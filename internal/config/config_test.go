package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	t.Chdir(t.TempDir()) // không để .env của máy chen vào test
	for _, key := range []string{"PORT", "REDIS_URL", "CORS_ORIGINS", "LOGIN_RATE_PER_MINUTE",
		"DB_MAX_OPEN_CONNS", "DB_MAX_IDLE_CONNS", "DB_CONN_MAX_LIFETIME"} {
		t.Setenv(key, "")
	}

	t.Run("thiếu DATABASE_URL", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "")
		_, err := Load()
		assert.ErrorContains(t, err, "DATABASE_URL")
	})

	t.Setenv("DATABASE_URL", "postgres://x")
	t.Run("giá trị mặc định", func(t *testing.T) {
		cfg, err := Load()
		require.NoError(t, err)
		assert.Equal(t, "8080", cfg.Port)
		assert.Equal(t, "redis://localhost:6379/0", cfg.RedisURL)
		assert.Equal(t, 5, cfg.LoginRatePerMinute)
	})

	for _, key := range []string{"LOGIN_RATE_PER_MINUTE", "DB_MAX_OPEN_CONNS", "DB_MAX_IDLE_CONNS", "DB_CONN_MAX_LIFETIME"} {
		t.Run(key+" sai định dạng", func(t *testing.T) {
			t.Setenv(key, "abc")
			_, err := Load()
			assert.ErrorContains(t, err, key)
		})
	}
}

func TestCheckSecret(t *testing.T) {
	assert.Error(t, Config{JWTSecret: []byte("short")}.CheckSecret())
	assert.NoError(t, Config{JWTSecret: make([]byte, minSecretBytes)}.CheckSecret())
}
