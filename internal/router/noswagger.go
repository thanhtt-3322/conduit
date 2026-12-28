//go:build noswagger

package router

import "github.com/labstack/echo/v5"

// Image Docker build với -tags noswagger: bộ file Swagger UI nhúng nặng khoảng
// 8 MB và không cần khi chạy production.
func registerSwagger(*echo.Echo) {}
