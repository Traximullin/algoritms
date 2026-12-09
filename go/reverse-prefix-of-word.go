func reversePrefix(word string, ch byte) string {
	str := ""
	lastIndex := 0

	for i, c := range word {
		if c == rune(ch) {
			str = word[0 : i+1]
			lastIndex = i + 1

			break
		}
	}

	r := ""

	for _, v := range str {
		r = string(v) + r
	}

	return r + word[lastIndex:]
}
