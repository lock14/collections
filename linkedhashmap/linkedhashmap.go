// Package linkedhashmap provides a generic hash map that preserves insertion
// or access order.
//
// [LinkedHashMap] implements [collections.SequencedMap] and [fmt.Stringer] by
// pairing a Go hash map with a circular doubly linked list. Choose
// linkedhashmap for deterministic encounter-order iteration or bounded least
// recently used (LRU) caching. For unordered O(1) maps with lower per-entry
// overhead, use a built-in Go map; for sorted key order, use package treemap.
//
// # Complexity
//
//   - Get, Peek, Set, SetEvict, SetFirst, SetLast, Delete, Has: average O(1)
//   - SetAll: average O(k) for k input entries
//   - First, Last, PopFirst, PopLast, Len, Clear: O(1)
//   - All, Keys, Values, Backward, BackwardKeys, BackwardValues: O(n)
//
// # Construction and behavior
//
// Construct a map with [New] or an access-ordered bounded cache with [NewLRU].
// By default, [New] keeps insertion order ([WithInsertionOrder]) with
// unbounded size. The zero value of [LinkedHashMap] is an empty insertion-order
// map ready to use and initializes lazily on first mutation.
//
// [New] and [NewLRU] panic if capacity is negative, maxElements is less than
// 1, or an option is nil. [LinkedHashMap.First], [LinkedHashMap.Last],
// [LinkedHashMap.PopFirst], and [LinkedHashMap.PopLast] return
// (zero, zero, false) when empty. Evicting an entry during bounded Set,
// SetEvict, or SetFirst reuses the evicted node in place for zero-allocation
// steady-state LRU operation.
//
// # Concurrency
//
// [LinkedHashMap] is not safe for concurrent use without external
// synchronization.
package linkedhashmap

import (
	"fmt"
	"iter"
	"math"
	"strings"

	"github.com/lock14/collections"
)

var (
	_ collections.SequencedMap[int, int] = (*LinkedHashMap[int, int])(nil)
	_ fmt.Stringer                       = (*LinkedHashMap[int, int])(nil)
)

// keyOrder specifies the iteration order maintained by a LinkedHashMap.
type keyOrder bool

const (
	insertionOrder keyOrder = false
	accessOrder    keyOrder = true
)

// config holds configuration values for a LinkedHashMap.
type config struct {
	order       keyOrder
	maxElements int
	capacity    int
}

// Option configures a LinkedHashMap.
type Option func(*config)

// WithAccessOrder configures the LinkedHashMap to move entries to the back
// whenever they are accessed via Get or updated via Set.
func WithAccessOrder() Option {
	return func(c *config) {
		c.order = accessOrder
	}
}

// WithInsertionOrder configures the LinkedHashMap to maintain entries in
// insertion order.
func WithInsertionOrder() Option {
	return func(c *config) {
		c.order = insertionOrder
	}
}

// WithMaxElements configures the maximum number of entries the LinkedHashMap
// can hold before evicting the eldest entry on insertion. New panics if
// maxElements is less than 1.
func WithMaxElements(maxElements int) Option {
	return func(c *config) {
		c.maxElements = maxElements
	}
}

// WithCapacity configures the initial capacity hint of the underlying hash
// table. New panics if capacity is negative.
func WithCapacity(capacity int) Option {
	return func(c *config) {
		c.capacity = capacity
	}
}

// LinkedHashMap is a hash map backed by a doubly linked list that preserves
// insertion or access order and supports optional bounded-size eviction.
// The zero value of LinkedHashMap is an empty insertion-order map ready to
// use.
type LinkedHashMap[K comparable, V any] struct {
	hashtable   map[K]*node[K, V]
	list        *node[K, V]
	accessOrder keyOrder
	maxElements int
	inBulk      bool
	selfIter    bool
}

type kvPair[K, V any] struct {
	key K
	val V
}

// New creates an empty LinkedHashMap configured with opts. By default, it
// maintains insertion order and has unbounded size. It panics if capacity is
// negative, maxElements is less than 1, or an option is nil.
func New[K comparable, V any](opts ...Option) *LinkedHashMap[K, V] {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt == nil {
			panic("linkedhashmap: option cannot be nil")
		}
		opt(cfg)
	}
	if cfg.capacity < 0 {
		panic("linkedhashmap: capacity cannot be negative")
	}
	if cfg.maxElements <= 0 {
		panic("linkedhashmap: maxElements must be at least 1")
	}
	return &LinkedHashMap[K, V]{
		hashtable:   make(map[K]*node[K, V], cfg.capacity),
		list:        sentinel[K, V](),
		accessOrder: cfg.order,
		maxElements: cfg.maxElements,
	}
}

