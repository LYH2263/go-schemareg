package schemareg_test

import (
	"testing"

	"github.com/LYH2263/go-schemareg"
)

func TestBug04_NilCompatCheckerNoPanic(t *testing.T) {
	r := schemareg.New(schemareg.WithCompatChecker(nil))
	defer r.Close()
	if _, err := r.Register("demo", []byte(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`)); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("CheckCompat panicked on nil checker: %v", rec)
		}
	}()
	ok, err := r.CheckCompat("demo", []byte(`{"type":"object","properties":{"id":{"type":"string"},"name":{"type":"string"}},"required":["id"]}`), schemareg.CompatBackward)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected compatible with default checker")
	}
}
