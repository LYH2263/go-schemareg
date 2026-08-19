package schemareg_test

import (
	"context"
	"errors"
	"testing"

	"github.com/LYH2263/go-schemareg"
)

func TestBug05_CompatErrorWrapsSentinel(t *testing.T) {
	r := schemareg.New()
	defer r.Close()
	if _, err := r.Register("demo", []byte(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`)); err != nil {
		t.Fatal(err)
	}
	bad := []byte(`{"type":"object","properties":{"name":{"type":"string"}}}`)
	ok, err := r.CheckCompatContext(context.Background(), "demo", bad, schemareg.CompatBackward)
	if ok {
		t.Fatal("expected incompatible")
	}
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, schemareg.ErrIncompatible) {
		t.Fatalf("CheckCompatContext must errors.Is ErrIncompatible, got %v", err)
	}
}
