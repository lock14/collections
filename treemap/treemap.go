// Package treemap provides a sorted map backed by a B+ tree.
//
// [TreeMap] implements [fmt.Stringer]. Choose treemap when keys must stay
// sorted for half-open range scans ([TreeMap.From], [TreeMap.To],
// [TreeMap.Between]) or proximity lookups ([TreeMap.Lower], [TreeMap.Floor],
// [TreeMap.Ceiling], [TreeMap.Higher]). For unordered O(1) lookups, use a
// built-in Go map; for insertion or LRU ordering, use package linkedhashmap.
//
// # Complexity
//
//   - Get, Set, Delete, Has: O(log n)
//   - SetAll: O(k log(n + k)) for k input entries
//   - First, Last, PopFirst, PopLast: O(log n)
//   - Lower, Floor, Ceiling, Higher: O(log n)
//   - From, To, Between: O(k + log n) for k yielded entries
//   - All, Keys, Values, Backward, BackwardKeys, BackwardValues: O(n)
//   - Len, Clear: O(1)
//
// # Construction and behavior
//
// Construct a map with [New] for [cmp.Ordered] keys, or with [NewFunc] for
// custom key ordering.
//
// Zero-value reads (Len, Get, Has, First, Last, PopFirst, PopLast, Lower,
// Floor, Ceiling, Higher, iterators, Delete, Clear, String) behave safely as
// an empty map. Mutating a zero-value [TreeMap] via Set or non-empty SetAll
// panics because no comparator is configured. [NewFunc] panics if cmpFunc is
// nil. [TreeMap.First], [TreeMap.Last], [TreeMap.PopFirst], and
// [TreeMap.PopLast] return (zero, zero, false) when empty.
//
// # Concurrency
//
// [TreeMap] is not safe for concurrent use without external synchronization.
package treemap

import (
	"cmp"
	"fmt"
	"iter"
	"strings"

	"github.com/lock14/collections/internal/btree"
)

var _ fmt.Stringer = (*TreeMap[int, int])(nil)

// TreeMap is a B+ tree backed sorted map. Zero-value reads behave safely as an
// empty map; construct with New or NewFunc before inserting entries.
type TreeMap[K any, V any] struct {
	tree btree.Tree[K, V]
}

type kvPair[K, V any] struct {
	key K
	val V
}

// New creates an empty TreeMap for cmp.Ordered keys using natural ascending
// order.
func New[K cmp.Ordered, V any]() *TreeMap[K, V] {
	return NewFunc[K, V](cmp.Compare[K])
}

// NewFunc creates an empty TreeMap ordered by cmpFunc. It panics if cmpFunc
// is nil.
func NewFunc[K any, V any](cmpFunc func(a, b K) int) *TreeMap[K, V] {
	if cmpFunc == nil {
		panic("treemap: comparator cannot be nil")
	}
	return &TreeMap[K, V]{
		tree: btree.NewFunc[K, V](cmpFunc),
	}
}

// Set associates value with key in the map. It panics if the map was not
// initialized with a comparator.
func (m *TreeMap[K, V]) Set(key K, value V) {
	if !m.tree.HasComparator() {
		panic("treemap: comparator is nil; construct with New or NewFunc")
	}
	m.tree.Set(key, value)
}

// SetAll copies all key-value pairs from seq into the map, overwriting values
// for existing keys. It panics if the map has no comparator and seq is
// non-empty.
func (m *TreeMap[K, V]) SetAll(seq iter.Seq2[K, V]) {
	prevBulk, prevSelf := m.tree.InBulk, m.tree.SelfIter
	m.tree.InBulk = true
	m.tree.SelfIter = false
	defer m.tree.RestoreBulk(prevBulk, prevSelf)

	var buf []kvPair[K, V]
	buffered := false
	for k, v := range seq {
		if !m.tree.HasComparator() {
			panic("treemap: comparator is nil; construct with New or NewFunc")
		}
		if buffered || m.tree.SelfIter {
			buffered = true
			buf = append(buf, kvPair[K, V]{key: k, val: v})
			continue
		}
		m.tree.Set(k, v)
	}
	for _, entry := range buf {
		m.tree.Set(entry.key, entry.val)
	}
}

// Delete removes the mapping for key if present.
func (m *TreeMap[K, V]) Delete(key K) {
	m.tree.Delete(key)
}

