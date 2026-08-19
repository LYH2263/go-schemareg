package schemareg_test

import (
	"bytes"
	"testing"

	"github.com/LYH2263/go-schemareg"
)

func TestBug01_RegisterSchemaBytesAlias(t *testing.T) {
	r := schemareg.New()
	defer r.Close()
	body := []byte(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`)
	ver, err := r.Register("orders", body)
	if err != nil {
		t.Fatal(err)
	}
	body[2] = 'X'
	got, err := r.GetSchema("orders", ver)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(got, []byte("Xype")) || bytes.Contains(got, []byte(`"X`)) {
		t.Fatalf("Register stored alias of caller bytes: %s", got)
	}
}
