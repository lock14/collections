# Contributing to collections

This guide is the single source of truth for repository design invariants, package layout, naming rules, local testing
workflows, and release steps for `github.com/lock14/collections`.

## Repository design principles

Every package follows consistent Go-idiomatic invariants:

- **Generics and type safety**:
  - Use Go 1.24+ generics (`any`, `comparable`, `cmp.Ordered`, and custom constraints). Avoid `interface{}` or `any`
    boxing and runtime type assertions.
  - Ordered collections and heaps provide `New` for `cmp.Ordered` types and `NewFunc` accepting unnamed
    `func(a, b T) int` comparators matching `cmp.Compare`, with non-generic `Option` types.
- **Standard library interfaces**:
  - Expose concrete generic types with consistent method names and no custom collection interface hierarchy.
  - Declare compile-time assertions for `fmt.Stringer` and applicable `encoding.Binary*` interfaces.
  - On `rope.Rope`, also assert `io.Writer`, `io.StringWriter`, `io.ByteWriter`, `io.WriterTo`, and `io.ReaderAt`:

  ```go
  var _ fmt.Stringer = (*HashSet[int])(nil)
  ```

- **Standard iteration**:
  - Expose Go 1.24+ iterators using `iter.Seq[T]` or `iter.Seq2[K, V]`. Stop immediately when `yield` returns `false`
    without leaking resources.
    - Single-value `iter.Seq[T]` covers `All()`, `Keys()`, `Values()`, and `labeledgraph` `Edges()`.
    - Pairwise `iter.Seq2[K, V]` covers map `All()`, map `Backward()`, `graph` `Edges()`, and `Counts()`.
  - Support safe self-iteration such as `c.AddAll(c.All())`, `m.SetAll(m.All())`, and `Backward()`.
  - Use panic-safe `inBulk` or `selfIter` flags or bounds snapshots so loops retain `0 allocs/op`. Place `defer` in
    `AddAll` or `SetAll`, never inside iterator closures.
- **Non-concurrent by design**:
  - Implementations are single-threaded by contract, matching built-in Go slices and maps. Never add internal mutexes,
    sync primitives, or goroutines to collection structs.
  - Callers manage synchronization. Immutable `ahocorasick.Matcher` is safe for concurrent read-only use.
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
| Stringer for graphs | `graph` and `labeledgraph` types | `graph[...]` for `Undirected` and `digraph[...]` for `Directed` (entries separated by `, `) |
| Stringer for specialized types | `ahocorasick`, `hashring`, `rope`, `hll`, `countmin`, `bloom`, `intervaltree` | Type-specific summary (plain text for `rope`, `[[s,e):v]` for `intervaltree`, compact metadata for sketches and matchers) |
| Slice-like indexing | `Get`, `Set` | Panic with a clear index error (`0..size-1`) |
| Empty extraction and peeks | `Pop`, `Peek`, `PeekFront`, `PeekBack`, `PopFront`, `PopBack`, `First`, `Last`, `PopFirst`, `PopLast` | Return `(zero, false)` or `(zero, zero, false)` via comma-OK; never panic on empty |
| Zero-value safety | All concrete structs | Non-comparator types without required parameters (including `hll.Sketch` at `DefaultPrecision`) usable at zero value; initialized-only types (`treemap`, `treeset`, `heap`, `bloom`, `prioritymap`, `ringbuffer`, `intervaltree`, `countmin`) read empty and panic on mutation |
| NaN keys and elements | `hashset`, `bimap`, `multiset`, `linkedhashmap`, `linkedhashset`, `bloom`, `disjointset`, `graph`, `labeledgraph`, `prioritymap`, `trie` slice variants | Panic on `NaN` insertion or update to prevent unremovable entries and invariant corruption (`bloom.Filter.Has` returns `false`) |
| Invalid options | `WithCapacity`, `WithMaxElements`, `WithReplicas`, `WithPrecision`, `NewFunc(nil)` | Panic on negative capacity, non-positive limits, out-of-range precision, or nil comparator or option |
| Targeted deletion | `Set.Delete`, `Map.Delete`, `DeleteVertex`, `DeleteEdge` | Act as a silent no-op when the element, key, vertex, or edge is absent |
| Key lookup and label update | `Map.Get(K)` and `LabeledGraph.SetLabel` | Return `(V, bool)` or `bool` using comma-OK semantics; never panic when absent |

