func decode(encoded []int, first int) []int {
	encoded = append([]int{first}, encoded...)

	for i := 0; i < len(encoded)-1; i++ {
		encoded[i+1] = encoded[i+1] ^ encoded[i]
	}

	return encoded
}
