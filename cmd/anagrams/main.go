package main

import (
	"fmt"

	"github.com/dignelidxdx/go-algorithms-lab/algorithms/anagrams"
)

func main() {
	words := []string{"4", "code", "doce", "ecod", "framer", "frame"}
	fmt.Println("Versión 1 (firma con sort.Slice):", anagrams.FunWithAnagrams(words))
	manualResult := anagrams.FunWithAnagramsManual(words)
	fmt.Println("Versión 1 manual (misma firma con loops):", manualResult)
	fmt.Println("Versión 2 (comparación directa):", anagrams.FunWithAnagrams2(words))
	fmt.Println("Versión 3 (frecuencia de runas):", anagrams.FunWithAnagrams3(words))
	fmt.Println("Versión 4 (firma y salida ordenadas manualmente):", anagrams.FunWithAnagrams4(words))
	fmt.Println("Versión 4 optimizada (sort.Slice y sort.Strings):", anagrams.FunWithAnagrams4UsingSort(words))
}
