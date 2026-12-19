func twoSum(numbers []int, target int) []int {
	result := []int {}
	left := 0
	right := len(numbers) - 1
	for left < right {
		if numbers[left] + numbers[right] > target{
			right--
			continue
		}
		if numbers[left] + numbers[right] < target{
			left++
			continue
		}
		if numbers[left] + numbers[right] == target{
			result = append(result, left + 1, right + 1)
			break
		}
	}	

	return result
}
