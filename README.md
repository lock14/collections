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

Configurable collections accept non-generic `Option` values and expose standard Go 1.24 `iter` iterators. Prefer
built-in `[]T` and `map[K]V` unless you need specialized semantics or shared `collections` interfaces.

Preallocate capacity, bulk-populate collections, and configure custom ordering or B-tree degree via constructors:

```go
m := treemap.New[string, int](treemap.WithDegree(16))
m.SetAll(pairs) // bulk-insert from iter.Seq2[string, int]

// Or construct with a custom comparator function:
rev := treemap.NewFunc[string, int](comparator.Reverse[string]())
```

Ordered collections support half-open range queries (`From`, `To`, `Between`). They also provide proximity lookups
(`Lower`, `Floor`, `Ceiling`, `Higher`). Call `linkedhashmap.NewLRU` or `linkedhashset.NewLRU` to bound cache size:

```go
cache := linkedhashmap.NewLRU[string, []byte](1024, linkedhashmap.WithCapacity(1024))
cache.Set("session", []byte("ok"))
val, ok := cache.Get("session")
```

For probabilistic membership checks, size a filter from expected item count and false positive rate:

```go
filter := bloom.New[string](10_000, 0.01)
filter.Add("alpha")
seen := filter.Has("alpha") // true; may return false positives, never false negatives
```

Additional specialized packages follow consistent patterns:

- **Serializable Bloom filters**: Use `bloom.BytesFilter` with `bloom.NewBytes`, `ToBytes`, and `bloom.FromBytes` for
  deterministic cross-process storage of `[]byte` and `string` keys.
- **Bitsets**: Call `From`, `To`, and `Between` on `bitset.BitSet` for range iteration. Read bit width with `BitLen`
  and serialize with `ToBytes` or `bitset.FromBytes`.
- **Radix tries**: Build string tries with `trie.NewMap` or `trie.NewSet`, and slice tries with `trie.NewSliceMap` or
  `trie.NewSliceSet`. Query prefixes via `HasPrefix`, `KeysWithPrefix`, `LongestPrefixOf`, and `DeletePrefix`.
- **Graphs**: Construct unlabeled graphs with `graph.NewUndirected` or `graph.NewDirected`, and labeled graphs with
  `labeledgraph`. Range over `Neighbors`, `Successors`, `Predecessors`, or `Edges`.

## Package reference

The root [`collections`](https://pkg.go.dev/github.com/lock14/collections) package defines eight flat generic
interfaces across sets, maps, and sequences:

- **Sets**: `Set`, `SequencedSet`, and `SortedSet`.
- **Maps**: `Map`, `SequencedMap`, and `SortedMap`.
- **Sequences**: `Deque` and `Queue`.

Concrete implementations live in dedicated subpackages:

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
- **Zero-value safety**:
  - Parameterless types work immediately at their zero value.
  - Initialized-only types treat zero-value reads as empty and panic on mutation. These include `treemap`, `treeset`,
    `heap`, `prioritymap`, and `intervaltree`.
  - Required-parameter types follow the same rule: `bloom`, `ringbuffer`, `hll`, and `countmin`.
- **Comma-OK empty returns**:
  - Empty extractions return `(zero, false)` or `(zero, zero, false)` instead of panicking.
  - This covers `Pop`, `Peek`, `PopFront`, `PopBack`, `PeekFront`, and `PeekBack`.
  - Ordered removals follow the same rule: `First`, `Last`, `PopFirst`, and `PopLast`.
  - Targeted removals such as `Delete`, `DeleteVertex`, and `DeleteEdge` act as silent no-ops when absent.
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
