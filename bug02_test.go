package schemareg_test

import (
	"testing"

	"github.com/LYH2263/go-schemareg"
)

func TestBug02_GetSchemaSharedBytes(t *testing.T) {
	r := schemareg.New()
	defer r.Close()
	ver, err := r.Register("orders", []byte(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.GetSchema("orders", ver)
	if err != nil {
		t.Fatal(err)
	}
	got[0] = '!'
	got2, err := r.GetSchema("orders", ver)
	if err != nil {
		t.Fatal(err)
	}
	if got2[0] == '!' {
		t.Fatal("GetSchema returned shared backing array")
	}
	view, err := r.GetView("orders", ver)
	if err != nil {
		t.Fatal(err)
	}
	view.Schema[0] = '?'
	got3, err := r.GetSchema("orders", ver)
	if err != nil {
		t.Fatal(err)
	}
	if got3[0] == '?' {
		t.Fatal("GetView schema aliased store")
	}
}
