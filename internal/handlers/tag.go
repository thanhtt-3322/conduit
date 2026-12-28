package handlers

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v5"
)

// TagService là danh sách tag (có cache) mà các handler cần.
type TagService interface {
	List(ctx context.Context) ([]string, error)
	Invalidate(ctx context.Context)
}

// TagHandler phục vụ /api/tags.
type TagHandler struct {
	tags TagService
}

// NewTagHandler nhận dependency qua constructor.
func NewTagHandler(tags TagService) *TagHandler {
	return &TagHandler{tags: tags}
}

// List trả GET /api/tags.
func (h *TagHandler) List(c *echo.Context) error {
	names, err := h.tags.List(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"tags": names})
}
