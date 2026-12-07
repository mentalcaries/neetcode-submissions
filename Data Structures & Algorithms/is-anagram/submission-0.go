func isAnagram(s string, t string) bool {
	if len(s) != len(t){
		return false
	}

	hash1 := map[rune]int{}
	hash2 := map[rune]int{}

	for _, char := range s {
		hash1[char] += 1
	}


	for _, char := range t {
		hash2[char] += 1
	}
	
	for k, _ := range hash1{
		if hash1[k] != hash2[k]{
			return false
		}
	}

	return true
}
