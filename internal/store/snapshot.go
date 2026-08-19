package store

import "time"

// SnapshotFile 落盘 JSON 结构。
type SnapshotFile struct {
	Subjects map[string][]SnapshotEntry `json:"subjects"`
}

// SnapshotEntry 单版本快照。
type SnapshotEntry struct {
	Version   int       `json:"version"`
	Schema    string    `json:"schema"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}
