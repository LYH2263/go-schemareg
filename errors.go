package schemareg

import ierr "github.com/LYH2263/go-schemareg/internal/errors"

// 对外导出哨兵，便于 errors.Is。
var (
	ErrClosed         = ierr.ErrClosed
	ErrNotFound       = ierr.ErrNotFound
	ErrInvalidSubject = ierr.ErrInvalidSubject
	ErrInvalidSchema  = ierr.ErrInvalidSchema
	ErrIncompatible    = ierr.ErrIncompatible
	ErrPersist        = ierr.ErrPersist
	ErrCanceled       = ierr.ErrCanceled
	ErrEmptySchema    = ierr.ErrEmptySchema
	ErrTooMany        = ierr.ErrTooMany
	ErrNilStore       = ierr.ErrNilStore
	ErrNilChecker     = ierr.ErrNilChecker
	ErrFlush          = ierr.ErrFlush
	ErrSync           = ierr.ErrSync
)
