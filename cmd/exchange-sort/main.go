package main

import (
	"fmt"

	"github.com/dignelidxdx/go-algorithms-lab/algorithms/sorting/exchange"
)

func main() {
	numbers := []int{8, 3, 6, 1, 4}

	stats := exchange.Sort(numbers, func(step exchange.Step) {
		fmt.Printf(
			"i=%d, j=%d | comparo %d con %d | arreglo: %v\n",
			step.I, step.J, step.Left, step.Right, numbers,
		)
	})

	fmt.Println("Resultado:", numbers)
	fmt.Println("Comparaciones:", stats.Comparisons)
	fmt.Println("Intercambios:", stats.Swaps)
}
