func returnToBoundaryCount(nums []int) int {
	antReturnsToBoundary := 0
	sum := nums[0]

	for i := 1; i < len(nums); i++ {
		sum += nums[i]
		if sum == 0 {
			antReturnsToBoundary++
		}
	}

	return antReturnsToBoundary
}
