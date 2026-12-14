package beautifulsubstring

import "strconv"

// CodingChallenge returns the length of the longest beautiful substring.
// A beautiful substring is nondecreasing alphabetically and contains all five
// English vowels at least once.
func CodingChallenge(str string) string {
	last := [5]int{-1, -1, -1, -1, -1}
	start := 0
	longest := 0
	length := len(str)

	for i := 0; i < length; i++ {
		char := str[i]
		// reinicia el inicio y el último índice de las vocales si encuentra un carácter que no sea una letra minúscula
		if char < 'a' || char > 'z' {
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

		earliestLast := last[0]
		for j := 1; j < len(last); j++ {
			if last[j] < earliestLast {
				earliestLast = last[j]
			}
		}

		if earliestLast >= start && i-start+1 > longest {
			longest = i - start + 1
		}
	}

	return strconv.Itoa(longest)
}
