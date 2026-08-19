package compat

import "github.com/LYH2263/go-schemareg/internal/parse"

// CheckBoth 同时满足 backward 与 forward。
func CheckBoth(oldDoc, newDoc *parse.Document) error {
	if err := CheckBackward(oldDoc, newDoc); err != nil {
		return err
	}
	return CheckForward(oldDoc, newDoc)
}
