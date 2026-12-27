package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/repository"
)

// UserFinder tìm người dùng theo username.
type UserFinder interface {
	FindByUsername(ctx context.Context, username string) (*models.User, error)
}

// debugUser lấy người đang thao tác từ header X-Debug-User.
// CHỈ DÙNG TẠM: ai cũng giả mạo được. Bài 4 thay bằng JWT.
func debugUser(c *echo.Context, users UserFinder) (*models.User, error) {
	u, err := users.FindByUsername(c.Request().Context(), c.Request().Header.Get("X-Debug-User"))
	if errors.Is(err, repository.ErrNotFound) {
		return nil, &APIError{Status: http.StatusUnauthorized, Field: "body", Message: "unknown X-Debug-User"}
	}
	return u, err
}
