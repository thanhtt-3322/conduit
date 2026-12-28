package service

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// memCache là Cache trong RAM; down = true giả lập Redis chết.
type memCache struct {
	mu   sync.Mutex
	data map[string][]byte
	down bool
}

func (m *memCache) Get(_ context.Context, key string) ([]byte, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.down {
		return nil, false, errors.New("cache down")
	}
	v, ok := m.data[key]
	return v, ok, nil
}

func (m *memCache) Set(_ context.Context, key string, value []byte, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.down {
		return errors.New("cache down")
	}
	if m.data == nil {
		m.data = map[string][]byte{}
	}
	m.data[key] = value
	return nil
}

func (m *memCache) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}

// countingSource đếm số lần "database" bị gọi.
type countingSource struct {
	calls  atomic.Int64
	delay  time.Duration
	during func() // chạy trong lúc đang "đọc DB"
	err    error
}

func (s *countingSource) ListNames(context.Context) ([]string, error) {
	s.calls.Add(1)
	time.Sleep(s.delay)
	if s.during != nil {
		s.during()
	}
	return []string{"go"}, s.err
}

func newService(src TagSource, cache Cache) *TagService {
	return NewTagService(src, cache, slog.New(slog.DiscardHandler))
}

func TestTagServiceConcurrentMissHitsSourceOnce(t *testing.T) {
	const callers = 100
	src := &countingSource{delay: 50 * time.Millisecond}
	svc := newService(src, &memCache{})

	var wg sync.WaitGroup
	start := make(chan struct{})
	for range callers {
		wg.Go(func() {
			<-start // cho cả 100 goroutine xuất phát cùng lúc
			tags, err := svc.List(context.Background())
			assert.NoError(t, err)
			assert.Equal(t, []string{"go"}, tags)
		})
	}
	close(start)
	wg.Wait()

	t.Logf("%d goroutine gọi List, database bị gọi %d lần", callers, src.calls.Load())
	assert.EqualValues(t, 1, src.calls.Load())
}

func TestTagServiceCacheAside(t *testing.T) {
	ctx := context.Background()
	src := &countingSource{}
	svc := newService(src, &memCache{})

	for range 3 {
		_, err := svc.List(ctx)
		require.NoError(t, err)
	}
	assert.EqualValues(t, 1, src.calls.Load(), "hai lần sau phải lấy từ cache")

	svc.Invalidate(ctx)
	_, err := svc.List(ctx)
	require.NoError(t, err)
	assert.EqualValues(t, 2, src.calls.Load(), "sau Invalidate phải đọc lại")
}

func TestTagServiceFailures(t *testing.T) {
	ctx := context.Background()

	t.Run("cache chết vẫn trả dữ liệu", func(t *testing.T) {
		tags, err := newService(&countingSource{}, &memCache{down: true}).List(ctx)
		require.NoError(t, err)
		assert.Equal(t, []string{"go"}, tags)
	})
	t.Run("lỗi database được trả lên", func(t *testing.T) {
		want := errors.New("db down")
		_, err := newService(&countingSource{err: want}, &memCache{}).List(ctx)
		assert.ErrorIs(t, err, want)
	})
	t.Run("giá trị hỏng trong cache bị bỏ qua", func(t *testing.T) {
		cache := &memCache{data: map[string][]byte{TagsKey: []byte("{")}}
		tags, err := newService(&countingSource{}, cache).List(ctx)
		require.NoError(t, err)
		assert.Equal(t, []string{"go"}, tags)
	})
	t.Run("dữ liệu đổi trong lúc đọc thì không cache bản cũ", func(t *testing.T) {
		cache := &memCache{}
		src := &countingSource{}
		svc := newService(src, cache)
		src.during = func() { svc.Invalidate(ctx) }

		_, err := svc.List(ctx)
		require.NoError(t, err)
		_, found, _ := cache.Get(ctx, TagsKey)
		assert.False(t, found)
	})
}
