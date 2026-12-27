package presenter

import "github.com/thanhtt-3322/conduit/internal/models"

// Profile là thông tin công khai của một người dùng: không có email, password.
type Profile struct {
	Username  string  `json:"username"`
	Bio       *string `json:"bio"` // RealWorld cho phép null
	Image     *string `json:"image"`
	Following bool    `json:"following"`
}

// NewProfile nhận following từ bên ngoài để mapper không phải truy vấn DB.
func NewProfile(u models.User, following bool) Profile {
	return Profile{
		Username:  u.Username,
		Bio:       nullable(u.Bio),
		Image:     nullable(u.Image),
		Following: following,
	}
}

// nullable đổi chuỗi rỗng thành null trong JSON.
func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
