// Package store 提供内存 + 可选文件快照的 schema 存储。
package store

import (
	"sync"
	"time"

	"github.com/LYH2263/go-schemareg/internal/bytesclone"
	"github.com/LYH2263/go-schemareg/internal/clock"
	ierr "github.com/LYH2263/go-schemareg/internal/errors"
	"github.com/LYH2263/go-schemareg/internal/subject"
	"github.com/LYH2263/go-schemareg/internal/version"
)

// Entry 单版本记录。
type Entry struct {
	Version   int
	Schema    []byte
	Type      string
	CreatedAt time.Time
}

// SubjectData 一个 subject 的全部版本。
type SubjectData struct {
	Versions map[int]Entry
	Max      int
}

// Store 内存存储，可挂脏缓冲与文件。
type Store struct {
	mu sync.Mutex

	subjects    map[string]*SubjectData
	path        string
	clk         clock.Clock
	maxVersions int

	dirty   bool
	buf     []byte
	file    *fileHandle
	closed  bool
}

// New 构造 Store。
func New(path string, clk clock.Clock, maxVersions int) *Store {
	if clk == nil {
		clk = clock.Real{}
	}
	if maxVersions < 1 {
		maxVersions = 4096
	}
	return &Store{
		subjects:    make(map[string]*SubjectData),
		path:        path,
		clk:         clk,
		maxVersions: maxVersions,
	}
}

// Put 写入新版本，返回元信息与版本号。schema 假定调用方已 CloneBytes。
func (s *Store) Put(name string, schema []byte, typ string, at time.Time) (Entry, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Entry{}, 0, ierr.ErrClosed
	}
	name = subject.Normalize(name)
	sd := s.subjects[name]
	if sd == nil {
		sd = &SubjectData{Versions: make(map[int]Entry)}
		s.subjects[name] = sd
	}
	if len(sd.Versions) >= s.maxVersions {
		return Entry{}, 0, ierr.ErrTooMany
	}
	ver := version.Next(sd.Max)
	ent := Entry{
		Version:   ver,
		Schema:    bytesclone.CloneBytes(schema),
		Type:      typ,
		CreatedAt: at.UTC(),
	}
	sd.Versions[ver] = ent
	sd.Max = ver
	s.markDirtyLocked()
	return ent, ver, nil
}

// RollbackLast 删除刚写入的版本（持久化失败回滚）。
func (s *Store) RollbackLast(name string, ver int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	name = subject.Normalize(name)
	sd := s.subjects[name]
	if sd == nil {
		return nil
	}
	delete(sd.Versions, ver)
	if sd.Max == ver {
		sd.Max = version.MaxOf(keysOf(sd.Versions))
	}
	if len(sd.Versions) == 0 {
		delete(s.subjects, name)
	}
	s.markDirtyLocked()
	return nil
}

func keysOf(m map[int]Entry) []int {
	out := make([]int, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// Get 返回库存指针侧字节（调用方应再 CloneBytes）。
func (s *Store) Get(name string, ver int) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sd := s.subjects[subject.Normalize(name)]
	if sd == nil {
		return nil, false
	}
	ent, ok := sd.Versions[ver]
	if !ok {
		return nil, false
	}
	return ent.Schema, true
}

// Latest 最新版本。
func (s *Store) Latest(name string) (int, []byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sd := s.subjects[subject.Normalize(name)]
	if sd == nil || sd.Max < version.First {
		return 0, nil, false
	}
	ent, ok := sd.Versions[sd.Max]
	if !ok {
		return 0, nil, false
	}
	return ent.Version, ent.Schema, true
}

// ListSubjects 排序名列表。
func (s *Store) ListSubjects() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	names := make([]string, 0, len(s.subjects))
	for k := range s.subjects {
		names = append(names, k)
	}
	subject.SortNames(names)
	return names
}

// ListVersions 版本列表。
func (s *Store) ListVersions(name string) ([]int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sd := s.subjects[subject.Normalize(name)]
	if sd == nil {
		return nil, false
	}
	vers := keysOf(sd.Versions)
	version.SortAsc(vers)
	return vers, true
}

// Counts 统计。
func (s *Store) Counts() (subjects, versions int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	subjects = len(s.subjects)
	for _, sd := range s.subjects {
		versions += len(sd.Versions)
	}
	return subjects, versions
}
