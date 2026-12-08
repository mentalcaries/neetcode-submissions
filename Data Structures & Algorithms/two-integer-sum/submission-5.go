func twoSum(nums []int, target int) []int {
    hash := map[int]int {}
	for i, val := range nums{
		difference := target - val
		if _, exists := hash[difference]; exists {
			return []int{hash[difference], i}
		}
		hash[val] = i
		
	}
	return nil

}
