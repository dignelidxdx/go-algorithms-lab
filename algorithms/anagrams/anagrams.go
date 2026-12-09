// Package anagrams contains exercises about grouping and filtering anagrams.
package anagrams

import "sort"

// FunWithAnagrams keeps the first word for each anagram group and returns the
// retained words in lexicographical order. It does not modify words.
func FunWithAnagrams(words []string) []string {
	seen := make(map[string]struct{}, len(words))
	result := make([]string, 0, len(words))

	for _, word := range words {
		key := signature(word)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, word)
	}

	sort.Strings(result)
	return result
}

func signature(word string) string {
	runes := []rune(word)
	sort.Slice(runes, func(i, j int) bool { return runes[i] < runes[j] })
	return string(runes)
}
