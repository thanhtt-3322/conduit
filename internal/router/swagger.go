//go:build !noswagger

package router

import (
	"github.com/labstack/echo/v5"
	echoSwagger "github.com/swaggo/echo-swagger/v2"

	_ "github.com/thanhtt-3322/conduit/docs" // đăng ký spec do swag sinh
)

func registerSwagger(e *echo.Echo) {
	e.GET("/swagger/*", echoSwagger.WrapHandler)
}
