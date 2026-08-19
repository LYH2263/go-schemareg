package validate

import (
	"context"

	ierr "github.com/LYH2263/go-schemareg/internal/errors"
)

// Batch 对多段 schema 逐条校验，每轮检查 ctx。
func Batch(ctx context.Context, schemas [][]byte) error {
	for i, raw := range schemas {
		if err := ctx.Err(); err != nil {
			return ierr.WrapErr(ierr.ErrCanceled, err)
		}
		if err := SchemaBytes(raw); err != nil {
			return ierr.Wrapf(err, "index=%d", i)
		}
	}
	return nil
}
