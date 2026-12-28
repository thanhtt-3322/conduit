package models

import "time"

// Article không nhúng gorm.Model vì không cần soft delete: bài đã "xóa mềm"
// sẽ vẫn chiếm unique index của slug.
type Article struct {
	ID          uint      `gorm:"primaryKey;index:idx_articles_created_id,sort:desc,priority:2"`
	Slug        string    `gorm:"uniqueIndex;not null"`
	Title       string    `gorm:"not null"`
	Description string    `gorm:"not null"`
	Body        string    `gorm:"not null"`
	AuthorID    uint      `gorm:"index;not null"`
	CreatedAt   time.Time `gorm:"index:idx_articles_created_id,sort:desc,priority:1"` // cho keyset pagination
	UpdatedAt   time.Time
	// FavoritesCount là bản đếm sẵn của bảng favorites (phi chuẩn hóa). Chỉ
	// SocialRepository được cập nhật, bằng phép cộng ngay trong DB.
	FavoritesCount int64 `gorm:"not null;default:0"`

	Author User // Belongs To
	// Xóa bài thì DB tự xóa comment và dòng trong article_tags.
	Comments []Comment `gorm:"constraint:OnDelete:CASCADE"`
	Tags     []Tag     `gorm:"many2many:article_tags;constraint:OnDelete:CASCADE"`
	// TagOrder giữ thứ tự tagList client gửi; bảng nối article_tags không có
	// thứ tự.
	TagOrder []string `gorm:"serializer:json"`
}
