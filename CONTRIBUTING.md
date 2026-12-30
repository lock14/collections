# Contributing to collections

This guide defines the architecture principles, package layout, local development workflow, and verification checks for
`github.com/lock14/collections`.

## Repository design principles

Every package in this repository follows consistent design invariants:

- **Generics and type safety**: Use Go 1.23+ generics (`any`, `comparable`, `cmp.Ordered`, and custom constraints).
  Avoid `interface{}` or `any` boxing and runtime type assertions. Sorted collections and heaps provide `New` for
  `cmp.Ordered` types and `NewFunc` for custom comparators, with non-generic `Option` types.
- **Interface compliance**: Implement the nine flat collection interfaces in `collections.go` and `fmt.Stringer` where
  applicable. Declare compile-time interface assertions on every concrete struct:

  ```go
  var (
  	_ collections.Set[int] = (*HashSet[int])(nil)
  	_ fmt.Stringer         = (*HashSet[int])(nil)
  )
  ```

- **Standard iteration**: Expose Go 1.23+ range-over-function iterators using `iter.Seq[T]` (such as `All()`) or
  `iter.Seq2[K, V]` (such as `All()`, `Keys()`, and `Values()`). Stop immediately when `yield` returns `false` without
  leaking resources, and support safe `AddAll` and `SetAll` self-iteration (`c.AddAll(c.All())`, `m.SetAll(m.All())`,
  and `Backward()`) without `defer` allocations inside iterator closures.
- **Non-concurrent by design**: Implementations are single-threaded by contract, matching Go's built-in slice and map
  philosophy. Never add internal mutexes or sync primitives to collection structs. Callers manage synchronization.
- **Zero-allocation reads**: Read operations such as `Get`, `Has`, `Peek`, and `Len` must avoid heap allocations
  (`0 B/op` and `0 allocs/op` in benchmarks).
- **Predictable memory and growth**: Keep growth policies amortized O(1), such as geometric resizing, and expose
  capacity configuration through non-generic `Option` and `WithCapacity`. Scope `Clear` and word scans to active
  elements rather than unused capacity.
- **General-purpose trade-offs**: Prioritize broad real-world performance and safe memory lifecycle over narrow
  microbenchmark wins. Avoid extra internal complexity, default-only fast paths, or arenas that retain peak memory
  indefinitely unless `internal/workload` demonstrates clear net gains without regressing spiky or small-instance use.
- **String representations**: Match Go's built-in `fmt.Stringer` output formats. Format sets and sequences as
  `[e1 e2 e3]` (`[]` when empty), maps as `map[k1:v1 k2:v2]` (`map[]` when empty), and graphs as `graph[...]` or
  `digraph[...]`.
- **Zero-value and panic alignment**: Follow idiomatic Go semantics across all operations:
  - **Slice-like indexing** (`Get`, `Set`, `Insert`, and `RemoveAt`): Panic with a clear index error when out of bounds
    (`0..size` for `Insert`, and `0..size-1` otherwise).
  - **Empty extraction and peeks** (`Pop`, `Peek`, `PopFront`, `PopBack`, `PeekFront`, `PeekBack`, `First`, `Last`,
    `PopFirst`, and `PopLast`): Return `(zero, false)` or `(zero, zero, false)` via comma-OK instead of panicking.
  - **Zero-value safety**: Non-comparator types are usable at their zero value. Comparator-backed types (`treemap`,
    `treeset`, and `heap`) treat zero-value reads as empty and panic clearly on mutation.
  - **Invalid options** (`WithCapacity`, `WithMaxElements`, `WithDegree`, and `NewFunc(nil)`): Panic in constructors on
    negative capacity, non-positive `maxElements`, degree less than 2, or nil comparator or option.
  - **Targeted deletions and lookups** (`Delete`, `DeleteVertex`, `DeleteEdge`, `Map.Get`, and `SetLabel`): Treat
    deletion of an absent item as a silent no-op matching `delete(m, k)`. Return `(V, bool)` or `bool` for lookups and
    label updates without panicking when absent.

## Package architecture and file structure

