func topKFrequent(nums []int, k int) []int {
	counts := map[int]int{}
	for _, num := range nums {
		if _, exists := counts[num]; exists {
			counts[num] += 1
		} else {
			counts[num] = 1
		}
	}

	frequencies := make([][]int, len(nums) + 1)

	for number, count := range counts{
		frequencies[count] = append(frequencies[count], number)
	}

	topK := []int{}
	

	for i := len(frequencies) - 1; i >= 0; i-- {
		if len(topK) < k{
		topK = append(topK, frequencies[i]...)

		}
	}

	return topK
}
