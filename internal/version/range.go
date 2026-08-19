package version

import "sort"

// SortAsc 升序排序版本号。
func SortAsc(vers []int) {
	sort.Ints(vers)
}

// FilterRange 过滤 [lo, hi] 闭区间（lo/hi<=0 表示不限制对应端）。
func FilterRange(vers []int, lo, hi int) []int {
	out := make([]int, 0, len(vers))
	for _, v := range vers {
		if lo > 0 && v < lo {
			continue
		}
		if hi > 0 && v > hi {
			continue
		}
		out = append(out, v)
	}
	return out
}
