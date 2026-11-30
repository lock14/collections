# Contributing to collections

This guide defines the architecture principles, package layout, local development workflow, and verification checks for
`github.com/lock14/collections`.

## Repository design principles

Every package in this repository follows consistent design invariants:

- **Generics and type safety**: Use Go 1.23+ generics (`any`, `comparable`, `cmp.Ordered`, and custom constraints).
  Avoid `interface{}` or `any` boxing and runtime type assertions. Sorted collections provide `New` with
  `WithComparator` for custom ordering and `NewOrdered` for `cmp.Ordered` types.
- **Interface compliance**: Implement the generic collection interfaces in `collections.go` and `fmt.Stringer` where
  applicable. Declare compile-time interface assertions on every concrete struct:

  ```go
  var (
  	_ collections.MutableSet[int] = (*HashSet[int])(nil)
  	_ fmt.Stringer                = (*HashSet[int])(nil)
  )
  ```

- **Standard iteration**: Expose Go 1.23+ range-over-function iterators using `iter.Seq[T]` (such as `All()`) or
  `iter.Seq2[K, V]` (such as `All()`, `Keys()`, and `Values()`). Stop immediately when `yield` returns `false` without
  leaking resources, and minimize iterator allocations in loops.
- **Non-concurrent by design**: Implementations are single-threaded by contract, matching Go's built-in slice and map
  philosophy. Never add internal mutexes or sync primitives to collection structs. Callers manage synchronization.
- **Zero-allocation reads**: Read operations such as `Get`, `Contains`, `Peek`, `Size`, and `Empty` must avoid heap
  allocations (`0 B/op` and `0 allocs/op` in benchmarks).
- **Predictable memory and growth**: Keep growth policies amortized O(1), such as geometric resizing, and expose explicit
  capacity configuration through `Option` and `WithCapacity`.
- **String representations**: Match Go's built-in `fmt.Stringer` output formats. Format `Collection[T]` as `[e1 e2 e3]`
  (`[]` when empty), `Map[K, V]` as `map[k1:v1 k2:v2]` (`map[]` when empty), and graphs as `graph[...]` or
  `digraph[...]`.
- **Panic and error alignment**: Follow Go built-in panic semantics across all operations:
  - **Slice-like indexing** (`Get` and `Set`): Panic with a clear index error when `idx < 0` or `idx >= size`.
  - **Positional access and extraction** (such as `Remove`, `First`, `Last`, `Peek`, `Pop`, or `PollFirst`): Panic with
    a clear error on an empty collection.
  - **Invalid options** (`WithCapacity`, `WithMaxElements`, and `WithDegree`): Panic in `New` on negative capacity,
    non-positive `maxElements`, or degree less than 2.
  - **Targeted deletions and lookups** (`RemoveElement`, `Map.Remove`, and `Map.Get`): Treat deletion of an absent
    element or key as a silent no-op matching `delete(m, k)`. Return `(V, bool)` using the comma-OK idiom for lookups
    without panicking on missing keys.

## Package architecture and file structure

