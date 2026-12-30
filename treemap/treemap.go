// Package treemap provides a sorted map backed by a B-tree.
//
// [TreeMap] implements [collections.SortedMap] and [fmt.Stringer]. Choose
// treemap when keys must stay sorted for half-open range scans ([TreeMap.From],
// [TreeMap.To], [TreeMap.Between]) or proximity lookups ([TreeMap.Lower],
// [TreeMap.Floor], [TreeMap.Ceiling], [TreeMap.Higher]). For unordered O(1)
// lookups, use a built-in Go map; for insertion or LRU ordering, use package
// linkedhashmap.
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
// custom key ordering. Both accept non-generic [Option] values such as
// [WithDegree] (default [DefaultDegree]).
//
// Zero-value reads (Len, Get, Has, First, Last, PopFirst, PopLast, Lower,
// Floor, Ceiling, Higher, iterators, Delete, Clear, String) behave safely as
// an empty map. Mutating a zero-value [TreeMap] via Set or non-empty SetAll
// panics because no comparator is configured. [New] and [NewFunc] panic if
// degree is less than 2, cmpFunc is nil, or an option is nil. [TreeMap.First],
// [TreeMap.Last], [TreeMap.PopFirst], and [TreeMap.PopLast] return
// (zero, zero, false) when empty.
//
// # Concurrency
//
// [TreeMap] is not safe for concurrent use without external synchronization.
package treemap

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/lock14/collections"
	"github.com/lock14/collections/comparator"
)

var (
	_ collections.SortedMap[int, int] = (*TreeMap[int, int])(nil)
	_ fmt.Stringer                    = (*TreeMap[int, int])(nil)
)

const (
	// DefaultDegree is the default minimum degree (t) for the B-tree.
	DefaultDegree = 32
)

// config holds configuration values for constructing a TreeMap.
type config struct {
	degree int
}

// Option configures a TreeMap.
type Option func(*config)

// WithDegree configures the minimum degree (t) of the B-tree.
// Constructors panic if degree is less than 2.
func WithDegree(degree int) Option {
	return func(c *config) {
		c.degree = degree
	}
}

// TreeMap is a B-tree backed map implementing collections.SortedMap. Zero-value
// reads behave safely as an empty map; construct with New or NewFunc before
// inserting entries.
type TreeMap[K any, V any] struct {
	root       *node[K, V]
	size       int
	degree     int
	comparator comparator.Comparator[K]
	inBulk     bool
	selfIter   bool
}

type kvPair[K, V any] struct {
	key K
	val V
}

// New creates an empty TreeMap for cmp.Ordered keys using natural ascending
// order. It panics if degree is less than 2 or an option is nil.
func New[K cmp.Ordered, V any](opts ...Option) *TreeMap[K, V] {
	return NewFunc[K, V](comparator.NaturalOrder[K](), opts...)
}

// NewFunc creates an empty TreeMap ordered by cmpFunc. It panics if cmpFunc
// is nil, degree is less than 2, or an option is nil.
func NewFunc[K any, V any](cmpFunc comparator.Comparator[K], opts ...Option) *TreeMap[K, V] {
	if cmpFunc == nil {
		panic("treemap: comparator cannot be nil")
	}
	cfg := &config{
		degree: DefaultDegree,
	}
	for _, option := range opts {
		if option == nil {
			panic("treemap: option cannot be nil")
		}
		option(cfg)
	}
	if cfg.degree < 2 {
		panic("treemap: degree must be at least 2")
	}
	m := &TreeMap[K, V]{
		degree:     cfg.degree,
		comparator: cmpFunc,
	}
	m.root = m.newNode(true)
	return m
}

// Set associates value with key in the map. It panics if the map was not
// initialized with a comparator.
func (m *TreeMap[K, V]) Set(key K, value V) {
	if m.comparator == nil {
		panic("treemap: comparator is nil; construct with New or NewFunc")
	}
	m.put(key, value)
}

// SetAll copies all key-value pairs from seq into the map, overwriting values
// for existing keys. It panics if the map has no comparator and seq is
// non-empty.
func (m *TreeMap[K, V]) SetAll(seq iter.Seq2[K, V]) {
	prevBulk, prevSelf := m.inBulk, m.selfIter
	m.inBulk = true
	m.selfIter = false
	defer m.restoreBulk(prevBulk, prevSelf)

	var buf []kvPair[K, V]
	buffered := false
	for k, v := range seq {
		if m.comparator == nil {
			panic("treemap: comparator is nil; construct with New or NewFunc")
		}
		if buffered || m.selfIter {
			buffered = true
			buf = append(buf, kvPair[K, V]{key: k, val: v})
			continue
		}
		m.put(k, v)
	}
	for _, entry := range buf {
		m.put(entry.key, entry.val)
	}
}

// Delete removes the mapping for key if present.
func (m *TreeMap[K, V]) Delete(key K) {
	m.remove(key)
}

