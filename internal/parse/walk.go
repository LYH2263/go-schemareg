package parse

// WalkFunc 遍历字段回调；返回 false 停止。
type WalkFunc func(path string, f Field) bool

// Walk 深度优先遍历字段。
func (d *Document) Walk(fn WalkFunc) {
	if d == nil || fn == nil {
		return
	}
	walkFields("", d.Fields, fn)
}

func walkFields(prefix string, fields map[string]Field, fn WalkFunc) {
	for name, f := range fields {
		path := name
		if prefix != "" {
			path = prefix + "." + name
		}
		if !fn(path, f) {
			return
		}
		if len(f.Nested) > 0 {
			walkFields(path, f.Nested, fn)
		}
	}
}

// CountFields 含嵌套字段数。
func (d *Document) CountFields() int {
	n := 0
	d.Walk(func(_ string, _ Field) bool {
		n++
		return true
	})
	return n
}

// RequiredNames 返回非 Optional 字段名。
func (d *Document) RequiredNames() []string {
	if d == nil || d.Fields == nil {
		return nil
	}
	out := make([]string, 0)
	for name, f := range d.Fields {
		if !f.Optional {
			out = append(out, name)
		}
	}
	sortStrings(out)
	return out
}
