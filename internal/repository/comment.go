package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/thanhtt-3322/conduit/internal/models"
)

// CommentRepository đọc ghi bảng comments.
type CommentRepository struct {
	db *gorm.DB
}

// NewCommentRepository nhận *gorm.DB đã mở sẵn.
func NewCommentRepository(db *gorm.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

// ListByArticle trả comment của một bài, mới nhất trước.
func (r *CommentRepository) ListByArticle(ctx context.Context, articleID uint) ([]models.Comment, error) {
	var comments []models.Comment
	err := r.db.WithContext(ctx).
		Joins("Author").
		Where("comments.article_id = ?", articleID).
		Order("comments.created_at DESC, comments.id DESC").
		Find(&comments).Error
	return comments, mapError("list comments", err)
}

// Create thêm một comment.
func (r *CommentRepository) Create(ctx context.Context, c *models.Comment) error {
	return mapError("create comment", r.db.WithContext(ctx).Omit("Author").Create(c).Error)
}

// FindInArticle tìm comment theo id VÀ bài viết, nên đổi slug trên URL không
// đụng được tới comment của bài khác.
func (r *CommentRepository) FindInArticle(ctx context.Context, id, articleID uint) (*models.Comment, error) {
	var c models.Comment
	err := r.db.WithContext(ctx).Where("id = ? AND article_id = ?", id, articleID).First(&c).Error
	if err != nil {
		return nil, mapError("find comment", err)
	}
	return &c, nil
}

// Delete xóa một comment.
func (r *CommentRepository) Delete(ctx context.Context, c *models.Comment) error {
	return mapError("delete comment", r.db.WithContext(ctx).Delete(c).Error)
}
