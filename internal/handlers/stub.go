// Package handlers nhận request, gọi repository và trả JSON.
package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// NotImplemented giữ chỗ cho endpoint chưa viết.
func NotImplemented(c *echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]string{"message": "not implemented"})
}

// GetArticle mới chỉ đọc slug; dữ liệu thật có ở bài 2.
func GetArticle(c *echo.Context) error {
	c.Logger().Info("get article", "slug", c.Param("slug"))
	return NotImplemented(c)
}

// Ping dùng để kiểm tra server còn sống.
func Ping(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "pong"})
}
