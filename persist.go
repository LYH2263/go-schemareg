package schemareg

import ierr "github.com/LYH2263/go-schemareg/internal/errors"

// Flush 强制把脏缓冲刷到持久化文件（若配置了 PersistPath）。
func (r *Registry) Flush() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.checkOpenLocked(); err != nil {
		return err
	}
	if err := r.store.Flush(); err != nil {
		return ierr.WrapErr(ierr.ErrPersist, err)
	}
	return nil
}

// Sync 同步底层文件。
func (r *Registry) Sync() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.checkOpenLocked(); err != nil {
		return err
	}
	if err := r.store.Sync(); err != nil {
		return ierr.WrapErr(ierr.ErrPersist, err)
	}
	return nil
}
