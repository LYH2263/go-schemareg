package schemareg

import (
	"github.com/LYH2263/go-schemareg/internal/clock"
	"github.com/LYH2263/go-schemareg/internal/compat"
)

// Option 配置 Registry。
type Option func(*Registry)

// WithClock 注入时钟（测试可用 Fake）。
func WithClock(c clock.Clock) Option {
	return func(r *Registry) {
		if c != nil {
			r.clk = c
		}
	}
}

// WithCompatChecker 安装自定义兼容检查器；传 nil 时 New 会装默认实现。
func WithCompatChecker(c compat.Checker) Option {
	return func(r *Registry) {
		r.checker = c
	}
}

// WithPersistPath 设置 JSON 快照路径；非空时 Register 会尝试 Flush。
func WithPersistPath(path string) Option {
	return func(r *Registry) {
		r.persistPath = path
	}
}

// WithMaxVersionsPerSubject 限制每个 subject 保留的版本数（0 表示默认）。
func WithMaxVersionsPerSubject(n int) Option {
	return func(r *Registry) {
		if n > 0 {
			r.maxVersions = n
		}
	}
}

// WithDefaultCompat 设置 CheckCompat 未显式指定时的默认模式。
func WithDefaultCompat(m CompatMode) Option {
	return func(r *Registry) {
		r.defaultMode = m
	}
}
