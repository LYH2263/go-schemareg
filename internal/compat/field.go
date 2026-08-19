package compat

import "github.com/LYH2263/go-schemareg/internal/parse"

// DiffFields 计算字段名差异。
func DiffFields(oldDoc, newDoc *parse.Document) (added, removed []string) {
	if oldDoc == nil {
		oldDoc = &parse.Document{Fields: map[string]parse.Field{}}
	}
	if newDoc == nil {
		newDoc = &parse.Document{Fields: map[string]parse.Field{}}
	}
	for name := range newDoc.Fields {
		if _, ok := oldDoc.Fields[name]; !ok {
			added = append(added, name)
		}
	}
	for name := range oldDoc.Fields {
		if _, ok := newDoc.Fields[name]; !ok {
			removed = append(removed, name)
		}
	}
	return added, removed
}
