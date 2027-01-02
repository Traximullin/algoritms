func clearDigits(s string) string {
	stack := []rune{}

	for _, char := range s {
		if char >= '0' && char <= '9' {
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, char)
		}
	}

	return string(stack)
}
