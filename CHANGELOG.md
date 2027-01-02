# Changelog

All notable changes to `github.com/lock14/collections` are documented in this file. This project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.5.0] - 2027-01-02

### Added

- **Signed DDSketch quantile estimation**:
  - Added the `ddsketch` package providing a signed collapsing-lowest `Sketch` with bounded bin count,
    configurable relative accuracy, and zero-value usability.
  - Supports adding values, querying quantiles, merging with `Union`, and canonical binary serialization through
    `encoding.BinaryMarshaler` and `encoding.BinaryUnmarshaler`.
- **Stateful Aho-Corasick streaming API**:
  - Added copyable `State` handles with `StartState` and `Step` for zero-allocation incremental scanning.
  - Added match inspection methods `HasMatch`, `MatchCount`, `MatchesAt`, and `PatternLen`.

### Changed

- **Pre-1.0 security policy**:
  - Simplified `SECURITY.md` to cover `main` and the latest `0.x` release with best-effort response expectations.
- **Verification coverage**:
  - Added `ddsketch` and streaming `ahocorasick` benchmarks, zero-allocation workload checks, algebraic-law
    property tests, decoder fuzzing, and mutation-testing thresholds.

## [0.4.1] - 2027-01-02

### Changed

- **Documentation and runnable examples**:
  - Refreshed package Go doc comments, `README.md`, `CONTRIBUTING.md`, `collections.go`, and companion reference
    docs to describe current observable behavior.
  - Replaced repetitive per-method examples with 98 scenario-based and key-method runnable examples across all 24
    packages, verifying exported symbol call coverage and labeled output inspection in `internal/testlint`.
- **Mutation-testing and self-operation coverage**:
  - Added mutation-gap and self-operation tests across `labeledgraph`, `treemap`, and `treeset`, including
    deterministic comparator-call checks and vertex-count equality assertions.

### Fixed

- **Pull request commit-identity check**:
  - Checked the pull request author rather than the workflow actor when enforcing the maintainer email allowlist in
    CI, permitting maintainer follow-up commits on external contributor pull requests.

## [0.4.0] - 2027-01-01

### Added

- **Indexing, byte-slice reads, I/O interfaces, and capacity options**:
  - `arraydeque`: Added `Get` and `Set` for constant-time indexed access.
  - `trie`: Added zero-allocation byte-slice reads on `StringMap` and `StringSet` (`GetBytes`, `HasBytes`,
    `HasPrefixBytes`, and longest or shortest prefix lookups).
  - `rope`: Implemented `io.Writer`, `io.StringWriter`, `io.ByteWriter`, `io.ReaderAt`, and `io.WriterTo`.
  - `graph` and `labeledgraph`: Added `WithCapacity` pre-allocation options.
  - **Serialization**: Implemented standard `encoding.BinaryMarshaler`, `encoding.BinaryUnmarshaler`, and
    `encoding.BinaryAppender` across serializable types.
- **Automated verification and API guardrails**:
  - Added `api/api.txt` public API golden snapshot, pinned `tools.mod`, monotonic CI gate checks, and
    human-verifiable `Example*` output rules.

### Changed

- **Data-structure and memory-layout upgrades**:
  - Migrated `rope` and `intervaltree` from AVL trees to B+ trees and moved `treemap` and `treeset` to a shared
    inline B-tree (`internal/btree`).
  - Replaced `linkedhashmap` and `linkedhashset` node allocations with paged arenas and moved `graph` and
    `labeledgraph` to flat edge arenas.
  - Compiled `ahocorasick` to a flat byte-class DFA, upgraded `heap` and `prioritymap` to 4-ary hole-sifting, and
    compacted `disjointset` and deque iterators.
  - Upgraded `hll` to sparse-to-dense representation with Ertl cardinality estimation and wire format v2, converted
    `hashring` and `trie` edges to structure-of-arrays layouts, and moved `bloom` and `countmin` to single-pass
    hashing with reclaiming `Clear` semantics.
- **Standard-library-idiomatic APIs and documentation**:
  - Exposed concrete generic types directly, harmonized iterator and predicate helpers, and updated documentation
    across `README.md`, `CONTRIBUTING.md`, `llms.txt`, and `skills/go-collections/SKILL.md`.

### Removed

- **Custom root collection interface hierarchy**: Removed `collections.Set`, `collections.Map`, `collections.Deque`,
  `collections.Queue`, and sibling interfaces in favor of concrete generic types and standard library interfaces.

### Fixed

