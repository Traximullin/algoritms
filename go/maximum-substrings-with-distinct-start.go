func maxDistinct(s string) int {
	letters := make([]int, 26)

	for _, r := range s {
		letters[r-'a'] += 1
	}

	t := 0

	for _, letter := range letters {
		if letter > 0 {
			t += 1
		}
	}

	return t
}
