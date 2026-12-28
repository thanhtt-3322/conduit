// Command api chạy REST API của Conduit.
package main

import (
	"context"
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

func main() {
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

	e := router.New(router.Options{
		CORSOrigins: cfg.CORSOrigins,
		Articles:    repository.NewArticleRepository(db),
		Tags:        repository.NewTagRepository(db),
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
