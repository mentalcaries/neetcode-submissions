import "slices"

func sortString(str string) string {
	r := []rune(str)
	slices.Sort(r)
	return string(r)
}

func groupAnagrams(strs []string) [][]string {
	anagrams := map[string][]string{}
	for _ , str := range strs {
		sortedWord := sortString(str)
		if _, exists := anagrams[sortedWord]; exists {
			anagrams[sortedWord] = append(anagrams[sortedWord], str)
		} else {
			anagrams[sortedWord]= []string{str}
		}
	}
	sublists := [][]string{}
	for _, values := range anagrams {
		sublists = append(sublists, values)
	}

	return sublists
}