// PopFirst removes and returns the smallest key-value pair and reports whether
// the map was non-empty.
func (m *TreeMap[K, V]) PopFirst() (K, V, bool) {
	k, v, ok := m.First()
	if !ok {
		return k, v, false
	}
	m.Delete(k)
	return k, v, true
}

// PopLast removes and returns the largest key-value pair and reports whether
// the map was non-empty.
func (m *TreeMap[K, V]) PopLast() (K, V, bool) {
	k, v, ok := m.Last()
	if !ok {
		return k, v, false
	}
	m.Delete(k)
	return k, v, true
}

// Clear removes all key-value pairs from the map.
func (m *TreeMap[K, V]) Clear() {
	if m.degree >= 2 {
		m.root = m.newNode(true)
	} else {
		m.root = nil
	}
	m.size = 0
}

// Get returns the value associated with key and reports whether it was found.
func (m *TreeMap[K, V]) Get(key K) (V, bool) {
	if m.root == nil {
		var zero V
		return zero, false
	}
	return m.get(m.root, key)
}

// Has reports whether the map contains key.
func (m *TreeMap[K, V]) Has(key K) bool {
	_, ok := m.Get(key)
	return ok
}

// Len returns the number of key-value pairs in the map.
func (m *TreeMap[K, V]) Len() int {
	return m.size
}

// First returns the smallest key-value pair without removing it and reports
// whether the map is non-empty.
func (m *TreeMap[K, V]) First() (K, V, bool) {
	if m.size == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	n := m.root
	for !n.leaf {
		n = n.children[0]
	}
	return n.keys[0], n.values[0], true
}

// Last returns the largest key-value pair without removing it and reports
// whether the map is non-empty.
func (m *TreeMap[K, V]) Last() (K, V, bool) {
	if m.size == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	n := m.root
	for !n.leaf {
		n = n.children[len(n.children)-1]
	}
	return n.keys[len(n.keys)-1], n.values[len(n.values)-1], true
}

// Lower returns the entry for the greatest key strictly less than key, or
// (zero, zero, false) if not found.
func (m *TreeMap[K, V]) Lower(key K) (K, V, bool) {
	var bestK K
	var bestV V
	var found bool

	n := m.root
	for n != nil && len(n.keys) > 0 {
		i, _ := slices.BinarySearchFunc(n.keys, key, m.comparator)
		if i > 0 {
			bestK = n.keys[i-1]
			bestV = n.values[i-1]
			found = true
		}
		if n.leaf {
			break
		}
		n = n.children[i]
	}
	return bestK, bestV, found
}

// Floor returns the entry for the greatest key less than or equal to key, or
// (zero, zero, false) if not found.
func (m *TreeMap[K, V]) Floor(key K) (K, V, bool) {
	var bestK K
	var bestV V
	var found bool

	n := m.root
	for n != nil && len(n.keys) > 0 {
		i, match := slices.BinarySearchFunc(n.keys, key, m.comparator)
		if match {
			return n.keys[i], n.values[i], true
		}
		if i > 0 {
			bestK = n.keys[i-1]
			bestV = n.values[i-1]
			found = true
		}
		if n.leaf {
			break
		}
		n = n.children[i]
	}
	return bestK, bestV, found
}

// Ceiling returns the entry for the least key greater than or equal to key, or
// (zero, zero, false) if not found.
func (m *TreeMap[K, V]) Ceiling(key K) (K, V, bool) {
	var bestK K
	var bestV V
	var found bool

	n := m.root
	for n != nil && len(n.keys) > 0 {
		i, match := slices.BinarySearchFunc(n.keys, key, m.comparator)
		if match {
			return n.keys[i], n.values[i], true
		}
		if i < len(n.keys) {
			bestK = n.keys[i]
			bestV = n.values[i]
			found = true
		}
		if n.leaf {
			break
		}
		n = n.children[i]
	}
	return bestK, bestV, found
}

// Higher returns the entry for the least key strictly greater than key, or
// (zero, zero, false) if not found.
func (m *TreeMap[K, V]) Higher(key K) (K, V, bool) {
	var bestK K
	var bestV V
	var found bool

	n := m.root
	for n != nil && len(n.keys) > 0 {
		i, match := slices.BinarySearchFunc(n.keys, key, m.comparator)
		if match {
			i++
		}
		if i < len(n.keys) {
			bestK = n.keys[i]
			bestV = n.values[i]
			found = true
		}
		if n.leaf {
			break
		}
		n = n.children[i]
	}
	return bestK, bestV, found
}

// All returns an iterator over all key-value pairs in ascending key order.
func (m *TreeMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if m.inBulk {
			m.selfIter = true
		}
		m.inOrder(m.root, yield)
	}
}

