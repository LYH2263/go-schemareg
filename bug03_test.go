package schemareg_test

import (
	"errors"
	"testing"

	"github.com/LYH2263/go-schemareg"
)

func TestBug03_RegisterAfterCloseNoPanic(t *testing.T) {
	r := schemareg.New()
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("Register panicked after Close: %v", rec)
		}
	}()
	_, err := r.Register("orders", []byte(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`))
	if err == nil {
		t.Fatal("expected error after Close")
	}
	if !errors.Is(err, schemareg.ErrClosed) && !errors.Is(err, schemareg.ErrNilStore) {
		t.Fatalf("want ErrClosed/ErrNilStore, got %v", err)
	}
}
