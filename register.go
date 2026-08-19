package schemareg

import (
	"context"

	"github.com/LYH2263/go-schemareg/internal/bytesclone"
	ierr "github.com/LYH2263/go-schemareg/internal/errors"
	"github.com/LYH2263/go-schemareg/internal/parse"
	"github.com/LYH2263/go-schemareg/internal/subject"
	"github.com/LYH2263/go-schemareg/internal/validate"
)

// Register 注册 schema，返回新版本号。入库前经 CloneBytes 深拷贝，避免调用方改库存。
func (r *Registry) Register(name string, schema []byte) (int, error) {
	return r.RegisterContext(context.Background(), name, schema)
}

// RegisterContext 带 context 的注册。
func (r *Registry) RegisterContext(ctx context.Context, name string, schema []byte) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, ierr.WrapErr(ierr.ErrCanceled, err)
	}
	if err := subject.Validate(name); err != nil {
		return 0, err
	}
	if len(schema) == 0 {
		return 0, ierr.ErrEmptySchema
	}
	if err := validate.SchemaBytes(schema); err != nil {
		return 0, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.checkOpenLocked(); err != nil {
		return 0, err
	}

	// 正确性钩子：深拷贝后再存，plant 可改成直接 alias。
	copied := bytesclone.CloneBytes(schema)
	kind := parse.Detect(copied)
	meta, ver, err := r.store.Put(name, copied, string(kind), r.now())
	if err != nil {
		return 0, err
	}
	_ = meta

	// 持久化失败须回滚内存中刚写入的版本并向调用方返回 ErrPersist，
	// 否则会出现「内存有 v3、磁盘只有 v2、Reload 后 v3 消失」的不一致。
	if r.persistPath != "" {
		if err := r.store.Flush(); err != nil {
			_ = r.store.RollbackLast(name, ver)
			return 0, ierr.WrapErr(ierr.ErrPersist, err)
		}
	}

	r.registers++
	return ver, nil
}
