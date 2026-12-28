package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache là kho key-value tạm. Redis là bản dùng thật; test dùng bản trong RAM.
type Cache interface {
	// Get trả found = false khi không có key; err khác nil khi cache hỏng.
	Get(ctx context.Context, key string) (value []byte, found bool, err error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

// RedisCache cài đặt Cache bằng Redis.
type RedisCache struct {
	client *redis.Client
}

// NewRedisCache nhận URL dạng redis://host:port/db. Không kết nối ngay: Redis
// chưa chạy thì server vẫn khởi động được.
func NewRedisCache(url string) (*RedisCache, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("service: redis url: %w", err)
	}
	// Cache chỉ là tối ưu: khi Redis chết phải bỏ cuộc nhanh rồi đọc DB,
	// thay vì để request chờ theo timeout mặc định vài giây.
	opts.DialTimeout = 200 * time.Millisecond
	opts.ReadTimeout = 200 * time.Millisecond
	opts.WriteTimeout = 200 * time.Millisecond
	opts.DialerRetries = 1
	opts.MaxRetries = -1
	return &RedisCache{client: redis.NewClient(opts)}, nil
}

// Get đổi redis.Nil (không có key) thành found = false.
func (c *RedisCache) Get(ctx context.Context, key string) ([]byte, bool, error) {
	b, err := c.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return b, true, nil
}

// Set ghi key kèm thời gian sống.
func (c *RedisCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return c.client.Set(ctx, key, value, ttl).Err()
}

// Delete xóa key; key không tồn tại không phải lỗi.
func (c *RedisCache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
}

// Close đóng connection pool.
func (c *RedisCache) Close() error { return c.client.Close() }
