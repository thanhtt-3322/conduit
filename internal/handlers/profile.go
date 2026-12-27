package handlers

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/thanhtt-3322/conduit/internal/presenter"
	"github.com/thanhtt-3322/conduit/internal/repository"
)

// ProfileHandler phục vụ /api/profiles.
type ProfileHandler struct {
	users UserFinder
}

// NewProfileHandler nhận dependency qua constructor.
func NewProfileHandler(users UserFinder) *ProfileHandler {
	return &ProfileHandler{users: users}
}

// Get trả GET /api/profiles/:username.
func (h *ProfileHandler) Get(c *echo.Context) error {
	logViewer(c)
	u, err := h.users.FindByUsername(c.Request().Context(), c.Param("username"))
	if errors.Is(err, repository.ErrNotFound) {
		return errNotFound()
	}
	if err != nil {
		return err
	}
	// following luôn false cho tới bài 6.
	return c.JSON(http.StatusOK, map[string]any{"profile": presenter.NewProfile(*u, false)})
}
