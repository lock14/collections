// Package linkedhashmap provides a generic hash map that preserves insertion or
// access order.
//
// [LinkedHashMap] implements [collections.MutableSequencedMap] and
// [fmt.Stringer] by pairing a Go hash map with an index-based circular doubly
// linked list arena. Choose linkedhashmap for deterministic encounter-order
// iteration or bounded least recently used (LRU) caching. For unordered O(1)
// maps with lower per-entry overhead, use package hashmap; for sorted key
// order, use package treemap.
//
// # Complexity
//
//   - Get, Put, PutFirst, PutLast, Remove, ContainsKey: average O(1)
//   - PutAll: average O(k) for k input entries
//   - First, Last, PollFirst, PollLast, Size, Empty, Clear: O(1)
//   - All, Keys, Values, Backward, BackwardKeys, BackwardValues: O(n)
//
// # Construction and behavior
//
// Construct a map with [New]. By default, entries remain in insertion order
// ([WithInsertionOrder]) with unbounded size. Configure [WithAccessOrder] to
// move accessed or updated entries to the back, [WithMaxElements] to evict the
// front entry whenever insertions exceed the limit, and [WithCapacity] to
// preallocate the hash table and entry arena.
//
// [New] panics if capacity is negative or maxElements is less than 1.
// [LinkedHashMap.First], [LinkedHashMap.Last], [LinkedHashMap.PollFirst], and
// [LinkedHashMap.PollLast] panic when the map is empty. Do not use a zero-value
// [LinkedHashMap] directly.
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
	_ collections.MutableSequencedMap[int, int] = (*LinkedHashMap[int, int])(nil)
	_ fmt.Stringer                              = (*LinkedHashMap[int, int])(nil)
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
// whenever they are accessed via Get or updated via Put.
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
// table and entry arena. New panics if capacity is negative.
func WithCapacity(capacity int) Option {
	return func(c *config) {
		c.capacity = capacity
	}
}

type entry[K, V any] struct {
	key   K
	value V
	prev  int // -1 marks a freed slot in the arena free list.
	next  int
}

// LinkedHashMap is a hash map backed by an index-based doubly linked list arena
// that preserves insertion or access order and supports optional bounded-size
// eviction. Do not use a zero-value LinkedHashMap directly; construct one with
// New.
type LinkedHashMap[K comparable, V any] struct {
	hashtable   map[K]int
	entries     []entry[K, V] // entries[0] is the circular list sentinel.
	freeHead    int
	accessOrder keyOrder
	maxElements int
	inBulk      bool
	selfIter    bool
}

type kvPair[K, V any] struct {
	key K
	val V
}

// New creates an empty LinkedHashMap configured with the given options.
// By default, it maintains insertion order and has unbounded size. It panics
// if configured with a negative capacity or maxElements less than 1.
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
	entries := make([]entry[K, V], 1, cfg.capacity+1)
	return &LinkedHashMap[K, V]{
		hashtable:   make(map[K]int, cfg.capacity),
		entries:     entries,
		accessOrder: cfg.order,
		maxElements: cfg.maxElements,
	}
}

// Put associates the specified value with the specified key in the map.
// If the key already exists and access order is enabled, the entry is moved to
// the back. If the key is new and exceeds maxElements, the front entry is
// evicted.
func (m *LinkedHashMap[K, V]) Put(key K, value V) {
	if idx, ok := m.hashtable[key]; ok {
		m.entries[idx].value = value
		if m.accessOrder {
			m.unlink(idx)
			m.insertBefore(0, idx)
		}
		return
	}
	if len(m.hashtable) >= m.maxElements {
		eldest := m.entries[0].next
		delete(m.hashtable, m.entries[eldest].key)
		m.unlink(eldest)
		m.freeSlot(eldest)
	}
	idx := m.allocSlot(key, value)
	m.hashtable[key] = idx
	m.insertBefore(0, idx)
}

// PutAll copies all key-value pairs from seq into the map, overwriting values
// for existing keys.
func (m *LinkedHashMap[K, V]) PutAll(seq iter.Seq2[K, V]) {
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
		m.Put(k, v)
	}
	for _, pair := range buf {
		m.Put(pair.key, pair.val)
	}
}

