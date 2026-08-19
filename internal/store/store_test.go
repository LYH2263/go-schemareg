package store_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/LYH2263/go-schemareg/internal/clock"
	"github.com/LYH2263/go-schemareg/internal/store"
)

func TestFlushCloseOrder(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "s.json")
	s := store.New(path, clock.Real{}, 100)
	_, ver, err := s.Put("a", []byte(`{"type":"object"}`), "json", time.Now())
	if err != nil || ver != 1 {
		t.Fatalf("put: %v ver=%d", err, ver)
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) == 0 {
		t.Fatal(err)
	}
}

func TestLoadDeferClose(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "s.json")
	s := store.New(path, clock.Real{}, 100)
	_, _, _ = s.Put("a", []byte(`{"type":"object"}`), "json", time.Now())
	_ = s.Flush()
	_ = s.Close()

	s2 := store.New(path, clock.Real{}, 100)
	if err := s2.Load(path); err != nil {
		t.Fatal(err)
	}
	raw, ok := s2.Get("a", 1)
	if !ok || len(raw) == 0 {
		t.Fatal("missing")
	}
	_ = s2.Close()
}
