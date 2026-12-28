package models

import "time"

// Favorite là một dòng của bảng favorites. Khóa chính kép (user_id, article_id)
// đảm bảo ở mức DB rằng một người không thể thích một bài hai lần.
type Favorite struct {
	UserID    uint `gorm:"primaryKey"`
	ArticleID uint `gorm:"primaryKey;index"`
	CreatedAt time.Time

	User    User    `gorm:"constraint:OnDelete:CASCADE"`
	Article Article `gorm:"constraint:OnDelete:CASCADE"`
}
