func numOfStrings(patterns []string, word string) int {
	c := 0

	for _, pattern := range patterns {
		if strings.Contains(word, pattern) {
			c += 1
		}
	}

	return c
}
