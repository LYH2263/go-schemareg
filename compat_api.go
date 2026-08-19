package schemareg

import (
	"context"
	"fmt"

	"github.com/LYH2263/go-schemareg/internal/bytesclone"
	"github.com/LYH2263/go-schemareg/internal/compat"
	ierr "github.com/LYH2263/go-schemareg/internal/errors"
	"github.com/LYH2263/go-schemareg/internal/parse"
	"github.com/LYH2263/go-schemareg/internal/subject"
	"github.com/LYH2263/go-schemareg/internal/validate"
)

// CheckCompat 用默认或指定模式检查候选 schema 与已注册最新版本的兼容性。
func (r *Registry) CheckCompat(name string, candidate []byte, mode CompatMode) (bool, error) {
	return r.CheckCompatContext(context.Background(), name, candidate, mode)
}

// CheckCompatContext 带 context 的兼容检查；循环中响应取消。
func (r *Registry) CheckCompatContext(ctx context.Context, name string, candidate []byte, mode CompatMode) (bool, error) {
	// 正确性钩子：入口检查 ctx.Err()。
	if err := ctx.Err(); err != nil {
		return false, ierr.WrapErr(ierr.ErrCanceled, err)
	}
	if err := subject.Validate(name); err != nil {
		return false, err
	}
	if len(candidate) == 0 {
		return false, ierr.ErrEmptySchema
	}
	if err := validate.SchemaBytes(candidate); err != nil {
		return false, err
	}
	if mode == CompatNone {
		mode = r.defaultMode
	}

	candCopy := bytesclone.CloneBytes(candidate)
	candDoc, err := parse.Parse(candCopy)
	if err != nil {
		return false, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.checkOpenLocked(); err != nil {
		return false, err
	}

	// nil-guard：checker 为空时安装默认（与 New 一致，防选项误清）。
	checker := r.checker
	if checker == nil {
		checker = compat.NewDefaultChecker()
		r.checker = checker
	}

	vers, ok := r.store.ListVersions(name)
	if !ok || len(vers) == 0 {
		// 无历史版本视为兼容。
		r.compatOK++
		return true, nil
	}

	for _, ver := range vers {
		// 正确性钩子：循环内检查取消。
		if err := ctx.Err(); err != nil {
			return false, ierr.WrapErr(ierr.ErrCanceled, err)
		}
		raw, ok := r.store.Get(name, ver)
		if !ok {
			continue
		}
		oldDoc, err := parse.Parse(raw)
		if err != nil {
			return false, err
		}
		if err := checker.Check(mode, oldDoc, candDoc); err != nil {
			r.compatFail++
			return false, fmt.Errorf("incompatible: %v", err)
		}
	}
	r.compatOK++
	return true, nil
}
