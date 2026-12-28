// Package repository là tầng duy nhất biết về GORM; nó không biết gì về HTTP.
package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/thanhtt-3322/conduit/internal/config"
	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/migrations"
)

// Open mở connection pool. Chỉ gọi một lần khi khởi động.
func Open(dsn string, pool config.Pool, logSQL bool) (*gorm.DB, error) {
	level := logger.Warn
	if logSQL {
		level = logger.Info
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		TranslateError: true, // lỗi trùng khóa thành gorm.ErrDuplicatedKey
		Logger:         logger.Default.LogMode(level),
	})
	if err != nil {
		return nil, fmt.Errorf("repository: connect database: %w", err)
	}
	// Dùng struct Follow làm bảng nối để có thêm cột created_at.
	if err := db.SetupJoinTable(&models.User{}, "Following", &models.Follow{}); err != nil {
		return nil, fmt.Errorf("repository: setup follows: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("repository: get pool: %w", err)
	}
	sqlDB.SetMaxOpenConns(pool.MaxOpenConns)
	sqlDB.SetMaxIdleConns(pool.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(pool.ConnMaxLifetime)
	return db, nil
}

// Migrate tạo schema. users và tags do golang-migrate quản lý, phần còn lại
// (articles, comments, article_tags, follows, favorites) do AutoMigrate. Vì có quan hệ, AutoMigrate
// cũng ngó qua users/tags, nên struct của chúng phải khớp file SQL để nó không
// phải chạy lệnh DDL nào trên hai bảng đó.
func Migrate(db *gorm.DB, dsn string) error {
	if err := migrateUp(dsn); err != nil {
		return err
	}
	if err := db.AutoMigrate(&models.Article{}, &models.Comment{}, &models.Follow{}, &models.Favorite{}); err != nil {
		return fmt.Errorf("repository: auto migrate: %w", err)
	}
	// Khóa chính (article_id, tag_id) không giúp được truy vấn lọc theo tag, và
	// bảng nối do GORM tạo nên không khai báo index bằng tag struct được.
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_article_tags_tag_id ON article_tags (tag_id)").Error; err != nil {
		return fmt.Errorf("repository: index article_tags: %w", err)
	}
	return nil
}

// migrateUp chạy các file SQL chưa áp dụng. Nó dùng kết nối riêng vì
// m.Close() đóng luôn *sql.DB được truyền vào.
func migrateUp(dsn string) error {
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("repository: open migration connection: %w", err)
	}
	driver, err := pgx.WithInstance(conn, &pgx.Config{})
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("repository: migration driver: %w", err)
	}
	source, err := iofs.New(migrations.FS, ".")
	if err != nil {
		_ = driver.Close()
		return fmt.Errorf("repository: migration source: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", source, "pgx5", driver)
	if err != nil {
		_ = driver.Close()
		return fmt.Errorf("repository: new migrate: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("repository: migrate up: %w", err)
	}
	return nil
}