- **Audit correctness, NaN, overflow, and lifecycle hardening**:
  - Fixed `NaN` comparator ordering, second-argument `NaN` guards, and strict-`<` `Difference` semantics across
    ordered sets, maps, graphs, and disjoint sets.
  - Added overflow guards in `bitset`, `hll`, and `countmin`, zeroed drained slots for GC reclamation, fixed
    read-path races and containment bugs, and hardened compaction edge cases.

## [0.3.0] - 2026-12-30

### Added

- **Five new data-structure packages**:
  - `ahocorasick`: Single-pass multi-pattern `Matcher` (`New`, `NewBytes`) with zero-allocation `Contains`,
    `ContainsString`, `Count`, `CountString`, `FindAll`, and `FindAllString`.
  - `hashring`: Deterministic weighted consistent-hashing `Ring` (`New`, `WithReplicas`, `DefaultReplicas`) with
    zero-allocation `Get`, `GetBytes`, `Has`, `Weight`, and `Len`, plus `Add`, `AddWeighted`, `Delete`, `Clear`,
    `GetN`, `GetNBytes`, and `Nodes`.
  - `rope`: AVL-balanced `Rope` augmented with byte length and newline counts for text editing (`New`, `Insert`,
    `Delete`, `Replace`, `Slice`, `Line`, `Lines`, `Chunks`, `ByteAt`, `LineStart`, `OffsetToLineCol`,
    `LineColToOffset`, `Clone`, and `Clear`).
  - `hll`: Mergeable, serializable HyperLogLog `Sketch` (`New`, `WithPrecision`, `FromBytes`, `ToBytes`) with
    zero-allocation `Add`, `AddString`, `AddHash`, and `Count`, plus `AddAll`, `Union`, `Compatible`, `Precision`,
    `Clone`, and `Clear`.
  - `countmin`: Mergeable, serializable Count-Min `Sketch` (`New`, `NewWithParams`, `FromBytes`, `ToBytes`) with
    saturating `uint64` counters, zero-allocation `Add`, `AddString`, `Estimate`, and `EstimateString`, plus `Total`,
    `Width`, `Depth`, `Union`, `Compatible`, `Clone`, and `Clear`.
- **Serializable Bloom filters and graph algorithms**:
  - `bloom`: Added deterministic, serializable `BytesFilter` (`NewBytes`, `NewBytesWithParams`, `FromBytes`, `ToBytes`,
    `Add`, `AddString`, `Has`, `HasString`, `Union`, `Clone`, and `Clear`) backed by pure-Go MurmurHash3-x64-128
    (`internal/dethash`).
  - `graph` and `labeledgraph`: Added `TopologicalSort`, `FindCycle`, `StronglyConnectedComponents`,
    `ConnectedComponents`, `Reachable`, `Ancestors`, unweighted `ShortestPath`, and weighted Dijkstra
    `ShortestPathDirected` and `ShortestPathUndirected`.
- **Collection API additions**:
  - `linkedhashmap` and `linkedhashset`: Added zero-allocation `Peek` and in-place evicting `SetEvict` and `AddEvict`.
  - `prioritymap`: Added `Values() iter.Seq[P]` and compile-time `collections.Map[K, P]` compliance.
  - `bitset`: Added word-level `Union`, zero-allocation `Intersects`, and `Clone`.
- **Fuzzing, algebraic laws, and supply chain verification**:
  - Added algebraic-law property suites (`Monoid`, `CommutativeMonoid`, `JoinSemilattice`, `DistributiveLattice`, and
    `MonoidHomomorphism`) in `internal/proptest` and nine native Go `Fuzz*` targets across binary decoders and core
    data structures.
  - Added CI and release gates verifying zero external runtime dependencies, zero `unsafe` imports, and
    cross-architecture (`386` and `wasip1/wasm`) compilation, OpenSSF Scorecard automation, and immutable GitHub
    Releases with an attested SPDX SBOM and SHA-256 checksums.

### Changed

- **Lazy zero default capacity**: Removed eager `DefaultCapacity = 10` allocations from `bimap`, `disjointset`,
  `multiset`, and `prioritymap` so plain `New()` calls avoid upfront bucket allocations.
- **Benchmarks and documentation**: Migrated all remaining benchmark suites to Go 1.24 `b.Loop()`, expanded algorithm
  and workload benchmarks, added `ExampleWithDegree` and concrete `trie` prefix examples, and synchronized
  `README.md`, `CONTRIBUTING.md`, `AGENTS.md`, `llms.txt`, and `skills/go-collections/SKILL.md` across all 24 public
  packages.

