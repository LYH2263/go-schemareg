package clock

import "time"

// Real 使用系统 UTC 时间。
type Real struct{}

func (Real) Now() time.Time { return time.Now().UTC() }
