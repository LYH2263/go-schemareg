package errors_test

import (
	"errors"
	"fmt"
	"testing"

	ierr "github.com/LYH2263/go-schemareg/internal/errors"
)

func TestWrapPercentW(t *testing.T) {
	err := ierr.Wrap(ierr.ErrIncompatible, "x")
	if !errors.Is(err, ierr.ErrIncompatible) {
		t.Fatal(err)
	}
	base := fmt.Errorf("root")
	err2 := ierr.WrapErr(ierr.ErrPersist, base)
	if !errors.Is(err2, ierr.ErrPersist) || !errors.Is(err2, base) {
		t.Fatal(err2)
	}
}
