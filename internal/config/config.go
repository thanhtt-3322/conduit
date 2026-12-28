// Package config đọc cấu hình từ biến môi trường.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config gom mọi giá trị có thể khác nhau giữa các môi trường.
type Config struct {
	Port        string
	DatabaseURL string
	RedisURL    string
	CORSOrigins []string
	// PprofAddr là địa chỉ riêng cho /debug/pprof; rỗng là tắt.
	PprofAddr string
	JWTSecret []byte
	// LoginRatePerMinute: số lần login mỗi IP mỗi phút; 0 để tắt.
	LoginRatePerMinute int

	DB Pool
	// DBLogSQL in mọi câu SQL; chỉ bật khi phát triển.
	DBLogSQL bool
}

// Pool giới hạn số kết nối tới database.
type Pool struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// minSecretBytes: HS256 dùng khóa 256 bit, ngắn hơn dễ bị dò.
const minSecretBytes = 32

// Load báo lỗi ngay lúc khởi động nếu cấu hình thiếu hoặc sai,
// thay vì để request đầu tiên mới phát hiện.
func Load() (Config, error) {
	// .env chỉ để tiện khi phát triển: biến đã có trong môi trường được ưu
	// tiên, và production không có file này thì bỏ qua.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("config: load .env: %w", err)
	}
	cfg := Config{
		Port:        getenv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisURL:    getenv("REDIS_URL", "redis://localhost:6379/0"),
		PprofAddr:   os.Getenv("PPROF_ADDR"),
		DBLogSQL:    os.Getenv("DB_LOG_SQL") == "true",
		JWTSecret:   []byte(os.Getenv("JWT_SECRET")),
		CORSOrigins: strings.Split(getenv("CORS_ORIGINS", "http://localhost:3000"), ","),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("config: DATABASE_URL is required")
	}

	var err error
	if cfg.LoginRatePerMinute, err = getInt("LOGIN_RATE_PER_MINUTE", 5); err != nil {
		return Config{}, err
	}
	if cfg.DB.MaxOpenConns, err = getInt("DB_MAX_OPEN_CONNS", 25); err != nil {
		return Config{}, err
	}
	if cfg.DB.MaxIdleConns, err = getInt("DB_MAX_IDLE_CONNS", 10); err != nil {
		return Config{}, err
	}
	if cfg.DB.ConnMaxLifetime, err = getDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// CheckSecret được server gọi trước khi ký token. Tách khỏi Load vì các lệnh
// khác (seed) không cần secret.
func (c Config) CheckSecret() error {
	if len(c.JWTSecret) < minSecretBytes {
		return fmt.Errorf("config: JWT_SECRET must be at least %d bytes, got %d (generate one with: openssl rand -base64 48)",
			minSecretBytes, len(c.JWTSecret))
	}
	return nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getInt(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("config: %s: %w", key, err)
	}
	return n, nil
}

func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("config: %s: %w", key, err)
	}
	return d, nil
}
