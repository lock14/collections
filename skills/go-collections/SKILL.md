---
name: go-collections
description: >-
  Choose and use github.com/lock14/collections generic Go 1.24+ data structures including sorted B-tree maps and sets,
  bounded LRU caches, 4-ary and indexed priority queues, Bloom filters, HyperLogLog, Count-Min sketches, DDSketch
  quantile estimators, Aho-Corasick pattern matchers, consistent hash rings, text ropes, union-find, bidirectional maps, multisets,
  interval trees, ring buffers, bitsets, radix tries, deques, and typed graphs. Use when a Go project
  needs these specialized structures or references github.com/lock14/collections. Do not add this dependency when
  built-in slices or maps suffice.
license: Apache-2.0
---

# Go collections skill

Use `github.com/lock14/collections` for Go 1.24+ data structures with zero external runtime dependencies,
zero-allocation read paths, and standard `iter.Seq` and `iter.Seq2` iterators. Keep ordinary slice and map code on
Go's built-in `[]T` and `map[K]V` unless you need specialized semantics.

## Install and inspect APIs

Add the module to a Go project and inspect exact package signatures on demand with `go doc`:

```bash
go get github.com/lock14/collections@latest
go doc github.com/lock14/collections/<pkg>
```

## Choose the right package

| Requirement | Package or built-in | Constructors |
| :--- | :--- | :--- |
| Plain indexed sequence or unordered map | Built-in `[]T`, `map[K]V` | Built-in literals or `make` |
| Bounded LRU cache or encounter-ordered map | `linkedhashmap` | `New`, `NewLRU` |
| Bounded LRU cache or encounter-ordered set | `linkedhashset` | `New`, `NewLRU` |
| Bidirectional 1-to-1 key-value lookup | `bimap` | `New` |
| Fixed-capacity overwriting ring buffer | `ringbuffer` | `New` |
| Large text editing and line and column indexing | `rope` | `New` |
| Priority queue or 4-ary heap | `heap` | `New`, `NewMax`, `NewFunc` |
| Indexed priority queue (update or delete by key) | `prioritymap` | `New`, `NewMax`, `NewFunc` |
| Union-find or connected components | `disjointset` | `New` |
| Element frequency counts or bag | `multiset` | `New` |
| Overlapping interval or point-in-range queries | `intervaltree` | `New`, `NewFunc` |
| Sorted map with range or proximity queries | `treemap` | `New`, `NewFunc` |
| Sorted set with range or proximity queries | `treeset` | `New`, `NewFunc` |
| Dense non-negative integer set or bit vector | `bitset` | `New` |
| Probabilistic membership prefilter | `bloom` | `New`, `NewWithParams`, `NewBytes`, `NewBytesWithParams` |
| Mergeable cardinality estimation | `hll` | `New` |
| Mergeable frequency estimation | `countmin` | `New`, `NewWithParams` |
| Mergeable quantile or percentile estimation (p50, p95, p99) | `ddsketch` | `New` |
| Single-pass or streaming multi-pattern scanning | `ahocorasick` | `New`, `NewBytes` |
| Deterministic consistent hash sharding | `hashring` | `New` |
| Prefix lookup, zero-alloc byte reads, autocomplete, or prefix delete | `trie` | `NewMap`, `NewSet`, `NewSliceMap`, `NewSliceSet` |
| FIFO queue or indexed double-ended ring buffer | `arraydeque` | `New` |
| Unlabeled undirected or directed graph | `graph` | `NewUndirected`, `NewDirected` |
| Edge-labeled or weighted graph | `labeledgraph` | `NewUndirected`, `NewDirected` |
| Hash-backed unique element set | `hashset` | `New` |

## Core idioms and gotchas

- **Concrete types and standard library interfaces**:
  - Packages expose concrete generic types directly.
  - Serializers implement `encoding.BinaryMarshaler`, `encoding.BinaryUnmarshaler`, and `encoding.BinaryAppender`.
  - `rope.Rope` implements `io.Writer`, `io.StringWriter`, `io.ByteWriter`, `io.WriterTo`, and `io.ReaderAt`.
