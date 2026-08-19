package validate

import (
	"encoding/json"

	ierr "github.com/LYH2263/go-schemareg/internal/errors"
)

// HasProperties 要求 JSON 对象含 properties 或 fields。
func HasProperties(raw []byte) error {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return ierr.WrapErr(ierr.ErrInvalidSchema, err)
	}
	if _, ok := m["properties"]; ok {
		return nil
	}
	if _, ok := m["fields"]; ok {
		return nil
	}
	return ierr.Wrap(ierr.ErrInvalidSchema, "missing properties/fields")
}

// RequireKeys 要求顶层键存在。
func RequireKeys(raw []byte, keys ...string) error {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return ierr.WrapErr(ierr.ErrInvalidSchema, err)
	}
	for _, k := range keys {
		if _, ok := m[k]; !ok {
			return ierr.Wrapf(ierr.ErrInvalidSchema, "missing key %q", k)
		}
	}
	return nil
}
