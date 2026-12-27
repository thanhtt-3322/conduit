package handlers

import (
	"testing"
	"time"

	"github.com/thanhtt-3322/conduit/internal/repository"
)

func TestCursorRoundTrip(t *testing.T) {
	// Postgres lưu tới micro giây; mất phần này thì sẽ sót hoặc lặp bài.
	want := repository.Cursor{CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 123456000, time.UTC), ID: 42}
	got, err := decodeCursor(encodeCursor(want))
	if err != nil {
		t.Fatal(err)
	}
	if !got.CreatedAt.Equal(want.CreatedAt) || got.ID != want.ID {
		t.Errorf("got %+v, want %+v", *got, want)
	}
	if first, err := decodeCursor(""); first != nil || err != nil {
		t.Errorf(`decodeCursor("") = %v, %v`, first, err)
	}
	if _, err := decodeCursor("!!!"); err == nil {
		t.Error("garbage cursor accepted")
	}
}
