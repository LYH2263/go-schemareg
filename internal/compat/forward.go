package compat

import (
	ierr "github.com/LYH2263/go-schemareg/internal/errors"
	"github.com/LYH2263/go-schemareg/internal/parse"
)

// CheckForward：旧 schema 必须能读新数据。
// - 不可新增旧侧读不懂的必填字段语义：新字段在旧侧不存在时，新字段须可选
// - 不可删除旧字段若旧侧仍会写出（对称：新不可缺旧必填字段时已在 backward；forward 侧重旧能忽略新）
func CheckForward(oldDoc, newDoc *parse.Document) error {
	if oldDoc == nil || newDoc == nil {
		return ierr.Wrap(ierr.ErrIncompatible, "nil document")
	}
	for name, newF := range newDoc.Fields {
		oldF, ok := oldDoc.Fields[name]
		if !ok {
			// 旧读新：新字段若必填，旧读不到 → 不兼容；可选则可忽略
			if !newF.Optional {
				return ierr.Wrapf(ierr.ErrIncompatible, "forward: new required field %q", name)
			}
			continue
		}
		if !typesCompatible(oldF.Type, newF.Type) {
			return ierr.Wrapf(ierr.ErrIncompatible, "forward: type change %q %s->%s", name, oldF.Type, newF.Type)
		}
		if err := checkNested(ModeForward, oldF.Nested, newF.Nested); err != nil {
			return err
		}
	}
	for name, oldF := range oldDoc.Fields {
		if _, ok := newDoc.Fields[name]; ok {
			continue
		}
		// 旧字段在新中被删：旧写出的字段新侧会丢；forward 允许删除可选字段
		if !oldF.Optional {
			return ierr.Wrapf(ierr.ErrIncompatible, "forward: removed required field %q", name)
		}
	}
	return nil
}
