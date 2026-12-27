// Package middleware chứa middleware riêng của Conduit.
package middleware

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v5"
	"github.com/labstack/echo/v5"

	"github.com/thanhtt-3322/conduit/internal/presenter"
	"github.com/thanhtt-3322/conduit/internal/service"
)

// contextKey là nơi echo-jwt cất token đã kiểm tra.
const contextKey = "user"

func config(secret []byte) echojwt.Config {
	return echojwt.Config{
		SigningKey: secret,
		ContextKey: contextKey,
		// RealWorld dùng "Token <jwt>" chứ không phải "Bearer". Chú ý dấu cách.
		TokenLookup: "header:Authorization:Token ",
		NewClaimsFunc: func(*echo.Context) jwt.Claims {
			return new(service.Claims)
		},
	}
}

// RequireAuth chặn request không có token hợp lệ.
func RequireAuth(secret []byte) echo.MiddlewareFunc {
	cfg := config(secret)
	cfg.ErrorHandler = func(_ *echo.Context, err error) error {
		if errors.Is(err, echojwt.ErrJWTMissing) {
			return presenter.TokenError("is missing")
		}
		return presenter.TokenError("is invalid")
	}
	return echojwt.WithConfig(cfg)
}

// OptionalAuth cho khách đi qua, nhưng token sai hoặc hết hạn vẫn bị 401
// để frontend biết phải đăng nhập lại.
func OptionalAuth(secret []byte) echo.MiddlewareFunc {
	cfg := config(secret)
	cfg.ContinueOnIgnoredError = true
	cfg.ErrorHandler = func(_ *echo.Context, err error) error {
		if errors.Is(err, echojwt.ErrJWTMissing) {
			return nil // không có token: tiếp tục như khách
		}
		return presenter.TokenError("is invalid")
	}
	return echojwt.WithConfig(cfg)
}

// UserID trả ID của người gọi, hoặc 0 nếu là khách.
func UserID(c *echo.Context) uint {
	tok, err := echo.ContextGet[*jwt.Token](c, contextKey)
	if err != nil {
		return 0
	}
	claims, ok := tok.Claims.(*service.Claims)
	if !ok {
		return 0
	}
	return claims.UserID
}