// NewLRU creates a bounded, access-ordered LinkedHashMap holding at most
// maxElements entries. It panics if maxElements is less than 1, capacity is
// negative, or an option is nil.
func NewLRU[K comparable, V any](maxElements int, opts ...Option) *LinkedHashMap[K, V] {
	allOpts := make([]Option, 0, len(opts)+2)
	allOpts = append(allOpts, WithAccessOrder(), WithMaxElements(maxElements))
	allOpts = append(allOpts, opts...)
	return New[K, V](allOpts...)
}

// Set associates value with key in the map. If key already exists and access
// order is enabled, the entry moves to the back. If key is new and the map is
// at maxElements, the front entry is evicted and its node is reused in place.
func (m *LinkedHashMap[K, V]) Set(key K, value V) {
	_, _, _ = m.SetEvict(key, value)
}

// SetEvict associates value with key in the map, returning the evicted eldest
// key-value pair and true if inserting a new key caused eviction at
// maxElements. If key already existed or no entry was evicted, it returns
// (zero, zero, false). The evicted node is reused in place for zero-allocation
// steady-state LRU operation.
func (m *LinkedHashMap[K, V]) SetEvict(key K, value V) (K, V, bool) {
	var zeroK K
	var zeroV V
	m.ensureInit()
	if n, ok := m.hashtable[key]; ok {
		n.value = value
		if m.accessOrder {
			unlink(n)
			insertBefore(m.list, n)
		}
		return zeroK, zeroV, false
	}
	var (
		n        *node[K, V]
		evictedK K
		evictedV V
		evicted  bool
	)
	if len(m.hashtable) >= m.maxElements {
		n = m.list.next
		evictedK = n.key
		evictedV = n.value
		evicted = true
		unlink(n)
		delete(m.hashtable, n.key)
		n.key = key
		n.value = value
	} else {
		n = &node[K, V]{
			key:   key,
			value: value,
		}
	}
	m.hashtable[key] = n
	insertBefore(m.list, n)
	return evictedK, evictedV, evicted
}

// SetAll copies all key-value pairs from seq into the map, overwriting values
// for existing keys.
func (m *LinkedHashMap[K, V]) SetAll(seq iter.Seq2[K, V]) {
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
		m.Set(k, v)
	}
	for _, entry := range buf {
		m.Set(entry.key, entry.val)
	}
}

// SetFirst inserts or updates key at the front of the map. If key is new and
// the map is at maxElements, the back entry is evicted and its node is reused
// in place.
func (m *LinkedHashMap[K, V]) SetFirst(key K, value V) {
	m.ensureInit()
	if n, ok := m.hashtable[key]; ok {
		n.value = value
		unlink(n)
		insertBefore(m.list.next, n)
		return
	}
	var n *node[K, V]
	if len(m.hashtable) >= m.maxElements {
		n = m.list.prev
		unlink(n)
		delete(m.hashtable, n.key)
		n.key = key
		n.value = value
	} else {
		n = &node[K, V]{
			key:   key,
			value: value,
		}
	}
	m.hashtable[key] = n
	insertBefore(m.list.next, n)
}

// SetLast inserts or updates key at the end of the map. If key is new and the
// map is at maxElements, the front entry is evicted and its node is reused in
// place.
func (m *LinkedHashMap[K, V]) SetLast(key K, value V) {
	m.ensureInit()
	if n, ok := m.hashtable[key]; ok {
		n.value = value
		unlink(n)
		insertBefore(m.list, n)
		return
	}
	m.Set(key, value)
}

// PopFirst removes and returns the first key-value pair and reports whether
// the map was non-empty.
func (m *LinkedHashMap[K, V]) PopFirst() (K, V, bool) {
	if len(m.hashtable) == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	e := m.list.next
	unlink(e)
	delete(m.hashtable, e.key)
	return e.key, e.value, true
}

// PopLast removes and returns the last key-value pair and reports whether the
// map was non-empty.
func (m *LinkedHashMap[K, V]) PopLast() (K, V, bool) {
	if len(m.hashtable) == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	e := m.list.prev
	unlink(e)
	delete(m.hashtable, e.key)
	return e.key, e.value, true
}

// Delete removes the mapping for key if present.
func (m *LinkedHashMap[K, V]) Delete(key K) {
	if n, ok := m.hashtable[key]; ok {
		unlink(n)
		delete(m.hashtable, key)
	}
}

// Clear removes all key-value pairs from the map.
func (m *LinkedHashMap[K, V]) Clear() {
	if m.maxElements <= 0 {
		m.maxElements = math.MaxInt
	}
	m.hashtable = make(map[K]*node[K, V])
	m.list = sentinel[K, V]()
}

// Get returns the value associated with key and reports whether it was found.
// If found and access order is enabled, the entry moves to the back.
func (m *LinkedHashMap[K, V]) Get(key K) (V, bool) {
	n, ok := m.hashtable[key]
	if !ok {
		var zero V
		return zero, false
	}
	if m.accessOrder {
		unlink(n)
		insertBefore(m.list, n)
	}
	return n.value, true
}

