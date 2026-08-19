package schemareg

import (
	"time"

	"github.com/LYH2263/go-schemareg/internal/compat"
)

// CompatMode 兼容检查模式。
type CompatMode = compat.Mode

const (
	CompatNone     = compat.ModeNone
	CompatBackward = compat.ModeBackward
	CompatForward  = compat.ModeForward
	CompatBoth     = compat.ModeBoth
)

// SchemaType 识别到的 schema 族。
type SchemaType string

const (
	SchemaJSON SchemaType = "json"
	SchemaAvro SchemaType = "avro"
	SchemaUnknown SchemaType = "unknown"
)

// VersionInfo 某个 subject 下的版本元数据。
type VersionInfo struct {
	Subject   string
	Version   int
	Type      SchemaType
	Size      int
	CreatedAt time.Time
}

// Stats 运行时计数。
type Stats struct {
	Subjects   int
	Versions   int
	Registers  uint64
	CompatOK   uint64
	CompatFail uint64
	Closed     bool
	Persist    string
}
