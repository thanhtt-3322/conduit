// Package repository là tầng duy nhất biết về GORM; nó không biết gì về HTTP.
package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/migrations"
)

// PoolConfig giới hạn số kết nối tới database.
type PoolConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// Open mở connection pool. Chỉ gọi một lần khi khởi động.
func Open(dsn string, pool PoolConfig) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("repository: connect database: %w", err)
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

// Migrate tạo schema. Mỗi bảng chỉ do MỘT cơ chế quản lý:
// users và tags do golang-migrate, phần còn lại do AutoMigrate.
func Migrate(db *gorm.DB, dsn string) error {
	if err := migrateUp(dsn); err != nil {
		return err
	}
	if err := db.AutoMigrate(&models.Article{}, &models.Comment{}); err != nil {
		return fmt.Errorf("repository: auto migrate: %w", err)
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