The root `collections.go` file defines the shared generic interfaces. Fifteen top-level subpackages provide concrete
implementations across maps, sets, sequences, graphs, and tries. See [README.md](README.md#package-reference) for the
complete package table.

Single-collection packages (such as `hashset`, `hashmap`, `arraydeque`, and `treeset`) contain five files:

1. `<pkg>.go`: Primary implementation with type declarations, compile-time assertions, options, constructors, and
   exported or unexported methods.
2. `<pkg>_test.go`: Table-driven unit tests verifying correctness, edge cases, and bounds checks (`package <pkg>`).
3. `prop_test.go`: White-box property-based, stateful model, and complexity tests using `pgregory.net/rapid` and
   `internal/proptest` (`package <pkg>`).
4. `bench_test.go`: Black-box performance benchmarks measuring throughput and zero-allocation invariants against the
   public API (`package <pkg>_test`).
5. `example_test.go`: Runnable consumer examples with `// Output:` or `// Unordered output:` comments
   (`package <pkg>_test`).

Multi-file packages (`treemap` with `btree.go`, `trie` with `string.go` and `slice.go`, and `graph` and `labeledgraph`
with `undirected.go` and `directed.go`) keep entry points, options, and shared types in `<pkg>.go`, use symmetric
variant test filenames, and share a single `prop_test.go`. Only `*_test.go` files import `internal/proptest` and
`pgregory.net/rapid` so all public packages keep zero external runtime dependencies.

## Development setup and workflow

Install the prerequisites before running local checks:

- Go 1.23 or later
- Git
- Optional linters and benchmark tools: `golangci-lint`, `revive`, `staticcheck`, `govulncheck`, `benchstat`, and
  `benchdiff`

### Clone and test

Clone the repository and run the unit test and benchmark suites:

```bash
# Clone the repository
git clone https://github.com/lock14/collections.git
cd collections

# Verify dependencies
go mod verify

# Run all unit, property, and deterministic complexity tests with race detection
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

### Property-based and complexity testing

Write property-based, stateful model, and complexity tests in `prop_test.go` (`package <pkg>`) using
`pgregory.net/rapid` and `internal/proptest`:

- Reuse the matching `internal/proptest` contract suite (`List`, `Deque`, `Queue`, `Set`, `SequencedSet`, `SortedSet`,
  `Map`, `SequencedMap`, and `SortedMap`) and attach a `CheckInternal` callback to verify private structural invariants
  after every mutation.
- Name each property with `proptest.Check(t, "<Area>/<Law>", ...)` so `go test -v` prints a readable specification, and
  keep `pgregory.net/rapid` and `internal/proptest` strictly inside `*_test.go` files.
- Pass `-rapid.checks`, `-rapid.steps`, and `-rapid.shrinktime` to run extended stress checks locally, or pass
  `-rapid.seed` to replay a counterexample reported by the nightly workflow:

```bash
# Run extended checks and deeper state-machine trajectories on a package
go test -race -shuffle=on -count=1 -run '_Properties' ./treemap \
  -rapid.checks=50000 -rapid.steps=100 -rapid.shrinktime=2m

# Replay a specific failing seed on a single package
go test -race -run 'TestTreeMap_Properties' ./treemap -rapid.seed=123456789
```

### Benchmarking and performance regression verification

Follow these rules when adding or modifying benchmarks:

- Place black-box benchmarks in `bench_test.go` (`package <pkg>_test`) using the `Benchmark<Type>_<Method>` naming
  convention.
- Call `b.ReportAllocs()` in every benchmark function, isolate setup with `b.ResetTimer()`, and batch `b.StopTimer()`
  and `b.StartTimer()` outside fast inner loops.
- Verify that read-path benchmarks report `0 B/op` and `0 allocs/op`, and compare local throughput against `main` with
  `benchstat` and `benchdiff`:

```bash
go install golang.org/x/perf/cmd/benchstat@latest
go install filippo.io/mostly-harmless/benchdiff@latest
benchdiff -base-ref origin/main -- -run '^$' -bench . -benchmem -count=6 ./...
```

- Run deterministic operation and allocation ceiling checks (`Test*_Complexity`) or enable `RUN_EMPIRICAL_COMPLEXITY=1`
  to fit multi-scale Big-O curves (`Test*_EmpiricalComplexity`):

```bash
# Run deterministic comparator, active-word, and allocation ceiling checks
go test -race -v -run 'Test.*_Complexity$' ./...

# Run multi-scale empirical Big-O curve fitting (without -race)
RUN_EMPIRICAL_COMPLEXITY=1 go test -v -count=1 -run 'Test.*_EmpiricalComplexity$' ./...
```

- Evaluate engine optimizations with `internal/workload`, which simulates realistic scale, payloads, and Zipfian
  traffic alongside memory-lifecycle assertions (spike-and-drain retention, pointer reclamation, small-instance size,
  and GC scan time). Benchmarks report custom `live-B`, `retained-B`, and `gc-us` metrics via `b.ReportMetric` so
  `benchdiff` and `benchstat` flag memory or GC regressions next to latency:

```bash
# Run memory-lifecycle and GC tests
go test -race -v ./internal/workload

# Compare macro-workload throughput, memory, and GC metrics against origin/main
benchdiff -base-ref origin/main -- -run '^$' -bench . -benchmem -count=3 -benchtime=200ms ./internal/workload
```

### Runnable examples

Write consumer examples in `example_test.go` (`package <pkg>_test`) following these guidelines:

- Demonstrate clean, idiomatic usage such as standard constructors and direct `for ... range` iteration over `iter.Seq`
  or `iter.Seq2`.
- End deterministic examples with `// Output:` and unordered collections (`hashmap`, `hashset`, `graph`, `labeledgraph`,
  and `trie` slice variants) with Go's `// Unordered output:` rather than collecting and sorting slices.
