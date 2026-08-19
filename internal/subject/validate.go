package subject

import (
	"unicode"

	ierr "github.com/LYH2263/go-schemareg/internal/errors"
)

const (
	maxNameLen = 255
	minNameLen = 1
)

// Validate 校验 subject 名：非空、长度限制、字母数字与 ._-。
func Validate(name string) error {
	name = Normalize(name)
	if len(name) < minNameLen {
		return ierr.Wrap(ierr.ErrInvalidSubject, "empty")
	}
	if len(name) > maxNameLen {
		return ierr.Wrap(ierr.ErrInvalidSubject, "too long")
	}
	for i, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			continue
		}
		switch r {
		case '.', '_', '-', '/':
			continue
		default:
			return ierr.Wrapf(ierr.ErrInvalidSubject, "bad rune at %d", i)
		}
	}
	return nil
}
