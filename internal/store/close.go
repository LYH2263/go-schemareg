package store

import ierr "github.com/LYH2263/go-schemareg/internal/errors"

// Close 正确顺序：Flush → Sync → Close file，再释放 handle。
// 禁止先丢掉 dirty writer / 先 Close 再 Flush。
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	var first error
	// 正确性钩子：Flush 脏缓冲 BEFORE 释放 writer/file。
	if s.dirty || (s.path != "" && s.buf != nil) {
		raw, err := s.buildSnapshotLocked()
		if err != nil && first == nil {
			first = ierr.WrapErr(ierr.ErrFlush, err)
		} else if err == nil {
			s.buf = raw
			if s.path != "" {
				if s.file == nil {
					fh, err := openFile(s.path)
					if err != nil {
						if first == nil {
							first = ierr.WrapErr(ierr.ErrPersist, err)
						}
					} else {
						s.file = fh
					}
				}
				if s.file != nil {
					if _, err := s.file.Write(s.buf); err != nil && first == nil {
						first = ierr.WrapErr(ierr.ErrFlush, err)
					} else {
						s.dirty = false
					}
				}
			}
		}
	}
	if s.file != nil {
		if err := s.file.Sync(); err != nil && first == nil {
			first = ierr.WrapErr(ierr.ErrSync, err)
		}
		if err := s.file.Close(); err != nil && first == nil {
			first = err
		}
		s.file = nil
	}
	s.closed = true
	s.buf = nil
	return first
}
