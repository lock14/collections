# Contributing to collections

This guide is the single source of truth for repository design invariants, package layout, naming rules, local testing
workflows, and release steps for `github.com/lock14/collections`.

## Repository design principles

Every package follows consistent Go-idiomatic invariants:

- **Generics and type safety**: Use Go 1.24+ generics (`any`, `comparable`, `cmp.Ordered`, and custom constraints).
  Avoid `interface{}` or `any` boxing and runtime type assertions. Ordered collections and heaps provide `New` for
  `cmp.Ordered` types and `NewFunc` for custom comparators, with non-generic `Option` types.
- **Interface compliance**: Implement the eight flat collection interfaces in `collections.go` and `fmt.Stringer` where
  applicable. Declare compile-time interface assertions on every concrete struct:

  ```go
  var (
  	_ collections.Set[int] = (*HashSet[int])(nil)
  	_ fmt.Stringer         = (*HashSet[int])(nil)
  )
  ```

- **Standard iteration**: Expose Go 1.24+ range-over-function iterators using `iter.Seq[T]` (such as `All()`) or
  `iter.Seq2[K, V]` (such as `All()`, `Keys()`, and `Values()`). Stop immediately when `yield` returns `false` without
  leaking resources, and support safe `AddAll` and `SetAll` self-iteration (`c.AddAll(c.All())`, `m.SetAll(m.All())`,
  and `Backward()`). Use panic-safe `inBulk`/`selfIter` flags (with `defer` in `AddAll`/`SetAll`, never inside `iter`
  closures) or bounds snapshots so loops retain `0 allocs/op`.
- **Non-concurrent by design**: Implementations are single-threaded by contract, matching built-in Go slices and maps.
  Never add internal mutexes, sync primitives, or goroutines to collection structs. Callers manage synchronization
  (immutable `ahocorasick.Matcher` and stateless `comparator` helpers are safe for concurrent read-only use).
- **Zero-allocation reads**: Read operations such as `Get`, `Has`, `Peek`, and `Len` must avoid heap allocations
  (`0 B/op` and `0 allocs/op` in benchmarks).
- **Predictable memory and growth**: Keep growth policies amortized O(1) (such as geometric resizing) and support
  explicit capacity configuration (`Option` and `WithCapacity`). Scope `Clear` and bulk or word scans to active elements
  (`size` or `maxWordInUse`) rather than unused capacity, and keep `# Complexity` doc bounds synchronized with code.
- **General-purpose trade-offs**: Prioritize broad real-world performance and safe memory lifecycle over narrow
  microbenchmark wins. Avoid extra internal complexity, default-only fast paths, or arenas that retain peak memory
  indefinitely unless `internal/workload` demonstrates clear net gains without regressing spiky or small-instance use.

## Contract matrix

String formatting (`fmt.Stringer`), zero-value safety, and panic behavior must match idiomatic Go:

| Contract area | Types or operations | Required behavior |
| :--- | :--- | :--- |
| Stringer for collections | `Set`, `Deque`, `Queue`, `DisjointSet`, `MultiSet`, `RingBuffer` | Space-separated `[e1 e2 e3]`, or `[]` when empty |
| Stringer for maps | `Map` implementations and `PriorityMap` | Space-separated `map[k1:v1 k2:v2]`, or `map[]` when empty |
| Stringer for graphs | `graph` and `labeledgraph` types | `graph[...]` for `Undirected` and `digraph[...]` for `Directed` |
| Stringer for specialized types | `ahocorasick`, `hashring`, `rope`, `hll`, `countmin`, `bloom`, `intervaltree` | Type-specific summary (plain text for `rope`, `[[s,e):v]` for `intervaltree`, compact metadata for sketches and matchers) |
| Slice-like indexing | `Get`, `Set` | Panic with a clear index error (`0..size-1`) |
| Empty extraction and peeks | `Pop`, `Peek`, `PopFront`, `PopBack`, `First`, `Last`, `PopFirst`, `PopLast` | Return `(zero, false)` or `(zero, zero, false)` via comma-OK; never panic on empty |
| Zero-value safety | All concrete structs | Non-comparator types without required parameters usable at zero value; initialized-only types (`treemap`, `treeset`, `heap`, `bloom`, `prioritymap`, `ringbuffer`, `intervaltree`, `hll`, `countmin`) read empty and panic on mutation |
| Invalid options | `WithCapacity`, `WithMaxElements`, `WithDegree`, `NewFunc(nil)` | Panic on negative capacity, non-positive `maxElements`, degree less than 2, or nil comparator or option |
| Targeted deletion | `Set.Delete`, `Map.Delete`, `DeleteVertex`, `DeleteEdge` | Act as a silent no-op when the element, key, vertex, or edge is absent |
| Key lookup and label update | `Map.Get(K)` and `LabeledGraph.SetLabel` | Return `(V, bool)` or `bool` using comma-OK semantics; never panic when absent |

