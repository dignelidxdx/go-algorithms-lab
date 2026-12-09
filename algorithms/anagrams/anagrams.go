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
	// sort.Slice calls this comparator with pairs of indexes while ordering runes.
	// The callback says whether rune i should appear before rune j.
	sort.Slice(runes, func(i, j int) bool { return runes[i] < runes[j] })
	return string(runes)
}

// FunWithAnagramsManual uses a nested-loop signature sort to make its O(k²)
// work visible while keeping the same result as FunWithAnagrams.
func FunWithAnagramsManual(words []string) []string {
	seen := make(map[string]struct{}, len(words))
	result := make([]string, 0, len(words))

	for _, word := range words {
		key := signatureManual(word)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, word)
	}

	sort.Strings(result)
	return result
}

// signatureManual sorts runes with visible loops instead of sort.Slice.
// For a word with k runes it performs k(k-1)/2 comparisons: O(k²) time and O(k)
// auxiliary space for the rune slice.
func signatureManual(word string) string {
	runes := []rune(word)

	for i := 0; i < len(runes); i++ {
		for j := i + 1; j < len(runes); j++ {
			if runes[i] > runes[j] {
				runes[i], runes[j] = runes[j], runes[i]
			}
		}
	}

	return string(runes)
}
