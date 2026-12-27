package repository

import (
	"context"

	"gorm.io/gorm"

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

// List trả mọi bài, mới nhất trước, kèm tổng số bài.
func (r *ArticleRepository) List(ctx context.Context) ([]models.Article, int64, error) {
	var articles []models.Article
	// id làm tiêu chí phụ để thứ tự ổn định khi hai bài trùng created_at.
	if err := r.db.WithContext(ctx).Order("created_at DESC, id DESC").Find(&articles).Error; err != nil {
		return nil, 0, mapError("list articles", err)
	}
	return articles, int64(len(articles)), nil
}

// FindBySlug trả ErrNotFound khi slug không tồn tại.
func (r *ArticleRepository) FindBySlug(ctx context.Context, slug string) (*models.Article, error) {
	var a models.Article
	if err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&a).Error; err != nil {
		return nil, mapError("find article", err)
	}
	return &a, nil
}

// Create thêm bài mới.
func (r *ArticleRepository) Create(ctx context.Context, a *models.Article) error {
	return mapError("create article", r.db.WithContext(ctx).Create(a).Error)
}

// Update lưu lại toàn bộ cột của bài đã đọc từ DB.
func (r *ArticleRepository) Update(ctx context.Context, a *models.Article) error {
	return mapError("update article", r.db.WithContext(ctx).Save(a).Error)
}

// Delete xóa hẳn bài viết.
func (r *ArticleRepository) Delete(ctx context.Context, a *models.Article) error {
	return mapError("delete article", r.db.WithContext(ctx).Delete(a).Error)
}
