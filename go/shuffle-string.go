func restoreString(s string, indices []int) string {
	bytes := make([]byte, len(s))

	for i, ind := range indices {
		bytes[ind] = s[i]
	}

	return string(bytes)
}