// Keys returns an iterator over all keys in ascending order.
func (m *TreeMap[K, V]) Keys() iter.Seq[K] {
	return func(yield func(K) bool) {
		for k := range m.All() {
			if !yield(k) {
				return
			}
		}
	}
}

// Values returns an iterator over all values in ascending key order.
func (m *TreeMap[K, V]) Values() iter.Seq[V] {
	return func(yield func(V) bool) {
		for _, v := range m.All() {
			if !yield(v) {
				return
			}
		}
	}
}

// Backward returns an iterator over key-value pairs in descending key order.
func (m *TreeMap[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if m.inBulk {
			m.selfIter = true
		}
		m.reverseInOrder(m.root, yield)
	}
}

// BackwardKeys returns an iterator over keys in descending order.
func (m *TreeMap[K, V]) BackwardKeys() iter.Seq[K] {
	return func(yield func(K) bool) {
		for k := range m.Backward() {
			if !yield(k) {
				return
			}
		}
	}
}

// BackwardValues returns an iterator over values in descending key order.
func (m *TreeMap[K, V]) BackwardValues() iter.Seq[V] {
	return func(yield func(V) bool) {
		for _, v := range m.Backward() {
			if !yield(v) {
				return
			}
		}
	}
}

// From returns an iterator over entries with keys greater than or equal to
// from.
func (m *TreeMap[K, V]) From(from K) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		var zero K
		if m.inBulk {
			m.selfIter = true
		}
		m.rangeInOrder(m.root, from, zero, true, false, yield)
	}
}

// To returns an iterator over entries with keys strictly less than to.
func (m *TreeMap[K, V]) To(to K) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		var zero K
		if m.inBulk {
			m.selfIter = true
		}
		m.rangeInOrder(m.root, zero, to, false, true, yield)
	}
}

// Between returns an iterator over entries in the half-open interval
// [from, to).
func (m *TreeMap[K, V]) Between(from, to K) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if m.root == nil || m.comparator(from, to) >= 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		m.rangeInOrder(m.root, from, to, true, true, yield)
	}
}

// String returns a string representation of the map matching Go built-in map
// formatting.
func (m *TreeMap[K, V]) String() string {
	if m.size == 0 {
		return "map[]"
	}
	var sb strings.Builder
	sb.WriteString("map[")
	first := true
	for k, v := range m.All() {
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		_, _ = fmt.Fprintf(&sb, "%v:%v", k, v)
	}
	sb.WriteByte(']')
	return sb.String()
}

func (m *TreeMap[K, V]) restoreBulk(prevBulk, prevSelf bool) {
	m.inBulk = prevBulk
	m.selfIter = prevSelf
}

func (m *TreeMap[K, V]) inOrder(n *node[K, V], yield func(K, V) bool) bool {
	if n == nil {
		return true
	}
	for i := 0; i < len(n.keys); i++ {
		if !n.leaf {
			if !m.inOrder(n.children[i], yield) {
				return false
			}
		}
		if !yield(n.keys[i], n.values[i]) {
			return false
		}
	}
	if !n.leaf {
		if !m.inOrder(n.children[len(n.keys)], yield) {
			return false
		}
	}
	return true
}

func (m *TreeMap[K, V]) reverseInOrder(n *node[K, V], yield func(K, V) bool) bool {
	if n == nil || len(n.keys) == 0 {
		return true
	}
	if !n.leaf {
		if !m.reverseInOrder(n.children[len(n.keys)], yield) {
			return false
		}
	}
	for i := len(n.keys) - 1; i >= 0; i-- {
		if !yield(n.keys[i], n.values[i]) {
			return false
		}
		if !n.leaf {
			if !m.reverseInOrder(n.children[i], yield) {
				return false
			}
		}
	}
	return true
}

func (m *TreeMap[K, V]) rangeInOrder(n *node[K, V], from, to K, checkFrom, checkTo bool, yield func(K, V) bool) bool {
	if n == nil || len(n.keys) == 0 {
		return true
	}
	startIdx := 0
	foundFrom := false
	if checkFrom {
		startIdx, foundFrom = slices.BinarySearchFunc(n.keys, from, m.comparator)
	}

	for i := startIdx; i < len(n.keys); i++ {
		if !n.leaf && (i != startIdx || !foundFrom) {
			cmpTo := -1
			if checkTo {
				cmpTo = m.comparator(n.keys[i], to)
			}
			if !m.rangeInOrder(n.children[i], from, to, checkFrom && i == startIdx, cmpTo >= 0, yield) {
				return false
			}
			if cmpTo >= 0 {
				return false
			}
		} else if checkTo && m.comparator(n.keys[i], to) >= 0 {
			return false
		}

		if !yield(n.keys[i], n.values[i]) {
			return false
		}
	}

	if !n.leaf {
		if !m.rangeInOrder(n.children[len(n.keys)], from, to, checkFrom && startIdx == len(n.keys), checkTo, yield) {
			return false
		}
	}
	return true
}
