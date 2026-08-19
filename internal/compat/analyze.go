package compat

import "github.com/LYH2263/go-schemareg/internal/parse"

// Analysis 字段级差异摘要。
type Analysis struct {
	Added    []string
	Removed  []string
	Changed  []string
	Optional []string
}

// Analyze 比较两份文档的字段集合与类型。
func Analyze(oldDoc, newDoc *parse.Document) Analysis {
	a := Analysis{}
	if oldDoc == nil {
		oldDoc = &parse.Document{Fields: map[string]parse.Field{}}
	}
	if newDoc == nil {
		newDoc = &parse.Document{Fields: map[string]parse.Field{}}
	}
	for name, nf := range newDoc.Fields {
		of, ok := oldDoc.Fields[name]
		if !ok {
			a.Added = append(a.Added, name)
			if nf.Optional {
				a.Optional = append(a.Optional, name)
			}
			continue
		}
		if !typesCompatible(of.Type, nf.Type) {
			a.Changed = append(a.Changed, name)
		}
	}
	for name := range oldDoc.Fields {
		if _, ok := newDoc.Fields[name]; !ok {
			a.Removed = append(a.Removed, name)
		}
	}
	return a
}

// Score 粗略兼容分：越高越好（满分 100）。
func Score(mode Mode, oldDoc, newDoc *parse.Document) int {
	err := DefaultChecker{}.Check(mode, oldDoc, newDoc)
	if err == nil {
		return 100
	}
	a := Analyze(oldDoc, newDoc)
	pen := len(a.Removed)*20 + len(a.Changed)*25 + len(a.Added)*5
	s := 100 - pen
	if s < 0 {
		return 0
	}
	return s
}
