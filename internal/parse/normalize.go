package parse

import (
	"bytes"
	"encoding/json"
	"strings"
)

// CompactJSON 去掉空白后的紧凑 JSON（失败则原样返回拷贝）。
func CompactJSON(raw []byte) []byte {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		out := make([]byte, len(raw))
		copy(out, raw)
		return out
	}
	b, err := json.Marshal(v)
	if err != nil {
		out := make([]byte, len(raw))
		copy(out, raw)
		return out
	}
	return b
}

// PrettyJSON 缩进格式化。
func PrettyJSON(raw []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, bytes.TrimSpace(raw), "", "  "); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// NormalizeTypeName 统一类型别名。
func NormalizeTypeName(t string) string {
	t = strings.ToLower(strings.TrimSpace(t))
	switch t {
	case "integer", "int32", "int64", "long":
		return "int"
	case "float", "double", "float32", "float64":
		return "number"
	case "boolean":
		return "bool"
	default:
		return t
	}
}
