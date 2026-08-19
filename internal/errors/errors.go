// Package errors 定义 schemareg 内部哨兵与包装辅助。
package errors

import "errors"

var (
	ErrClosed         = errors.New("schemareg: closed")
	ErrNotFound       = errors.New("schemareg: not found")
	ErrInvalidSubject = errors.New("schemareg: invalid subject")
	ErrInvalidSchema  = errors.New("schemareg: invalid schema")
	ErrIncompatible    = errors.New("schemareg: incompatible")
	ErrPersist        = errors.New("schemareg: persist")
	ErrCanceled       = errors.New("schemareg: canceled")
	ErrEmptySchema    = errors.New("schemareg: empty schema")
	ErrTooMany        = errors.New("schemareg: too many versions")
	ErrFlush          = errors.New("schemareg: flush")
	ErrSync           = errors.New("schemareg: sync")
	ErrNilStore       = errors.New("schemareg: nil store")
	ErrNilChecker     = errors.New("schemareg: nil compat checker")
)
