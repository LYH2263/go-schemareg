package subject

import "strings"

// SplitPath 按 / 拆分层级 subject。
func SplitPath(name string) []string {
	name = Normalize(name)
	if name == "" {
		return nil
	}
	parts := strings.Split(name, "/")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// JoinPath 用 / 连接。
func JoinPath(parts ...string) string {
	clean := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.Trim(strings.TrimSpace(p), "/")
		if p != "" {
			clean = append(clean, p)
		}
	}
	return strings.Join(clean, "/")
}

// Parent 返回父路径；顶级返回空。
func Parent(name string) string {
	parts := SplitPath(name)
	if len(parts) <= 1 {
		return ""
	}
	return JoinPath(parts[:len(parts)-1]...)
}
