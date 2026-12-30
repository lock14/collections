# Collections

[![Go Version](https://img.shields.io/github/go-mod/go-version/lock14/collections)](https://go.dev/)
[![Release](https://img.shields.io/github/v/release/lock14/collections?include_prereleases)](https://github.com/lock14/collections/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/lock14/collections/ci.yml?branch=main&label=CI)](https://github.com/lock14/collections/actions/workflows/ci.yml)
[![Benchmarks](https://img.shields.io/github/actions/workflow/status/lock14/collections/benchmark.yml?branch=main&label=Benchmarks)](https://github.com/lock14/collections/actions/workflows/benchmark.yml)
[![Security](https://img.shields.io/github/actions/workflow/status/lock14/collections/security.yml?branch=main&label=Security)](https://github.com/lock14/collections/actions/workflows/security.yml)
[![OpenSSF Scorecard](https://img.shields.io/ossf-scorecard/github.com/lock14/collections?label=OpenSSF%20Scorecard)](https://scorecard.dev/viewer/?uri=github.com/lock14/collections)
[![Coverage](https://img.shields.io/codecov/c/github/lock14/collections)](https://codecov.io/gh/lock14/collections)
[![Go Reference](https://pkg.go.dev/badge/github.com/lock14/collections.svg)](https://pkg.go.dev/github.com/lock14/collections)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)

Generic data structures and collection interfaces for Go 1.24 and later with zero external runtime dependencies. Every
package avoids interface boxing and runtime type assertions while providing zero-allocation read paths and standard Go
range-over-function iterators.

## Quick start

Install the module with `go get`:

```bash
go get github.com/lock14/collections
```

Create a sorted `TreeSet` and iterate over its elements in ascending order:

```go
package main

import (
	"fmt"

	"github.com/lock14/collections/treeset"
)

func main() {
	set := treeset.New[int]()

	set.Add(5)
	set.Add(1)
	set.Add(10)

	for val := range set.All() {
		fmt.Println(val)
	}
}
```

## Core usage patterns

Configurable collections accept non-generic functional options (`Option`) and expose standard Go 1.24 `iter` iterators
for traversal:

- **Preallocate capacity and bulk-populate**: Pass `WithCapacity(n)` to `New` on slice-backed, map-backed, or graph
  collections (such as `arraydeque.New`, `hashset.New`, or `graph.NewUndirected`) to avoid resize allocations. Populate
  collections and maps in bulk with `AddAll` and `SetAll`. Prefer built-in `[]T` and `map[K]V` when you do not need
  specialized semantics or `collections` interfaces.
- **Configure ordering and B-tree degree**: Use `New` for `cmp.Ordered` types, or call `NewFunc` with a custom
  comparator function from package `comparator` (`heap.NewMax` constructs a max-heap for `cmp.Ordered` elements). Tune
  B-tree node fanout on `treemap` and `treeset` with `WithDegree(t)`.
- **Prefilter membership checks**: Construct a probabilistic `bloom.Filter` with `bloom.New` from an expected item
  count and target false positive rate, or `bloom.NewWithParams` for exact dimensions, and merge cloned shards with
  `Union`. For deterministic cross-process serialization over `[]byte` and `string` keys, use `bloom.BytesFilter`
  (`bloom.NewBytes`, `ToBytes`, and `bloom.FromBytes`).
- **Query ranges, neighbors, and bitsets**: Call `From`, `To`, and `Between` for half-open range iteration on
  `treemap.TreeMap`, `treeset.TreeSet`, and `bitset.BitSet`. Use `Lower`, `Floor`, `Ceiling`, and `Higher` for proximity
  lookups, read the bit length with `BitLen`, and serialize integer bitsets with `bitset.FromBytes` and
  `BitSet.ToBytes`.
- **Match string and slice prefixes**: Construct tries with `trie.NewMap` and `trie.NewSet` for strings or
  `trie.NewSliceMap` and `trie.NewSliceSet` for comparable slices. Program against `trie.Map` and `trie.Set` using
  `HasPrefix`, `KeysWithPrefix`, `LongestPrefixOf`, `ShortestPrefixOf`, and `DeletePrefix`.
- **Model undirected and directed graphs**: Build undirected graphs with `graph.NewUndirected` and
  `labeledgraph.NewUndirected`, or directed graphs with `graph.NewDirected` and `labeledgraph.NewDirected`. Traverse
  labeled neighbors with `Neighbors`, `Successors`, and `Predecessors` (yielding neighbor and label pairs via
  `iter.Seq2`), or iterate every edge as `Edge[V, L]` via `Edges`.
- **Preserve order and bound cache size**: `linkedhashmap.New` and `linkedhashset.New` preserve insertion order by
  default. Call `NewLRU` for a bounded access-ordered cache, or combine `WithAccessOrder()` with `WithMaxElements(n)`.

## Package reference

The root [`collections`](https://pkg.go.dev/github.com/lock14/collections) package defines eight flat generic interfaces
across sets (`Set`, `SequencedSet`, `SortedSet`), maps (`Map`, `SequencedMap`, `SortedMap`), and sequences (`Deque`,
`Queue`). Concrete implementations live in dedicated subpackages:

| Package | Category | Primary type | Description |
| :--- | :--- | :--- | :--- |
| [`ahocorasick`](https://pkg.go.dev/github.com/lock14/collections/ahocorasick) | Pattern matching | `Matcher` | Single-pass multi-pattern byte and string matcher with zero-allocation reads (`New` and `NewBytes`) |
| [`arraydeque`](https://pkg.go.dev/github.com/lock14/collections/arraydeque) | Deque | `ArrayDeque[T]` | Ring-buffer deque implementing `collections.Deque[T]` (`New`) |
| [`bimap`](https://pkg.go.dev/github.com/lock14/collections/bimap) | Bidirectional map | `BiMap[K, V]` | 1-to-1 bidirectional hash map implementing `collections.Map[K, V]` (`New`) |
| [`bitset`](https://pkg.go.dev/github.com/lock14/collections/bitset) | Set | `BitSet` | Word-aligned dense integer set implementing `collections.SortedSet[int]` (`New` and `FromBytes`) |
| [`bloom`](https://pkg.go.dev/github.com/lock14/collections/bloom) | Probabilistic set | `Filter[T]`, `BytesFilter` | Generic `maphash.Comparable` filter and deterministic serializable `[]byte` and `string` filter (`New`, `NewWithParams`, `NewBytes`, `NewBytesWithParams`, `FromBytes`) |
| [`comparator`](https://pkg.go.dev/github.com/lock14/collections/comparator) | Ordering | `Comparator[T]` | Type-safe comparison helpers (`NaturalOrder` and `Reverse`) |
| [`countmin`](https://pkg.go.dev/github.com/lock14/collections/countmin) | Probabilistic sketch | `Sketch` | Mergeable serializable Count-Min Sketch for frequency estimation (`New`, `NewWithParams`, `FromBytes`) |
| [`disjointset`](https://pkg.go.dev/github.com/lock14/collections/disjointset) | Partition | `DisjointSet[T]` | Union-find structure with union by size and path halving (`New`) |
| [`graph`](https://pkg.go.dev/github.com/lock14/collections/graph) | Graph | `Undirected[V]`, `Directed[V]` | Unlabeled graphs with topo sort, cycle detection, SCC, components, and BFS shortest paths (`NewUndirected`, `NewDirected`) |
| [`hashring`](https://pkg.go.dev/github.com/lock14/collections/hashring) | Consistent hashing | `Ring` | Deterministic weighted consistent hash ring with zero-allocation lookups (`New`) |
| [`hashset`](https://pkg.go.dev/github.com/lock14/collections/hashset) | Set | `HashSet[T]` | Hash-backed unique element set implementing `collections.Set[T]` (`New`) |
| [`heap`](https://pkg.go.dev/github.com/lock14/collections/heap) | Priority queue | `Heap[T]` | Binary heap implementing `collections.Queue[T]` (`New`, `NewMax`, and `NewFunc`) |
| [`hll`](https://pkg.go.dev/github.com/lock14/collections/hll) | Probabilistic sketch | `Sketch` | Mergeable serializable HyperLogLog cardinality estimator (`New` and `FromBytes`) |
| [`intervaltree`](https://pkg.go.dev/github.com/lock14/collections/intervaltree) | Interval tree | `Tree[K, V]` | Augmented AVL tree for half-open `[Start, End)` overlap and point queries (`New` and `NewFunc`) |
| [`labeledgraph`](https://pkg.go.dev/github.com/lock14/collections/labeledgraph) | Graph | `Undirected[V, L]`, `Directed[V, L]` | Labeled graphs with topo sort, cycle detection, SCC, components, and Dijkstra shortest paths (`NewUndirected`, `NewDirected`) |
| [`linkedhashmap`](https://pkg.go.dev/github.com/lock14/collections/linkedhashmap) | Map | `LinkedHashMap[K, V]` | Sequenced map with insertion or access order (`New` and `NewLRU`) |
| [`linkedhashset`](https://pkg.go.dev/github.com/lock14/collections/linkedhashset) | Set | `LinkedHashSet[T]` | Sequenced set with insertion or access order (`New` and `NewLRU`) |
| [`multiset`](https://pkg.go.dev/github.com/lock14/collections/multiset) | Multiset | `MultiSet[T]` | Hash-backed bag tracking positive element multiplicities (`New`) |
| [`prioritymap`](https://pkg.go.dev/github.com/lock14/collections/prioritymap) | Priority queue | `PriorityMap[K, P]` | Indexed binary heap implementing `collections.Map[K, P]` with reprioritization and deletion by key (`New`, `NewMax`, and `NewFunc`) |
| [`ringbuffer`](https://pkg.go.dev/github.com/lock14/collections/ringbuffer) | Circular buffer | `RingBuffer[T]` | Fixed-capacity overwriting ring buffer (`New`) |
| [`rope`](https://pkg.go.dev/github.com/lock14/collections/rope) | Text rope | `Rope` | AVL-balanced text rope with byte-offset and line and column indexing (`New`) |
| [`treemap`](https://pkg.go.dev/github.com/lock14/collections/treemap) | Sorted map | `TreeMap[K, V]` | B-tree sorted map implementing `collections.SortedMap[K, V]` (`New` and `NewFunc`) |
| [`treeset`](https://pkg.go.dev/github.com/lock14/collections/treeset) | Sorted set | `TreeSet[T]` | B-tree sorted set implementing `collections.SortedSet[T]` (`New` and `NewFunc`) |
| [`trie`](https://pkg.go.dev/github.com/lock14/collections/trie) | Prefix tree | `StringMap`, `StringSet`, `SliceMap`, `SliceSet` | Compressed radix tries for `string` and `[]E` keys implementing `trie.Map` and `trie.Set` (`NewMap`, `NewSet`, `NewSliceMap`, `NewSliceSet`) |

## Runtime behavior and concurrency

Collections align with Go's built-in slice and map semantics for allocation efficiency, zero-value behavior, error
handling, and concurrency:

- **Zero-allocation reads**: Read operations such as `Get`, `Has`, `Peek`, and `Len` perform zero heap allocations.
- **Zero-value safety**: Non-comparator types without required parameters are immediately usable at their zero value.
  Comparator-backed and initialized-only types (`treemap`, `treeset`, `heap`, `bloom`, `prioritymap`, `ringbuffer`,
  `intervaltree`, `hll`, and `countmin`) treat zero-value reads as empty and panic clearly on mutation.
- **Comma-OK empty returns**: Empty extractions and peeks (`Pop`, `Peek`, `PopFront`, `PopBack`, `PeekFront`, `PeekBack`,
  `First`, `Last`, `PopFirst`, and `PopLast`) return `(zero, false)` or `(zero, zero, false)` instead of panicking.
  Targeted removals (`Delete`, `DeleteVertex`, and `DeleteEdge`) act as silent no-ops when absent.
- **Idiomatic panics**: Out-of-bounds indexing (`Get` and `Set`), invalid constructor options, and mutating a zero-value
  comparator-backed or initialized-only collection panic with a clear error message.
- **External synchronization**: Collections are not thread-safe by design, matching Go's built-in slices and maps.
  Protect concurrent access across goroutines with an external lock such as `sync.Mutex`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for architecture principles, local verification commands, and pull request
requirements.

## Security

Report security vulnerabilities privately according to [SECURITY.md](SECURITY.md).

## License

Apache 2.0. See [LICENSE](LICENSE).
