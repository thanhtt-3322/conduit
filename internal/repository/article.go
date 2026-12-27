package repository

import (
	"context"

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
		Preload("Tags", func(tx *gorm.DB) *gorm.DB { return tx.Order("tags.id") })
}

// List trả mọi bài, mới nhất trước, kèm tổng số bài.
func (r *ArticleRepository) List(ctx context.Context) ([]models.Article, int64, error) {
	var articles []models.Article
	// id làm tiêu chí phụ để thứ tự ổn định khi hai bài trùng created_at.
	if err := r.withRelations(ctx).Order("articles.created_at DESC, articles.id DESC").Find(&articles).Error; err != nil {
		return nil, 0, mapError("list articles", err)
	}
	return articles, int64(len(articles)), nil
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
		a.Tags = tags
		// Omit("Tags.*"): chỉ ghi article_tags, không upsert lại bảng tags.
		return tx.Omit("Author", "Tags.*").Create(a).Error
	})
	return mapError("create article", err)
}

// Update lưu các cột của bài viết, không đụng tới quan hệ.
func (r *ArticleRepository) Update(ctx context.Context, a *models.Article) error {
	return mapError("update article", r.db.WithContext(ctx).Omit(clause.Associations).Save(a).Error)
}

// Delete xóa hẳn bài viết.
func (r *ArticleRepository) Delete(ctx context.Context, a *models.Article) error {
	return mapError("delete article", r.db.WithContext(ctx).Delete(a).Error)
}
