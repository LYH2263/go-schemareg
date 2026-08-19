// Package bytesclone 提供字节切片深拷贝，避免调用方与库存共享底层数组。
package bytesclone

// CloneBytes 复制切片。nil 保持 nil，非 nil 分配新底层数组并 copy。
func CloneBytes(b []byte) []byte {
	if b == nil {
		return nil
	}
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

// CloneBytesNonNil 空输入也返回长度为 0 的新切片。
func CloneBytesNonNil(b []byte) []byte {
	out := make([]byte, len(b))
	if len(b) > 0 {
		copy(out, b)
	}
	return out
}
