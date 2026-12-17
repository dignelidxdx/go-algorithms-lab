package consecutiverun

// MaxConsecutiveRunSum returns the largest sum of a contiguous run where
// each integer is exactly one greater than the previous integer.
// It returns 0 for an empty input.
func MaxConsecutiveRunSum(numbers []int) int {
	if len(numbers) == 0 {
		return 0
	}

	currentSum := numbers[0]
	maxSum := numbers[0]

	for i := 1; i < len(numbers); i++ {
		if numbers[i] == numbers[i-1]+1 {
			currentSum += numbers[i]
		} else {
			currentSum = numbers[i]
		}

		if currentSum > maxSum {
			maxSum = currentSum
		}
	}

	return maxSum
}
