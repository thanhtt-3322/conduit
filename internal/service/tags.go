package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
)

const (
	// TagsKey là key Redis chứa danh sách tag.
	TagsKey = "conduit:tags"
	tagsTTL = 10 * time.Minute
	// loadTimeout giới hạn lần đọc DB dùng chung cho nhiều request.
	loadTimeout = 5 * time.Second
)

// TagSource là nguồn sự thật của danh sách tag (database).
type TagSource interface {
	ListNames(ctx context.Context) ([]string, error)
}

// TagService đọc tag theo mô hình cache-aside.
type TagService struct {
	source TagSource
	cache  Cache
	log    *slog.Logger

	group singleflight.Group
	// generation tăng mỗi lần Invalidate, để một lần đọc DB bắt đầu TRƯỚC khi
	// dữ liệu đổi không ghi bản cũ vào cache.
	generation atomic.Uint64
}

// NewTagService ghép nguồn dữ liệu với cache.
func NewTagService(source TagSource, cache Cache, log *slog.Logger) *TagService {
	return &TagService{source: source, cache: cache, log: log}
}

// List trả danh sách tag. Cache hỏng chỉ làm chậm, không làm request lỗi.
func (s *TagService) List(ctx context.Context) ([]string, error) {
	if tags, ok := s.cached(ctx); ok {
		return tags, nil
	}
	// Cache trống: chỉ MỘT goroutine đọc DB, số còn lại chờ kết quả của nó.
	v, err, _ := s.group.Do(TagsKey, func() (any, error) {
		return s.load(ctx)
	})
	if err != nil {
		return nil, err
	}
	return v.([]string), nil
}

// Invalidate được gọi sau khi dữ liệu tag có thể đã đổi.
func (s *TagService) Invalidate(ctx context.Context) {
	s.generation.Add(1)
	s.group.Forget(TagsKey) // lời gọi sau không bám vào lần đọc cũ
	if err := s.cache.Delete(ctx, TagsKey); err != nil {
		// Key cũ sẽ tự hết hạn sau tagsTTL.
		s.log.Warn("cache delete failed", "key", TagsKey, "error", err)
	}
}

func (s *TagService) load(ctx context.Context) ([]string, error) {
	// Nhiều request cùng chờ kết quả này nên không được hủy chỉ vì request
	// đầu tiên bị client ngắt.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), loadTimeout)
	defer cancel()

	// Goroutine trước có thể vừa ghi cache xong.
	if tags, ok := s.cached(ctx); ok {
		return tags, nil
	}
	generation := s.generation.Load()
	tags, err := s.source.ListNames(ctx)
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(tags)
	if err != nil {
		return nil, err
	}
	if s.generation.Load() == generation {
		if err := s.cache.Set(ctx, TagsKey, b, tagsTTL); err != nil {
			s.log.Warn("cache set failed", "key", TagsKey, "error", err)
		}
	}
	return tags, nil
}

func (s *TagService) cached(ctx context.Context) ([]string, bool) {
	b, found, err := s.cache.Get(ctx, TagsKey)
	if err != nil {
		s.log.Warn("cache get failed", "key", TagsKey, "error", err)
		return nil, false
	}
	if !found {
		return nil, false
	}
	var tags []string
	if err := json.Unmarshal(b, &tags); err != nil {
		s.log.Warn("cache value is corrupt", "key", TagsKey, "error", err)
		return nil, false
	}
	return tags, true
}