// PopFirst removes and returns the smallest key-value pair and reports whether
// the map was non-empty.
func (m *TreeMap[K, V]) PopFirst() (K, V, bool) {
	return m.tree.PopFirst()
}

// PopLast removes and returns the largest key-value pair and reports whether
// the map was non-empty.
func (m *TreeMap[K, V]) PopLast() (K, V, bool) {
	return m.tree.PopLast()
}

// Clear removes all key-value pairs from the map.
func (m *TreeMap[K, V]) Clear() {
	m.tree.Clear()
}

// Get returns the value associated with key and reports whether it was found.
func (m *TreeMap[K, V]) Get(key K) (V, bool) {
	return m.tree.Get(key)
}

// Has reports whether the map contains key.
func (m *TreeMap[K, V]) Has(key K) bool {
	return m.tree.Has(key)
}

// Len returns the number of key-value pairs in the map.
func (m *TreeMap[K, V]) Len() int {
	return m.tree.Len()
}

// First returns the smallest key-value pair without removing it and reports
// whether the map is non-empty.
func (m *TreeMap[K, V]) First() (K, V, bool) {
	return m.tree.First()
}

// Last returns the largest key-value pair without removing it and reports
// whether the map is non-empty.
func (m *TreeMap[K, V]) Last() (K, V, bool) {
	return m.tree.Last()
}

// Lower returns the entry for the greatest key strictly less than key, or
// (zero, zero, false) if not found.
func (m *TreeMap[K, V]) Lower(key K) (K, V, bool) {
	return m.tree.Lower(key)
}

// Floor returns the entry for the greatest key less than or equal to key, or
// (zero, zero, false) if not found.
func (m *TreeMap[K, V]) Floor(key K) (K, V, bool) {
	return m.tree.Floor(key)
}

// Ceiling returns the entry for the least key greater than or equal to key, or
// (zero, zero, false) if not found.
func (m *TreeMap[K, V]) Ceiling(key K) (K, V, bool) {
	return m.tree.Ceiling(key)
}

// Higher returns the entry for the least key strictly greater than key, or
// (zero, zero, false) if not found.
func (m *TreeMap[K, V]) Higher(key K) (K, V, bool) {
	return m.tree.Higher(key)
}

// All returns an iterator over all key-value pairs in ascending key order.
func (m *TreeMap[K, V]) All() iter.Seq2[K, V] {
	return m.tree.All()
}

// Keys returns an iterator over all keys in ascending order.
func (m *TreeMap[K, V]) Keys() iter.Seq[K] {
	return m.tree.Keys()
}

// Values returns an iterator over all values in ascending key order.
func (m *TreeMap[K, V]) Values() iter.Seq[V] {
	return m.tree.Values()
}

// Backward returns an iterator over key-value pairs in descending key order.
func (m *TreeMap[K, V]) Backward() iter.Seq2[K, V] {
	return m.tree.Backward()
}

// BackwardKeys returns an iterator over keys in descending order.
func (m *TreeMap[K, V]) BackwardKeys() iter.Seq[K] {
	return m.tree.BackwardKeys()
}

// BackwardValues returns an iterator over values in descending key order.
func (m *TreeMap[K, V]) BackwardValues() iter.Seq[V] {
	return m.tree.BackwardValues()
}

// From returns an iterator over entries with keys greater than or equal to
// from.
func (m *TreeMap[K, V]) From(from K) iter.Seq2[K, V] {
	return m.tree.From(from)
}

// To returns an iterator over entries with keys strictly less than to.
func (m *TreeMap[K, V]) To(to K) iter.Seq2[K, V] {
	return m.tree.To(to)
}

// Between returns an iterator over entries in the half-open interval
// [from, to).
func (m *TreeMap[K, V]) Between(from, to K) iter.Seq2[K, V] {
	return m.tree.Between(from, to)
}

// String returns a string representation of the map matching Go built-in map
// formatting.
func (m *TreeMap[K, V]) String() string {
	if m.tree.Len() == 0 {
		return "map[]"
	}
	var sb strings.Builder
	sb.WriteString("map[")
	first := true
	for k, v := range m.tree.All() {
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		_, _ = fmt.Fprintf(&sb, "%v:%v", k, v)
	}
	sb.WriteByte(']')
	return sb.String()
}
