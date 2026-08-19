// Package validate 校验 schema 字节与批量输入。
package validate

import (
	"bytes"
	"encoding/json"

	ierr "github.com/LYH2263/go-schemareg/internal/errors"
)

const maxSchemaBytes = 1 << 20 // 1 MiB

// SchemaBytes 校验非空、大小与合法 JSON 对象。
func SchemaBytes(raw []byte) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return ierr.ErrEmptySchema
	}
	if len(raw) > maxSchemaBytes {
		return ierr.Wrap(ierr.ErrInvalidSchema, "too large")
	}
	if raw[0] != '{' {
		return ierr.Wrap(ierr.ErrInvalidSchema, "must be object")
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return ierr.WrapErr(ierr.ErrInvalidSchema, err)
	}
	return nil
}
