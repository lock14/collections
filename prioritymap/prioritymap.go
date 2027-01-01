// Package prioritymap provides a generic indexed 4-ary heap priority queue.
//
// [PriorityMap] maps unique comparable keys to priorities with O(log n)
// insertion, arbitrary-key reprioritization, and arbitrary-key deletion. It
// implements [fmt.Stringer]. Choose prioritymap for schedulers, Dijkstra's
// algorithm, A* search, or timers where an existing key's priority changes or
// needs cancellation. For a plain priority queue without key lookup or
// reprioritization, use package heap.
//
// # Complexity
//
//   - Set, Pop, Delete: O(log n)
//   - SetAll: O(k log(n + k)) for k input entries
//   - Get, Has, Peek, Len: O(1)
//   - Clear, All, Keys, Values: O(n)
//
// # Construction and behavior
//
// Construct a min-priority map or max-priority map for [cmp.Ordered]
// priorities with [New] or [NewMax], or supply a custom comparator via
// [NewFunc]. All constructors accept non-generic [Option] values such as
// [WithCapacity].
//
// Zero-value reads (Get, Has, Peek, Pop, Delete, Len, All, Keys, Values,
// Clear, String) behave safely as an empty map. Mutating a zero-value
// [PriorityMap] via Set or non-empty SetAll panics because no comparator is
// configured. [PriorityMap.Set] and [PriorityMap.SetAll] also panic if a key
// is NaN. [PriorityMap.Peek] and [PriorityMap.Pop] return
// (zero, zero, false) when empty. [PriorityMap.Delete] is a silent no-op when
// the key is absent. [PriorityMap.All], [PriorityMap.Keys], and
// [PriorityMap.Values] yield items in internal heap order rather than priority
// order.
//
// # Concurrency
//
// [PriorityMap] is not safe for concurrent use without external
// synchronization.
package prioritymap

import (
	"cmp"
	"fmt"
	"iter"
	"strings"
)

var _ fmt.Stringer = (*PriorityMap[int, int])(nil)

// config holds configuration for a PriorityMap.
type config struct {
	capacity int
}

// Option configures a PriorityMap.
type Option func(*config)

// WithCapacity configures the initial preallocated capacity of the
// PriorityMap. Passing a negative capacity causes constructors to panic.
func WithCapacity(capacity int) Option {
	return func(cfg *config) {
		cfg.capacity = capacity
	}
}

type entry[K comparable, P any] struct {
	key      K
	priority P
}

// PriorityMap is an indexed 4-ary heap mapping unique comparable keys to
// priorities. Zero-value reads behave safely as an empty map; construct with
// New, NewMax, or NewFunc before inserting entries.
type PriorityMap[K comparable, P any] struct {
	entries  []entry[K, P]
	index    map[K]int
	cmp      func(a, b P) int
	inBulk   bool
	selfIter bool
}

// New creates a min-priority map for cmp.Ordered priorities using natural
// ordering. It panics if capacity is negative or an option is nil.
func New[K comparable, P cmp.Ordered](opts ...Option) *PriorityMap[K, P] {
	return NewFunc[K](cmp.Compare[P], opts...)
}

// NewMax creates a max-priority map for cmp.Ordered priorities using reversed
// natural ordering. It panics if capacity is negative or an option is nil.
func NewMax[K comparable, P cmp.Ordered](opts ...Option) *PriorityMap[K, P] {
	return NewFunc[K](func(a, b P) int { return cmp.Compare(b, a) }, opts...)
}

// NewFunc creates a PriorityMap ordered by cmpFunc. It panics if cmpFunc is
// nil, if capacity is negative, or if an option is nil.
func NewFunc[K comparable, P any](cmpFunc func(a, b P) int, opts ...Option) *PriorityMap[K, P] {
	if cmpFunc == nil {
		panic("prioritymap: comparator cannot be nil")
	}
	cfg := &config{}
	for _, opt := range opts {
		if opt == nil {
			panic("prioritymap: option cannot be nil")
		}
		opt(cfg)
	}
	if cfg.capacity < 0 {
		panic("prioritymap: capacity cannot be negative")
	}
	return &PriorityMap[K, P]{
		entries: make([]entry[K, P], 0, cfg.capacity),
		index:   make(map[K]int, cfg.capacity),
		cmp:     cmpFunc,
	}
}

func isNaN[T comparable](v T) bool {
	w := v
	return v != w
}

// Set inserts key with priority, or updates its priority and restores heap
// order if key is already present. It panics if the map was not initialized
// with a comparator or if key is NaN.
func (p *PriorityMap[K, P]) Set(key K, priority P) {
	if p.cmp == nil {
		panic("prioritymap: comparator is nil; construct with New, NewMax, or NewFunc")
	}
	if isNaN(key) {
		panic("prioritymap: key cannot be NaN")
	}
	if i, ok := p.index[key]; ok {
		oldPriority := p.entries[i].priority
		p.entries[i].priority = priority
		if c := p.cmp(priority, oldPriority); c < 0 {
			p.siftUp(i)
		} else if c > 0 {
			p.siftDown(i)
		}
		return
	}
	i := len(p.entries)
	p.entries = append(p.entries, entry[K, P]{key: key, priority: priority})
	p.index[key] = i
	p.siftUp(i)
}

// SetAll inserts or updates all key-priority pairs yielded by seq. It is safe
// to pass p.All() to SetAll. It panics if the map is uninitialized and seq is
// non-empty.
func (p *PriorityMap[K, P]) SetAll(seq iter.Seq2[K, P]) {
	prevBulk, prevSelf := p.inBulk, p.selfIter
	p.inBulk = true
	p.selfIter = false
	defer p.restoreBulk(prevBulk, prevSelf)

	var snapshot []entry[K, P]
	buffered := false
	for k, pr := range seq {
		if buffered || p.selfIter {
			buffered = true
			if snapshot == nil {
				snapshot = make([]entry[K, P], 0, len(p.entries))
			}
			snapshot = append(snapshot, entry[K, P]{key: k, priority: pr})
			continue
		}
		p.Set(k, pr)
	}
	for _, e := range snapshot {
		p.Set(e.key, e.priority)
	}
}

