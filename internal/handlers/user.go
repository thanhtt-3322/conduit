package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/presenter"
	"github.com/thanhtt-3322/conduit/internal/repository"
	"github.com/thanhtt-3322/conduit/internal/service"
)

// UserRepository là những gì UserHandler cần.
type UserRepository interface {
	UserFinder
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	Create(ctx context.Context, u *models.User) error
	Update(ctx context.Context, u *models.User) error
}

// TokenIssuer cấp JWT.
type TokenIssuer interface {
	Issue(userID uint) (string, error)
}

// UserHandler phục vụ đăng ký, đăng nhập và /api/user.
type UserHandler struct {
	users  UserRepository
	tokens TokenIssuer
}

// NewUserHandler nhận dependency qua constructor.
func NewUserHandler(users UserRepository, tokens TokenIssuer) *UserHandler {
	return &UserHandler{users: users, tokens: tokens}
}

type registerRequest struct {
	User struct {
		Username string `json:"username" validate:"required"`
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,min=8,maxbytes=72"`
	} `json:"user"`
}

type loginRequest struct {
	User struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,maxbytes=72"`
	} `json:"user"`
}

type updateUserRequest struct {
	User struct {
		Email    optionalString `json:"email"`
		Username optionalString `json:"username"`
		Password optionalString `json:"password"`
		Bio      optionalString `json:"bio"`
		Image    optionalString `json:"image"`
	} `json:"user"`
}

// userChanges là phần cần kiểm tra của một lần cập nhật; nil là không đổi.
type userChanges struct {
	Email    *string `json:"email" validate:"omitnil,notblank,email"`
	Username *string `json:"username" validate:"omitnil,notblank"`
	Password *string `json:"password" validate:"omitnil,notblank,min=8,maxbytes=72"`
}

// Register trả POST /api/users.
func (h *UserHandler) Register(c *echo.Context) error {
	var req registerRequest
	if err := bindAndValidate(c, &req); err != nil {
		return err
	}
	hash, err := service.HashPassword(req.User.Password)
	if err != nil {
		return err
	}
	u := &models.User{Username: req.User.Username, Email: req.User.Email, Password: hash}
	if err := h.users.Create(c.Request().Context(), u); err != nil {
		return h.writeError(c.Request().Context(), u, err)
	}
	return h.write(c, http.StatusCreated, u)
}

// Login trả POST /api/users/login.
func (h *UserHandler) Login(c *echo.Context) error {
	var req loginRequest
	if err := bindAndValidate(c, &req); err != nil {
		return err
	}
	// Một thông điệp chung cho cả hai trường hợp: không tiết lộ email nào tồn tại.
	invalid := &presenter.APIError{Status: http.StatusUnauthorized, Field: "credentials", Message: "invalid"}

	u, err := h.users.FindByEmail(c.Request().Context(), req.User.Email)
	if errors.Is(err, repository.ErrNotFound) {
		service.CheckDummyPassword(req.User.Password)
		return invalid
	}
	if err != nil {
		return err
	}
	if !service.CheckPassword(u.Password, req.User.Password) {
		return invalid
	}
	return h.write(c, http.StatusOK, u)
}

// Current trả GET /api/user.
func (h *UserHandler) Current(c *echo.Context) error {
	u, err := currentUser(c, h.users)
	if err != nil {
		return err
	}
	return h.write(c, http.StatusOK, u)
}

// Update trả PUT /api/user.
func (h *UserHandler) Update(c *echo.Context) error {
	var req updateUserRequest
	if err := echo.BindBody(c, &req); err != nil {
		return err
	}
	in := req.User
	changes := userChanges{
		Email:    in.Email.required(),
		Username: in.Username.required(),
		Password: in.Password.required(),
	}
	if err := c.Validate(&changes); err != nil {
		return err
	}
	u, err := currentUser(c, h.users)
	if err != nil {
		return err
	}
	if changes.Email != nil {
		u.Email = *changes.Email
	}
	if changes.Username != nil {
		u.Username = *changes.Username
	}
	if changes.Password != nil {
		if u.Password, err = service.HashPassword(*changes.Password); err != nil {
			return err
		}
	}
	// bio và image được phép xóa: null hay "" đều lưu rỗng, trả ra null.
	if in.Bio.Set {
		u.Bio = in.Bio.orEmpty()
	}
	if in.Image.Set {
		u.Image = in.Image.orEmpty()
	}
	if err := h.users.Update(c.Request().Context(), u); err != nil {
		return h.writeError(c.Request().Context(), u, err)
	}
	return h.write(c, http.StatusOK, u)
}

func (h *UserHandler) write(c *echo.Context, status int, u *models.User) error {
	token, err := h.tokens.Issue(u.ID)
	if err != nil {
		return err
	}
	return c.JSON(status, map[string]any{"user": presenter.NewUser(*u, token)})
}

// writeError đổi lỗi trùng khóa thành 409 kèm đúng tên field. Unique index
// của DB là chốt chặn thật; truy vấn ở đây chỉ để biết field nào bị trùng.
func (h *UserHandler) writeError(ctx context.Context, u *models.User, err error) error {
	if !errors.Is(err, repository.ErrDuplicate) {
		return err
	}
	field := "email"
	if other, findErr := h.users.FindByUsername(ctx, u.Username); findErr == nil && other.ID != u.ID {
		field = "username"
	}
	return &presenter.APIError{Status: http.StatusConflict, Field: field, Message: "has already been taken"}
}

// bindAndValidate đọc body JSON rồi kiểm tra tag validate.
func bindAndValidate(c *echo.Context, req any) error {
	if err := echo.BindBody(c, req); err != nil {
		return err
	}
	return c.Validate(req)
}
