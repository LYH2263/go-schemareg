package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/LYH2263/go-schemareg/internal/clock"
)

func TestBug09_SnapshotRotateClosesWriters(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "snap.json")
	s := New(path, clock.Real{}, 64)
	defer s.Close()
	if _, _, err := s.Put("orders", []byte(`{"type":"object"}`), "json", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := s.RotateSnapshot(path); err != nil {
			t.Fatalf("rotate %d: %v", i, err)
		}
	}
	replacement := []byte(`{"subjects":{}}`)
	if err := os.WriteFile(path, replacement, 0o644); err != nil {
		t.Fatalf("cannot replace snapshot after rotate (writers not closed): %v", err)
	}
	if err := s.Load(path); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	n := len(s.subjects)
	s.mu.Unlock()
	if n != 0 {
		t.Fatalf("reload after replace still has subjects=%d (stale/locked snapshot)", n)
	}
}
