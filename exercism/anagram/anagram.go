package anagram

import "strings"

func isSameStr(str string, other string) bool {
	return str == other
}

func isSameSize(str string, other string) bool {
	return (len(str) == len(other))
}

func isAnagram(str string, other string) bool {

	lowerStr := strings.ToLower(str)
	lowerOther := strings.ToLower(other)

	if !isSameStr(lowerStr, lowerOther) && isSameSize(lowerStr, lowerOther) {

		m := make(map[rune]int)

		for _, r := range lowerStr {
			m[r] += 1
		}

		for _, r := range lowerOther {
			m[r] -= 1

			if m[r] < 0 {
				return false
			}
		}

		return true

	}

	return false
}

func Detect(subject string, candidates []string) []string {
	var result []string = make([]string, 0)

	for _, cand := range candidates {
		if isAnagram(subject, cand) {
			result = append(result, cand)
		}
	}

	return result
}