## Package architecture and file structure

The root `collections.go` file defines the shared generic interfaces. See [README.md](README.md#package-reference) for
the complete catalog of concrete subpackages.

Single-collection packages (such as `hashset`, `arraydeque`, `bimap`, and `treeset`) contain five files:

1. `<pkg>.go`: Type declaration, compile-time assertions, options, constructors, and exported or unexported methods.
2. `<pkg>_test.go`: Table-driven unit tests for correctness, edge cases, and bounds checks (`package <pkg>`).
3. `prop_test.go`: White-box property-based, stateful model, and complexity tests using `pgregory.net/rapid` and
   `internal/proptest` (`package <pkg>`).
4. `bench_test.go`: Black-box performance benchmarks measuring throughput and zero-allocation invariants against the
   public API (`package <pkg>_test`).
5. `example_test.go`: Runnable consumer examples with `// Output:` or `// Unordered output:` comments
   (`package <pkg>_test`).

Multi-file packages (`bloom` with `bytes.go`, `treemap` with `btree.go`, `trie` with `string.go` and `slice.go`, and
`graph` and `labeledgraph` with `undirected.go`, `directed.go`, and `algo.go`) keep entry points, options, and shared
types in `<pkg>.go`, use symmetric variant test filenames, and share a single `prop_test.go`. Keep `pgregory.net/rapid`
and `internal/proptest` strictly inside `*_test.go` files so all public packages retain zero runtime dependencies.

Follow a fixed top-to-bottom section order inside each primary `<pkg>.go` file:

1. Package doc comment, `package` declaration, and sorted `import` block.
2. Compile-time assertions, constants, config types, and functional options (`Option`, `With...`).
3. Struct definitions and constructors (`New`, `NewFunc`, `NewMax`, `NewLRU`, `NewUndirected`, `NewDirected`).
4. Exported methods (mutators, accessors, iterators, and stringer) followed by private helpers.

## Naming and code style

Use short (one or two letters), consistent mnemonic receivers on every struct. Never use `this` or `self`:

| Receiver | Types |
| :--- | :--- |
| `s` | `*HashSet[T]`, `*TreeSet[T]`, `*LinkedHashSet[T]`, `*BitSet`, `*MultiSet[T]`, `*StringSet`, `*SliceSet[E]`, `countmin.Sketch` |
| `m` | `*TreeMap[K, V]`, `*LinkedHashMap[K, V]`, `*BiMap[K, V]`, `*StringMap[V]`, `*SliceMap[E, V]`, `ahocorasick.Matcher` |
| `d` | `*ArrayDeque[T]`, `*DisjointSet[T]` |
| `r` | `*RingBuffer[T]`, `hashring.Ring`, `rope.Rope` |
| `h` | `*Heap[T]`, `hll.Sketch` |
| `p` | `*PriorityMap[K, P]` |
| `g` | `*Undirected[V]`, `*Directed[V]`, `*Undirected[V, L]`, `*Directed[V, L]` |
| `f` | `*Filter[T]`, `*BytesFilter` |
| `tr` | `*Tree[K, V]` |

- **Avoid identifier shadowing**: Never shadow Go built-in identifiers (`max`, `min`, `len`, `cap`, `new`, or
  `delete`). Use descriptive names such as `maxElements`, `capacity`, `cmpFunc`, or `limit`.
- **Doc comments and formatting**: Write complete Go doc comments starting with the symbol name for all exported
  symbols. Wrap Go doc and implementation comments at 80 columns. Document package purpose, complexity, construction
  and panic behavior, and concurrency at the top of `<pkg>.go` using Go 1.19+ `# Heading` sections rather than adding
  per-package `README.md` or `doc.go` files. Run `gofmt -s -w .` after every edit.

## Development setup and workflow

Install the prerequisites before running local checks:

- Go 1.24 or later
- Git
- Optional linters and benchmark tools: `golangci-lint`, `revive`, `staticcheck`, `govulncheck`, `benchstat`, and
  `benchdiff`

### Clone and test

Clone the repository and run the unit test and benchmark suites:

```bash
git clone https://github.com/lock14/collections.git
cd collections

go mod verify
go test -race ./...
go test -bench=. -benchmem ./...
```

### Table-driven testing

Write unit tests using the table-driven pattern:

- Define a `cases` slice of structs containing a `name string` field.
- Iterate with `for _, tc := range cases`, rebind `tc := tc`, and call `t.Run(tc.name, func(t *testing.T) { ... })`.
- Call `t.Parallel()` where appropriate using independent collection instances.

### Property-based and complexity testing

Write property-based, stateful model, algebraic-law, and complexity tests in `prop_test.go` (`package <pkg>`) with three
entry points: `Test<Type>_Properties` (`t.Parallel()`, never sharing a `*rapid.Generator` across parallel subtests),
sequential `Test<Type>_Complexity` (`testing.AllocsPerRun` and deterministic step ceilings), and
`Test<Type>_EmpiricalComplexity` (`proptest.SkipUnlessEmpirical` multi-scale `AssertBigO` curve fits). Reuse the
declarative algebraic-law suites in `internal/proptest` (`Monoid`, `CommutativeMonoid`, `JoinSemilattice`,
`DistributiveLattice`, and `MonoidHomomorphism`) on merge, union, intersection, concatenation, and serialization paths.

```bash
# Run extended checks and deeper state-machine trajectories on a package
go test -race -shuffle=on -count=1 -run '_Properties' ./treemap \
  -rapid.checks=50000 -rapid.steps=100 -rapid.shrinktime=2m

# Replay a specific failing seed on a single package
go test -race -run 'TestTreeMap_Properties' ./treemap -rapid.seed=123456789
```

Packages with binary decoders or complex invariants (`bloom`, `hll`, `countmin`, `bitset`, `rope`, `ahocorasick`,
`trie`, and `intervaltree`) also define native Go `Fuzz*` targets inside `prop_test.go`. Run them with
`go test -fuzz=^Fuzz -fuzztime=30s ./<pkg>`.

### Mutation testing and clean-room audits

Use these practices when deepening test confidence without overfitting:

- **Test hygiene gate**: Every `go test ./...` run executes `internal/testlint`, a zero-dependency AST suite across all
  `*_test.go` files rejecting assertion-free `Test*` functions, discarded `recover()`, constant `rapid.Check` and
  `proptest.Check` callbacks, `AssertBigO` callbacks ignoring `n`, `Example*` functions without `// Output:`, unread
  table-driven struct fields, `fuzz-early-return-before-assert`, `unguarded-ok-if-in-prop`, `loop-only-order-assert`,
  `slice-len-after-variadic`, `unchecked-map-lookup-in-assert`, and `raw-peak-guard` in `internal/workload`.
- **Witnesses, snapshot algebra, and canary tests**: In `internal/proptest`, `Witness` enforces that required regimes
  and branches actually execute across `rapid` trials; `AlgebraSpec` takes an independent `Observe` snapshot function
  rather than reusing the SUT's `Clone` or equality methods; `AssertCallsInRange` and `AssertZeroAllocsIter` (returning
  yielded count `> 0`) enforce non-zero work lower bounds; and canary mutant stubs prove all shared suites and
  complexity helpers fail on broken behavior. All `Fuzz*` targets also assert seed-corpus reachability.
