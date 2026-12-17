package main

import (
	"fmt"

	"github.com/dignelidxdx/go-algorithms-lab/algorithms/arrays/consecutive_run"
)

func main() {
	numbers := []int{-1, 1, 4, -2, 1, 2, 3, 2, -3, 3}
	result := consecutiverun.MaxConsecutiveRunSum(numbers)

	fmt.Println("Números:", numbers)
	fmt.Println("Suma máxima de la secuencia consecutiva:", result)
}
