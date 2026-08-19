// Package parse 解析 JSON Schema / Avro-record 类文档。
package parse

import (
	"bytes"
	"encoding/json"

	ierr "github.com/LYH2263/go-schemareg/internal/errors"
)

// Kind schema 族。
type Kind string

const (
	KindJSON    Kind = "json"
	KindAvro    Kind = "avro"
	KindUnknown Kind = "unknown"
)

// Detect 根据顶层字段猜测类型。
func Detect(raw []byte) Kind {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return KindUnknown
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return KindUnknown
	}
	if _, ok := m["type"]; ok {
		// Avro record 通常有 name + fields；JSON Schema 有 properties / $schema。
		if _, hasFields := m["fields"]; hasFields {
			if _, hasName := m["name"]; hasName {
				return KindAvro
			}
		}
		if _, hasProps := m["properties"]; hasProps {
			return KindJSON
		}
		if _, hasSchema := m["$schema"]; hasSchema {
			return KindJSON
		}
		// type=record 视为 Avro
		var typ string
		if err := json.Unmarshal(m["type"], &typ); err == nil && typ == "record" {
			return KindAvro
		}
		return KindJSON
	}
	if _, ok := m["properties"]; ok {
		return KindJSON
	}
	return KindUnknown
}

// Parse 解析为 Document。
func Parse(raw []byte) (*Document, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, ierr.ErrEmptySchema
	}
	kind := Detect(raw)
	switch kind {
	case KindAvro:
		return ParseAvro(raw)
	case KindJSON, KindUnknown:
		doc, err := ParseJSONSchema(raw)
		if err != nil {
			return nil, err
		}
		if kind == KindUnknown {
			doc.Kind = KindUnknown
		}
		return doc, nil
	default:
		return ParseJSONSchema(raw)
	}
}