- **Mutation testing**: Calibrated per-package efficacy and mutant-coverage floors live in `.gremlins.yaml` (derived
  from measured baselines with a 3 to 5 point ratchet buffer). Automated PR diff checks run via
  `.github/workflows/mutation.yml` (`--diff origin/<base> --threshold-min-mutants 5` so tiny diffs are reported without
  false-failing on a single equivalent mutant) and nightly full-package checks run in
  `.github/workflows/property-stress.yml`. Locally, run `gremlins` on algorithmic cores to expose assertion blind spots
  hidden behind 100% statement coverage:

  ```bash
  go run github.com/go-gremlins/gremlins/cmd/gremlins@v0.10.2 unleash \
    --schemata --test-memory-limit 512M --timeout-max 15s ./<pkg>
  ```

  Ignore benign equivalent threshold mutants and avoid overfitting tests to internal layout.
- **Clean-room audit stopping rule**: Run one full repository audit plus at most one narrow diff-scoped verification
  pass on the resulting fixes, stopping as soon as Critical and High findings reach zero. Reserve the next full audit
  for major new surface area or a pre-release check.
- **Generalizing test improvements**: Lift recurring bug classes into shared suites (`internal/proptest` and
  `internal/workload`) and test observable API contracts rather than duplicating white-box assertions across packages.

