package models

import "time"

// Article không nhúng gorm.Model vì không cần soft delete: bài đã "xóa mềm"
// sẽ vẫn chiếm unique index của slug.
type Article struct {
	ID          uint   `gorm:"primaryKey"`
	Slug        string `gorm:"uniqueIndex;not null"`
	Title       string `gorm:"not null"`
	Description string `gorm:"not null"`
	Body        string `gorm:"not null"`
	AuthorID    uint   `gorm:"index;not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
