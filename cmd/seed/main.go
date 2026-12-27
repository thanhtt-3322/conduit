// Command seed sinh dữ liệu mẫu. Chạy lại nhiều lần không tạo bản ghi trùng.
package main

import (
	"log/slog"
	"os"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/thanhtt-3322/conduit/internal/config"
	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/repository"
)

// seedPassword là mật khẩu của các user mẫu, chỉ dùng trên máy phát triển.
const seedPassword = "password123"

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
	db, err := repository.Open(cfg.DatabaseURL, cfg.DB, cfg.DBLogSQL)
	if err != nil {
		return err
	}
	if err := repository.Migrate(db, cfg.DatabaseURL); err != nil {
		return err
	}

	return seed(db)
}

// seed dùng FirstOrCreate theo khóa tự nhiên nên chạy lại không nhân đôi.
func seed(db *gorm.DB) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(seedPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	users := map[string]*models.User{}
	for _, name := range []string{"jake", "jane"} {
		u := &models.User{Username: name, Email: name + "@example.com", Password: string(hash)}
		if err := db.Where(models.User{Username: name}).FirstOrCreate(u).Error; err != nil {
			return err
		}
		users[name] = u
	}

	tags := map[string]models.Tag{}
	for _, name := range []string{"go", "echo", "gorm", "docker", "testing"} {
		t := models.Tag{Name: name}
		if err := db.Where(t).FirstOrCreate(&t).Error; err != nil {
			return err
		}
		tags[name] = t
	}

	// Tạo theo thứ tự này nên "seed-3" là bài mới nhất.
	samples := []struct {
		slug, title, author string
		tags, comments      []string
	}{
		{"seed-1", "Seed 1", "jake", []string{"go", "echo"}, []string{"Hay quá", "Cảm ơn bạn"}},
		{"seed-2", "Seed 2", "jane", []string{"go", "gorm", "docker"}, []string{"Đã lưu lại"}},
		{"seed-3", "Seed 3", "jake", []string{"testing", "go"}, []string{"Chờ phần sau"}},
	}
	for _, s := range samples {
		a := models.Article{Slug: s.slug, Title: s.title, Description: "Bài mẫu " + s.title, Body: "Nội dung " + s.title, AuthorID: users[s.author].ID}
		res := db.Where(models.Article{Slug: s.slug}).FirstOrCreate(&a)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			continue // đã seed từ trước
		}
		list := make([]models.Tag, 0, len(s.tags))
		for _, name := range s.tags {
			list = append(list, tags[name])
		}
		if err := db.Model(&a).Omit("Tags.*").Association("Tags").Append(list); err != nil {
			return err
		}
		for _, body := range s.comments {
			other := users["jane"]
			if s.author == "jane" {
				other = users["jake"]
			}
			if err := db.Create(&models.Comment{Body: body, ArticleID: a.ID, AuthorID: other.ID}).Error; err != nil {
				return err
			}
		}
	}
	slog.Info("seed done")
	return nil
}
