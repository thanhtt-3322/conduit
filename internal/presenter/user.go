package presenter

import "github.com/thanhtt-3322/conduit/internal/models"

// User là tài khoản của CHÍNH người gọi: có email và token, không có password.
type User struct {
	Email    string  `json:"email"`
	Token    string  `json:"token"`
	Username string  `json:"username"`
	Bio      *string `json:"bio"`
	Image    *string `json:"image"`
}

// NewUser ghép user với token vừa cấp.
func NewUser(u models.User, token string) User {
	return User{
		Email:    u.Email,
		Token:    token,
		Username: u.Username,
		Bio:      nullable(u.Bio),
		Image:    nullable(u.Image),
	}
}
