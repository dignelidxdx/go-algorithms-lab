# Go Algorithms Lab

Hands-on Go lab for learning algorithms, Big O, and data structures through progressive exercises, tests, and benchmarks.

## Learning path

1. Go fundamentals and problem-solving patterns
2. Time and space complexity
3. Core data structures
4. Searching, sorting, recursion, and graph algorithms
5. Backtracking, greedy algorithms, and dynamic programming
6. Practice problems by difficulty

See [the learning path](docs/learning-path.md) and [the complexity guide](docs/complexity-guide.md).
The first algorithm exercises are in [Anagrams](algorithms/anagrams/README.md).
Try the [Most Repeated Letter exercise](algorithms/strings/most_repeated_letter/README.md) next.

## Application scaffold

The `internal/` package contains a small example of dependency injection and
inversion of control. `cmd/server` is the composition root: it constructs the
repository, injects it into the service, injects the service into the HTTP
controller, and passes the controller to the router. Gin is used only at the
HTTP adapter boundary; algorithms exercises remain independent of it.

```text
cmd/server/       Application entry point and dependency wiring
internal/
  controller/     HTTP handlers, independent of route registration
  router/         Gin engine and route registration
  service/        Application behavior and repository port
  repository/     In-memory adapter
algorithms/       Standalone algorithm exercises and tests
```

## Requirements

- Go 1.22 or newer

## Run

```sh
go run ./cmd/server
```

The server listens on `:8000`. Try `GET http://localhost:8000/health` and
`GET http://localhost:8000/hello?name=Go`.

In VS Code, open **Run and Debug** to choose **Debug server**, **Debug Anagrams
tests**, **Debug Anagrams Variants**, or **Debug Exchange Sort**. Run and compare
the three anagram implementations with `go run ./cmd/anagrams`. To run the
sorting trace, use `go run ./cmd/exchange-sort`; see its [exercise guide](algorithms/sorting/exchange/README.md).

The dependency injection and inversion of control are visible in
`cmd/server/main.go`: it creates the concrete memory repository and passes it
to the service constructor. The service receives its `GreetingRepository`
interface; the service is then passed to the controller constructor, and that
controller is passed to `router.New`. Each layer depends on the smaller
interface it consumes, while `main` owns the concrete wiring.

## Test and benchmark

```sh
go test ./...
go test -bench=. ./...
```

Exercises should include focused tests and document expected time and space
complexity. Add benchmarks when comparing implementations or data sizes can
answer a useful question; benchmarks complement complexity analysis, they do
not replace it.

## Repository structure

```text
fundamentals/
complexity/
data-structures/
  arrays/ linked-lists/ stacks/ queues/ hash-tables/ trees/ heaps/ graphs/
algorithms/
  anagrams/ searching/ sorting/ recursion/ backtracking/ greedy/ dynamic-programming/
cmd/
  server/ exchange-sort/
problems/
  easy/ medium/ hard/
docs/
  learning-path.md complexity-guide.md
cmd/server/
internal/
```

Each practice can include a short `README.md`, an implementation, table-driven
tests, and an optional benchmark file. Write down the problem, edge cases,
approach, and time/space complexity before or alongside the solution.

The fifth practice problem is [Beautiful Substring](algorithms/strings/beautiful_substring/README.md).

The sixth algorithm exercise is [Maximum Sum of a Consecutive Run](algorithms/arrays/consecutive_run/README.md).
