package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/thanhtt-3322/conduit/internal/presenter"
)

// NotImplemented giữ chỗ cho endpoint chưa viết.
func NotImplemented(c *echo.Context) error {
	return &presenter.APIError{Status: http.StatusNotImplemented, Field: "body", Message: "not implemented"}
}

// Ping dùng để kiểm tra server còn sống.
func Ping(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "pong"})
}
