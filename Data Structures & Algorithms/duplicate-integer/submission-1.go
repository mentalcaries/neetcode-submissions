func hasDuplicate(nums []int) bool {
    values := map[int]int{}
	for _, num := range nums{
		if values[num] > 0 {
			return true
		}
		values[num] = 1
	}
	return false
}
