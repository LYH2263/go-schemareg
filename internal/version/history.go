package version

// Gaps 找出 [1..max] 中缺失的版本号。
func Gaps(vers []int) []int {
	if len(vers) == 0 {
		return nil
	}
	max := MaxOf(vers)
	have := map[int]bool{}
	for _, v := range vers {
		have[v] = true
	}
	missing := make([]int, 0)
	for i := First; i <= max; i++ {
		if !have[i] {
			missing = append(missing, i)
		}
	}
	return missing
}

// Dense 是否从 First 连续到 max。
func Dense(vers []int) bool {
	return len(Gaps(vers)) == 0
}

// Clamp 把 v 限制到 [lo, hi]。
func Clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if hi > 0 && v > hi {
		return hi
	}
	return v
}
