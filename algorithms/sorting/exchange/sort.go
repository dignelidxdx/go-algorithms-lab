// Package exchange demonstrates a quadratic exchange sort with operation counts.
package exchange

// Step describes one comparison. Compared values are captured before a possible swap.
type Step struct {
	I, J        int
	Left, Right int
	Swapped     bool
}

// Stats counts the algorithm's comparisons and swaps.
type Stats struct {
	Comparisons int
	Swaps       int
}

// Sort orders values in place and optionally reports each comparison.
// The observer receives the original compared values and whether they were swapped.
func Sort(values []int, observe func(Step)) Stats {
	var stats Stats

	for i := 0; i < len(values); i++ {
		for j := i; j < len(values); j++ {
			left, right := values[i], values[j]
			stats.Comparisons++
			swapped := left > right
			if swapped {
				values[i], values[j] = values[j], values[i]
				stats.Swaps++
			}

			if observe != nil {
				observe(Step{I: i, J: j, Left: left, Right: right, Swapped: swapped})
			}
		}
	}

	return stats
}
