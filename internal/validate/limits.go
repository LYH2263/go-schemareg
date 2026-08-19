package validate

// MaxSchemaBytes 返回单 schema 上限。
func MaxSchemaBytes() int { return maxSchemaBytes }

// MaxSubjectLen / MaxSchemaLen 对外常量别名。
const (
	MaxSubjectLen = 256
	MaxSchemaLen  = 1 << 20
)

// ClampBatch 截断批次长度。
func ClampBatch(n, max int) int {
	if max < 1 {
		max = 256
	}
	if n > max {
		return max
	}
	if n < 0 {
		return 0
	}
	return n
}
