package schemareg_test

import (
	"context"
	"errors"
	"testing"

	"github.com/LYH2263/go-schemareg"
)

func TestBug07_CheckCompatContextHonorsCancel(t *testing.T) {
	r := schemareg.New()
	defer r.Close()
	if _, err := r.Register("demo", []byte(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`)); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ok, err := r.CheckCompatContext(ctx, "demo", []byte(`{"type":"object","properties":{"id":{"type":"string"},"name":{"type":"string"}},"required":["id"]}`), schemareg.CompatBackward)
	if ok {
		t.Fatal("canceled ctx should not report ok")
	}
	if err == nil {
		t.Fatal("expected cancel error")
	}
	if !errors.Is(err, schemareg.ErrCanceled) && !errors.Is(err, context.Canceled) {
		t.Fatalf("want canceled, got %v", err)
	}
}