The root `collections.go` file defines the shared generic interfaces. Fifteen top-level subpackages provide concrete
implementations across maps, sets, sequences, graphs, and tries. See [README.md](README.md#package-reference) for the
complete package table.

Single-collection packages (such as `hashset`, `hashmap`, `arraydeque`, and `treeset`) contain five files:

1. `<pkg>.go`: Primary implementation with type declarations, compile-time assertions, options, constructors, and
   exported or unexported methods.
2. `<pkg>_test.go`: Table-driven unit tests verifying correctness, edge cases, and bounds checks (`package <pkg>`).
3. `prop_test.go`: White-box property-based and stateful model tests using `pgregory.net/rapid` and
   `internal/proptest` (`package <pkg>`).
4. `bench_test.go`: Black-box performance benchmarks measuring throughput and zero-allocation invariants against the
   public API (`package <pkg>_test`).
5. `example_test.go`: Runnable consumer examples with `// Output:` or `// Unordered output:` comments
   (`package <pkg>_test`).

Multi-file packages (`treemap` with `btree.go` and `trie` with `string.go` and `slice.go`) keep entry points,
interfaces, and constructors in `<pkg>.go`, use symmetric variant filenames (`string_test.go` and `slice_test.go`), and
share a single `prop_test.go`. Shared property-testing contract suites live in `internal/proptest` and are imported only
by `*_test.go` files so all public packages keep zero external runtime dependencies.

## Development setup and workflow

Install the prerequisites before running local checks:

- Go 1.23 or later
- Git
- Optional linters and analysis tools: `golangci-lint`, `revive`, `staticcheck`, `govulncheck`, and `benchdiff`

### Clone and test

Clone the repository and run the unit test and benchmark suites:

```bash
# Clone the repository
git clone https://github.com/lock14/collections.git
cd collections

# Verify dependencies
go mod verify

# Run all unit tests with race detection
go test -race ./...

# Run all benchmarks
go test -bench=. -benchmem ./...
```

### Table-driven testing

Write unit tests using the table-driven pattern:

- Define a `cases` slice of structs containing a `name string` field.
- Iterate with `for _, tc := range cases`.
- Rebind `tc := tc` and call `t.Run(tc.name, func(t *testing.T) { ... })`.
- Call `t.Parallel()` where appropriate using independent collection instances.

### Property-based testing

Write property-based and stateful model tests in `prop_test.go` (`package <pkg>`) using `pgregory.net/rapid` and the
shared suites in `internal/proptest`:

- Reuse the matching `internal/proptest` contract suite (`MutableList`, `MutableDeque`, `MutableSet`,
  `MutableNavigableMap`, and peers) and attach a `CheckInternal` callback to verify private structural invariants after
  every mutation.
- Name each property with `proptest.Check(t, "<Area>/<Law>", ...)` so `go test -v` prints a readable specification.
- Keep `pgregory.net/rapid` and `internal/proptest` strictly inside `*_test.go` files.
- Run extended stress checks locally or replay a counterexample seed reported by the nightly workflow:

```bash
# Run extended checks and deeper state-machine trajectories on a package
go test -race -shuffle=on -count=1 -run '_Properties' ./treemap -rapid.checks=50000 -rapid.steps=100 -rapid.shrinktime=2m

# Replay a specific failing seed or failfile on a single package
go test -race -run 'TestTreeMap_Properties' ./treemap -rapid.seed=123456789
```

### Benchmarking and performance regression verification

Follow these rules when adding or modifying benchmarks:

- Place black-box benchmarks in `bench_test.go` (`package <pkg>_test`) named `func Benchmark<Type>_<Method>(b *testing.B)`.
- Call `b.ReportAllocs()` in every benchmark function.
- Isolate setup code with `b.ResetTimer()`.
- Verify that read-path benchmarks report `0 B/op` and `0 allocs/op`.
- Compare local performance against `main` with `benchdiff`:

```bash
go install filippo.io/mostly-harmless/benchdiff@latest
benchdiff -base-ref origin/main -- -run '^$' -bench . -benchmem -count=6 ./...
```

- Verify deterministic operation and allocation bounds, or run multi-scale empirical Big-O curve fits across all
  packages:

```bash
# Run deterministic comparator, active-word, and allocation ceiling checks
go test -race -v -run 'Test.*_Complexity$' ./...

# Run multi-scale empirical Big-O curve fitting (without -race)
RUN_EMPIRICAL_COMPLEXITY=1 go test -v -count=1 -run 'Test.*_EmpiricalComplexity$' ./...
```

### Runnable examples

Write consumer examples in `example_test.go` (`package <pkg>_test`) following these guidelines:

- Demonstrate clean, idiomatic usage such as standard constructors and direct `for ... range` iteration over `iter.Seq`
  or `iter.Seq2`.
- End deterministic examples with `// Output:` and unordered collections (`hashmap`, `hashset`, `graph`, `labeledgraph`,
  and `trie` slice variants) with Go's `// Unordered output:` rather than collecting and sorting slices.
- Keep helper structs local to each `Example*` function body so `pkg.go.dev` renders self-contained snippets.

## Verification checklist

Run every verification command locally and confirm zero errors or warnings before opening a pull request:

```bash
# 1. Format code
gofmt -s -w .

# 2. Verify module hygiene
go mod tidy
git diff --exit-code go.mod go.sum

# 3. Run static analysis
go vet ./...
revive -config revive.toml -formatter friendly ./...
staticcheck ./...
golangci-lint run ./...

# 4. Scan for vulnerabilities
govulncheck ./...

# 5. Run unit tests with race detection
go test -race ./...
```

## Pull request guidelines

Follow these steps when preparing a pull request:

1. **Branch naming**: Use descriptive branch names such as `feat/new-collection`, `fix/bounds-check`, or
   `perf/hash-distribution`.
2. **Commit messages**: Write concise Conventional Commit subjects such as `feat: add LinkedHashSet` or
   `fix: correct deque wrap-around index`.
3. **Pull request description**: Complete the [pull request template](.github/PULL_REQUEST_TEMPLATE.md) with a clear
   summary, architecture checks, and verification results.
4. **Documentation sync**: Update Go doc comments, `README.md`, `CONTRIBUTING.md`, `AGENTS.md`, and `llms.txt` in the
   same pull request whenever APIs or behaviors change.
