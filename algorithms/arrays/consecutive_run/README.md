# Exercise 6: Maximum Sum of a Consecutive Run

Given an array of integers, return the largest sum of a contiguous run in which every value is exactly one greater than the value before it. A run may contain a single value. Return `0` for an empty array.

Example:

```text
Input:  [-1, 1, 4, -2, 1, 2, 3, 2, -3, 3]
Output: 6
```

The run `[1, 2, 3]` is contiguous in the input, and each value is exactly one greater than its predecessor. Its sum is `6`. The run ends at `3` because the next value, `2`, does not continue the sequence.

Implement `MaxConsecutiveRunSum` in `exercise6.go`.

Consider how to keep a running sum, when to reset it, and how to preserve the largest sum found. Target complexity: `O(n)` time and `O(1)` auxiliary space.

Run the example from the repository root:

```sh
go run ./cmd/consecutive-run
```

In VS Code, select **Debug Consecutive Run** in Run and Debug and press F5.
