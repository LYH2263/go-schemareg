package compat

import "github.com/LYH2263/go-schemareg/internal/parse"

// MergeFields 把 overlay 字段合并进 base（同名以 overlay 为准）。
func MergeFields(base, overlay map[string]parse.Field) map[string]parse.Field {
	out := parse.CloneFields(base)
	if out == nil {
		out = map[string]parse.Field{}
	}
	for k, v := range overlay {
		cp := v
		if v.Nested != nil {
			cp.Nested = parse.CloneFields(v.Nested)
		}
		out[k] = cp
	}
	return out
}

// SoftenRequired 把指定字段标为可选（用于演进辅助）。
func SoftenRequired(doc *parse.Document, names ...string) {
	if doc == nil || doc.Fields == nil {
		return
	}
	set := map[string]bool{}
	for _, n := range names {
		set[n] = true
	}
	for name, f := range doc.Fields {
		if set[name] {
			f.Optional = true
			doc.Fields[name] = f
		}
	}
}
