package handlers

import (
	"context"
	"errors"

	"github.com/labstack/echo/v5"

	"github.com/thanhtt-3322/conduit/internal/middleware"
	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/presenter"
	"github.com/thanhtt-3322/conduit/internal/repository"
)

// UserFinder tìm người dùng.
type UserFinder interface {
	FindByID(ctx context.Context, id uint) (*models.User, error)
	FindByUsername(ctx context.Context, username string) (*models.User, error)
}

// currentUser đọc người đang đăng nhập (route phải đi qua RequireAuth).
func currentUser(c *echo.Context, users UserFinder) (*models.User, error) {
	u, err := users.FindByID(c.Request().Context(), middleware.UserID(c))
	if errors.Is(err, repository.ErrNotFound) {
		// Token còn hạn nhưng tài khoản không còn.
		return nil, presenter.TokenError("is invalid")
	}
	return u, err
}

// logViewer ghi lại người đang xem ở các route đăng nhập tùy chọn.
func logViewer(c *echo.Context) {
	if id := middleware.UserID(c); id != 0 {
		c.Logger().Info("viewer", "path", c.Path(), "viewer", id)
		return
	}
	c.Logger().Info("viewer", "path", c.Path(), "viewer", "guest")
}
