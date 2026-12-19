func isPrefixString(s string, words []string) bool {
	si, wi, ci := 0, 0, 0
	for si < len(s) && wi < len(words) {
		if s[si] != words[wi][ci] {
			return false
		}
		si++
		ci++
		if ci == len(words[wi]) {
			wi++
			ci = 0
		}
	}
	return si == len(s) && ci == 0
}
