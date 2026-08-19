// Package subject 处理 subject 名称规范化与校验。
package subject

import "strings"

// Normalize 去掉首尾空白。
func Normalize(name string) string {
	return strings.TrimSpace(name)
}

// Equal 忽略大小写比较（subject 对外仍区分大小写存储，此处供查找辅助）。
func Equal(a, b string) bool {
	return Normalize(a) == Normalize(b)
}