### Removed

- **Built-in wrappers and List interface**: Removed `hashmap`, `arraylist`, `linkedlist`, and `collections.List[T]`
  so the module focuses on high-value data structures and eight flat root interfaces.

### Fixed

- **Overflow, deserialization, and iteration hardening**:
  - Added overflow and dimension bounds guards in `hashring`, `labeledgraph` (Dijkstra path weights), `bloom`, `hll`,
    `countmin` (including `FromBytes` row-sum validation), and `multiset`.
  - Fixed mid-iteration `Clear` termination in `linkedhashmap`, preserved nested self-iteration flags in `ringbuffer`,
    `prioritymap`, `bimap`, and `multiset`, deferred empty-heap `AddAll` `heapify` for panic safety, made
    `trie.SliceMap` prefix iterators lazy when created empty, coalesced small `rope` leaves and cloned split
    substrings, and fixed a 32-bit constant overflow in `bloom` tests.

## [0.2.2] - 2026-12-29

### Added

- **Per-symbol runnable examples and algorithm showcases**:
  - Restored full per-exported-symbol `Example*` coverage across all 11 shrunken PR #113 and PR #114 packages and
    completed per-symbol examples across all seven `v0.2.x` packages.
  - Restored original `a88cfc9` scenario examples including the Sieve of Eratosthenes (`bitset`), Dijkstra's shortest
    path using `prioritymap`, Prim's Minimum Spanning Tree (`labeledgraph`), priority queue (`heap`), and LRU caches
    (`linkedhashmap` and `linkedhashset`).
  - Added algorithm and application showcase examples across every remaining package including Kruskal's MST
    (`disjointset`), Kahn's topological sort and BFS (`graph`), K-way merge (`heap`), monotonic deque (`arraydeque`),
    time-series queries (`treemap`), leaderboard queries (`treeset`), HTTP router (`trie`), and multi-key sorting
    (`comparator`).
- **Restored benchmark suites**:
  - Restored comprehensive Go 1.24 `b.Loop()` benchmarks with package-level sinks across all nine PR #113 packages.
  - Restored specialized benchmarks including `SetBits_Sparse`, `Higher`, `Between`, `PrimesLessThan`, `SetAll`,
    `First`, `RetainAll`, `PushFront`, `PeekBack`, `InsertRemoveMiddle`, `AddVertex_Preallocated`, `Vertices`, and
    `Predecessors`.

### Changed

- **Example documentation standard**: Codified the per-exported-symbol `Example*` requirement in `CONTRIBUTING.md` so
  future refactors preserve complete `pkg.go.dev` coverage.

## [0.2.1] - 2026-12-29

### Fixed

- **Ring buffer self-iteration safety**: Guarded `ringbuffer.PushAll` with panic-safe `inBulk` and `selfIter`
  snapshotting so `PushAll(r.Backward())` and `PushAll(r.All())` preserve element order when overwriting a full
  buffer.

### Changed

- **Hardened v0.2.0 test suites**:
  - Upgraded `prop_test.go` across `bloom`, `prioritymap`, `disjointset`, `bimap`, `ringbuffer`, `multiset`, and
    `intervaltree` to `t.Repeat`, `CountingComparator` comparison ceilings, `AssertZeroAllocsIter`, pointer
    GC-zeroing, `NaN` ordering, mid-iteration panic recovery, and `StandardSizes` empirical Big-O fits.
  - Added package-level sinks, `WithCapacity` growth comparisons, multi-size sub-benchmarks, and iterator scans across
    all seven `bench_test.go` suites.
  - Expanded `example_test.go` and focused edge-case unit tests including delete-triggered AVL rotations and
    same-start tie-breaking in `intervaltree`.

## [0.2.0] - 2026-12-29

### Added

