// Package disjointset provides a generic union-find (disjoint-set) data
// structure with union by size and path halving.
//
// [DisjointSet] tracks a partition of comparable elements into disjoint sets
// and implements [fmt.Stringer]. Choose disjointset for connected components,
// Kruskal's minimum spanning tree algorithm, equivalence-class merging, or
// incremental cycle detection.
//
// # Complexity
//
// Let α(n) be the inverse Ackermann function (effectively constant for all
// practical n):
//
//   - Add, Len, SetCount, Has: O(1)
//   - Find, Union, Connected, SetSize: amortized O(α(n))
//   - AddAll: average O(k) for k input elements
//   - Clear, All: O(n)
//
// # Construction and behavior
//
// Construct a set with [New] and optional non-generic [Option] values such as
// [WithCapacity]. The zero value is fully usable without initialization.
//
// [DisjointSet.Union] inserts absent endpoints automatically and returns true
// only when two distinct sets are merged. [DisjointSet.Add],
// [DisjointSet.AddAll], and [DisjointSet.Union] panic if given a NaN element.
// [DisjointSet.Find] and [DisjointSet.SetSize] return (zero, false) when the
// element is absent. [DisjointSet.Connected] returns false if either element
// is absent.
//
// # Concurrency
//
// [DisjointSet] is not safe for concurrent use without external
// synchronization.
package disjointset

import (
	"fmt"
	"iter"
	"strings"
)

var _ fmt.Stringer = (*DisjointSet[int])(nil)

// config holds configuration for a DisjointSet.
type config struct {
	capacity int
}

// Option configures a DisjointSet.
type Option func(*config)

// WithCapacity configures the initial preallocated capacity of the
// DisjointSet. Passing a negative capacity causes [New] to panic.
func WithCapacity(capacity int) Option {
	return func(cfg *config) {
		cfg.capacity = capacity
	}
}

// DisjointSet tracks a partition of comparable elements into disjoint sets
// using a dense forest with union by size and iterative path halving. Its zero
// value is ready to use.
type DisjointSet[T comparable] struct {
	index  map[T]int
	elems  []T
	parent []int // >= 0: parent index; < 0: root storing -size
	sets   int
}

// New creates a new DisjointSet configured by opts. It panics if capacity is
// negative or an option is nil.
func New[T comparable](opts ...Option) *DisjointSet[T] {
	cfg := &config{}
	for _, opt := range opts {
		if opt == nil {
			panic("disjointset: option cannot be nil")
		}
		opt(cfg)
	}
	if cfg.capacity < 0 {
		panic("disjointset: capacity cannot be negative")
	}
	return &DisjointSet[T]{
		index:  make(map[T]int, cfg.capacity),
		elems:  make([]T, 0, cfg.capacity),
		parent: make([]int, 0, cfg.capacity),
	}
}

func isNaN[T comparable](v T) bool {
	w := v
	return v != w
}

func (d *DisjointSet[T]) ensureIdx(x T) int {
	if isNaN(x) {
		panic("disjointset: element cannot be NaN")
	}
	if id, ok := d.index[x]; ok {
		return id
	}
	if d.index == nil {
		d.index = make(map[T]int)
	}
	id := len(d.elems)
	d.index[x] = id
	d.elems = append(d.elems, x)
	d.parent = append(d.parent, -1)
	d.sets++
	return id
}

// Add inserts x as a singleton set if it is not already present. It reports
// whether x was newly added. It panics if x is NaN.
func (d *DisjointSet[T]) Add(x T) bool {
	prev := len(d.parent)
	d.ensureIdx(x)
	return len(d.parent) > prev
}

// AddAll inserts all elements from seq as singleton sets. It is safe to pass
// d.All() to AddAll. It panics if any element is NaN.
func (d *DisjointSet[T]) AddAll(seq iter.Seq[T]) {
	for x := range seq {
		d.Add(x)
	}
}

// Union merges the sets containing a and b, adding either element as a
// singleton first if absent. It returns true if two distinct sets were merged,
// and false if a and b were already in the same set. It panics if either
// element is NaN.
func (d *DisjointSet[T]) Union(a, b T) bool {
	if isNaN(b) {
		panic("disjointset: element cannot be NaN")
	}
	ra := d.findIdx(d.ensureIdx(a))
	rb := d.findIdx(d.ensureIdx(b))
	if ra == rb {
		return false
	}
	if d.parent[ra] > d.parent[rb] {
		ra, rb = rb, ra
	}
	d.parent[ra] += d.parent[rb]
	d.parent[rb] = ra
	d.sets--
	return true
}

// Find returns the canonical representative of the set containing x and
// reports whether x is present.
func (d *DisjointSet[T]) Find(x T) (T, bool) {
	id, ok := d.index[x]
	if !ok {
		var zero T
		return zero, false
	}
	return d.elems[d.findIdx(id)], true
}

// Connected reports whether a and b are both present and belong to the same
// set.
func (d *DisjointSet[T]) Connected(a, b T) bool {
	ia, ok := d.index[a]
	if !ok {
		return false
	}
	ib, ok := d.index[b]
	if !ok {
		return false
	}
	return d.findIdx(ia) == d.findIdx(ib)
}

// SetSize returns the number of elements in the set containing x and reports
// whether x is present.
func (d *DisjointSet[T]) SetSize(x T) (int, bool) {
	id, ok := d.index[x]
	if !ok {
		return 0, false
	}
	return -d.parent[d.findIdx(id)], true
}

// Has reports whether x is present in the disjoint set.
func (d *DisjointSet[T]) Has(x T) bool {
	_, ok := d.index[x]
	return ok
}

// Len returns the total number of elements tracked across all sets.
func (d *DisjointSet[T]) Len() int {
	return len(d.elems)
}

// SetCount returns the number of disjoint sets.
func (d *DisjointSet[T]) SetCount() int {
	return d.sets
}

// All returns an iterator over all elements in insertion order. It stops
// immediately when yield returns false.
func (d *DisjointSet[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, elem := range d.elems {
			if !yield(elem) {
				return
			}
		}
	}
}

// Clear removes all elements and zeroes active backing element slots for
// garbage collection.
func (d *DisjointSet[T]) Clear() {
	clear(d.index)
	clear(d.elems)
	d.elems = d.elems[:0]
	d.parent = d.parent[:0]
	d.sets = 0
}

// String returns the elements formatted as [e1 e2 e3].
func (d *DisjointSet[T]) String() string {
	var b strings.Builder
	b.WriteByte('[')
	for i, e := range d.elems {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprint(&b, e)
	}
	b.WriteByte(']')
	return b.String()
}

func (d *DisjointSet[T]) findIdx(id int) int {
	for {
		p := d.parent[id]
		if p < 0 {
			return id
		}
		gp := d.parent[p]
		if gp < 0 {
			return p
		}
		d.parent[id] = gp
		id = gp
	}
}
