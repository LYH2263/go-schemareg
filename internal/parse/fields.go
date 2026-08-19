package parse

// HasField 是否包含字段。
func (d *Document) HasField(name string) bool {
	if d == nil || d.Fields == nil {
		return false
	}
	_, ok := d.Fields[name]
	return ok
}

// FieldType 返回字段类型；不存在返回空串。
func (d *Document) FieldType(name string) string {
	if d == nil || d.Fields == nil {
		return ""
	}
	f, ok := d.Fields[name]
	if !ok {
		return ""
	}
	return f.Type
}

// CloneFields 浅拷贝字段 map（Field 值拷贝）。
func CloneFields(in map[string]Field) map[string]Field {
	if in == nil {
		return nil
	}
	out := make(map[string]Field, len(in))
	for k, v := range in {
		cp := v
		if v.Nested != nil {
			cp.Nested = CloneFields(v.Nested)
		}
		out[k] = cp
	}
	return out
}
