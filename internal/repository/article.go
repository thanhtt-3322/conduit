package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/thanhtt-3322/conduit/internal/models"
)

// ArticleRepository đọc ghi bảng articles.
type ArticleRepository struct {
	db *gorm.DB
}

// NewArticleRepository nhận *gorm.DB đã mở sẵn.
func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

// withRelations nạp sẵn những gì presenter cần, tránh N+1.
func (r *ArticleRepository) withRelations(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).
		Joins("Author"). // belongs-to: gộp vào cùng câu SELECT
		Preload("Tags", orderTags)
}

// orderTags giữ tagList theo thứ tự tag được tạo.
func orderTags(tx *gorm.DB) *gorm.DB { return tx.Order("tags.id") }

// ArticleFilter là bộ lọc và trang của danh sách bài viết; field rỗng là không lọc.
type ArticleFilter struct {
	Tag    string
	Author string
	// Favorited là username: chỉ lấy bài người đó đã thích.
	Favorited string
	Limit     int
	Offset    int
}

// List trả một trang bài khớp bộ lọc, mới nhất trước, và TỔNG số bài khớp.
func (r *ArticleRepository) List(ctx context.Context, f ArticleFilter) ([]models.Article, int64, error) {
	return r.page(ctx, f.Limit, f.Offset, ByTag(f.Tag), ByAuthor(f.Author), FavoritedBy(f.Favorited))
}

// Feed trả bài của những người mà userID đang follow.
func (r *ArticleRepository) Feed(ctx context.Context, userID uint, limit, offset int) ([]models.Article, int64, error) {
	return r.page(ctx, limit, offset, FollowedBy(userID))
}

// page chạy COUNT rồi SELECT trên cùng bộ lọc; chỉ SELECT mới phân trang.
func (r *ArticleRepository) page(ctx context.Context, limit, offset int, filters ...scope) ([]models.Article, int64, error) {
	base := r.db.WithContext(ctx).Model(&models.Article{}).Scopes(filters...)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, mapError("count articles", err)
	}
	var articles []models.Article
	err := base.Scopes(newestFirst, Paginate(limit, offset)).
		Joins("Author").
		Find(&articles).Error
	if err == nil {
		err = r.loadTags(ctx, articles)
	}
	return articles, total, mapError("list articles", err)
}

// loadTags nạp tag cho cả trang bằng MỘT câu JOIN. Preload many2many tốn hai
// câu và quét qua reflection, là điểm nóng CPU của GET /api/articles khi đo
// bằng pprof.
func (r *ArticleRepository) loadTags(ctx context.Context, articles []models.Article) error {
	if len(articles) == 0 {
		return nil
	}
	ids := make([]uint, len(articles))
	index := make(map[uint]int, len(articles))
	for i, a := range articles {
		ids[i], index[a.ID] = a.ID, i
	}
	rows, err := r.db.WithContext(ctx).Table("article_tags").
		Select("article_tags.article_id, tags.id, tags.name").
		Joins("JOIN tags ON tags.id = article_tags.tag_id").
		Where("article_tags.article_id IN ?", ids).
		Order("tags.id").
		Rows()
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var articleID uint
		var t models.Tag
		if err := rows.Scan(&articleID, &t.ID, &t.Name); err != nil {
			return err
		}
		a := &articles[index[articleID]]
		a.Tags = append(a.Tags, t)
	}
	return rows.Err()
}

// Cursor là vị trí của bài cuối trang trước.
type Cursor struct {
	CreatedAt time.Time
	ID        uint
}

// ListAfter phân trang theo khóa: không OFFSET, không COUNT. after = nil là
// trang đầu; next = nil là đã hết.
func (r *ArticleRepository) ListAfter(ctx context.Context, f ArticleFilter, after *Cursor) (articles []models.Article, next *Cursor, err error) {
	q := r.db.WithContext(ctx).Model(&models.Article{}).
		Scopes(ByTag(f.Tag), ByAuthor(f.Author), FavoritedBy(f.Favorited), newestFirst)
	if after != nil {
		q = q.Scopes(Before(after.CreatedAt, after.ID))
	}
	// Lấy dư một bài để biết còn trang sau hay không.
	err = q.Joins("Author").Limit(f.Limit + 1).Find(&articles).Error
	if err == nil {
		err = r.loadTags(ctx, articles)
	}
	if err != nil {
		return nil, nil, mapError("list articles after cursor", err)
	}
	if len(articles) > f.Limit {
		articles = articles[:f.Limit]
		last := articles[len(articles)-1]
		next = &Cursor{CreatedAt: last.CreatedAt, ID: last.ID}
	}
	return articles, next, nil
}

// FindBySlug trả ErrNotFound khi slug không tồn tại.
func (r *ArticleRepository) FindBySlug(ctx context.Context, slug string) (*models.Article, error) {
	var a models.Article
	if err := r.withRelations(ctx).Where("articles.slug = ?", slug).First(&a).Error; err != nil {
		return nil, mapError("find article", err)
	}
	return &a, nil
}

// CreateWithTags tạo tag còn thiếu, bài viết và liên kết trong MỘT transaction:
// lỗi ở bước nào thì không bước nào được ghi lại.
func (r *ArticleRepository) CreateWithTags(ctx context.Context, a *models.Article, names []string) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Trong callback chỉ dùng tx; dùng r.db là nằm ngoài transaction.
		tags, err := findOrCreateTags(tx, names)
		if err != nil {
			return err
		}
		a.Tags, a.TagOrder = tags, tagNames(tags)
		// Omit("Tags.*"): chỉ ghi article_tags, không upsert lại bảng tags.
		return tx.Omit("Author", "Tags.*").Create(a).Error
	})
	return mapError("create article", err)
}

// Update lưu các cột của bài viết. names khác nil thì thay toàn bộ tag (rỗng là
// gỡ hết) trong cùng transaction.
func (r *ArticleRepository) Update(ctx context.Context, a *models.Article, names *[]string) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if names != nil {
			tags, err := findOrCreateTags(tx, *names)
			if err != nil {
				return err
			}
			a.TagOrder = tagNames(tags)
			if err := tx.Model(a).Omit("Tags.*").Association("Tags").Replace(tags); err != nil {
				return err
			}
			a.Tags = tags
		}
		// Không ghi đè bộ đếm bằng giá trị đã đọc trước đó: request favorite
		// chen giữa lúc đọc và lúc lưu sẽ bị mất.
		return tx.Omit(clause.Associations, "FavoritesCount").Save(a).Error
	})
	return mapError("update article", err)
}

// Delete xóa hẳn bài viết.
func (r *ArticleRepository) Delete(ctx context.Context, a *models.Article) error {
	return mapError("delete article", r.db.WithContext(ctx).Delete(a).Error)
}
