// race car
// race ?car
// racecar
// abb !a => abba

var nonAlphanumericRegex = regexp.MustCompile(`[^a-zA-Z0-9]+`)

func stripNonAlphanumeric(s string) string {
	return nonAlphanumericRegex.ReplaceAllString(s, "")
}


func isPalindrome(s string) bool {
	filtered := stripNonAlphanumeric(s)
	filtered = strings.ToLower(filtered)

	left := 0
	right := len(filtered) - 1

	for left < right {
		if filtered[left] != filtered[right] {
			return false
		}
		left++
		right--
	}
	return true
}
