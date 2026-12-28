package handlers

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/thanhtt-3322/conduit/internal/middleware"
	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/presenter"
	"github.com/thanhtt-3322/conduit/internal/repository"
)

// ProfileHandler phục vụ /api/profiles.
type ProfileHandler struct {
	users  UserFinder
	social SocialRepository
}

// NewProfileHandler nhận dependency qua constructor.
func NewProfileHandler(users UserFinder, social SocialRepository) *ProfileHandler {
	return &ProfileHandler{users: users, social: social}
}

// Get trả GET /api/profiles/:username.
func (h *ProfileHandler) Get(c *echo.Context) error {
	logViewer(c)
	u, err := h.find(c)
	if err != nil {
		return err
	}
	return h.write(c, u)
}

// Follow trả POST /api/profiles/:username/follow.
func (h *ProfileHandler) Follow(c *echo.Context) error {
	u, err := h.find(c)
	if err != nil {
		return err
	}
	me := middleware.UserID(c)
	if u.ID == me {
		return &presenter.APIError{Status: http.StatusUnprocessableEntity, Field: "username", Message: "can't follow yourself"}
	}
	if err := h.social.Follow(c.Request().Context(), me, u.ID); err != nil {
		return err
	}
	return h.write(c, u)
}

// Unfollow trả DELETE /api/profiles/:username/follow.
func (h *ProfileHandler) Unfollow(c *echo.Context) error {
	u, err := h.find(c)
	if err != nil {
		return err
	}
	if err := h.social.Unfollow(c.Request().Context(), middleware.UserID(c), u.ID); err != nil {
		return err
	}
	return h.write(c, u)
}

func (h *ProfileHandler) find(c *echo.Context) (*models.User, error) {
	u, err := h.users.FindByUsername(c.Request().Context(), c.Param("username"))
	if errors.Is(err, repository.ErrNotFound) {
		return nil, errNotFound()
	}
	return u, err
}

func (h *ProfileHandler) write(c *echo.Context, u *models.User) error {
	following, err := h.social.Following(c.Request().Context(), middleware.UserID(c), []uint{u.ID})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"profile": presenter.NewProfile(*u, following[u.ID])})
}
