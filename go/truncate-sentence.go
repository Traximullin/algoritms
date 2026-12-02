func truncateSentence(s string, k int) string {
	spl := strings.Split(s, " ")

	return strings.Join(spl[0:k], " ")
}
