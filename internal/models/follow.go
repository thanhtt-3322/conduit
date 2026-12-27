package models

import "time"

// Follow là một dòng của bảng follows: follower theo dõi following.
// Khóa chính kép nên một cặp chỉ tồn tại một lần. Nó được đăng ký làm bảng
// nối của quan hệ User.Following (xem repository.Open).
type Follow struct {
	FollowerID  uint `gorm:"primaryKey"`
	FollowingID uint `gorm:"primaryKey;index"`
	CreatedAt   time.Time
}
