func validStrings(n int) []string {
	return generate(n, "")
}

func generate(n int, s string) []string {
	if n == 0 {
		return []string{s}
	}

	result := make([]string, 0)
	if len(s) == 0 || s[len(s)-1] == '1' {
		for _, value := range generate(n-1, s+"0") {
			result = append(result, value)
		}
	}
	for _, value := range generate(n-1, s+"1") {
		result = append(result, value)
	}
	return result
}
