func minOperations(nums []int, k int) int {
	sort.Ints(nums)
	c := 0

	for _, v := range nums {
		if v < k {
			c += 1
			continue
		}

		break
	}

	return c
}
