package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/thanhtt-3322/conduit/internal/models"
)

// TagRepository đọc bảng tags.
type TagRepository struct {
	db *gorm.DB
}

// NewTagRepository nhận *gorm.DB đã mở sẵn.
func NewTagRepository(db *gorm.DB) *TagRepository {
	return &TagRepository{db: db}
}

// ListNames trả tên mọi tag theo thứ tự được tạo.
func (r *TagRepository) ListNames(ctx context.Context) ([]string, error) {
	// Khởi tạo slice rỗng để JSON ra [] chứ không phải null.
	names := []string{}
	err := r.db.WithContext(ctx).Model(&models.Tag{}).Order("id").Pluck("name", &names).Error
	return names, mapError("list tags", err)
}
