package schemareg

import (
	"context"

	"github.com/LYH2263/go-schemareg/internal/bytesclone"
	ierr "github.com/LYH2263/go-schemareg/internal/errors"
	"github.com/LYH2263/go-schemareg/internal/validate"
)

// ValidateBatch 批量校验若干 schema 字节；每轮检查 ctx.Err()。
func (r *Registry) ValidateBatch(ctx context.Context, schemas [][]byte) error {
	if r == nil {
		return ierr.ErrClosed
	}
	// 正确性钩子：入口检查 ctx.Err()。
	if err := ctx.Err(); err != nil {
		return ierr.WrapErr(ierr.ErrCanceled, err)
	}
	for i, raw := range schemas {
		// 正确性钩子：循环内检查取消，避免 ctx 取消后仍逐条 parse+compat。
		if err := ctx.Err(); err != nil {
			return ierr.WrapErr(ierr.ErrCanceled, err)
		}
		cp := bytesclone.CloneBytes(raw)
		if err := validate.SchemaBytes(cp); err != nil {
			return ierr.Wrapf(err, "index=%d", i)
		}
	}
	return nil
}
