# Changelog

All notable changes to `github.com/lock14/collections` are documented in this file. This project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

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

[0.2.2]: https://github.com/lock14/collections/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/lock14/collections/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/lock14/collections/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/lock14/collections/releases/tag/v0.1.0
