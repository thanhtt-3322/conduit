// Command seed sinh dữ liệu mẫu. Chạy lại nhiều lần không tạo bản ghi trùng.
package main

import (
	"log/slog"
	"os"

	"github.com/thanhtt-3322/conduit/internal/config"
	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/repository"
)

func main() {
	if err := run(); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := repository.Open(cfg.DatabaseURL, cfg.DB)
	if err != nil {
		return err
	}
	if err := repository.Migrate(db, cfg.DatabaseURL); err != nil {
		return err
	}

	for _, name := range []string{"go", "echo", "gorm", "docker", "testing"} {
		tag := models.Tag{Name: name}
		if err := db.Where(tag).FirstOrCreate(&tag).Error; err != nil {
			return err
		}
	}

	// Tạo theo thứ tự này nên "seed-3" là bài mới nhất.
	articles := []models.Article{
		{Slug: "seed-1", Title: "Seed 1", Description: "Bài mẫu thứ nhất", Body: "Nội dung 1"},
		{Slug: "seed-2", Title: "Seed 2", Description: "Bài mẫu thứ hai", Body: "Nội dung 2"},
		{Slug: "seed-3", Title: "Seed 3", Description: "Bài mẫu thứ ba", Body: "Nội dung 3"},
	}
	for _, a := range articles {
		if err := db.Where(models.Article{Slug: a.Slug}).FirstOrCreate(&a).Error; err != nil {
			return err
		}
	}
	slog.Info("seed done")
	return nil
}
