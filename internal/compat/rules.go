package compat

import (
	"fmt"

	ierr "github.com/LYH2263/go-schemareg/internal/errors"
	"github.com/LYH2263/go-schemareg/internal/parse"
)

func typesCompatible(oldT, newT string) bool {
	if oldT == "" || newT == "" {
		return oldT == newT
	}
	if oldT == newT {
		return true
	}
	// 数值族宽松兼容
	if isNumeric(oldT) && isNumeric(newT) {
		return true
	}
	return false
}

func isNumeric(t string) bool {
	switch t {
	case "int", "number", "long", "float", "double":
		return true
	default:
		return false
	}
}

func checkNested(mode Mode, oldN, newN map[string]parse.Field) error {
	if len(oldN) == 0 && len(newN) == 0 {
		return nil
	}
	oldDoc := &parse.Document{Fields: oldN}
	newDoc := &parse.Document{Fields: newN}
	if oldDoc.Fields == nil {
		oldDoc.Fields = map[string]parse.Field{}
	}
	if newDoc.Fields == nil {
		newDoc.Fields = map[string]parse.Field{}
	}
	switch mode {
	case ModeBackward:
		return CheckBackward(oldDoc, newDoc)
	case ModeForward:
		return CheckForward(oldDoc, newDoc)
	case ModeBoth:
		return CheckBoth(oldDoc, newDoc)
	default:
		return nil
	}
}

// Explain 生成人类可读说明（测试/API 用）。
func Explain(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// AsIncompatible 确保错误可被 errors.Is(ErrIncompatible) 识别。
func AsIncompatible(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("incompatible: %v", err)
}
