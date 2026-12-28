package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// Ping dùng để kiểm tra server còn sống.
func Ping(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "pong"})
}
