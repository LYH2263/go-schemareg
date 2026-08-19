package bytesclone

import "bytes"

// Equal 比较两段字节是否相等。
func Equal(a, b []byte) bool {
	return bytes.Equal(a, b)
}

// CloneStrings 复制字符串切片。
func CloneStrings(s []string) []string {
	if s == nil {
		return nil
	}
	out := make([]string, len(s))
	copy(out, s)
	return out
}
