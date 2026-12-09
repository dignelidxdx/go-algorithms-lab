# Most Repeated Letter

## Exercise

Write a function that receives a string and returns a sentence describing the letter that appears most often and its count.

Example:

```text
Input:  Hola, mi nombre es Ariel, soy una sirena, vivo bajo el mar
Output: La letra que más se repite es la A con 6 repeticiones
```

The function is intentionally left incomplete in `most_repeated_letter.go` so you can solve it.

## Decisions to make

- Should uppercase and lowercase letters count as the same letter?
- Should spaces, punctuation, or digits be ignored?
- How should accented letters be handled?
- What should happen when two letters tie or the input has no letters?

Use `range` to iterate Unicode code points and consider `map[rune]int` for counts. These are Go language features, not external libraries. The target is one pass over the input: `O(k)` time, where `k` is its rune count. State the space cost in terms of the number of distinct letters counted.

Run the starter from the repository root with `go run ./cmd/most-repeated-letter`. In VS Code, choose **Debug Most Repeated Letter**, place a breakpoint in `DescribeMostFrequentLetter`, and press F5.
