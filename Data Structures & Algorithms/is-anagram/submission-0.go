func isAnagram(s string, t string) bool {
	set := map[rune]int{}

	for _, char := range s {
		set[char]++
	}

	for _, char := range t {
		set[char]--
	}

	for _, count := range set {
		if count != 0 {
			return false
		}
	}

	return true;

}