// PutFirst inserts the specified key-value pair at the front of the map.
// If the key already exists, its value is updated and it is moved to the front.
// If the key is new and exceeds maxElements, the back entry is evicted.
func (m *LinkedHashMap[K, V]) PutFirst(key K, value V) {
	if idx, ok := m.hashtable[key]; ok {
		m.entries[idx].value = value
		m.unlink(idx)
		m.insertBefore(m.entries[0].next, idx)
		return
	}
	if len(m.hashtable) >= m.maxElements {
		eldest := m.entries[0].prev
		delete(m.hashtable, m.entries[eldest].key)
		m.unlink(eldest)
		m.freeSlot(eldest)
	}
	idx := m.allocSlot(key, value)
	m.hashtable[key] = idx
	m.insertBefore(m.entries[0].next, idx)
}

// PutLast inserts the specified key-value pair at the end of the map.
// If the key already exists, its value is updated and it is moved to the back.
// If the key is new and exceeds maxElements, the front entry is evicted.
func (m *LinkedHashMap[K, V]) PutLast(key K, value V) {
	if idx, ok := m.hashtable[key]; ok {
		m.entries[idx].value = value
		m.unlink(idx)
		m.insertBefore(0, idx)
		return
	}
	m.Put(key, value)
}

// PollFirst removes and returns the first key-value pair in the map.
// It panics if the map is empty.
func (m *LinkedHashMap[K, V]) PollFirst() (K, V) {
	if m.Size() == 0 {
		panic("linkedhashmap: PollFirst called on empty map")
	}
	idx := m.entries[0].next
	k, v := m.entries[idx].key, m.entries[idx].value
	delete(m.hashtable, k)
	m.unlink(idx)
	m.freeSlot(idx)
	return k, v
}

// PollLast removes and returns the last key-value pair in the map.
// It panics if the map is empty.
func (m *LinkedHashMap[K, V]) PollLast() (K, V) {
	if m.Size() == 0 {
		panic("linkedhashmap: PollLast called on empty map")
	}
	idx := m.entries[0].prev
	k, v := m.entries[idx].key, m.entries[idx].value
	delete(m.hashtable, k)
	m.unlink(idx)
	m.freeSlot(idx)
	return k, v
}

// Remove removes the mapping for the specified key from the map if present.
func (m *LinkedHashMap[K, V]) Remove(key K) {
	if idx, ok := m.hashtable[key]; ok {
		delete(m.hashtable, key)
		m.unlink(idx)
		m.freeSlot(idx)
	}
}

// Clear removes all key-value pairs from the map.
func (m *LinkedHashMap[K, V]) Clear() {
	if m.maxElements <= 0 {
		m.maxElements = math.MaxInt
	}
	m.hashtable = make(map[K]int)
	m.entries = make([]entry[K, V], 1)
	m.freeHead = 0
}

// Get returns the value associated with the specified key, and a boolean
// indicating whether it was found. If the key is found and access order is
// enabled, the entry is moved to the back.
func (m *LinkedHashMap[K, V]) Get(key K) (V, bool) {
	idx, ok := m.hashtable[key]
	if !ok {
		var zero V
		return zero, false
	}
	val := m.entries[idx].value
	if m.accessOrder {
		m.unlink(idx)
		m.insertBefore(0, idx)
	}
	return val, true
}

// First returns the first key-value pair in the map without removing it.
// It panics if the map is empty.
func (m *LinkedHashMap[K, V]) First() (K, V) {
	if m.Size() == 0 {
		panic("linkedhashmap: First called on empty map")
	}
	e := m.entries[m.entries[0].next]
	return e.key, e.value
}

// Last returns the last key-value pair in the map without removing it.
// It panics if the map is empty.
func (m *LinkedHashMap[K, V]) Last() (K, V) {
	if m.Size() == 0 {
		panic("linkedhashmap: Last called on empty map")
	}
	e := m.entries[m.entries[0].prev]
	return e.key, e.value
}

// ContainsKey returns true if the map contains a mapping for the specified key.
func (m *LinkedHashMap[K, V]) ContainsKey(key K) bool {
	_, ok := m.hashtable[key]
	return ok
}

// Size returns the number of key-value pairs in the map.
func (m *LinkedHashMap[K, V]) Size() int {
	return len(m.hashtable)
}

