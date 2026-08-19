package schemareg_test

import (
	"context"
	"errors"
	"testing"

	"github.com/LYH2263/go-schemareg"
)

func TestBug08_ValidateBatchHonorsContext(t *testing.T) {
	r := schemareg.New()
	defer r.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := r.ValidateBatch(ctx, [][]byte{
		[]byte(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`),
		[]byte(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`),
	})
	if err == nil {
		t.Fatal("ValidateBatch ignored canceled ctx")
	}
	if !errors.Is(err, schemareg.ErrCanceled) && !errors.Is(err, context.Canceled) {
		t.Fatalf("want canceled, got %v", err)
	}
}
