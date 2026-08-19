package clock

import "time"

// Fake 固定或可推进的时钟。
type Fake struct {
	T time.Time
}

func (f *Fake) Now() time.Time {
	if f == nil || f.T.IsZero() {
		return time.Unix(0, 0).UTC()
	}
	return f.T.UTC()
}

// Advance 推进时钟。
func (f *Fake) Advance(d time.Duration) {
	if f == nil {
		return
	}
	if f.T.IsZero() {
		f.T = time.Unix(0, 0).UTC()
	}
	f.T = f.T.Add(d)
}
