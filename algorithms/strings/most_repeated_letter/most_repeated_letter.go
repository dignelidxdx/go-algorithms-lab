// Package mostrepeated contains the "most repeated letter" practice exercise.
package mostrepeated

import (
	"fmt"
	"strconv"
	"unicode"
)

// DescribeMostFrequentLetter returns a Spanish description of the most
// frequent letter in text.
//
// Example:
//
//	input:  "Hola, mi nombre es Ariel, soy una sirena, vivo bajo el mar"
//	output: "La letra que más se repite es la A con 6 repeticiones"
//
// Hints:
//   - Decide how to handle uppercase/lowercase, spaces, punctuation, accents,
//     and ties; document your choices.
//   - A Go string is UTF-8. Consider ranging over it if counting characters.
//   - You may use a map[rune]int to store counts.
//   - Try for O(k) time, where k is the number of characters, and state the
//     auxiliary-space complexity in your exercise notes.
func DescribeMostFrequentLetter(text string) string {
	// TODO: count the letters and build the requested description.
	var quedateConElMayorLetra string
	countLetter := map[rune]int{} // Initialize a map to count occurrences of each letter
	maxCount := 0
	for _, char := range text {
		fmt.Printf("carácter: %c | valor Unicode: %U | tipo: %T\n", char, char, char)
		char = unicode.ToUpper(char)    // Convert to uppercase for case-insensitive counting
		if char >= 'A' && char <= 'Z' { // Check if the character is a letter
			countLetter[char]++
			if countLetter[char] > maxCount {
				maxCount = countLetter[char]
				quedateConElMayorLetra = string(char)
			}

			// Count the occurrences of each letter
			// You can use a map[rune]int to store counts
			// Update quedateConElMayorLetra if this letter has the highest count so far
		}
	}

	// Build and return the description string based on quedateConElMayorLetra and its count
	return "La letra que más se repite es la '" + quedateConElMayorLetra + "' con " + strconv.Itoa(countLetter[rune(quedateConElMayorLetra[0])]) + " repeticiones"
	// Replace X with the actual count of the most frequent letter.
	// If there are no letters, you may return an appropriate message.
	// For example: "No hay letras en el texto."
	// Note: You may also want to handle ties and other edge cases as per your design.

}
