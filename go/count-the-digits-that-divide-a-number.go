func countDigits(num int) (r int) {
	s := strconv.Itoa(num)

	for _, v := range s {
		i, _ := strconv.Atoi(string(v))
		if num%i == 0 {
			r++
		}
	}

	return
}
