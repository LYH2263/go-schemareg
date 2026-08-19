package subject

import "sort"

// SortNames 原地排序 subject 名。
func SortNames(names []string) {
	sort.Strings(names)
}

// Contains 线性查找。
func Contains(names []string, name string) bool {
	n := Normalize(name)
	for _, x := range names {
		if Normalize(x) == n {
			return true
		}
	}
	return false
}
