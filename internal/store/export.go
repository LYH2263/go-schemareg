package store

import (
	"os"
	"path/filepath"

	ierr "github.com/LYH2263/go-schemareg/internal/errors"
)

// SnapshotSession 导出会话：写入临时文件后必须 Close（Sync+Close+Rename）才能替换目标快照。
type SnapshotSession struct {
	f    *os.File
	tmp  string
	dst  string
	done bool
}

// BeginSnapshotExport 打开临时导出文件并写入当前快照内容，返回未关闭的会话。
func (s *Store) BeginSnapshotExport(dst string) (*SnapshotSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, ierr.ErrClosed
	}
	if dst == "" {
		return nil, ierr.Wrap(ierr.ErrPersist, "empty export path")
	}
	raw, err := s.buildSnapshotLocked()
	if err != nil {
		return nil, ierr.WrapErr(ierr.ErrPersist, err)
	}
	dir := filepath.Dir(dst)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, ierr.WrapErr(ierr.ErrPersist, err)
		}
	}
	tmp := dst + ".export-tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, ierr.WrapErr(ierr.ErrPersist, err)
	}
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return nil, ierr.WrapErr(ierr.ErrPersist, err)
	}
	return &SnapshotSession{f: f, tmp: tmp, dst: dst}, nil
}

// Close 先 Sync/Close 临时文件，再 Rename 覆盖目标。未关闭句柄时 Windows 无法替换。
func (sess *SnapshotSession) Close() error {
	if sess == nil || sess.done {
		return nil
	}
	sess.done = true
	// Rename 前必须 Sync+Close 临时写句柄，否则 Windows 上句柄仍占用导出文件，
	// Rename 覆盖目标后目标文件被锁，后续轮转/替换会报“文件被占用”。
	if sess.f != nil {
		if err := sess.f.Sync(); err != nil {
			_ = sess.f.Close()
			sess.f = nil
			return ierr.WrapErr(ierr.ErrSync, err)
		}
		if err := sess.f.Close(); err != nil {
			sess.f = nil
			return ierr.WrapErr(ierr.ErrPersist, err)
		}
		sess.f = nil
	}
	_ = os.Remove(sess.dst)
	if err := os.Rename(sess.tmp, sess.dst); err != nil {
		return ierr.WrapErr(ierr.ErrPersist, err)
	}
	return nil
}

// ExportSnapshot 导出并关闭会话。
func (s *Store) ExportSnapshot(dst string) error {
	sess, err := s.BeginSnapshotExport(dst)
	if err != nil {
		return err
	}
	return sess.Close()
}
