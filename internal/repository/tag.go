package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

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

// findOrCreateTags giữ đúng thứ tự client gửi, bỏ tên rỗng và tên lặp.
func findOrCreateTags(tx *gorm.DB, names []string) ([]models.Tag, error) {
	tags := make([]models.Tag, 0, len(names))
	seen := map[string]bool{}
	for _, name := range names {
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true

		var t models.Tag
		// ON CONFLICT DO NOTHING: request khác vừa tạo cùng tag thì không lỗi.
		err := tx.Where(models.Tag{Name: name}).
			Clauses(clause.OnConflict{DoNothing: true}).
			FirstOrCreate(&t).Error
		if err != nil {
			return nil, err
		}
		if t.ID == 0 { // bị request khác chen trước: đọc lại
			if err := tx.Where(models.Tag{Name: name}).First(&t).Error; err != nil {
				return nil, err
			}
		}
		tags = append(tags, t)
	}
	return tags, nil
}

func tagNames(tags []models.Tag) []string {
	names := make([]string, len(tags))
	for i, t := range tags {
		names[i] = t.Name
	}
	return names
}
