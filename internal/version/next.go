package version

// Next 在已知最大版本上取下一号；无历史时返回 First。
func Next(max int) int {
	if max < First {
		return First
	}
	return max + 1
}

// MaxOf 返回切片中最大版本。
func MaxOf(vers []int) int {
	max := 0
	for _, v := range vers {
		if v > max {
			max = v
		}
	}
	return max
}
