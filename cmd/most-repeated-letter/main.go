package main

import (
	"fmt"

	mostrepeated "github.com/dignelidxdx/go-algorithms-lab/algorithms/strings/most_repeated_letter"
)

func main() {
	text := "Hola, mi nombre es Ariel, soy una sirena, vivo bajo el mar"
	fmt.Println("Input:", text)
	fmt.Println(mostrepeated.DescribeMostFrequentLetter(text))
	fmt.Println("")
}
