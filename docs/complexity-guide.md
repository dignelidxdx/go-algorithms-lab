# Complexity Guide

Big O describes how resource use grows as input size grows. State the input variable and distinguish runtime from auxiliary space.

| Complexity | Common description |
| --- | --- |
| `O(1)` | Constant |
| `O(log n)` | Logarithmic |
| `O(n)` | Linear |
| `O(n log n)` | Linearithmic |
| `O(n²)` | Quadratic |
| `O(2ⁿ)` | Exponential |

For each solution, explain the dominant operations and any assumptions, such as average-case hash lookup. For space, say whether the input itself is included. For recursive solutions, account for call-stack depth.

Big O is an asymptotic model, not a runtime measurement. Use Go benchmarks when comparing actual implementations, and keep inputs representative and comparable.
