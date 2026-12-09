# Fun With Anagrams

Given a list of words, keep the first word for each anagram group and return the retained words sorted lexicographically. This follows the intent of the supplied Java exercise.

## Three exercise statements

1. **Canonical signature:** keep the first word from each anagram group by sorting its runes and tracking signatures in a map (`FunWithAnagrams`).
2. **Direct comparison:** for each word, compare it with words already kept and discard it if one is an anagram (`FunWithAnagrams2`). This is straightforward to trace but can take quadratic time in the number of words.
3. **Rune frequencies:** keep the first word for each character-frequency pattern (`FunWithAnagrams3`).

`FunWithAnagramsManual` is a second implementation of statement 1. It replaces `sort.Slice` with nested loops so you can study those operations in the debugger.

All implementations keep the first input word for each anagram group and return the retained words sorted lexicographically. The supplied Java versions 2 and 3 had logic issues: the adjacent comparison could keep duplicates or omit words, and iterating a `HashSet` did not preserve which spelling appeared first. The Go variants retain the intended behavior with deterministic results.

- Let `n` be the number of words and `k` their maximum rune length.
- Version 1 time: `O(n * k log k + n log n)`; auxiliary space: `O(n * k)`.
- Manual signature sorting: for a word of `k` runes it performs exactly `k(k-1)/2` comparisons, so it is `O(k²)` time and `O(k)` auxiliary space. The full `FunWithAnagramsManual` is `O(n * k² + n log n)` time and `O(n * k)` space.
- Version 2 time: `O(n² * k + n log n)`; auxiliary space: `O(n * k)`.
- Version 3 counts runes and sorts the distinct runes in each word; time is `O(n * (k + u log u) + n log n)`, where `u` is the maximum number of distinct runes in a word. Auxiliary space: `O(n * u)`.

## Your fourth exercise

Implement `FunWithAnagrams4` in `exercise4.go`. Keep the first spelling from each anagram group, then return the retained words in lexicographical order. The function is an unimplemented scaffold so you can solve it yourself.

The rule “without a library” here means **without a sorting helper**. `sort` is part of Go's standard library, not an external dependency. For this exercise, do not use `sort.Slice`, `sort.Strings`, or the existing solution helpers. You may use language features such as loops, slices, rune conversion, and maps. The function comment above the scaffold includes the input/output example and constraints.

Run the comparison program with `go run ./cmd/anagrams`; the fourth result will remain empty until you implement it. Select **Debug Anagrams Variants** in VS Code, set a breakpoint in `FunWithAnagrams4`, and press F5. For the manual signature approach, set a breakpoint in `signatureManual` to step through `i` and `j`.

Run package tests with `go test -v ./algorithms/anagrams` and benchmarks with `go test -bench=. -benchmem ./algorithms/anagrams` after you implement the exercise.
