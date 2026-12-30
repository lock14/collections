# Changelog

All notable changes to `github.com/lock14/collections` are documented in this file. This project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-11-30

### Added

- **Root collection interfaces**:
  - Composable read-only and mutable generic interfaces for `Iterable`, `Collection`, `List`, `Queue`, `Stack`, `Deque`,
    `Set`, `SequencedSet`, `SortedSet`, `NavigableSet`, `Map`, `SequencedMap`, `SortedMap`, and `NavigableMap`.
  - Range-over-function iterators (`iter.Seq` and `iter.Seq2`) across forward, reverse (`Backward`), key, value, and
    half-open `[from, to)` views, plus bulk `AddAll` and `PutAll` mutations.
- **Sequence, queue, stack, and priority packages**:
  - `arraydeque`: Dynamic ring-buffer `ArrayDeque[T]` implementing `MutableDeque`.
  - `arraylist`: Slice-backed `ArrayList[T]` (`New` and `Wrap`) implementing `MutableList` (`Get`, `Set`, `Insert`,
    `RemoveAt`, `Backward`) and `MutableStack`.
  - `linkedlist`: Doubly linked `LinkedList[T]` implementing `MutableList` and `MutableDeque`.
  - `heap`: Binary priority `Heap[T]` (`Min`, `Max`, `NewOrdered`, and `New` with `WithComparator`).
  - `comparator`: Stateless `Comparator[T]` helpers (`NaturalOrder` and `Reverse`).
- **Set, map, prefix-tree, and graph packages**:
  - `hashset` and `hashmap`: Average `O(1)` `HashSet[T]` and `HashMap[K, V]` (`New` and `Wrap`).
  - `linkedhashset` and `linkedhashmap`: Encounter-ordered `LinkedHashSet[T]` and `LinkedHashMap[K, V]` supporting
    insertion order, access order, and bounded `WithMaxElements` eviction.
  - `treeset` and `treemap`: B-tree backed `TreeSet[T]` and `TreeMap[K, V]` implementing `MutableNavigableSet` and
    `MutableNavigableMap` with configurable `WithDegree`.
  - `bitset`: Word-aligned non-negative integer `BitSet` implementing `MutableNavigableSet[int]` with `FromBytes` and
    `ToBytes` serialization.
  - `trie`: Exported concrete `StringMap[V]`, `StringSet`, `SliceMap[E, V]`, and `SliceSet[E]` prefix tries implementing
    read-only (`Map`, `Set`) and mutable (`MutableMap`, `MutableSet`) interfaces for `string` and `[]E` slice keys.
  - `graph` and `labeledgraph`: Undirected and directed `Graph[V]` and `LabeledGraph[V, L]` adjacency structures with
    `Edge[V, L]` and `LabeledEdges`, `LabeledIncidentEdges`, `LabeledInEdges`, and `LabeledOutEdges` iterators.

[0.1.0]: https://github.com/lock14/collections/releases/tag/v0.1.0
