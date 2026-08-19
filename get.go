package schemareg

import (
	"github.com/LYH2263/go-schemareg/internal/bytesclone"
	ierr "github.com/LYH2263/go-schemareg/internal/errors"
	"github.com/LYH2263/go-schemareg/internal/subject"
)

// GetSchema 返回指定版本 schema 的独立拷贝（CloneBytes），调用方可安全修改。
func (r *Registry) GetSchema(name string, version int) ([]byte, error) {
	if err := subject.Validate(name); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.checkOpenLocked(); err != nil {
		return nil, err
	}
	raw, ok := r.store.Get(name, version)
	if !ok {
		return nil, ierr.Wrapf(ierr.ErrNotFound, "subject=%s version=%d", name, version)
	}
	// 正确性钩子：返回深拷贝，plant 可改成 return raw。
	return bytesclone.CloneBytes(raw), nil
}

// GetLatest 返回最新版本号与 schema 拷贝。
func (r *Registry) GetLatest(name string) (int, []byte, error) {
	if err := subject.Validate(name); err != nil {
		return 0, nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.checkOpenLocked(); err != nil {
		return 0, nil, err
	}
	ver, raw, ok := r.store.Latest(name)
	if !ok {
		return 0, nil, ierr.Wrapf(ierr.ErrNotFound, "subject=%s", name)
	}
	return ver, bytesclone.CloneBytes(raw), nil
}

// ListSubjects 列出全部 subject 名（排序）。
func (r *Registry) ListSubjects() ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.checkOpenLocked(); err != nil {
		return nil, err
	}
	return r.store.ListSubjects(), nil
}

// ListVersions 列出 subject 下全部版本号。
func (r *Registry) ListVersions(name string) ([]int, error) {
	if err := subject.Validate(name); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.checkOpenLocked(); err != nil {
		return nil, err
	}
	vers, ok := r.store.ListVersions(name)
	if !ok {
		return nil, ierr.Wrapf(ierr.ErrNotFound, "subject=%s", name)
	}
	return vers, nil
}
