package store

import (
	"strings"

	"github.com/LYH2263/go-schemareg/internal/bytesclone"
	"github.com/LYH2263/go-schemareg/internal/subject"
)

// FindByPrefix 按 subject 前缀查找。
func (s *Store) FindByPrefix(prefix string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, 0)
	for name := range s.subjects {
		if strings.HasPrefix(name, prefix) {
			out = append(out, name)
		}
	}
	subject.SortNames(out)
	return out
}

// ExportSubject 导出某 subject 全部版本的 schema 拷贝。
func (s *Store) ExportSubject(name string) (map[int][]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sd := s.subjects[subject.Normalize(name)]
	if sd == nil {
		return nil, false
	}
	out := make(map[int][]byte, len(sd.Versions))
	for ver, ent := range sd.Versions {
		out[ver] = bytesclone.CloneBytes(ent.Schema)
	}
	return out, true
}

// HasSubject 是否存在。
func (s *Store) HasSubject(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.subjects[subject.Normalize(name)]
	return ok
}

// SchemaSize 某版本字节长度。
func (s *Store) SchemaSize(name string, ver int) (int, bool) {
	raw, ok := s.Get(name, ver)
	if !ok {
		return 0, false
	}
	return len(raw), true
}
