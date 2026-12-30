// Package treemap provides a sorted, navigable map backed by a B-tree.
//
// [TreeMap] implements [collections.MutableNavigableMap] and [fmt.Stringer].
// Choose treemap when keys must stay sorted for half-open range scans
// ([TreeMap.From], [TreeMap.To], [TreeMap.Between]) or proximity lookups
// ([TreeMap.Lower], [TreeMap.Floor], [TreeMap.Ceiling], [TreeMap.Higher]). For
// unordered O(1) lookups, use package hashmap; for insertion or LRU ordering,
// use package linkedhashmap.
//
// # Complexity
//
//   - Get, Put, Remove, ContainsKey: O(log n)
//   - PutAll: O(k log(n + k)) for k input entries
//   - First, Last, PollFirst, PollLast: O(log n)
//   - Lower, Floor, Ceiling, Higher: O(log n)
//   - From, To, Between: O(k + log n) for k yielded entries
//   - All, Keys, Values, Backward, BackwardKeys, BackwardValues: O(n)
//   - Size, Empty, Clear: O(1)
//
// # Construction and behavior
//
// Construct a map with [NewOrdered] for [cmp.Ordered] keys, or with [New] and
// [WithComparator] for custom key ordering. Tune B-tree branching with
// [WithDegree] (default [DefaultDegree]).
//
// [New] panics if degree is less than 2 or if no non-nil comparator is
// configured. [TreeMap.First], [TreeMap.Last], [TreeMap.PollFirst], and
// [TreeMap.PollLast] panic when the map is empty. Do not use a zero-value
// [TreeMap] directly.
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
	_ collections.MutableNavigableMap[int, int] = (*TreeMap[int, int])(nil)
	_ fmt.Stringer                              = (*TreeMap[int, int])(nil)
)

const (
	// DefaultDegree is the default minimum degree (t) for the B-tree.
	DefaultDegree = 32
)

// config holds the configuration values for constructing a TreeMap.
type config[K any] struct {
	degree     int
	comparator comparator.Comparator[K]
}

// Option configures a TreeMap.
type Option[K any] func(*config[K])

// WithDegree configures the minimum degree (t) of the B-tree.
// New panics if degree is less than 2.
func WithDegree[K any](degree int) Option[K] {
	return func(c *config[K]) {
		c.degree = degree
	}
}

// WithComparator configures the key comparator used by the TreeMap.
// New panics if cmpFunc is nil.
func WithComparator[K any](cmpFunc comparator.Comparator[K]) Option[K] {
	return func(c *config[K]) {
		c.comparator = cmpFunc
	}
}

// TreeMap is a B-tree backed map that implements
// collections.MutableNavigableMap. Do not use a zero-value TreeMap directly;
// construct one with New or NewOrdered.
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

