func twoSum(numbers []int, target int) []int {
	numHash := map[int]int{}
	result := []int {}
	for i, num := range numbers {
		numHash[num] = i
	}

	for i, num := range numbers {
		if _, exists := numHash[target - num]; exists {
			result = append(result, i + 1, numHash[target - num] + 1)
			break
		}
	}
	return result
}
