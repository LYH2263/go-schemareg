package store

import ierr "github.com/LYH2263/go-schemareg/internal/errors"

// RotateSnapshot 释放持久化句柄后导出并重新 Load，保证可替换快照文件。
func (s *Store) RotateSnapshot(path string) error {
	if path == "" {
		return ierr.Wrap(ierr.ErrPersist, "empty rotate path")
	}
	s.mu.Lock()
	// 关闭持久化写句柄，避免其占用目标快照文件导致 Rename 失败（Windows）。
	if s.file != nil {
		_ = s.file.Sync()
		_ = s.file.Close()
		s.file = nil
	}
	s.mu.Unlock()
	if err := s.ExportSnapshot(path); err != nil {
		return err
	}
	return s.Load(path)
}
