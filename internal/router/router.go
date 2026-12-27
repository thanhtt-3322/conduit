// Package router khai báo middleware và toàn bộ route ở một chỗ.
package router

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/thanhtt-3322/conduit/internal/handlers"
)

// Options là phần cấu hình mà router cần.
type Options struct {
	CORSOrigins []string
}

// New dựng Echo đã gắn middleware và route, dùng chung cho main và test.
func New(opts Options) *echo.Echo {
	e := echo.New()

	// Pre chạy trước khi router tìm route nên mới đổi được URL.
	e.Pre(middleware.RemoveTrailingSlash())
	// Use chạy theo đúng thứ tự đăng ký: RequestID đứng đầu để log nào cũng có id,
	// Recover đứng sau Logger để panic vẫn được ghi log với status 500.
	e.Use(middleware.RequestID())
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS(opts.CORSOrigins...))

	register(e)
	return e
}

func register(e *echo.Echo) {
	api := e.Group("/api")
	api.GET("/ping", handlers.Ping)
	api.GET("/tags", handlers.NotImplemented)
	api.GET("/articles", handlers.NotImplemented)
	api.GET("/articles/:slug", handlers.GetArticle)

	users := api.Group("/users")
	users.POST("", handlers.NotImplemented)
	users.POST("/login", handlers.NotImplemented)
}
