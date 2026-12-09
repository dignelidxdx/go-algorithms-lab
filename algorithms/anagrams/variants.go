package anagrams

import (
	"sort"
	"strconv"
)

// FunWithAnagrams2 removes anagrams by comparing each word with the words
// already retained. It favors a direct comparison over canonical map keys.
func FunWithAnagrams2(words []string) []string {
	result := make([]string, 0, len(words))
	for _, word := range words {
		duplicate := false
		for _, retained := range result {
			if areAnagrams(retained, word) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			result = append(result, word)
		}
	}

	sort.Strings(result)
	return result
}

// FunWithAnagrams3 deduplicates words using a signature made from rune counts.
func FunWithAnagrams3(words []string) []string {
	seen := make(map[string]struct{}, len(words))
	result := make([]string, 0, len(words))
	for _, word := range words {
		key := frequencySignature(word)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, word)
	}

	sort.Strings(result)
	return result
}

func areAnagrams(left, right string) bool {
	leftRunes, rightRunes := []rune(left), []rune(right)
	if len(leftRunes) != len(rightRunes) {
		return false
	}

	counts := make(map[rune]int, len(leftRunes))
	for _, char := range leftRunes {
		counts[char]++
	}
	for _, char := range rightRunes {
		counts[char]--
		if counts[char] < 0 {
			return false
		}
	}
	return true
}

func frequencySignature(word string) string {
	counts := make(map[rune]int)
	for _, char := range word {
		counts[char]++
	}
	chars := make([]int, 0, len(counts))
	for char := range counts {
		chars = append(chars, int(char))
	}
	sort.Ints(chars)

	key := make([]byte, 0, len(word)*2)
	for _, char := range chars {
		key = strconv.AppendInt(key, int64(char), 10)
		key = append(key, ':')
		key = strconv.AppendInt(key, int64(counts[rune(char)]), 10)
		key = append(key, ';')
	}
	return string(key)
}
