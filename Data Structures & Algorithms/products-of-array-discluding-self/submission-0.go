func productExceptSelf(nums []int) []int {
	products := []int {}
	
	maxProduct := 1
	zeroCount := 0
	for _, num := range nums {
		if num != 0 {
			maxProduct *= num
		} else {
			zeroCount += 1
		}
	}

	for _, num := range nums {
		if zeroCount > 1 {
			products = append(products, 0)
		}
		if zeroCount == 1{
			if num == 0 {
				products = append(products, maxProduct)
			} else {
				products = append(products, 0)
			}
		} 
		if zeroCount == 0 {
			products = append(products, maxProduct/num)
		}
		
	}

	return products
}
