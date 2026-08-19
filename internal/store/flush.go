package store

import (
	ierr "github.com/LYH2263/go-schemareg/internal/errors"
)

// Flush 把脏缓冲写入文件（若配置了 path）。先序列化到 buf，再写 file。
func (s *Store) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ierr.ErrClosed
	}
	if s.path == "" {
		s.dirty = false
		return nil
	}
	if !s.dirty && s.buf != nil {
		return nil
	}
	raw, err := s.buildSnapshotLocked()
	if err != nil {
		return ierr.WrapErr(ierr.ErrFlush, err)
	}
	s.buf = raw
	if s.file == nil {
		fh, err := openFile(s.path)
		if err != nil {
			return ierr.WrapErr(ierr.ErrPersist, err)
		}
		s.file = fh
	}
	if _, err := s.file.Write(s.buf); err != nil {
		return ierr.WrapErr(ierr.ErrFlush, err)
	}
	s.dirty = false
	return nil
}

// Sync 同步文件。
func (s *Store) Sync() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ierr.ErrClosed
	}
	if s.file == nil {
		return nil
	}
	if err := s.file.Sync(); err != nil {
		return ierr.WrapErr(ierr.ErrSync, err)
	}
	return nil
}
