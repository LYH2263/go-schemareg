// Package clock 抽象时间源，便于测试注入。
package clock

import "time"

// Clock 可注入时钟。
type Clock interface {
	Now() time.Time
}