- **Set operations**:
  - `AddAll`, `DeleteAll`, and `HasAll` take `iter.Seq[T]`.
  - `DeleteFunc` and `RetainFunc` take `func(T) bool` (panicking on `nil`).
  - `Union`, `Intersect`, `Difference`, and `Equal` operate on same-type `*S` sets and treat `nil` as empty.
- **Empty check**: Use `Len() == 0` to test whether a collection is empty.
- **Idiomatic method names**:
  - Sets and maps: `Add`, `Set`, `Get`, `Has`, and `Delete`. Use `AddAll` and `SetAll` for bulk inserts.
  - Sequences: `PushFront`, `PopFront`, `PushBack`, `PopBack`, `PeekFront`, and `PeekBack`.
  - Priority queues: `Push`, `Pop`, and `Peek`.
  - Bitsets: `BitLen` reports bit width.
  - Graphs: `VertexCount`, `EdgeCount`, `HasVertex`, `HasEdge`, `DeleteVertex`, and `DeleteEdge`.
- **Comma-OK empty returns**:
  - Empty extractions return `(zero, false)` or `(zero, zero, false)`.
  - This covers `Pop`, `Peek`, `PopFront`, `PopBack`, `PeekFront`, and `PeekBack`.
  - Ordered lookups follow the same rule: `First`, `Last`, `PopFirst`, and `PopLast`.
  - `labeledgraph` `SetLabel` returns `bool`, and deleting an absent item is a silent no-op.
- **Zero-value safety**:
  - Non-comparator types without required parameters work immediately at their zero value.
  - Initialized-only types treat zero-value reads as empty and panic on mutation until constructed.
  - This applies to `treemap.TreeMap`, `treeset.TreeSet`, `heap.Heap`, `prioritymap.PriorityMap`, and
    `intervaltree.Tree`.
  - It also applies to `bloom.Filter`, `bloom.BytesFilter`, `ringbuffer.RingBuffer`, and `countmin.Sketch`.
  - Zero-value `hll.Sketch` and `ddsketch.Sketch` are ready to use at their default parameters.
- **Non-generic options**:
  - Pass sizing options without type parameters: `WithCapacity(n)`, `WithMaxElements(n)`, `WithReplicas(n)`,
    `WithPrecision(p)`, `WithRelativeAccuracy(a)`, and `WithMaxBins(b)`.
  - Pass ordering options without type parameters: `WithAccessOrder()` and `WithInsertionOrder()`. Use `NewFunc` for
    a custom comparator.
- **Typed graphs**:
  - `graph` and `labeledgraph` encode directedness directly in the `Undirected` and `Directed` types.
  - `labeledgraph` neighbor iterators (`Neighbors`, `Successors`, `Predecessors`) return `iter.Seq2[V, L]`. Callers
    can range over either neighbor alone or neighbor and label.
- **Single-threaded contract**: Collections are not safe for concurrent use without external synchronization such as
  `sync.Mutex` or `sync.RWMutex`. Immutable `ahocorasick.Matcher` is safe for concurrent read-only use.

## Common patterns

Use these minimal Go 1.24+ idioms as starting templates:

```go
// Bounded LRU cache (zero-allocation hit path).
cache := linkedhashmap.NewLRU[string, []byte](1024, linkedhashmap.WithCapacity(1024))
cache.Set("k", []byte("v"))
if val, ok := cache.Get("k"); ok {
	_ = val
}

// Custom-comparator min-heap (use New or NewMax for cmp.Ordered types).
type job struct {
	priority int
	id       string
}
pq := heap.NewFunc[job](func(a, b job) int {
	return cmp.Compare(a.priority, b.priority)
})
pq.Push(job{priority: 1, id: "alpha"})
if next, ok := pq.Pop(); ok {
	_ = next
}

// Weighted directed graph traversal yielding (neighbor, weight) pairs.
g := labeledgraph.NewDirected[string, int]()
g.AddEdge("A", "B", 4)
for to, weight := range g.Successors("A") {
	fmt.Printf("A -> %s (%d)\n", to, weight)
}
```
