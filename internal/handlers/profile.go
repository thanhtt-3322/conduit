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

// Get godoc
//
//	@Summary	Xem profile
//	@Tags		profiles
//	@Produce	json
//	@Param		username path string true "Username"
//	@Success	200	{object}	presenter.ProfileResponse
//	@Failure	404	{object}	presenter.ErrorResponse
//	@Router		/profiles/{username} [get]
func (h *ProfileHandler) Get(c *echo.Context) error {
	logViewer(c)
	u, err := h.find(c)
	if err != nil {
		return err
	}
	return h.write(c, u)
}

// Follow godoc
//
//	@Summary	Follow
//	@Tags		profiles
//	@Produce	json
//	@Param		username path string true "Username"
//	@Security	Token
//	@Success	200	{object}	presenter.ProfileResponse
//	@Failure	401	{object}	presenter.ErrorResponse
//	@Failure	404	{object}	presenter.ErrorResponse
//	@Failure	422	{object}	presenter.ErrorResponse
//	@Router		/profiles/{username}/follow [post]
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

// Unfollow godoc
//
//	@Summary	Bỏ follow
//	@Tags		profiles
//	@Produce	json
//	@Param		username path string true "Username"
//	@Security	Token
//	@Success	200	{object}	presenter.ProfileResponse
//	@Failure	401	{object}	presenter.ErrorResponse
//	@Failure	404	{object}	presenter.ErrorResponse
//	@Router		/profiles/{username}/follow [delete]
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
		return nil, presenter.NotFound("profile")
	}
	return u, err
}

func (h *ProfileHandler) write(c *echo.Context, u *models.User) error {
	following, err := h.social.Following(c.Request().Context(), middleware.UserID(c), []uint{u.ID})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, presenter.ProfileResponse{Profile: presenter.NewProfile(*u, following[u.ID])})
}
