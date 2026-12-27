package models

import "time"

// Comment thuộc một bài viết và một người viết.
type Comment struct {
	ID        uint   `gorm:"primaryKey"`
	Body      string `gorm:"not null"`
	ArticleID uint   `gorm:"index;not null"`
	AuthorID  uint   `gorm:"index;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time

	Author User
}
