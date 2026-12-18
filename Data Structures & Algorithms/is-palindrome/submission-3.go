// race car
// race ?car
// racecar
// abb !a => abba

// var nonAlphanumericRegex = regexp.MustCompile(`[^a-zA-Z0-9]+`)

// func stripNonAlphanumeric(s string) string {
// 	return nonAlphanumericRegex.ReplaceAllString(s, "")
// }


// func isPalindrome(s string) bool {
// 	filtered := stripNonAlphanumeric(s)
// 	filtered = strings.ToLower(filtered)

// 	left := 0
// 	right := len(filtered) - 1

// 	for left < right {
// 		if filtered[left] != filtered[right] {
// 			return false
// 		}
// 		left++
// 		right--
// 	}
// 	return true
// }

func isPalindrome(s string) bool {
	left := 0
	right := len(s) - 1

	for left < right {
		for !unicode.IsLetter(rune(s[left])) && !unicode.IsDigit(rune(s[left])) && left < right{
			left++
		}
		for !unicode.IsLetter(rune(s[right])) && !unicode.IsDigit(rune(s[right])) && left < right{
			right--
		}
		if unicode.ToLower(rune(s[left])) != unicode.ToLower(rune(s[right])) {
			return false
		}
		left++
		right--
	}
	
	return true
}
