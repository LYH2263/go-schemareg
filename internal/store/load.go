package store

import (
	"encoding/json"
	"io"
	"os"
	"time"

	"github.com/LYH2263/go-schemareg/internal/bytesclone"
	ierr "github.com/LYH2263/go-schemareg/internal/errors"
	"github.com/LYH2263/go-schemareg/internal/subject"
	"github.com/LYH2263/go-schemareg/internal/version"
)

type fileSnapshotReader struct {
	f      *os.File
	closed bool
}

func (r *fileSnapshotReader) Read(p []byte) (int, error) {
	if r == nil || r.f == nil {
		return 0, io.ErrClosedPipe
	}
	return r.f.Read(p)
}

func (r *fileSnapshotReader) Close() error {
	if r == nil || r.closed {
		return nil
	}
	r.closed = true
	return nil
}

// Load 从 path 加载快照。使用 defer Close 关闭文件与 reader。
func (s *Store) Load(path string) error {
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return ierr.WrapErr(ierr.ErrPersist, err)
	}
	defer f.Close()
	r := &fileSnapshotReader{f: f}
	defer r.Close()
	return s.loadFromReader(r)
}

func (s *Store) loadFromReader(r io.Reader) error {
	raw, err := io.ReadAll(r)
	if err != nil {
		return ierr.WrapErr(ierr.ErrPersist, err)
	}
	var snap SnapshotFile
	if err := json.Unmarshal(raw, &snap); err != nil {
		return ierr.WrapErr(ierr.ErrPersist, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Load 全量替换，避免空快照留下旧 subject。
	s.subjects = make(map[string]*SubjectData)
	for name, list := range snap.Subjects {
		name = subject.Normalize(name)
		sd := &SubjectData{Versions: make(map[int]Entry)}
		max := 0
		for _, e := range list {
			ent := Entry{
				Version:   e.Version,
				Schema:    bytesclone.CloneBytes([]byte(e.Schema)),
				Type:      e.Type,
				CreatedAt: e.CreatedAt.UTC(),
			}
			if ent.CreatedAt.IsZero() {
				ent.CreatedAt = time.Unix(0, 0).UTC()
			}
			sd.Versions[ent.Version] = ent
			if ent.Version > max {
				max = ent.Version
			}
		}
		sd.Max = max
		if max < version.First && len(sd.Versions) > 0 {
			sd.Max = version.MaxOf(keysOf(sd.Versions))
		}
		s.subjects[name] = sd
	}
	s.dirty = false
	return nil
}
