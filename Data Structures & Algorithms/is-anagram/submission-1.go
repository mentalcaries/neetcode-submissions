func isAnagram(s string, t string) bool {
	if len(s) != len(t){
		return false
	}

	hash := map[rune]int{}

	for _, char := range s {
		hash[char] += 1
	}


	for _, char := range t {
		hash[char] -= 1
	}
	
	for _, v := range hash{
		if v != 0{
			return false
		}
	}
	return true
}
