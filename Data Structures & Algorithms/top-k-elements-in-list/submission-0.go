func topKFrequent(nums []int, k int) []int {
	counts := map[int]int{}
	for _, num := range nums {
		if _, exists := counts[num]; exists {
			counts[num] += 1
		} else {
			counts[num] = 1
		}
	}
	
	keys := make([]int, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return counts[keys[i]] > counts[keys[j]]
	})
	
	return keys[:k]
}
