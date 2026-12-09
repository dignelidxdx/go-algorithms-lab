# Exchange Sort and `O(n²)`

This exercise keeps the supplied nested-loop approach and adds counters for comparisons and swaps. It compares `values[i]` with `values[j]`, swapping when the left value is larger. The optional observer makes each step visible while debugging.

For an input of length `n`, the loops perform exactly `n(n+1)/2` comparisons because the inner loop starts at `j = i` and includes self-comparisons. This grows as `O(n²)`. The algorithm sorts in place and uses `O(1)` auxiliary space, excluding any work done by the optional observer.

This is an exchange-sort variant: it can swap several times during one outer-loop iteration. A conventional selection sort first finds the minimum and makes at most one swap per outer iteration.

Run the trace program from the repository root:

```sh
go run ./cmd/exchange-sort
```

In VS Code, open **Run and Debug** and select **Debug Exchange Sort**. Set a breakpoint in `Sort` to inspect `i`, `j`, the compared values, the counters, and the slice after each step. Running with the observer prints every comparison and affects wall-clock time, so use the counters—not trace duration—to study the algorithm's operation growth.
