# Changelog

All notable changes to `github.com/lock14/collections` are documented in this file. This project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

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

[0.1.0]: https://github.com/lock14/collections/releases/tag/v0.1.0
