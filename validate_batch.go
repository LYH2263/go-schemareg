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
	for i, raw := range schemas {
		// 正确性钩子：每次迭代检查取消。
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