- **Seven new generic data structures**:
  - `bloom`: Probabilistic `Filter[T]` using Go 1.24 `maphash.Comparable` with Kirsch-Mitzenmacher double hashing,
    Lemire range reduction, `New`, `NewWithParams`, `Clone`, and `Union`.
  - `prioritymap`: Indexed binary heap `PriorityMap[K, P]` supporting `O(log n)` insert, reprioritize, and delete by
    key (`New`, `NewMax`, and `NewFunc`).
  - `disjointset`: Union-find `DisjointSet[T]` with union by size, iterative path halving, and a usable zero value.
  - `bimap`: Bidirectional 1-to-1 `BiMap[K, V]` implementing `collections.Map[K, V]` with atomic displacement on
    `Set` and `O(1)` reverse lookup via `GetKey`, `HasValue`, and `DeleteValue`.
  - `ringbuffer`: Fixed-capacity overwriting `RingBuffer[T]` with branch-friendly wrap arithmetic and GC zeroing on
    pop and clear.
  - `multiset`: Hash-backed `MultiSet[T]` bag tracking positive element multiplicities with `AddN`, `DeleteN`,
    `DeleteAll`, `SetCount`, `UniqueLen`, `All`, and `Counts`.
  - `intervaltree`: Augmented AVL `Tree[K, V]` for half-open `[Start, End)` intervals ordered by `(Start, End)` with
    `maxEnd` subtree pruning for `Overlapping`, `HasOverlap`, and `Containing`.
- **Consumer agent skill and macro workloads**:
  - Added `skills/go-collections/SKILL.md` for consumer coding agents selecting and using packages.
  - Expanded `internal/workload` with memory-lifecycle checks for `bloom`, `prioritymap`, and `ringbuffer`, plus
    macro benchmarks for all seven new packages.

### Changed

- **Go 1.24 baseline**: Bumped `go.mod` to `go 1.24.0`, removed Go 1.23 from the CI test matrix, and removed the Go
  1.23 skip in `internal/proptest`.
- **Progressive-disclosure documentation**: Consolidated detailed architecture, contract, naming, and testing rules
  in `CONTRIBUTING.md`, slimmed `AGENTS.md` to always-on invariants with on-demand pointers, and tightened `llms.txt`
  into a link-first package index.

## [0.1.0] - 2026-12-29

### Added

- **Root collection interfaces**:
  - Nine flat generic interfaces in `collections` (`Set`, `SequencedSet`, `SortedSet`, `Map`, `SequencedMap`,
    `SortedMap`, `List`, `Deque`, and `Queue`) with no read-only and mutable split.
  - Go 1.23+ `iter.Seq` and `iter.Seq2` iterators, zero-allocation reads, zero-value safety, and comma-OK empty
    extraction and peek returns.
- **Sequence, deque, priority queue, and ordering packages**:
  - `arraydeque`: Dynamic ring-buffer `ArrayDeque[T]` implementing `collections.Deque[T]`.
  - `arraylist`: Slice-backed `ArrayList[T]` (`New` and `Wrap`) implementing `collections.List[T]`.
  - `linkedlist`: Doubly linked `LinkedList[T]` implementing `collections.List[T]` and `collections.Deque[T]`.
  - `heap`: Binary priority `Heap[T]` (`New`, `NewMax`, and `NewFunc`) implementing `collections.Queue[T]`.
  - `comparator`: Stateless `Comparator[T]` helpers (`NaturalOrder` and `Reverse`).
- **Set, map, prefix-tree, and graph packages**:
  - `hashset` and `hashmap`: Average `O(1)` `HashSet[T]` and `HashMap[K, V]` (`New` and `Wrap`).
  - `linkedhashset` and `linkedhashmap`: Encounter-ordered `LinkedHashSet[T]` and `LinkedHashMap[K, V]` (`New` and
    `NewLRU`) supporting insertion order, access order, and bounded `WithMaxElements` eviction.
  - `treeset` and `treemap`: B-tree `TreeSet[T]` and `TreeMap[K, V]` (`New` and `NewFunc`) implementing
    `collections.SortedSet` and `collections.SortedMap` with configurable `WithDegree`.
  - `bitset`: Word-aligned non-negative integer `BitSet` implementing `collections.SortedSet[int]` with `BitLen`,
    `FromBytes`, and `ToBytes`.
  - `trie`: Compressed radix `StringMap[V]`, `StringSet`, `SliceMap[E, V]`, and `SliceSet[E]` tries implementing
    `trie.Map` and `trie.Set` with prefix queries and `DeletePrefix`.
  - `graph` and `labeledgraph`: Separate compile-time `Undirected` and `Directed` graph types (`NewUndirected` and
    `NewDirected`), with `Edge[V, L]`, `SetLabel`, and `iter.Seq2[V, L]` adjacency iterators on labeled graphs.

[0.5.0]: https://github.com/lock14/collections/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/lock14/collections/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/lock14/collections/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/lock14/collections/compare/v0.2.2...v0.3.0
[0.2.2]: https://github.com/lock14/collections/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/lock14/collections/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/lock14/collections/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/lock14/collections/releases/tag/v0.1.0
