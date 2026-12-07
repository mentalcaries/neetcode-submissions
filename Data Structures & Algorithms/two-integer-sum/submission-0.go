func twoSum(nums []int, target int) []int {
    for i := 0; i < len(nums) - 1; i ++ {
		j := i + 1
		for j < len(nums) {
			if nums[i] + nums[j] == target {
				return []int{i, j}
			}
			j++
		}
	}
	return []int{0, 0}
}