func (p *PriorityMap[K, P]) restoreBulk(prevBulk, prevSelf bool) {
	p.inBulk = prevBulk
	p.selfIter = prevSelf
}

// Get returns the priority associated with key and reports whether key was
// present.
func (p *PriorityMap[K, P]) Get(key K) (P, bool) {
	var zero P
	i, ok := p.index[key]
	if !ok {
		return zero, false
	}
	return p.entries[i].priority, true
}

// Has reports whether key is present in the map.
func (p *PriorityMap[K, P]) Has(key K) bool {
	_, ok := p.index[key]
	return ok
}

// Peek returns the highest-priority key-priority pair without removing it. It
// returns (zero, zero, false) when the map is empty.
func (p *PriorityMap[K, P]) Peek() (K, P, bool) {
	if len(p.entries) == 0 {
		var zeroK K
		var zeroP P
		return zeroK, zeroP, false
	}
	e := p.entries[0]
	return e.key, e.priority, true
}

// Pop removes and returns the highest-priority key-priority pair. It returns
// (zero, zero, false) when the map is empty.
func (p *PriorityMap[K, P]) Pop() (K, P, bool) {
	if len(p.entries) == 0 {
		var zeroK K
		var zeroP P
		return zeroK, zeroP, false
	}
	top := p.entries[0]
	p.removeAt(0)
	return top.key, top.priority, true
}

// Delete removes key from the map. It is a silent no-op if key is absent.
func (p *PriorityMap[K, P]) Delete(key K) {
	i, ok := p.index[key]
	if !ok {
		return
	}
	p.removeAt(i)
}

// Clear removes all entries and zeroes active backing slots for garbage
// collection.
func (p *PriorityMap[K, P]) Clear() {
	clear(p.entries)
	p.entries = p.entries[:0]
	clear(p.index)
}

// Len returns the number of entries in the map.
func (p *PriorityMap[K, P]) Len() int {
	return len(p.entries)
}

// All returns an iterator over all key-priority pairs in internal heap order.
// It stops immediately when yield returns false.
func (p *PriorityMap[K, P]) All() iter.Seq2[K, P] {
	return func(yield func(K, P) bool) {
		if p.inBulk {
			p.selfIter = true
		}
		for _, e := range p.entries {
			if !yield(e.key, e.priority) {
				return
			}
		}
	}
}

// Keys returns an iterator over all keys in internal heap order. It stops
// immediately when yield returns false.
func (p *PriorityMap[K, P]) Keys() iter.Seq[K] {
	return func(yield func(K) bool) {
		if p.inBulk {
			p.selfIter = true
		}
		for _, e := range p.entries {
			if !yield(e.key) {
				return
			}
		}
	}
}

// Values returns an iterator over all priorities in internal heap order. It
// stops immediately when yield returns false.
func (p *PriorityMap[K, P]) Values() iter.Seq[P] {
	return func(yield func(P) bool) {
		if p.inBulk {
			p.selfIter = true
		}
		for _, e := range p.entries {
			if !yield(e.priority) {
				return
			}
		}
	}
}

// String returns the map formatted as map[k1:p1 k2:p2].
func (p *PriorityMap[K, P]) String() string {
	var b strings.Builder
	b.WriteString("map[")
	for i, e := range p.entries {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "%v:%v", e.key, e.priority)
	}
	b.WriteByte(']')
	return b.String()
}

func (p *PriorityMap[K, P]) removeAt(i int) {
	last := len(p.entries) - 1
	removedKey := p.entries[i].key
	delete(p.index, removedKey)
	if i == last {
		var zero entry[K, P]
		p.entries[last] = zero
		p.entries = p.entries[:last]
		return
	}
	p.entries[i] = p.entries[last]
	p.index[p.entries[i].key] = i
	var zero entry[K, P]
	p.entries[last] = zero
	p.entries = p.entries[:last]
	p.fix(i)
}

func (p *PriorityMap[K, P]) fix(i int) {
	if i > 0 && p.cmp(p.entries[i].priority, p.entries[(i-1)>>2].priority) < 0 {
		p.siftUp(i)
		return
	}
	p.siftDown(i)
}

func (p *PriorityMap[K, P]) siftUp(cur int) {
	entries := p.entries
	index := p.index
	cmpFn := p.cmp
	item := entries[cur]
	for cur > 0 {
		parent := (cur - 1) >> 2
		if cmpFn(item.priority, entries[parent].priority) >= 0 {
			break
		}
		moved := entries[parent]
		entries[cur] = moved
		index[moved.key] = cur
		cur = parent
	}
	entries[cur] = item
	index[item.key] = cur
}

func (p *PriorityMap[K, P]) siftDown(cur int) {
	entries := p.entries
	index := p.index
	cmpFn := p.cmp
	n := len(entries)
	item := entries[cur]
	for {
		child := cur<<2 + 1
		if child >= n {
			break
		}
		best := child
		end := min(child+4, n)
		for i := child + 1; i < end; i++ {
			if cmpFn(entries[i].priority, entries[best].priority) < 0 {
				best = i
			}
		}
		if cmpFn(item.priority, entries[best].priority) <= 0 {
			break
		}
		moved := entries[best]
		entries[cur] = moved
		index[moved.key] = cur
		cur = best
	}
	entries[cur] = item
	index[item.key] = cur
}