// Empty returns true if the map contains no key-value pairs.
func (m *LinkedHashMap[K, V]) Empty() bool {
	return len(m.hashtable) == 0
}

// All returns an iterator over all key-value pairs in the map in encounter
// order.
func (m *LinkedHashMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if len(m.entries) == 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		for cur := m.entries[0].next; cur != 0; {
			next := m.entries[cur].next
			if !yield(m.entries[cur].key, m.entries[cur].value) {
				return
			}
			cur = next
		}
	}
}

// Keys returns an iterator over all keys in the map in encounter order.
func (m *LinkedHashMap[K, V]) Keys() iter.Seq[K] {
	return func(yield func(K) bool) {
		if len(m.entries) == 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		for cur := m.entries[0].next; cur != 0; {
			next := m.entries[cur].next
			if !yield(m.entries[cur].key) {
				return
			}
			cur = next
		}
	}
}

// Values returns an iterator over all values in the map in encounter order.
func (m *LinkedHashMap[K, V]) Values() iter.Seq[V] {
	return func(yield func(V) bool) {
		if len(m.entries) == 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		for cur := m.entries[0].next; cur != 0; {
			next := m.entries[cur].next
			if !yield(m.entries[cur].value) {
				return
			}
			cur = next
		}
	}
}

// Backward returns an iterator over the key-value pairs in reverse encounter
// order.
func (m *LinkedHashMap[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if len(m.entries) == 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		for cur := m.entries[0].prev; cur != 0; {
			prev := m.entries[cur].prev
			if !yield(m.entries[cur].key, m.entries[cur].value) {
				return
			}
			cur = prev
		}
	}
}

// BackwardKeys returns an iterator over the keys in reverse encounter order.
func (m *LinkedHashMap[K, V]) BackwardKeys() iter.Seq[K] {
	return func(yield func(K) bool) {
		if len(m.entries) == 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		for cur := m.entries[0].prev; cur != 0; {
			prev := m.entries[cur].prev
			if !yield(m.entries[cur].key) {
				return
			}
			cur = prev
		}
	}
}

// BackwardValues returns an iterator over the values in reverse encounter
// order.
func (m *LinkedHashMap[K, V]) BackwardValues() iter.Seq[V] {
	return func(yield func(V) bool) {
		if len(m.entries) == 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		for cur := m.entries[0].prev; cur != 0; {
			prev := m.entries[cur].prev
			if !yield(m.entries[cur].value) {
				return
			}
			cur = prev
		}
	}
}

// String returns a string representation of the map in encounter order,
// matching Go's built-in map format.
func (m *LinkedHashMap[K, V]) String() string {
	if m.Empty() {
		return "map[]"
	}
	var sb strings.Builder
	sb.WriteString("map[")
	first := true
	for cur := m.entries[0].next; cur != 0; cur = m.entries[cur].next {
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		_, _ = fmt.Fprintf(&sb, "%v:%v", m.entries[cur].key, m.entries[cur].value)
	}
	sb.WriteByte(']')
	return sb.String()
}

func (m *LinkedHashMap[K, V]) allocSlot(key K, value V) int {
	if m.freeHead != 0 {
		idx := m.freeHead
		m.freeHead = m.entries[idx].next
		m.entries[idx].key = key
		m.entries[idx].value = value
		return idx
	}
	idx := len(m.entries)
	m.entries = append(m.entries, entry[K, V]{key: key, value: value})
	return idx
}

func (m *LinkedHashMap[K, V]) freeSlot(idx int) {
	var zeroK K
	var zeroV V
	m.entries[idx] = entry[K, V]{
		key:   zeroK,
		value: zeroV,
		prev:  -1,
		next:  m.freeHead,
	}
	m.freeHead = idx
}

func (m *LinkedHashMap[K, V]) insertBefore(target, idx int) {
	prev := m.entries[target].prev
	m.entries[idx].prev = prev
	m.entries[idx].next = target
	m.entries[prev].next = idx
	m.entries[target].prev = idx
}

func (m *LinkedHashMap[K, V]) unlink(idx int) {
	prev := m.entries[idx].prev
	next := m.entries[idx].next
	m.entries[prev].next = next
	m.entries[next].prev = prev
	m.entries[idx].prev = -1
	m.entries[idx].next = 0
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
