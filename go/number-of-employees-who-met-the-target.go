func numberOfEmployeesWhoMetTarget(hours []int, target int) int {
	var r int

	for _, h := range hours {
		if h >= target {
			r += 1
		}
	}

	return r
}
