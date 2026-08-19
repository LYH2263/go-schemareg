package parse

import (
	"encoding/json"

	ierr "github.com/LYH2263/go-schemareg/internal/errors"
)

type avroWire struct {
	Type   json.RawMessage `json:"type"`
	Name   string          `json:"name"`
	Fields []avroField    `json:"fields"`
}

type avroField struct {
	Name string          `json:"name"`
	Type json.RawMessage `json:"type"`
}

// ParseAvro 解析简化 Avro record。
func ParseAvro(raw []byte) (*Document, error) {
	var wire avroWire
	if err := json.Unmarshal(raw, &wire); err != nil {
		return nil, ierr.WrapErr(ierr.ErrInvalidSchema, err)
	}
	doc := &Document{
		Kind:   KindAvro,
		Name:   wire.Name,
		Fields: make(map[string]Field),
		RawType: "record",
	}
	for _, af := range wire.Fields {
		f, err := parseAvroType(af.Name, af.Type)
		if err != nil {
			return nil, err
		}
		doc.Fields[af.Name] = f
	}
	return doc, nil
}

func parseAvroType(name string, raw json.RawMessage) (Field, error) {
	// 字符串类型
	var typ string
	if err := json.Unmarshal(raw, &typ); err == nil {
		return Field{Name: name, Type: normalizeType(typ), Optional: false}, nil
	}
	// union ["null", "string"] → optional
	var arr []json.RawMessage
	if err := json.Unmarshal(raw, &arr); err == nil {
		optional := false
		chosen := "any"
		for _, item := range arr {
			var s string
			if err := json.Unmarshal(item, &s); err == nil {
				if s == "null" {
					optional = true
					continue
				}
				chosen = normalizeType(s)
			}
		}
		return Field{Name: name, Type: chosen, Optional: optional}, nil
	}
	// 嵌套 record
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err == nil {
		f := Field{Name: name, Type: "record", Optional: false, Nested: map[string]Field{}}
		if t, ok := obj["type"]; ok {
			var ts string
			if err := json.Unmarshal(t, &ts); err == nil {
				f.Type = normalizeType(ts)
			}
		}
		if fields, ok := obj["fields"]; ok {
			var nested []avroField
			if err := json.Unmarshal(fields, &nested); err == nil {
				for _, nf := range nested {
					child, err := parseAvroType(nf.Name, nf.Type)
					if err != nil {
						return Field{}, err
					}
					f.Nested[nf.Name] = child
				}
			}
		}
		return f, nil
	}
	return Field{}, ierr.Wrap(ierr.ErrInvalidSchema, "unsupported avro type")
}
