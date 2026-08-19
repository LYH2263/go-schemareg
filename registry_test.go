package schemareg_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/LYH2263/go-schemareg"
	"github.com/LYH2263/go-schemareg/internal/bytesclone"
)

const schemaV1 = `{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`
const schemaV2 = `{"type":"object","properties":{"id":{"type":"string"},"name":{"type":"string"}},"required":["id"]}`

func TestRegisterAndGetClone(t *testing.T) {
	r := schemareg.New()
	defer r.Close()

	src := []byte(schemaV1)
	ver, err := r.Register("orders", src)
	if err != nil {
		t.Fatal(err)
	}
	if ver != 1 {
		t.Fatalf("version=%d", ver)
	}
	src[2] = 'X' // 改调用方缓冲不应影响库存

	got, err := r.GetSchema("orders", ver)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(got, []byte("Xype")) {
		t.Fatal("store aliased caller buffer")
	}
	got[0] = '!'
	got2, err := r.GetSchema("orders", ver)
	if err != nil {
		t.Fatal(err)
	}
	if got2[0] == '!' {
		t.Fatal("GetSchema returned shared backing array")
	}
}

func TestCloneBytesIndependent(t *testing.T) {
	a := []byte("abc")
	b := bytesclone.CloneBytes(a)
	a[0] = 'Z'
	if b[0] == 'Z' {
		t.Fatal("CloneBytes aliased")
	}
}

func TestCloseNilStoreRegister(t *testing.T) {
	r := schemareg.New()
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if !r.Closed() {
		t.Fatal("expected closed")
	}
	_, err := r.Register("x", []byte(schemaV1))
	if !errors.Is(err, schemareg.ErrClosed) {
		t.Fatalf("want ErrClosed, got %v", err)
	}
}

func TestDefaultCompatChecker(t *testing.T) {
	r := schemareg.New()
	defer r.Close()
	if _, err := r.Register("demo", []byte(schemaV1)); err != nil {
		t.Fatal(err)
	}
	ok, err := r.CheckCompat("demo", []byte(schemaV2), schemareg.CompatBackward)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected compatible")
	}
}

func TestCompatIncompatibleWrap(t *testing.T) {
	r := schemareg.New()
	defer r.Close()
	if _, err := r.Register("demo", []byte(schemaV1)); err != nil {
		t.Fatal(err)
	}
	bad := []byte(`{"type":"object","properties":{"name":{"type":"string"}}}`)
	ok, err := r.CheckCompat("demo", bad, schemareg.CompatBackward)
	if ok {
		t.Fatal("expected incompatible")
	}
	if !errors.Is(err, schemareg.ErrIncompatible) {
		t.Fatalf("want ErrIncompatible, got %v", err)
	}
}

func TestCheckCompatContextCancel(t *testing.T) {
	r := schemareg.New()
	defer r.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := r.CheckCompatContext(ctx, "demo", []byte(schemaV1), schemareg.CompatBackward)
	if !errors.Is(err, schemareg.ErrCanceled) && !errors.Is(err, context.Canceled) {
		t.Fatalf("want canceled, got %v", err)
	}
}

func TestValidateBatchCancel(t *testing.T) {
	r := schemareg.New()
	defer r.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := r.ValidateBatch(ctx, [][]byte{[]byte(schemaV1)})
	if err == nil {
		t.Fatal("expected cancel error")
	}
}

func TestPersistAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "snap.json")
	r := schemareg.New(schemareg.WithPersistPath(path))
	ver, err := r.Register("orders", []byte(schemaV1))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	r2 := schemareg.New(schemareg.WithPersistPath(path))
	defer r2.Close()
	got, err := r2.GetSchema("orders", ver)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.TrimSpace(got), bytes.TrimSpace([]byte(schemaV1))) {
		t.Fatalf("loaded mismatch: %s", got)
	}
}

func TestListSubjectsVersions(t *testing.T) {
	r := schemareg.New()
	defer r.Close()
	_, _ = r.Register("a", []byte(schemaV1))
	_, _ = r.Register("b", []byte(schemaV1))
	_, _ = r.Register("a", []byte(schemaV2))
	names, err := r.ListSubjects()
	if err != nil || len(names) != 2 {
		t.Fatalf("subjects=%v err=%v", names, err)
	}
	vers, err := r.ListVersions("a")
	if err != nil || len(vers) != 2 {
		t.Fatalf("versions=%v err=%v", vers, err)
	}
	st := r.Stats()
	if st.Subjects != 2 || st.Versions != 3 {
		t.Fatalf("stats=%+v", st)
	}
}

func TestValidateBatchOK(t *testing.T) {
	r := schemareg.New()
	defer r.Close()
	err := r.ValidateBatch(context.Background(), [][]byte{[]byte(schemaV1), []byte(schemaV2)})
	if err != nil {
		t.Fatal(err)
	}
}

func TestGetLatest(t *testing.T) {
	r := schemareg.New()
	defer r.Close()
	_, _ = r.Register("x", []byte(schemaV1))
	time.Sleep(time.Millisecond)
	ver, raw, err := r.GetLatest("x")
	if err != nil || ver != 1 || len(raw) == 0 {
		t.Fatalf("ver=%d raw=%s err=%v", ver, raw, err)
	}
}
