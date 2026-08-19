// Package version 管理 schema 版本号分配。
package version

// First 初始版本号。
const First = 1

// Valid 版本号是否为正。
func Valid(v int) bool {
	return v >= First
}
