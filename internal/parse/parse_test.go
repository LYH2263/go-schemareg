package parse_test

import (
	"testing"

	"github.com/LYH2263/go-schemareg/internal/parse"
)

func TestDetectJSONAndAvro(t *testing.T) {
	j := []byte(`{"type":"object","properties":{"id":{"type":"string"}}}`)
	if parse.Detect(j) != parse.KindJSON {
		t.Fatal("json")
	}
	a := []byte(`{"type":"record","name":"X","fields":[{"name":"id","type":"string"}]}`)
	if parse.Detect(a) != parse.KindAvro {
		t.Fatal("avro")
	}
}

func TestParseJSON(t *testing.T) {
	doc, err := parse.Parse([]byte(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if !doc.HasField("id") {
		t.Fatal("missing id")
	}
}
