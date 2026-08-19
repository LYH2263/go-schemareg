package compat_test

import (
	"testing"

	"github.com/LYH2263/go-schemareg/internal/compat"
	"github.com/LYH2263/go-schemareg/internal/parse"
)

func TestBackwardAddOptional(t *testing.T) {
	oldDoc, err := parse.Parse([]byte(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`))
	if err != nil {
		t.Fatal(err)
	}
	newDoc, err := parse.Parse([]byte(`{"type":"object","properties":{"id":{"type":"string"},"n":{"type":"integer"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := compat.CheckBackward(oldDoc, newDoc); err != nil {
		t.Fatal(err)
	}
}

func TestBackwardRemoveFails(t *testing.T) {
	oldDoc, _ := parse.Parse([]byte(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`))
	newDoc, _ := parse.Parse([]byte(`{"type":"object","properties":{}}`))
	if err := compat.CheckBackward(oldDoc, newDoc); err == nil {
		t.Fatal("expected error")
	}
}
