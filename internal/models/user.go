// Package models chứa các struct GORM ánh xạ sang bảng.
package models

import "gorm.io/gorm"

// User là tài khoản đăng nhập và cũng là tác giả.
type User struct {
	gorm.Model
	Username string `gorm:"uniqueIndex;not null"`
	Email    string `gorm:"uniqueIndex;not null"`
	Password string `gorm:"not null"` // lưu hash bcrypt, không bao giờ lưu plaintext
	Bio      string
	Image    string

	// Quan hệ tự tham chiếu: bảng follows(follower_id, following_id).
	Following []User `gorm:"many2many:follows;joinForeignKey:FollowerID;joinReferences:FollowingID;constraint:OnDelete:CASCADE"`
}
