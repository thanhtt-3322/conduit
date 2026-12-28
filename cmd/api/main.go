// Command api chạy REST API của Conduit.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/thanhtt-3322/conduit/internal/config"
	"github.com/thanhtt-3322/conduit/internal/repository"
	"github.com/thanhtt-3322/conduit/internal/router"
	"github.com/thanhtt-3322/conduit/internal/service"
)

const (
	gracefulTimeout = 10 * time.Second
	tokenTTL        = 72 * time.Hour
)

// @title						Conduit API
// @version					1.0
// @description				Backend RealWorld (Conduit) viết bằng Echo v5 và GORM.
// @BasePath					/api
// @securityDefinitions.apikey	Token
// @in							header
// @name						Authorization
// @description				Nhập: `Token <jwt>` (không phải Bearer).
func main() {
	healthcheck := flag.Bool("healthcheck", false, "gọi /api/ping của server đang chạy rồi thoát (cho Docker)")
	flag.Parse()
	if *healthcheck {
		os.Exit(ping())
	}
	// Log JSON giống request log của Echo, để mọi dòng lọc được cùng một cách.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run tách khỏi main để defer chạy được trước khi os.Exit.
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := cfg.CheckSecret(); err != nil {
		return err
	}
	if cfg.PprofAddr != "" {
		startPprof(cfg.PprofAddr)
	}
	db, err := repository.Open(cfg.DatabaseURL, cfg.DB, cfg.DBLogSQL)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	// Chạy sau khi Start return, tức là khi mọi request dở dang đã xong.
	defer func() {
		if err := sqlDB.Close(); err != nil {
			slog.Error("close database", "error", err)
		}
		slog.Info("database closed")
	}()
	if err := repository.Migrate(db, cfg.DatabaseURL); err != nil {
		return err
	}

	cache, err := service.NewRedisCache(cfg.RedisURL)
	if err != nil {
		return err
	}
	defer func() {
		if err := cache.Close(); err != nil {
			slog.Error("close redis", "error", err)
		}
	}()

	e := router.New(router.Options{
		CORSOrigins: cfg.CORSOrigins,
		Articles:    repository.NewArticleRepository(db),
		Tags:        service.NewTagService(repository.NewTagRepository(db), cache, slog.Default()),
		Comments:    repository.NewCommentRepository(db),
		Users:       repository.NewUserRepository(db),
		Social:      repository.NewSocialRepository(db),
		JWTSecret:   cfg.JWTSecret,
		Tokens:      service.NewTokenIssuer(cfg.JWTSecret, tokenTTL),

		LoginRatePerMinute: cfg.LoginRatePerMinute,
	})
	for _, r := range e.Router().Routes() {
		e.Logger.Info("route", "method", r.Method, "path", r.Path)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	sc := echo.StartConfig{Address: ":" + cfg.Port, GracefulTimeout: gracefulTimeout}
	return sc.Start(ctx, e)
}
