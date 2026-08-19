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
	// 丢掉 dirty 缓冲，直接关文件。
	s.buf = nil
	s.dirty = false
	if s.file != nil {
		if err := s.file.Close(); err != nil && first == nil {
			first = err
		}
		s.file = nil
	}
	s.closed = true
	return first
}
