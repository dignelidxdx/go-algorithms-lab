package main

import (
	"fmt"

	beautifulsubstring "github.com/dignelidxdx/go-algorithms-lab/algorithms/strings/beautiful_substring"
)

func main() {
	input := "12aeieoubcdeiaaioaaaeiiioouuu"
	fmt.Println("Input:", input)
	fmt.Println("Output:", beautifulsubstring.CodingChallenge(input))
}
