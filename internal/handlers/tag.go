package handlers

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v5"
)

// TagRepository là những gì TagHandler cần.
type TagRepository interface {
	ListNames(ctx context.Context) ([]string, error)
}

// TagHandler phục vụ /api/tags.
type TagHandler struct {
	repo TagRepository
}

// NewTagHandler nhận dependency qua constructor.
func NewTagHandler(repo TagRepository) *TagHandler {
	return &TagHandler{repo: repo}
}

// List trả GET /api/tags.
func (h *TagHandler) List(c *echo.Context) error {
	names, err := h.repo.ListNames(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"tags": names})
}
