package schemareg_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/LYH2263/go-schemareg"
)

func TestBug10_CloseFlushesDirtyBeforeRelease(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "registry.json")
	r := schemareg.New(schemareg.WithPersistPath(path))
	if _, err := r.Register("orders", []byte(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`)); err != nil {
		t.Fatal(err)
	}
	// 不手动 Flush，依赖 Close 刷脏缓冲
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte("orders")) {
		t.Fatalf("persist file missing data after Close (dirty dropped): %q", raw)
	}
}
