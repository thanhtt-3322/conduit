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
	Articles    handlers.ArticleRepository
	Tags        handlers.TagRepository
	Comments    handlers.CommentRepository
	Users       handlers.UserFinder
}

// New dựng Echo đã gắn middleware và route, dùng chung cho main và test.
func New(opts Options) *echo.Echo {
	e := echo.New()
	e.Validator = handlers.NewValidator()
	e.HTTPErrorHandler = handlers.ErrorHandler

	// Pre chạy trước khi router tìm route nên mới đổi được URL.
	e.Pre(middleware.RemoveTrailingSlash())
	// Use chạy theo đúng thứ tự đăng ký: RequestID đứng đầu để log nào cũng có id,
	// Recover đứng sau Logger để panic vẫn được ghi log với status 500.
	e.Use(middleware.RequestID())
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS(opts.CORSOrigins...))

	register(e, opts)
	return e
}

func register(e *echo.Echo, opts Options) {
	api := e.Group("/api")
	api.GET("/ping", handlers.Ping)

	tags := handlers.NewTagHandler(opts.Tags)
	api.GET("/tags", tags.List)

	articles := handlers.NewArticleHandler(opts.Articles, opts.Users)
	ag := api.Group("/articles")
	ag.GET("", articles.List)
	ag.POST("", articles.Create)
	ag.GET("/:slug", articles.Get)
	ag.PUT("/:slug", articles.Update)
	ag.DELETE("/:slug", articles.Delete)

	comments := handlers.NewCommentHandler(opts.Articles, opts.Comments, opts.Users)
	ag.GET("/:slug/comments", comments.List)
	ag.POST("/:slug/comments", comments.Create)

	profiles := handlers.NewProfileHandler(opts.Users)
	api.GET("/profiles/:username", profiles.Get)

	users := api.Group("/users")
	users.POST("", handlers.NotImplemented)
	users.POST("/login", handlers.NotImplemented)
}
