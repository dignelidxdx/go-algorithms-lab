package anagrams

import "sort"

// FunWithAnagrams4 keeps the first word from each anagram group, then returns
// those words in lexicographical order. It builds signatures and orders the
// result manually, without importing package sort.
//
// Example:
//
//	input:  []string{"code", "doce", "ecod", "framer", "frame"}
//	output: []string{"code", "frame", "framer"}
//
// Time: O(n*k² + n²*k), where n is the word count and k is the maximum rune
// count in a word. Auxiliary space: O(n*k) for signatures and retained words.
func FunWithAnagrams4(words []string) []string {
	results := make([]string, 0, len(words))
	seenSignatures := make(map[string]struct{}, len(words))

	for _, word := range words {
		letters := []rune(word)

		// Build a canonical signature by manually ordering this word's runes.
		for i := 0; i < len(letters); i++ {
			for j := i + 1; j < len(letters); j++ {
				if letters[i] > letters[j] {
					letters[i], letters[j] = letters[j], letters[i]
				}
			}
		}

		signature := string(letters)
		if _, alreadySeen := seenSignatures[signature]; alreadySeen {
			continue
		}
		seenSignatures[signature] = struct{}{}
		results = append(results, word)
	}

	// Manually order the retained words lexicographically.
	for i := 0; i < len(results); i++ {
		for j := i + 1; j < len(results); j++ {
			if results[i] > results[j] {
				results[i], results[j] = results[j], results[i]
			}
		}
	}
	return results
}

// FunWithAnagrams4UsingSort solves the same task with Go's standard sorting
// helpers. Sorting each word's runes takes O(k log k); sorting r retained words
// takes O(r log r). Auxiliary space is O(n*k) for signatures and results.
func FunWithAnagrams4UsingSort(words []string) []string {
	results := make([]string, 0, len(words))
	seenSignatures := make(map[string]struct{}, len(words))

	for _, word := range words {
		letters := []rune(word)
		sort.Slice(letters, func(i, j int) bool {
			return letters[i] < letters[j]
		})

		signature := string(letters)
		if _, alreadySeen := seenSignatures[signature]; alreadySeen {
			continue
		}
		seenSignatures[signature] = struct{}{}
		results = append(results, word)
	}

	sort.Strings(results)
	return results
}
