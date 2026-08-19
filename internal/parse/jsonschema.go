package parse

import (
	"encoding/json"

	ierr "github.com/LYH2263/go-schemareg/internal/errors"
)

type jsonSchemaWire struct {
	Schema     string                     `json:"$schema"`
	Type       json.RawMessage           `json:"type"`
	Properties map[string]json.RawMessage `json:"properties"`
	Required   []string                   `json:"required"`
}

// ParseJSONSchema 解析简化 JSON Schema（object + properties）。
func ParseJSONSchema(raw []byte) (*Document, error) {
	var wire jsonSchemaWire
	if err := json.Unmarshal(raw, &wire); err != nil {
		return nil, ierr.WrapErr(ierr.ErrInvalidSchema, err)
	}
	doc := &Document{
		Kind:   KindJSON,
		Fields: make(map[string]Field),
	}
	if len(wire.Type) > 0 {
		var typ string
		if err := json.Unmarshal(wire.Type, &typ); err == nil {
			doc.RawType = typ
		}
	}
	req := map[string]bool{}
	for _, r := range wire.Required {
		req[r] = true
	}
	for name, rawProp := range wire.Properties {
		f, err := parseJSONProp(name, rawProp, !req[name])
		if err != nil {
			return nil, err
		}
		doc.Fields[name] = f
	}
	return doc, nil
}

func parseJSONProp(name string, raw json.RawMessage, optional bool) (Field, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return Field{}, ierr.WrapErr(ierr.ErrInvalidSchema, err)
	}
	f := Field{Name: name, Optional: optional, Type: "any"}
	if t, ok := m["type"]; ok {
		var typ string
		if err := json.Unmarshal(t, &typ); err == nil {
			f.Type = normalizeType(typ)
		}
	}
	if props, ok := m["properties"]; ok {
		var nested map[string]json.RawMessage
		if err := json.Unmarshal(props, &nested); err == nil {
			f.Nested = make(map[string]Field, len(nested))
			for nk, nv := range nested {
				nf, err := parseJSONProp(nk, nv, true)
				if err != nil {
					return Field{}, err
				}
				f.Nested[nk] = nf
			}
		}
	}
	return f, nil
}

func normalizeType(t string) string {
	switch t {
	case "integer", "int", "long", "int32", "int64":
		return "int"
	case "number", "float", "double", "float32", "float64":
		return "number"
	case "boolean", "bool":
		return "bool"
	case "string", "bytes", "null", "object", "array", "record", "map":
		return t
	default:
		return t
	}
}
