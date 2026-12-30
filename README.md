# Collections

[![Go Version](https://img.shields.io/github/go-mod/go-version/lock14/collections)](https://go.dev/)
[![Release](https://img.shields.io/github/v/release/lock14/collections?include_prereleases)](https://github.com/lock14/collections/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/lock14/collections/ci.yml?branch=main&label=CI)](https://github.com/lock14/collections/actions/workflows/ci.yml)
[![Benchmarks](https://img.shields.io/github/actions/workflow/status/lock14/collections/benchmark.yml?branch=main&label=Benchmarks)](https://github.com/lock14/collections/actions/workflows/benchmark.yml)
[![Security](https://img.shields.io/github/actions/workflow/status/lock14/collections/security.yml?branch=main&label=Security)](https://github.com/lock14/collections/actions/workflows/security.yml)
[![Coverage](https://img.shields.io/codecov/c/github/lock14/collections)](https://codecov.io/gh/lock14/collections)
[![Go Reference](https://pkg.go.dev/badge/github.com/lock14/collections.svg)](https://pkg.go.dev/github.com/lock14/collections)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)

Generic data structures and collection interfaces for Go 1.23 and later with zero external runtime dependencies. Every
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
	set := treeset.NewOrdered[int]()

	set.Add(5)
	set.Add(1)
	set.Add(10)

	for val := range set.All() {
		fmt.Println(val)
	}
}
```

## Core usage patterns

Configurable collections accept functional options (`Option`) and expose standard Go 1.23 `iter` iterators for
traversal:

- **Preallocate capacity, bulk-populate, or wrap existing storage**: Pass `WithCapacity(n)` to `New` on slice-backed,
  map-backed, or graph collections (such as `arraydeque.New`, `hashmap.New`, or `graph.New`) to avoid resize
  allocations. Populate collections and maps in bulk with `AddAll` and `PutAll`, or call `arraylist.Wrap` and
  `hashmap.Wrap` to adapt existing Go slices and maps without copying.
- **Configure ordering and B-tree degree**: Use `NewOrdered` for `cmp.Ordered` types, or pass `WithComparator` to `New`
  on `treemap`, `treeset`, and `heap` with helpers from `comparator` (`heap.Min` and `heap.Max` also accept `Option`
  values). Tune B-tree node fanout on `treemap` and `treeset` with `WithDegree(t)`.
- **Query ranges, neighbors, and bitsets**: Call `From`, `To`, and `Between` for half-open range iteration on
  `treemap.TreeMap`, `treeset.TreeSet`, and `bitset.BitSet`. Use `Lower`, `Floor`, `Ceiling`, and `Higher` for proximity
  lookups, and serialize integer bitsets with `bitset.FromBytes` and `BitSet.ToBytes`.
- **Match string and slice prefixes**: Construct mutable tries with `trie.NewMap` and `trie.NewSet` for strings or
  `trie.NewSliceMap` and `trie.NewSliceSet` for comparable slices. Query stored prefixes through read-only `trie.Map`
  and `trie.Set` views using `HasPrefix`, `KeysWithPrefix`, `LongestPrefixOf`, and `ShortestPrefixOf`.
- **Model undirected and directed graphs**: Build undirected graphs by default with `graph.New` and `labeledgraph.New`,
  or pass `WithDirected()` to create directed graphs. Traverse weighted or labeled edges without extra map lookups via
  `LabeledEdges`, `LabeledIncidentEdges`, `LabeledInEdges`, and `LabeledOutEdges`.
- **Preserve order and bound cache size**: `linkedhashmap.New` and `linkedhashset.New` default to `WithInsertionOrder()`.
  Combine `WithAccessOrder()` with `WithMaxElements(n)` to evict least recently used entries automatically.

## Package reference

The root [`collections`](https://pkg.go.dev/github.com/lock14/collections) package defines composable read-only and
mutable interfaces across sequence, set, and map families (including sequenced, sorted, and navigable extensions).
Concrete implementations live in dedicated subpackages:

| Package | Category | Primary type | Description |
| :--- | :--- | :--- | :--- |
| [`arraydeque`](https://pkg.go.dev/github.com/lock14/collections/arraydeque) | Queue and deque | `ArrayDeque[T]` | Double-ended queue backed by a dynamic ring buffer |
| [`arraylist`](https://pkg.go.dev/github.com/lock14/collections/arraylist) | List and stack | `ArrayList[T]` | Slice-backed dynamic list and stack (`New` and `Wrap`) |
| [`bitset`](https://pkg.go.dev/github.com/lock14/collections/bitset) | Set | `BitSet` | Word-aligned dense integer set implementing `MutableNavigableSet[int]` (`New` and `FromBytes`) |
| [`comparator`](https://pkg.go.dev/github.com/lock14/collections/comparator) | Ordering | `Comparator[T]` | Type-safe comparison helpers (`NaturalOrder` and `Reverse`) |
| [`graph`](https://pkg.go.dev/github.com/lock14/collections/graph) | Graph | `Graph[V]` | Directed and undirected graphs without edge labels (`WithDirected`) |
| [`hashmap`](https://pkg.go.dev/github.com/lock14/collections/hashmap) | Map | `HashMap[K, V]` | Generic wrapper around Go's built-in map (`New` and `Wrap`) |
| [`hashset`](https://pkg.go.dev/github.com/lock14/collections/hashset) | Set | `HashSet[T]` | Hash-backed unique element set |
| [`heap`](https://pkg.go.dev/github.com/lock14/collections/heap) | Priority queue | `Heap[T]` | Binary heap supporting `Min`, `Max`, `NewOrdered`, and custom comparators |
| [`labeledgraph`](https://pkg.go.dev/github.com/lock14/collections/labeledgraph) | Graph | `LabeledGraph[V, L]` | Directed and undirected graphs with typed edge labels (`WithDirected`) |
| [`linkedhashmap`](https://pkg.go.dev/github.com/lock14/collections/linkedhashmap) | Map | `LinkedHashMap[K, V]` | Hash map preserving insertion or access order with optional bounded eviction |
| [`linkedhashset`](https://pkg.go.dev/github.com/lock14/collections/linkedhashset) | Set | `LinkedHashSet[T]` | Hash set preserving insertion or access order with optional bounded eviction |
| [`linkedlist`](https://pkg.go.dev/github.com/lock14/collections/linkedlist) | List and deque | `LinkedList[T]` | Doubly linked list implementing `MutableList` and `MutableDeque` |
| [`treemap`](https://pkg.go.dev/github.com/lock14/collections/treemap) | Sorted map | `TreeMap[K, V]` | Sorted map backed by a B-tree (`WithDegree`) implementing `MutableNavigableMap` |
| [`treeset`](https://pkg.go.dev/github.com/lock14/collections/treeset) | Sorted set | `TreeSet[T]` | Sorted set backed by a B-tree (`WithDegree`) implementing `MutableNavigableSet` |
| [`trie`](https://pkg.go.dev/github.com/lock14/collections/trie) | Prefix tree | `StringMap`, `StringSet`, `SliceMap`, `SliceSet` | Concrete prefix tries for `string` and `[]E` slice keys implementing `Map`, `MutableMap`, `Set`, and `MutableSet` |

## Runtime behavior and concurrency

Collections align with Go's built-in slice and map semantics for allocation efficiency, error handling, and
concurrency:

- **Zero-allocation reads**: Read operations such as `Get`, `Contains`, `Peek`, `Size`, and `Empty` perform zero heap
  allocations.
- **Idiomatic panic and lookup semantics**: Out-of-bounds indexing (`Get`, `Set`, `Insert`, and `RemoveAt`) and
  empty-collection extraction (such as `Remove`, `Pop`, or `First`) panic, as do invalid constructor options.
  Missing-key lookups return `(zero, false)`, and targeted removals (`Map.Remove` and `Set.RemoveElement`) act as silent
  no-ops when absent.
- **External synchronization**: Collections aren't thread-safe by design, matching Go's built-in slices and maps.
  Protect concurrent access across goroutines with an external lock such as `sync.Mutex`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for architecture principles, local verification commands, and pull request
requirements.

## Security

Report security vulnerabilities privately according to [SECURITY.md](SECURITY.md).

## License

Apache 2.0. See [LICENSE](LICENSE).
