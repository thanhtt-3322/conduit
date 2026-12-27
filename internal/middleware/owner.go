package middleware

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/presenter"
	"github.com/thanhtt-3322/conduit/internal/repository"
)

const articleKey = "article"

// ArticleFinder là phần repository mà middleware này cần.
type ArticleFinder interface {
	FindBySlug(ctx context.Context, slug string) (*models.Article, error)
}

// RequireArticleOwner chỉ cho tác giả đi tiếp. Phải đặt SAU RequireAuth.
// Bài viết đã đọc được gắn vào context để handler không truy vấn lại.
func RequireArticleOwner(articles ArticleFinder) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			a, err := articles.FindBySlug(c.Request().Context(), c.Param("slug"))
			if errors.Is(err, repository.ErrNotFound) {
				return &presenter.APIError{Status: http.StatusNotFound, Field: "body", Message: "not found"}
			}
			if err != nil {
				return err
			}
			if a.AuthorID != UserID(c) {
				return &presenter.APIError{Status: http.StatusForbidden, Field: "body", Message: "forbidden"}
			}
			c.Set(articleKey, a)
			return next(c)
		}
	}
}

// Article lấy bài viết mà RequireArticleOwner đã gắn vào context.
func Article(c *echo.Context) (*models.Article, error) {
	return echo.ContextGet[*models.Article](c, articleKey)
}
