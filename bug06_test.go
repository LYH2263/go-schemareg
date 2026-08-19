package schemareg_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/LYH2263/go-schemareg"
)

func TestBug06_PersistFailureRollsBack(t *testing.T) {
	dir := t.TempDir()
	// 指向已存在的目录，OpenFile 会失败 → Flush 失败
	bad := filepath.Join(dir, "not-a-file-dir")
	if err := os.MkdirAll(bad, 0o755); err != nil {
		t.Fatal(err)
	}
	r := schemareg.New(schemareg.WithPersistPath(bad))
	defer r.Close()
	ver, err := r.Register("orders", []byte(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`))
	if err == nil {
		t.Fatal("expected persist error")
	}
	if ver != 0 {
		t.Fatalf("persist fail still returned version=%d", ver)
	}
	if !errors.Is(err, schemareg.ErrPersist) {
		t.Fatalf("want ErrPersist, got %v", err)
	}
	names, _ := r.ListSubjects()
	if len(names) != 0 {
		t.Fatalf("partial register left subjects=%v", names)
	}
}
