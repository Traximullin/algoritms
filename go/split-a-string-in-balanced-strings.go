func balancedStringSplit(s string) int {
	c, r := 0, 0

	for _, v := range s {
		if v == 'L' {
			c += 1
		} else {
			c -= 1
		}

		if c == 0 {
			r += 1
		}
	}

	return r
}
