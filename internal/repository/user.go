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

// FindByID trả ErrNotFound khi không có người dùng.
func (r *UserRepository) FindByID(ctx context.Context, id uint) (*models.User, error) {
	var u models.User
	if err := r.db.WithContext(ctx).First(&u, id).Error; err != nil {
		return nil, mapError("find user", err)
	}
	return &u, nil
}

// FindByEmail trả ErrNotFound khi không có người dùng.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error; err != nil {
		return nil, mapError("find user", err)
	}
	return &u, nil
}

// Create thêm người dùng; trùng email/username trả ErrDuplicate.
func (r *UserRepository) Create(ctx context.Context, u *models.User) error {
	return mapError("create user", r.db.WithContext(ctx).Create(u).Error)
}

// Update lưu lại người dùng đã đọc từ DB.
func (r *UserRepository) Update(ctx context.Context, u *models.User) error {
	return mapError("update user", r.db.WithContext(ctx).Save(u).Error)
}