// New creates an empty TreeMap configured with the given options.
// It panics if degree is less than 2 or if no non-nil comparator is provided.
func New[K any, V any](opts ...Option[K]) *TreeMap[K, V] {
	cfg := &config[K]{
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
	if cfg.comparator == nil {
		panic("treemap: comparator must be provided or use NewOrdered")
	}
	m := &TreeMap[K, V]{
		degree:     cfg.degree,
		comparator: cfg.comparator,
	}
	m.root = m.newNode(true)
	return m
}

// NewOrdered creates an empty TreeMap for cmp.Ordered keys using natural
// ascending order. Any options provided in opts are applied after the default
// natural-order comparator.
func NewOrdered[K cmp.Ordered, V any](opts ...Option[K]) *TreeMap[K, V] {
	allOpts := make([]Option[K], 0, len(opts)+1)
	allOpts = append(allOpts, WithComparator(comparator.NaturalOrder[K]()))
	allOpts = append(allOpts, opts...)
	return New[K, V](allOpts...)
}

// Put associates the specified value with the specified key in the map.
func (m *TreeMap[K, V]) Put(key K, value V) {
	m.put(key, value)
}

// PutAll copies all key-value pairs from seq into the map, overwriting values
// for existing keys.
func (m *TreeMap[K, V]) PutAll(seq iter.Seq2[K, V]) {
	prevBulk, prevSelf := m.inBulk, m.selfIter
	m.inBulk = true
	m.selfIter = false
	defer m.restoreBulk(prevBulk, prevSelf)

	var buf []kvPair[K, V]
	buffered := false
	for k, v := range seq {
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

// Remove removes the mapping for the specified key from the map if present.
func (m *TreeMap[K, V]) Remove(key K) {
	m.remove(key)
}

// PollFirst removes and returns the smallest key-value pair in the map.
// It panics if the map is empty.
func (m *TreeMap[K, V]) PollFirst() (K, V) {
	if m.Empty() {
		panic("treemap: PollFirst called on empty map")
	}
	k, v := m.First()
	m.Remove(k)
	return k, v
}

// PollLast removes and returns the largest key-value pair in the map.
// It panics if the map is empty.
func (m *TreeMap[K, V]) PollLast() (K, V) {
	if m.Empty() {
		panic("treemap: PollLast called on empty map")
	}
	k, v := m.Last()
	m.Remove(k)
	return k, v
}

// Clear removes all key-value pairs from the map.
func (m *TreeMap[K, V]) Clear() {
	m.root = m.newNode(true)
	m.size = 0
}

// Get returns the value associated with the specified key, and a boolean
// indicating whether it was found.
func (m *TreeMap[K, V]) Get(key K) (V, bool) {
	if m.root == nil {
		var zero V
		return zero, false
	}
	return m.get(m.root, key)
}

// ContainsKey returns true if the map contains a mapping for the specified key.
func (m *TreeMap[K, V]) ContainsKey(key K) bool {
	_, ok := m.Get(key)
	return ok
}

// Size returns the number of key-value pairs in the map.
func (m *TreeMap[K, V]) Size() int {
	return m.size
}

// Empty returns true if the map contains no key-value pairs.
func (m *TreeMap[K, V]) Empty() bool {
	return m.size == 0
}

// First returns the smallest key-value pair in the map without removing it.
// It panics if the map is empty.
func (m *TreeMap[K, V]) First() (K, V) {
	if m.Empty() {
		panic("treemap: First called on empty map")
	}
	n := m.root
	for !n.leaf {
		n = n.children[0]
	}
	return n.keys[0], n.values[0]
}

// Last returns the largest key-value pair in the map without removing it.
// It panics if the map is empty.
func (m *TreeMap[K, V]) Last() (K, V) {
	if m.Empty() {
		panic("treemap: Last called on empty map")
	}
	n := m.root
	for !n.leaf {
		n = n.children[len(n.children)-1]
	}
	return n.keys[len(n.keys)-1], n.values[len(n.values)-1]
}

// Lower returns the key-value pair for the greatest key strictly less than
// key, or false if not found.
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

// Floor returns the key-value pair for the greatest key less than or equal to
// key, or false if not found.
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

// Ceiling returns the key-value pair for the least key greater than or equal
// to key, or false if not found.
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

// Higher returns the key-value pair for the least key strictly greater than
// key, or false if not found.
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

// Backward returns an iterator over the key-value pairs in descending key
// order.
func (m *TreeMap[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if m.inBulk {
			m.selfIter = true
		}
		m.reverseInOrder(m.root, yield)
	}
}

// BackwardKeys returns an iterator over the keys in descending order.
func (m *TreeMap[K, V]) BackwardKeys() iter.Seq[K] {
	return func(yield func(K) bool) {
		for k := range m.Backward() {
			if !yield(k) {
				return
			}
		}
	}
}

// BackwardValues returns an iterator over the values in descending key order.
func (m *TreeMap[K, V]) BackwardValues() iter.Seq[V] {
	return func(yield func(V) bool) {
		for _, v := range m.Backward() {
			if !yield(v) {
				return
			}
		}
	}
}

// From returns an iterator over the key-value pairs whose keys are greater
// than or equal to from.
func (m *TreeMap[K, V]) From(from K) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		var zero K
		if m.inBulk {
			m.selfIter = true
		}
		m.rangeInOrder(m.root, from, zero, true, false, yield)
	}
}

// To returns an iterator over the key-value pairs whose keys are strictly less
// than to.
func (m *TreeMap[K, V]) To(to K) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		var zero K
		if m.inBulk {
			m.selfIter = true
		}
		m.rangeInOrder(m.root, zero, to, false, true, yield)
	}
}

// Between returns an iterator over the key-value pairs in the half-open
// interval [from, to).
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
	if m.Empty() {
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