### Benchmarking and performance regression verification

Follow these rules when adding or modifying benchmarks:

- Place black-box benchmarks in `bench_test.go` (`package <pkg>_test`) using `Benchmark<Type>_<Method>`.
- Call `b.ReportAllocs()`, use `for b.Loop()` (or `for i := 0; b.Loop(); i++`) instead of legacy `b.N` loops, and batch
  `b.StopTimer()` and `b.StartTimer()` outside fast inner loops when setup cannot run before the loop.
- Verify that read-path benchmarks report `0 B/op` and `0 allocs/op`, and compare local throughput against `main` with
  `benchstat` and `benchdiff`:

```bash
go install golang.org/x/perf/cmd/benchstat@latest
go install filippo.io/mostly-harmless/benchdiff@latest
benchdiff -base-ref origin/main -- -run '^$' -bench . -benchmem -count=6 ./...
```

- Run deterministic ceiling checks (`Test*_Complexity`) or enable `RUN_EMPIRICAL_COMPLEXITY=1` to fit multi-scale
  Big-O curves (`Test*_EmpiricalComplexity`):

```bash
go test -race -v -run 'Test.*_Complexity$' ./...
RUN_EMPIRICAL_COMPLEXITY=1 go test -v -count=1 -run 'Test.*_EmpiricalComplexity$' ./...
```

- Evaluate engine optimizations with `internal/workload`, which simulates realistic scale, payloads, and Zipfian
  traffic alongside memory-lifecycle assertions reporting `live-B`, `retained-B`, and `gc-us` via `b.ReportMetric`:

```bash
go test -race -v ./internal/workload
benchdiff -base-ref origin/main -- -run '^$' -bench . -benchmem -count=3 -benchtime=200ms ./internal/workload
```

### Runnable examples

Write consumer examples in `example_test.go` (`package <pkg>_test`) following these guidelines:

- Provide an `Example*` function for every exported constructor, option, and method on concrete types, plus scenario
  examples where helpful, so `pkg.go.dev` renders complete documentation and future refactors do not drop examples
  down to minimal stubs.
- Use standard constructors and direct `for ... range` iteration over `iter.Seq` or `iter.Seq2`.
- End deterministic examples with `// Output:` and unordered collections (`hashset`, `bimap`, `graph`, `labeledgraph`,
  `multiset`, `prioritymap`, `disjointset`, and `trie` slice variants) with `// Unordered output:`.
- Keep helper structs local to each `Example*` body for `pkg.go.dev`.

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
| `go test -fuzz=^Fuzz -fuzztime=30s ./<pkg>` | `Fuzz*` in `prop_test.go` | Runs coverage-guided fuzzing on binary decoders and complex invariants |
| `gremlins unleash ./<pkg>` | Algorithmic packages | Measures mutation test efficacy to spot weak assertions |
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
   Conventional Commit prefixes, separated by a blank line from a 72-column body explaining motivation.
3. **Pull request description**: Complete the [pull request template](.github/PULL_REQUEST_TEMPLATE.md) with a concise
   opening summary and atomic list items. Group multi-package items under `- **Group**:` with indented sub-bullets, and
   update descriptions with `gh pr edit` after follow-up commits.
4. **Documentation sync**: Update Go doc comments, `README.md`, `CONTRIBUTING.md`, `AGENTS.md`, `CHANGELOG.md`,
   `llms.txt`, and `skills/go-collections/SKILL.md` in the same pull request whenever APIs or behaviors change.
5. **Tagging releases**: Before updating the changelog, run a pre-release vetting pass: `gorelease -base=<prev-tag>`, a
   deep `rapid` soak (`-rapid.checks=2000 -rapid.steps=120` on `rapid` packages), full `RUN_EMPIRICAL_COMPLEXITY=1`, a
   fuzz smoke run across all `Fuzz*` targets, and `GOARCH=386` plus `wasip1/wasm` build checks. Then record a
   `## [<version>] - YYYY-MM-DD` entry in [CHANGELOG.md](CHANGELOG.md), merge to `main`, and push an annotated
   `vMAJOR.MINOR.PATCH` tag to trigger automated verification, immutable GitHub Release publishing with an attested SPDX
   SBOM and SHA-256 checksums, and Go module proxy indexing.
