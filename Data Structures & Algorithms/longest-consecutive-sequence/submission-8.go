// [0,3,2,5,4,6,1,1]
// smallest -10^9, max 10^9
// input 0-100,000 ints
// slices.Min to find starting point?

func longestConsecutive(nums []int) int {
	longestCount := 0
	if len(nums) == 0 {
		return longestCount
	}

	numHash := map[int]struct{}{}
	for _, num := range nums {
		if _, exists := numHash[num]; !exists {
			numHash[num] = struct{}{}
		}
	}
	
	for key := range numHash {
		count := 1
		_, exists := numHash[key - 1] 
		if exists {
			continue
			}	
		start := key
		for {
			_, exists := numHash[start + 1]; 
			if exists {
			count += 1
			start += 1
			} else {
			break
			}
		} 
			if count > longestCount {
				longestCount = count
			}

	}

	return longestCount
}
