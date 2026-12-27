package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/thanhtt-3322/conduit/internal/models"
)

// UserRepository đọc ghi bảng users.
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository nhận *gorm.DB đã mở sẵn.
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// FindByUsername trả ErrNotFound khi không có người dùng.
func (r *UserRepository) FindByUsername(ctx context.Context, username string) (*models.User, error) {
	var u models.User
	if err := r.db.WithContext(ctx).Where("username = ?", username).First(&u).Error; err != nil {
		return nil, mapError("find user", err)
	}
	return &u, nil
}
