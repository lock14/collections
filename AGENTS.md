# Agent instructions

This file defines architecture invariants, package layout, coding standards, and verification gates for
`github.com/lock14/collections`.

## Repository design principles

- **Generics and type safety**: Use Go 1.23+ generics (`any`, `comparable`, `cmp.Ordered`, and custom constraints).
  Avoid `interface{}` or `any` boxing and runtime type assertions where type parameters apply. Sorted collections
  provide `New` with `WithComparator` for custom ordering and `NewOrdered` for `cmp.Ordered` types.
- **Interface compliance**: Implement the generic collection interfaces in `collections.go` and `fmt.Stringer` where
  applicable. Declare compile-time assertions on every struct (`var _ Interface = (*Type)(nil)`, or value form for value
  receivers).
- **Standard iteration**: Expose Go 1.23+ range-over-function iterators using `iter.Seq[T]` (such as `All()`) or
  `iter.Seq2[K, V]` (such as `All()`, `Keys()`, and `Values()`). Stop immediately when `yield` returns `false` without
  leaking resources, and support safe `AddAll` and `PutAll` self-iteration (`c.AddAll(c.All())`, `m.PutAll(m.All())`,
  and `Backward()`). Use panic-safe `inBulk`/`selfIter` flags (with `defer` in `AddAll`/`PutAll`, never inside `iter`
  closures) or bounds snapshots so loops retain `0 allocs/op`.
- **Non-concurrent by design**: Implementations are single-threaded by contract, matching built-in Go slices and maps.
  Never add internal mutexes, sync primitives, or goroutines to collection structs. Callers manage synchronization.
- **Zero-allocation reads**: Read operations such as `Get`, `Contains`, `Peek`, `Size`, and `Empty` must avoid heap
  allocations (`0 B/op` and `0 allocs/op` in benchmarks).
- **Predictable memory and growth**: Keep growth policies amortized O(1) (such as geometric resizing) and support
  explicit capacity configuration (`Option` and `WithCapacity`). Scope `Clear` and bulk or word scans to active elements
  (`size` or `maxWordInUse`) rather than unused capacity, and keep `# Complexity` doc bounds synchronized with code.
- **General-purpose trade-offs**: Optimize for broad real-world workloads without catastrophic worst cases, not narrow
  microbenchmarks. Reject added complexity, default-only fast paths, or unbounded peak-memory retention unless
  `internal/workload` shows clear throughput, memory, or GC gains without regressing spiky or small-instance workloads.
- **No unsupported operation panics**: Follow the Interface Segregation Principle. Never declare or embed methods that
  compile but panic at runtime because a type doesn't support them (such as `AddFirst` or `PutFirst` on sorted
  collections).

String formatting (`fmt.Stringer`) and panic contracts must match built-in Go types:

| Contract area | Types or operations | Required behavior |
| :--- | :--- | :--- |
| Stringer for collections | `Collection[T]` implementations | Space-separated slice format `[e1 e2 e3]`, or `[]` when empty |
| Stringer for maps | `Map[K, V]` implementations | Space-separated map format `map[k1:v1 k2:v2]`, or `map[]` when empty |
| Stringer for graphs | `Graph[V]` and `LabeledGraph[V, L]` | `graph[...]` or `digraph[...]` with comma-separated edges (`u - v` or `u -> v: label`) and isolated vertices |
| Slice-like indexing | `Get`, `Set`, `Insert`, `RemoveAt` | Panic with a clear index error when out of bounds (`0..size` for `Insert`, `0..size-1` otherwise) |
| Positional extraction | `Remove`, `Pop`, `Peek`, `First`, `Last`, `PollFirst` | Panic with a clear error when empty. Every `MutableCollection[T]` supports `Remove() T` for draining until `Empty()` |
| Invalid options | `New` with `WithCapacity`, `WithMaxElements`, `WithDegree` | Panic on negative capacity, non-positive `maxElements`, or degree less than 2 |
| Targeted deletion | `RemoveElement(T)` and `Map.Remove(K)` | Act as a silent no-op when the element or key is absent, matching `delete(m, k)` |
| Map key lookup | `Map.Get(K)` | Return `(V, bool)` using the comma-OK idiom. Never panic for missing keys or empty maps |

## Package structure and layout

- **Standard five-file layout**: Single-collection packages (such as `hashset`, `hashmap`, `arraydeque`, `treeset`, and
  `linkedhashmap`) must contain five files:
  1. `<pkg>.go`: Type declaration, compile-time assertions, options, constructors, and exported or unexported methods.
  2. `<pkg>_test.go`: Table-driven unit tests for correctness, edge cases, and bounds checks (`package <pkg>`).
  3. `prop_test.go`: White-box property-based and stateful model tests using `pgregory.net/rapid` and
     `internal/proptest` (`package <pkg>`).
  4. `bench_test.go`: Black-box throughput and zero-allocation benchmarks against the public API (`package <pkg>_test`).
  5. `example_test.go`: Runnable consumer examples with `// Output:` or `// Unordered output:` (`package <pkg>_test`).
- **Multi-file packages**: Packages with multiple representations (`trie` with `string.go` and `slice.go`) or a separate
  algorithmic engine (`treemap` with `btree.go`) keep entry points, interfaces, and constructors in `<pkg>.go`, use
  symmetric variant test names (such as `string_test.go` and `slice_test.go`), and share a single `prop_test.go`.
  Keep `pgregory.net/rapid` and `internal/proptest` test-only so all public packages retain zero runtime dependencies.
  Never add ad-hoc files like `coverage_patch_test.go`, `set.go`, or `map.go`.
