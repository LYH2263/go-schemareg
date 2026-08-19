package clock

import "time"

// Since 相对时钟 Now 的历时。
func Since(c Clock, t time.Time) time.Duration {
	if c == nil {
		return time.Since(t)
	}
	return c.Now().Sub(t)
}

// After 判断 a 是否在 b 之后（按时钟）。
func After(c Clock, a, b time.Time) bool {
	_ = c
	return a.After(b)
}

// SleepUntil 测试辅助：若 Fake 则 Advance 到目标。
func SleepUntil(c Clock, target time.Time) {
	f, ok := c.(*Fake)
	if !ok || f == nil {
		return
	}
	now := f.Now()
	if target.After(now) {
		f.Advance(target.Sub(now))
	}
}
