package beautifulsubstring

import "strconv"

// CodingChallenge returns the length of the longest beautiful substring.
// A beautiful substring is nondecreasing alphabetically and contains all five
// English vowels at least once.
func CodingChallenge(str string) string {
	// Initialize an array to keep track of the last index of each vowel
	// Why last, start longest, length, and i?
	// Because we want to find the longest substring that meets the criteria of being beautiful.
	// We need to keep track of the last occurrence of each vowel to ensure that all vowels are
	// present in the substring. The start variable helps us determine where the current substring
	// begins, and longest keeps track of the maximum length found so far. }
	// The length variable is used to iterate through the string, and i is the current index in the loop.
	last := [5]int{-1, -1, -1, -1, -1}
	// start is the starting index of the current substring being evaluated.
	// substrings are evaluated from this index to the current index i.
	start := 0
	// longest keeps track of the length of the longest beautiful substring found so far.
	longest := 0
	// length is the total number of characters in the input string str.
	length := len(str)

	// Iterate through the string to find the longest beautiful substring,
	// each letter is checked to see if it is a vowel and if it is in nondecreasing order.
	for i := 0; i < length; i++ {
		char := str[i]
		// reinicia el inicio y el último índice de las vocales si encuentra un carácter que no sea una letra minúscula
		if char < 'a' || char > 'z' {
			// Reset start and last indices if a non-lowercase letter is found
			start = i + 1
			last = [5]int{-1, -1, -1, -1, -1}
			continue
		}

		// rompe cuando llega una vocal que es menor que la anterior, reiniciando el inicio y el último índice de las vocales
		if i > start && char < str[i-1] {
			start = i
			last = [5]int{-1, -1, -1, -1, -1}
		}

		// actualiza el último índice de la vocal correspondiente
		switch char {
		case 'a':
			last[0] = i
		case 'e':
			last[1] = i
		case 'i':
			last[2] = i
		case 'o':
			last[3] = i
		case 'u':
			last[4] = i
		}

		// Check if all vowels are present in the current substring
		//allVowelsPresent := true
		earliestLast := last[0]
		// Find the earliest last index among the vowels to ensure all are present
		// if -1 is found, it means that vowel is not present in the current substring
		for j := 1; j < len(last); j++ {
			if last[j] < earliestLast {
				earliestLast = last[j]
			}
		}

		// If all vowels are present, update the longest beautiful substring length
		// i-start+1 gives the length of the current substring from start to i
		// earliestLast >= start: ensures that all vowels are within the current substring
		if earliestLast >= start && i-start+1 > longest {
			// Update longest if the current substring is longer than the previous longest
			// example: if the current substring is "aeiou" and longest was 4, it will update to 5, i = 4, start = 0, longest = 5
			longest = i - start + 1
		}
	}

	return strconv.Itoa(longest)
}
