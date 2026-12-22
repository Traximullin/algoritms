func largestAltitude(gain []int) int {
	var a, sum int

	for _, num := range gain {
		sum += num
		a = max(a, sum)
	}

	return a
}
