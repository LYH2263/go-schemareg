package compat

import (
	ierr "github.com/LYH2263/go-schemareg/internal/errors"
	"github.com/LYH2263/go-schemareg/internal/parse"
)

// CheckBackward：新 schema 必须能读旧数据。
// - 不可删除旧字段（除非新侧仍存在）
// - 不可把可选字段改为不兼容类型
// - 新增字段必须可选（或有默认；本实现要求 Optional）
func CheckBackward(oldDoc, newDoc *parse.Document) error {
	if oldDoc == nil || newDoc == nil {
		return ierr.Wrap(ierr.ErrIncompatible, "nil document")
	}
	for name, oldF := range oldDoc.Fields {
		newF, ok := newDoc.Fields[name]
		if !ok {
			return ierr.Wrapf(ierr.ErrIncompatible, "backward: removed field %q", name)
		}
		if !typesCompatible(oldF.Type, newF.Type) {
			return ierr.Wrapf(ierr.ErrIncompatible, "backward: type change %q %s->%s", name, oldF.Type, newF.Type)
		}
		if err := checkNested(ModeBackward, oldF.Nested, newF.Nested); err != nil {
			return err
		}
	}
	for name, newF := range newDoc.Fields {
		if _, ok := oldDoc.Fields[name]; ok {
			continue
		}
		if !newF.Optional {
			return ierr.Wrapf(ierr.ErrIncompatible, "backward: added required field %q", name)
		}
	}
	return nil
}