- **Internal section order** (`<pkg>.go`): Follow a fixed top-to-bottom layout inside each primary package file:
  1. Package doc comment, `package` declaration, and sorted `import` block.
  2. Compile-time assertions, constants, config types, and functional options (`Option`, `With...`).
  3. Struct definitions and constructors (`New`, `NewOrdered`, `Wrap`).
  4. Exported methods (mutators, accessors, iterators, and stringer) followed by private helpers.

## Naming and code style

Use short (one or two letters), consistent mnemonic receivers on every struct. Never use `this` or `self`:

| Receiver | Types |
| :--- | :--- |
| `s` | `*HashSet[T]`, `*TreeSet[T]`, `*LinkedHashSet[T]`, `*BitSet`, `*StringSet`, `*SliceSet[E]` |
| `m` | `*HashMap[K, V]`, `*TreeMap[K, V]`, `*LinkedHashMap[K, V]`, `*StringMap[V]`, `*SliceMap[E, V]` |
| `d` | `*ArrayDeque[T]` |
| `l` | `*LinkedList[T]`, `*ArrayList[T]` |
| `h` | `*Heap[T]` |
| `g` | `*Graph[V]`, `*LabeledGraph[V, L]` |

- **Avoid identifier shadowing**: Never shadow Go built-in identifiers (such as `max`, `min`, `len`, `cap`, `new`, or
  `delete`). Use descriptive names like `maxElements`, `capacity`, `cmpFunc`, or `limit`.
- **Doc comments and formatting**: Write complete Go doc comments starting with the symbol name for all exported
  symbols in accordance with Go and Revive rules. Wrap Go doc and implementation comments at 80 columns so they render
  cleanly in `go doc` and split PR diffs. Document package purpose, complexity, construction and panic behavior, and
  concurrency at the top of `<pkg>.go` using Go 1.19+ `# Heading` sections rather than adding per-package `README.md`
  or `doc.go` files. Run `gofmt -s -w .` after every edit.

## Testing, benchmarking, and examples

- **Table-driven unit tests**: Define a `cases` slice of structs with a `name string` field, iterate with
  `for _, tc := range cases`, rebind `tc := tc`, and run `t.Run(tc.name, ...)`. Call `t.Parallel()` with independent
  collection instances where appropriate. Stress or randomized tests may use procedural loops when tables are
  impractical.
- **Property and complexity tests** (`prop_test.go`): Place white-box suites in `package <pkg>` with three entry points:
  `Test<Type>_Properties` (`t.Parallel()`, `internal/proptest` contracts, `CheckInternal` invariants, and differential
  isomorphisms), sequential `Test<Type>_Complexity` (for `testing.AllocsPerRun` and deterministic step ceilings), and
  `Test<Type>_EmpiricalComplexity` (`proptest.SkipUnlessEmpirical` multi-scale `AssertBigO` curve fits). Never share a
  single `*rapid.Generator` across parallel subtests.
- **Benchmarks** (`bench_test.go`): Place black-box benchmarks in `package <pkg>_test` named
  `func Benchmark<Type>_<Method>(b *testing.B)`. Always call `b.ReportAllocs()` and isolate setup with `b.ResetTimer()`,
  amortizing `b.StopTimer()` and `b.StartTimer()` across batches rather than per `b.N` iteration on fast operations.
  Measure steady-state mutators with balanced add and remove pairs, require `0 B/op` and `0 allocs/op` on read paths,
  and benchmark `WithCapacity` preallocation.
- **Real-world workloads** (`internal/workload`): Run `go test -race -v ./internal/workload` and
  `go test -run '^$' -bench . -benchmem ./internal/workload` for engine changes. Cover memory lifecycle (spike-and-drain
  retention, pointer clearing, small-instance overhead, GC scan cost) and Zipfian workloads with `b.ReportMetric`.
- **Runnable examples** (`example_test.go`): Showcase idiomatic usage in `package <pkg>_test` using standard
  constructors and direct `for ... range` loops over `iter.Seq` or `iter.Seq2` without `slices.Collect` or sorting
  workarounds. End deterministic examples with `// Output:` and unordered collections (`hashmap`, `hashset`, `graph`,
  `labeledgraph`, and `trie` slice variants) with `// Unordered output:` using self-contained lines. Keep helper structs
  or closures local to each `Example*` body for `pkg.go.dev`.

## Documentation boundaries and workflow

- **Surface boundaries**: Keep `README.md` strictly end-user facing (installation, quick start, public package catalog,
  and runtime behavior). Exclude internal plumbing, contributor workflow, and agent rules from `README.md`. Keep
  architecture rules, conventions, and agent workflows in root `AGENTS.md` (under 150 lines) and contributor setup in
  `CONTRIBUTING.md`.
- **Synchronization**: Update Go doc comments, `README.md`, `CONTRIBUTING.md`, `AGENTS.md`, `CHANGELOG.md`, and
  `llms.txt` together when public APIs or package layouts change.
- **Pull request discipline**: Keep PR descriptions accurate across all features, constructors, APIs, benchmarks, and CI
  changes. When a summary group covers multiple packages or distinct changes, list each item on its own sub-bullet
  rather than packing them into one paragraph, and proactively update descriptions with `gh pr edit` after follow-up
  commits.
- **Continuous learning**: Whenever the user corrects an architectural decision, style rule, testing pattern, or
  repository convention, codify the rule in `AGENTS.md` so future sessions follow it automatically.

## Pre-completion verification checklist

Run all checks and confirm zero errors or warnings before completing any code change:

```bash
gofmt -s -w .
go mod tidy && git diff --exit-code go.mod go.sum
go test -race ./...
golangci-lint run ./...  # or: revive -config revive.toml ./... && staticcheck ./... && go vet ./...
govulncheck ./...
```
