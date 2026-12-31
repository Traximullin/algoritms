func min(arr []int, toReturn string) int {
	minVal := arr[0]
	minIdx := 0

	for i, v := range arr {
		if v < minVal {
			minVal = v
			minIdx = i
		}
	}

	if toReturn == "value" {
		return minVal
	}
	return minIdx
}
