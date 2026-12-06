func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func minMovesToSeat(seats []int, students []int) int {
	count := 0
	sort.Ints(seats)
	sort.Ints(students)

	for i := 0; i < len(seats); i++ {
		count = count + abs(seats[i]-students[i])
	}

	return count
}
