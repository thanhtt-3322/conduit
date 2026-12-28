// Package router khai báo middleware và toàn bộ route ở một chỗ.
package router

import (
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/thanhtt-3322/conduit/internal/handlers"
	auth "github.com/thanhtt-3322/conduit/internal/middleware"
)

// Options là phần cấu hình mà router cần.
type Options struct {
	CORSOrigins []string
	Articles    handlers.ArticleRepository
	Tags        handlers.TagService
	Comments    handlers.CommentRepository
	Users       handlers.UserRepository
	Social      handlers.SocialRepository
	JWTSecret   []byte
	Tokens      handlers.TokenIssuer
	// LoginRatePerMinute giới hạn số lần login mỗi IP; 0 là không giới hạn.
	LoginRatePerMinute int
}

// New dựng Echo đã gắn middleware và route, dùng chung cho main và test.
func New(opts Options) *echo.Echo {
	e := echo.New()
	e.Validator = handlers.NewValidator()
	e.IPExtractor = echo.ExtractIPDirect()
	e.HTTPErrorHandler = handlers.ErrorHandler

	// Pre chạy trước khi router tìm route nên mới đổi được URL.
	e.Pre(middleware.RemoveTrailingSlash())
	// Use chạy theo đúng thứ tự đăng ký: RequestID đứng đầu để log nào cũng có id,
	// Recover đứng sau Logger để panic vẫn được ghi log với status 500.
	e.Use(middleware.RequestID())
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	// CORS panic nếu không có origin nào, nên chỉ gắn khi được cấu hình.
	if len(opts.CORSOrigins) > 0 {
		e.Use(middleware.CORS(opts.CORSOrigins...))
	}

	register(e, opts)
	return e
}

func register(e *echo.Echo, opts Options) {
	required := auth.RequireAuth(opts.JWTSecret)
	optional := auth.OptionalAuth(opts.JWTSecret)

	tags := handlers.NewTagHandler(opts.Tags)
	users := handlers.NewUserHandler(opts.Users, opts.Tokens)
	profiles := handlers.NewProfileHandler(opts.Users, opts.Social)
	articles := handlers.NewArticleHandler(opts.Articles, opts.Users, opts.Social, opts.Tags)
	comments := handlers.NewCommentHandler(opts.Articles, opts.Comments, opts.Users, opts.Social)

	registerSwagger(e)

	api := e.Group("/api")
	api.GET("/ping", handlers.Ping)
	api.GET("/tags", tags.List)

	api.POST("/users", users.Register)
	api.POST("/users/login", users.Login, loginLimit(opts.LoginRatePerMinute)...)
	api.GET("/user", users.Current, required)
	api.PUT("/user", users.Update, required)

	api.GET("/profiles/:username", profiles.Get, optional)
	api.POST("/profiles/:username/follow", profiles.Follow, required)
	api.DELETE("/profiles/:username/follow", profiles.Unfollow, required)

	ag := api.Group("/articles")
	owner := auth.RequireArticleOwner(opts.Articles)
	ag.GET("", articles.List, optional)
	ag.GET("/feed", articles.Feed, required)
	ag.POST("", articles.Create, required)
	ag.GET("/:slug", articles.Get, optional)
	ag.PUT("/:slug", articles.Update, required, owner)
	ag.DELETE("/:slug", articles.Delete, required, owner)
	ag.GET("/:slug/comments", comments.List, optional)
	ag.POST("/:slug/comments", comments.Create, required)
	ag.DELETE("/:slug/comments/:id", comments.Delete, required)
	ag.POST("/:slug/favorite", articles.Favorite, required)
	ag.DELETE("/:slug/favorite", articles.Unfavorite, required)
}

// loginLimit chống dò mật khẩu. Bộ đếm nằm trong bộ nhớ nên chỉ đúng khi chạy
// một instance; nhiều instance cần store dùng chung (Redis).
func loginLimit(perMinute int) []echo.MiddlewareFunc {
	if perMinute <= 0 {
		return nil
	}
	store := middleware.NewRateLimiterMemoryStoreWithConfig(middleware.RateLimiterMemoryStoreConfig{
		Rate:      float64(perMinute) / 60, // request mỗi giây
		Burst:     perMinute,
		ExpiresIn: 3 * time.Minute,
	})
	return []echo.MiddlewareFunc{middleware.RateLimiter(store)}
}
