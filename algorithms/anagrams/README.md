# Fun With Anagrams

Given a list of words, keep the first word for each anagram group and return the retained words sorted lexicographically. This follows the intent of the supplied Java exercise.

The implementation builds a canonical signature by sorting each word's runes, stores signatures in a hash map, and sorts the retained words.

- Let `n` be the number of words and `k` their maximum rune length.
- Time: `O(n * k log k + n log n)`.
- Auxiliary space: `O(n * k)` for signatures and output.

Run the tests with `go test -v ./algorithms/anagrams` or debug `TestFunWithAnagrams` in your Go IDE. Run the benchmark with `go test -bench=. -benchmem ./algorithms/anagrams`.
