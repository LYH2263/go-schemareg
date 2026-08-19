package compat

import (
	"github.com/LYH2263/go-schemareg/internal/parse"
)

// Checker 兼容检查接口。
type Checker interface {
	Check(mode Mode, oldDoc, newDoc *parse.Document) error
}

// DefaultChecker 基于字段增删与类型变更的默认实现。
type DefaultChecker struct{}

// NewDefaultChecker 返回默认检查器。
func NewDefaultChecker() Checker {
	return DefaultChecker{}
}

// Check 按模式检查。
func (DefaultChecker) Check(mode Mode, oldDoc, newDoc *parse.Document) error {
	switch mode {
	case ModeBackward:
		return CheckBackward(oldDoc, newDoc)
	case ModeForward:
		return CheckForward(oldDoc, newDoc)
	case ModeBoth:
		return CheckBoth(oldDoc, newDoc)
	default:
		return CheckBackward(oldDoc, newDoc)
	}
}
