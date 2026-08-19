// Package compat 实现 schema 兼容性检查规则。
package compat

// Mode 兼容模式。
type Mode string

const (
	ModeNone     Mode = ""
	ModeBackward Mode = "backward"
	ModeForward  Mode = "forward"
	ModeBoth     Mode = "both"
)

// ParseMode 解析模式字符串。
func ParseMode(s string) Mode {
	switch Mode(s) {
	case ModeBackward, ModeForward, ModeBoth:
		return Mode(s)
	default:
		return ModeNone
	}
}
