package store

import (
	"time"

	"github.com/LYH2263/go-schemareg/internal/subject"
)

// SubjectMeta subject 级摘要。
type SubjectMeta struct {
	Name     string
	Versions int
	Max      int
	Oldest   time.Time
	Newest   time.Time
}

// ListMeta 返回全部 subject 摘要。
func (s *Store) ListMeta() []SubjectMeta {
	s.mu.Lock()
	defer s.mu.Unlock()
	names := make([]string, 0, len(s.subjects))
	for k := range s.subjects {
		names = append(names, k)
	}
	subject.SortNames(names)
	out := make([]SubjectMeta, 0, len(names))
	for _, name := range names {
		sd := s.subjects[name]
		m := SubjectMeta{Name: name, Versions: len(sd.Versions), Max: sd.Max}
		for _, ent := range sd.Versions {
			if m.Oldest.IsZero() || ent.CreatedAt.Before(m.Oldest) {
				m.Oldest = ent.CreatedAt
			}
			if ent.CreatedAt.After(m.Newest) {
				m.Newest = ent.CreatedAt
			}
		}
		out = append(out, m)
	}
	return out
}

// Dirty 报告是否有未刷盘缓冲。
func (s *Store) Dirty() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dirty
}

// Path 返回持久化路径。
func (s *Store) Path() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.path
}
