package parse

// Field 统一字段描述（JSON properties / Avro fields）。
type Field struct {
	Name     string
	Type     string
	Optional bool
	Nested   map[string]Field
}

// Document 解析后的 schema 文档。
type Document struct {
	Kind   Kind
	Name   string
	Fields map[string]Field
	RawType string
}

// FieldNames 返回排序后的字段名。
func (d *Document) FieldNames() []string {
	if d == nil || d.Fields == nil {
		return nil
	}
	names := make([]string, 0, len(d.Fields))
	for k := range d.Fields {
		names = append(names, k)
	}
	sortStrings(names)
	return names
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		j := i
		for j > 0 && s[j] < s[j-1] {
			s[j], s[j-1] = s[j-1], s[j]
			j--
		}
	}
}