// Peek returns the value associated with key and reports whether it was found
// without updating access order.
func (m *LinkedHashMap[K, V]) Peek(key K) (V, bool) {
	n, ok := m.hashtable[key]
	if !ok {
		var zero V
		return zero, false
	}
	return n.value, true
}

// First returns the first key-value pair without removing it and reports
// whether the map is non-empty.
func (m *LinkedHashMap[K, V]) First() (K, V, bool) {
	if len(m.hashtable) == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	e := m.list.next
	return e.key, e.value, true
}

// Last returns the last key-value pair without removing it and reports whether
// the map is non-empty.
func (m *LinkedHashMap[K, V]) Last() (K, V, bool) {
	if len(m.hashtable) == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	e := m.list.prev
	return e.key, e.value, true
}

// Has reports whether the map contains key.
func (m *LinkedHashMap[K, V]) Has(key K) bool {
	_, ok := m.hashtable[key]
	return ok
}

// Len returns the number of key-value pairs in the map.
func (m *LinkedHashMap[K, V]) Len() int {
	return len(m.hashtable)
}

// All returns an iterator over all key-value pairs in encounter order.
func (m *LinkedHashMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		end := m.list
		if end == nil {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		for cur := end.next; cur != end; {
			next := cur.next
			if !yield(cur.key, cur.value) {
				return
			}
			cur = next
		}
	}
}

// Keys returns an iterator over all keys in encounter order.
func (m *LinkedHashMap[K, V]) Keys() iter.Seq[K] {
	return func(yield func(K) bool) {
		end := m.list
		if end == nil {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		for cur := end.next; cur != end; {
			next := cur.next
			if !yield(cur.key) {
				return
			}
			cur = next
		}
	}
}

// Values returns an iterator over all values in encounter order.
func (m *LinkedHashMap[K, V]) Values() iter.Seq[V] {
	return func(yield func(V) bool) {
		end := m.list
		if end == nil {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		for cur := end.next; cur != end; {
			next := cur.next
			if !yield(cur.value) {
				return
			}
			cur = next
		}
	}
}

// Backward returns an iterator over key-value pairs in reverse encounter
// order.
func (m *LinkedHashMap[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		end := m.list
		if end == nil {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		for cur := end.prev; cur != end; {
			prev := cur.prev
			if !yield(cur.key, cur.value) {
				return
			}
			cur = prev
		}
	}
}

// BackwardKeys returns an iterator over keys in reverse encounter order.
func (m *LinkedHashMap[K, V]) BackwardKeys() iter.Seq[K] {
	return func(yield func(K) bool) {
		end := m.list
		if end == nil {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		for cur := end.prev; cur != end; {
			prev := cur.prev
			if !yield(cur.key) {
				return
			}
			cur = prev
		}
	}
}

// BackwardValues returns an iterator over values in reverse encounter order.
func (m *LinkedHashMap[K, V]) BackwardValues() iter.Seq[V] {
	return func(yield func(V) bool) {
		end := m.list
		if end == nil {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		for cur := end.prev; cur != end; {
			prev := cur.prev
			if !yield(cur.value) {
				return
			}
			cur = prev
		}
	}
}

// String returns a string representation of the map in encounter order,
// matching Go's built-in map format.
func (m *LinkedHashMap[K, V]) String() string {
	if len(m.hashtable) == 0 {
		return "map[]"
	}
	var sb strings.Builder
	sb.WriteString("map[")
	first := true
	for cur := m.list.next; cur != m.list; cur = cur.next {
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		_, _ = fmt.Fprintf(&sb, "%v:%v", cur.key, cur.value)
	}
	sb.WriteByte(']')
	return sb.String()
}

func (m *LinkedHashMap[K, V]) ensureInit() {
	if m.hashtable == nil {
		m.hashtable = make(map[K]*node[K, V])
		m.list = sentinel[K, V]()
		if m.maxElements <= 0 {
			m.maxElements = math.MaxInt
		}
	}
}

func (m *LinkedHashMap[K, V]) restoreBulk(prevBulk, prevSelf bool) {
	m.inBulk = prevBulk
	m.selfIter = prevSelf
}

func defaultConfig() *config {
	return &config{
		order:       insertionOrder,
		maxElements: math.MaxInt,
	}
}

type node[K, V any] struct {
	key   K
	value V
	prev  *node[K, V]
	next  *node[K, V]
}

func sentinel[K, V any]() *node[K, V] {
	n := &node[K, V]{}
	n.prev = n
	n.next = n
	return n
}

func insertBefore[K, V any](n *node[K, V], b *node[K, V]) {
	b.prev = n.prev
	b.next = n
	n.prev.next = b
	n.prev = b
}

func unlink[K, V any](n *node[K, V]) {
	n.prev.next = n.next
	n.next.prev = n.prev
	n.prev = nil
	n.next = nil
}
