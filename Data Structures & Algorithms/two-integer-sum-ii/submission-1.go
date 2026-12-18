func twoSum(numbers []int, target int) []int {
	numHash := map[int]int{}
	result := []int {}
	for i, num := range numbers {
		if _, exists := numHash[target - num]; exists {
			result = append(result, numHash[target - num] + 1, i + 1)
			break
		} else {
			numHash[num] = i
		}
	}

	return result
}