## Package architecture and file structure

The root `collections.go` file documents shared conventions across all concrete subpackages. See
[README.md](README.md#package-reference) for the complete catalog of concrete subpackages.

Single-collection packages such as `hashset`, `arraydeque`, `bimap`, and `treeset` contain five files:

1. `<pkg>.go`: Type declaration, compile-time assertions, options, constructors, and exported or unexported methods.
2. `<pkg>_test.go`: Table-driven unit tests for correctness, edge cases, and bounds checks (`package <pkg>`).
3. `prop_test.go`: White-box property-based, stateful model, and complexity tests using `pgregory.net/rapid` and
   `internal/proptest` (`package <pkg>`).
4. `bench_test.go`: Black-box performance benchmarks measuring throughput and zero-allocation invariants against the
   public API (`package <pkg>_test`).
5. `example_test.go`: Runnable consumer examples with `// Output:` or `// Unordered output:` comments
   (`package <pkg>_test`).

Multi-file packages keep entry points, options, and shared types in `<pkg>.go`, use symmetric variant test filenames,
and share a single `prop_test.go`:

- `bloom`: adds `bytes.go`.
- `trie`: adds `string.go` and `slice.go`.
- `graph` and `labeledgraph`: add `undirected.go`, `directed.go`, and `algo.go`.
  - Tests live in `algo_test.go` and `algo_example_test.go`.

Keep `pgregory.net/rapid` and `internal/proptest` strictly inside `*_test.go` files so all public packages retain zero
runtime dependencies.

Follow a fixed top-to-bottom section order inside each primary `<pkg>.go` file:

1. Package doc comment, `package` declaration, and sorted `import` block.
2. Compile-time assertions, constants, config types, and functional options (`Option`, `With...`).
3. Struct definitions and constructors (`New`, `NewFunc`, `NewMax`, `NewLRU`, `NewUndirected`, `NewDirected`).
4. Exported methods (mutators, accessors, iterators, and stringer) followed by private helpers.

## Naming and code style

Use short (one or two letters), consistent mnemonic receivers on every struct. Never use `this` or `self`:

| Receiver | Types |
| :--- | :--- |
| `s` | `*HashSet[T]`, `*TreeSet[T]`, `*LinkedHashSet[T]`, `*BitSet`, `*MultiSet[T]`, `*StringSet`, `*SliceSet[E]`, `*countmin.Sketch` |
| `m` | `*TreeMap[K, V]`, `*LinkedHashMap[K, V]`, `*BiMap[K, V]`, `*StringMap[V]`, `*SliceMap[E, V]`, `*ahocorasick.Matcher` |
| `d` | `*ArrayDeque[T]`, `*DisjointSet[T]` |
| `r` | `*RingBuffer[T]`, `*hashring.Ring`, `*rope.Rope` |
| `h` | `*Heap[T]`, `*hll.Sketch` |
| `p` | `*PriorityMap[K, P]` |
| `g` | `*Undirected[V]`, `*Directed[V]`, `*Undirected[V, L]`, `*Directed[V, L]` |
| `f` | `*Filter[T]`, `*BytesFilter` |
| `tr` | `*Tree[K, V]` |

- **Avoid identifier shadowing**:
  - Never shadow Go built-in identifiers (`max`, `min`, `len`, `cap`, `new`, or `delete`).
  - Use descriptive names such as `maxElements`, `capacity`, `cmpFunc`, or `limit`.
- **Doc comments and formatting**:
  - Write complete Go doc comments starting with the symbol name for all exported symbols. Wrap Go doc and
    implementation comments at 80 columns.
  - Document package purpose, complexity, construction, panic behavior, and concurrency at the top of `<pkg>.go` using
    Go 1.19+ `# Heading` sections instead of per-package `README.md` or `doc.go` files.
  - Run `gofmt -s -w .` after every edit.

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
entry points:

- `Test<Type>_Properties`: runs with `t.Parallel()`. Never share a `*rapid.Generator` across parallel subtests.
- `Test<Type>_Complexity`: runs sequentially with `testing.AllocsPerRun` and deterministic step ceilings.
- `Test<Type>_EmpiricalComplexity`: uses `proptest.SkipUnlessEmpirical` for multi-scale `AssertBigO` curve fits.

Reuse the declarative algebraic-law suites in `internal/proptest` on merge, union, intersection, concatenation, and
serialization paths. These include `Monoid`, `CommutativeMonoid`, `JoinSemilattice`, `DistributiveLattice`, and
`MonoidHomomorphism`.

```bash
# Run extended checks and deeper state-machine trajectories on a package
go test -race -shuffle=on -count=1 -run '_Properties' ./treemap \
  -rapid.checks=50000 -rapid.steps=100 -rapid.shrinktime=2m

# Replay a specific failing seed on a single package
go test -race -run 'TestTreeMap_Properties' ./treemap -rapid.seed=123456789
```

Packages with binary decoders or complex invariants define native Go `Fuzz*` targets inside `prop_test.go`. Run them
with `go test -fuzz=^Fuzz -fuzztime=30s ./<pkg>`:

- `bloom`, `hll`, `countmin`, and `bitset`
- `rope`, `ahocorasick`, `trie`, and `intervaltree`

### Mutation testing and clean-room audits

Use these practices when deepening test confidence without overfitting:

- **Test hygiene gate**:
  - Every `go test ./...` run executes `internal/testlint`, a zero-dependency AST suite across all Go files.
  - It enforces `example-coverage` for every exported constructor, function, and method in non-`internal/` packages.
  - It enforces `example-opaque-output`, requiring labeled or state-based `Example*` outputs verifiable by inspection
    rather than bare booleans or unlabeled boolean expressions.
  - It rejects assertion-free `Test*` functions, discarded `recover()`, and `Example*` functions without `// Output:`.
  - It rejects constant `rapid.Check` or `proptest.Check` callbacks, `AssertBigO` callbacks ignoring `n`, and unread
    table-driven struct fields.
  - It also enforces `fuzz-early-return-before-assert`, `unguarded-ok-if-in-prop`, `loop-only-order-assert`,
    `slice-len-after-variadic`, and `unchecked-map-lookup-in-assert` across test files. It checks `raw-peak-guard` in
    `internal/workload`.
- **Witnesses, snapshot algebra, and canary tests**:
  - In `internal/proptest`, `Witness` enforces that required regimes and branches execute across `rapid` trials.
  - `AlgebraSpec` takes an independent `Observe` snapshot function instead of reusing `Clone` or equality methods.
  - `AssertCallsInRange` and `AssertZeroAllocsIter` (returning yielded count `> 0`) enforce non-zero work lower bounds.
  - Canary mutant stubs prove all shared suites and complexity helpers fail on broken behavior, and all `Fuzz*` targets
    assert seed-corpus reachability.
- **Mutation testing**:
  - Calibrated per-package efficacy and mutant-coverage floors live in `.gremlins.yaml`, derived from measured
    baselines with a 3 to 5 point ratchet buffer.
  - Automated PR diff checks run via `.github/workflows/mutation.yml` using `--diff origin/<base>` and
    `--threshold-min-mutants 5`. Nightly full-package checks run in `.github/workflows/property-stress.yml`.
  - Locally, run `gremlins` with the pinned `tools.mod` file on algorithmic cores to expose assertion blind spots
    behind 100% statement coverage:

    ```bash
    go tool -modfile=tools.mod gremlins unleash \
      --schemata --test-memory-limit 512M --timeout-max 15s ./<pkg>
    ```

  - Pinned local tools live in `tools.mod` via Go 1.24 `tool` directives. Local execution via `tools.mod` requires
    Go 1.27+, while the library supports Go 1.24+.
  - `golangci-lint` and `gremlins` match CI versions; CI runs `govulncheck` via `golang/govulncheck-action`.
  - **Public API golden and production invariants**:
    - `internal/testlint` checks `api/api.txt` via stdlib `go/types`.
    - Regenerate intentional API changes with `UPDATE_API_GOLDEN=1 go test ./internal/testlint -run TestPublicAPIGolden`.
    - Production audits enforce `no-concurrency`, `no-any-boxing`, `missing-stringer-assert`, and `broken-doc-link`.
  - **Runtime contract suites and 32-bit execution**:
    - `internal/workload` runs `TestGC_SlotRetention` (using `weak.Pointer`) and non-race `TestZeroAlloc_ReadPaths`.
    - CI executes `CGO_ENABLED=0 GOARCH=386 go test ./...` and a nightly `fuzz-sweep` job in `property-stress.yml`.
  - **CI gate protection**: Pull requests fail if `.gremlins.yaml` thresholds decrease or enabled linters are removed
    from `.golangci.yml`. They also fail if new suppression directives appear unless labeled `allow-gate-change` (such
    as `//nolint`, `//lint:ignore`, `//revive:disable`, or `//testlint:ignore`).
  - **External evaluation dispatch**: `.github/workflows/eval-dispatch.yml` dispatches post-merge evaluations on
    `main` when the `COLLECTIONS_EVAL_DISPATCH_TOKEN` secret is configured.

  - Ignore benign equivalent threshold mutants and avoid overfitting tests to internal layout.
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
- End deterministic examples with `// Output:`.
- End unordered examples with `// Unordered output:`.
  - Applies to `hashset`, `bimap`, `graph`, `labeledgraph`, and `multiset`.
  - Also applies to `heap`, `prioritymap`, and `trie` slice variants.
- Keep helper structs local to each `Example*` body for `pkg.go.dev`.

## Verification checklist and reference

Run every verification command locally and confirm zero errors or warnings before opening a pull request:

```bash
gofmt -s -w .
go mod verify
go mod tidy && git diff --exit-code go.mod go.sum
go test -race ./...
go test -v -run 'TestZeroAlloc|TestGC' ./internal/workload
CGO_ENABLED=0 GOARCH=386 go test ./...
GOOS=wasip1 GOARCH=wasm go build ./...
go tool -modfile=tools.mod golangci-lint run ./...
go tool -modfile=tools.mod govulncheck ./...
```

When intentionally changing public APIs, regenerate `api/api.txt` with
`UPDATE_API_GOLDEN=1 go test ./internal/testlint -run TestPublicAPIGolden`.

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
| `go tool -modfile=tools.mod gremlins unleash ./<pkg>` | Algorithmic packages | Measures mutation test efficacy to spot weak assertions |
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
4. **Documentation sync**: Update code docs, API golden, and markdown surfaces in the same pull request whenever APIs
   or behaviors change:
   - Go doc comments, `collections.go`, and `api/api.txt`
   - `README.md`, `CONTRIBUTING.md`, `AGENTS.md`, and `CHANGELOG.md`
   - `llms.txt` and `skills/go-collections/SKILL.md`
5. **Tagging releases**:
   - Run a pre-release vetting pass before updating the changelog: `gorelease -base=<prev-tag>`, a deep `rapid` soak
     (`-rapid.checks=2000 -rapid.steps=120`), full `RUN_EMPIRICAL_COMPLEXITY=1`, a fuzz smoke run, and `GOARCH=386`
     plus `wasip1/wasm` build checks.
   - Record a `## [<version>] - YYYY-MM-DD` entry in [CHANGELOG.md](CHANGELOG.md), merge to `main`, and push an
     annotated `vMAJOR.MINOR.PATCH` tag to publish the release and index the Go module proxy.
