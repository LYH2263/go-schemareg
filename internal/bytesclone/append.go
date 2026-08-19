package bytesclone

// AppendCopy 把 src 的独立拷贝追加到 dst。
func AppendCopy(dst, src []byte) []byte {
	if len(src) == 0 {
		return dst
	}
	cp := CloneBytes(src)
	return append(dst, cp...)
}

// CapHint 返回建议容量（至少 n）。
func CapHint(n int) int {
	if n < 0 {
		return 0
	}
	if n < 64 {
		return 64
	}
	return n
}