- Keep helper structs local to each `Example*` function body so `pkg.go.dev` renders self-contained snippets.

## Verification checklist and reference

Run every verification command locally and confirm zero errors or warnings before opening a pull request:

```bash
gofmt -s -w .
go mod tidy && git diff --exit-code go.mod go.sum
go vet ./...
revive -config revive.toml -formatter friendly ./...
staticcheck ./...
golangci-lint run ./...
govulncheck ./...
go test -race ./...
```

| Command, flag, or variable | Surface or scope | Behavior |
| :--- | :--- | :--- |
| `gofmt -s -w .` | All `*.go` files | Formats and simplifies Go source files |
| `go mod tidy` | `go.mod`, `go.sum` | Prunes unused module entries and verifies dependency sums |
| `go test -race ./...` | Unit, property, and complexity suites | Runs deterministic tests and 100-check `rapid` properties under the race detector |
| `-rapid.checks=<n>` | `Test*_Properties` | Overrides the number of generated `rapid` trials per property (default `100`) |
| `-rapid.steps=<n>` | `Test*_Properties` | Sets the average number of `t.Repeat` state-machine transitions (default `30`) |
| `-rapid.shrinktime=<d>` | `Test*_Properties` | Caps time spent minimizing a failing counterexample (default `30s`) |
| `-rapid.seed=<uint>` | `Test*_Properties` | Replays a specific deterministic pseudorandom seed |
| `RUN_EMPIRICAL_COMPLEXITY=1` | `Test*_EmpiricalComplexity` | Enables multi-scale Big-O curve-fitting tests across `N = 256..65536` |
| `go test -race -v ./internal/workload` | `internal/workload` | Runs memory-lifecycle, pointer-reclamation, and GC scan tests |
| `benchdiff -base-ref origin/main` | `bench_test.go`, `internal/workload` | Compares latency, allocations, and custom memory metrics against `origin/main` |
| `revive`, `staticcheck`, `go vet` | All packages | Enforces exported doc comments, naming conventions, and static correctness |
| `golangci-lint run ./...` | All packages | Runs the unified `.golangci.yml` v2 linter and `gofmt -s` suite |
| `gorelease` | Module API surface | Compares exported symbol compatibility against the previous SemVer tag |
| `govulncheck ./...` | Module call graph | Scans reachable symbols for known Go vulnerabilities |

## Pull request and release guidelines

Follow these steps when preparing a pull request or cutting a release:

1. **Branch naming**: Use descriptive branch names such as `feat/new-collection`, `fix/bounds-check`, or
   `perf/hash-distribution`.
2. **Commit messages**: Write capitalized imperative commit subjects up to 50 characters without trailing periods or
   Conventional Commit prefixes, separated by a blank line from a 72-column body explaining the motivation for the
   change.
3. **Pull request description**: Complete the [pull request template](.github/PULL_REQUEST_TEMPLATE.md) with a concise
   opening summary and atomic list items. When a summary group spans multiple packages or distinct behaviors, use a
   `- **Group**:` category stem and place each item on its own indented sub-bullet.
4. **Documentation sync**: Update Go doc comments, `README.md`, `CONTRIBUTING.md`, `AGENTS.md`, `CHANGELOG.md`,
   `llms.txt`, and `skills/go-collections/SKILL.md` in the same pull request whenever APIs or behaviors change.
5. **Tagging releases**: Record a `## [<version>] - YYYY-MM-DD` entry in [CHANGELOG.md](CHANGELOG.md), merge to `main`,
   and push an annotated `vMAJOR.MINOR.PATCH` tag (`git tag -a v0.1.0 -m "Release v0.1.0" && git push origin v0.1.0`) to
   trigger automated verification, GitHub Release publishing, and Go module proxy indexing.
