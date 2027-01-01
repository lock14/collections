// Package linkedhashmap provides a generic hash map that preserves insertion
// or access order.
//
// [LinkedHashMap] implements [fmt.Stringer] by pairing a Go hash map with a
// paged, index-linked entry arena. Choose linkedhashmap for deterministic
// encounter-order iteration or bounded least recently used (LRU) caching. For
// unordered O(1) maps with lower per-entry overhead, use a built-in Go map;
// for sorted key order, use package treemap.
//
// # Complexity
//
//   - Get, Peek, Set, SetEvict, SetFirst, SetLast, Delete, Has, PopFirst,
//     PopLast: average O(1) (amortized O(1) on Delete/Pop when arena
//     compaction runs)
//   - SetAll: average O(k) for k input entries
//   - First, Last, Len, Clear: O(1)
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
// 1, or an option is nil. [LinkedHashMap.Set], [LinkedHashMap.SetEvict],
// [LinkedHashMap.SetFirst], and [LinkedHashMap.SetLast] panic if key is NaN.
// [LinkedHashMap.First], [LinkedHashMap.Last], [LinkedHashMap.PopFirst], and
// [LinkedHashMap.PopLast] return (zero, zero, false) when empty. Evicting an
// entry during bounded Set, SetEvict, SetFirst, or SetLast reuses the evicted
// arena slot in place for zero-allocation steady-state LRU operation.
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
)

var _ fmt.Stringer = (*LinkedHashMap[int, int])(nil)

// keyOrder specifies the iteration order maintained by a LinkedHashMap.
type keyOrder bool

const (
	insertionOrder keyOrder = false
	accessOrder    keyOrder = true

	pageShift = 6
	pageSize  = 1 << pageShift
	pageMask  = pageSize - 1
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

type entry[K comparable, V any] struct {
	key  K
	val  V
	prev int32 // 1-based global slot: ((pid << pageShift) | slot) + 1; 0 == none
	next int32 // 1-based global slot; 0 == none (or 1-based local free slot)
}

type page[K comparable, V any] struct {
	entries  [pageSize]entry[K, V]
	used     uint8 // bump cursor 0..pageSize
	live     uint8 // live entries 0..pageSize
	freeHead uint8 // 1-based local free slot (1..pageSize); 0 == none
	inFree   bool  // true while this page index is queued in freePages
}

// LinkedHashMap is a hash map backed by a paged, index-linked arena that
// preserves insertion or access order and supports optional bounded-size
// eviction. The zero value of LinkedHashMap is an empty insertion-order map
// ready to use.
type LinkedHashMap[K comparable, V any] struct {
	hashtable   map[K]int32
	pages       []*page[K, V]
	freePages   []int32
	activePages int
	peakMapLen  int
	head        int32
	tail        int32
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
	m := &LinkedHashMap[K, V]{
		accessOrder: cfg.order,
		maxElements: cfg.maxElements,
	}
	if cfg.capacity > 0 {
		m.hashtable = make(map[K]int32, cfg.capacity)
	}
	return m
}

// NewLRU creates a bounded, access-ordered LinkedHashMap holding at most
// maxElements entries. Access ordering and maxElements take precedence over
// conflicting options in opts. It panics if maxElements is less than 1,
// capacity is negative, or an option is nil.
func NewLRU[K comparable, V any](maxElements int, opts ...Option) *LinkedHashMap[K, V] {
	allOpts := make([]Option, 0, len(opts)+2)
	allOpts = append(allOpts, opts...)
	allOpts = append(allOpts, WithAccessOrder(), WithMaxElements(maxElements))
	return New[K, V](allOpts...)
}

// Set associates value with key in the map. If key already exists and access
// order is enabled, the entry moves to the back. If key is new and the map is
// at maxElements, the front entry is evicted and its slot is reused in place.
func (m *LinkedHashMap[K, V]) Set(key K, value V) {
	_, _, _ = m.SetEvict(key, value)
}

func isNaN[T comparable](v T) bool {
	w := v
	return v != w
}

// SetEvict associates value with key in the map, returning the evicted eldest
// key-value pair and true if inserting a new key caused eviction at
// maxElements. If key already existed or no entry was evicted, it returns
// (zero, zero, false). The evicted slot is reused in place for zero-allocation
// steady-state LRU operation. It panics if key is NaN.
func (m *LinkedHashMap[K, V]) SetEvict(key K, value V) (K, V, bool) {
	if isNaN(key) {
		panic("linkedhashmap: key cannot be NaN")
	}
	var zeroK K
	var zeroV V
	m.ensureInit()
	if idx, ok := m.hashtable[key]; ok {
		m.entryPtr(idx).val = value
		if m.accessOrder {
			m.moveToBack(idx)
		}
		return zeroK, zeroV, false
	}
	return m.insertNewAtTail(key, value)
}

func (m *LinkedHashMap[K, V]) insertNewAtTail(key K, value V) (K, V, bool) {
	if len(m.hashtable) >= m.maxElements {
		idx := m.head
		e := m.entryPtr(idx)
		evictedK, evictedV := e.key, e.val
		delete(m.hashtable, evictedK)
		e.key = key
		e.val = value
		m.hashtable[key] = idx
		m.moveToBack(idx)
		return evictedK, evictedV, true
	}
	idx := m.allocSlot(key, value)
	m.hashtable[key] = idx
	m.trackPeak()
	m.pushBack(idx)
	var zeroK K
	var zeroV V
	return zeroK, zeroV, false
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
	for _, p := range buf {
		m.Set(p.key, p.val)
	}
}

// SetFirst inserts or updates key at the front of the map. If key is new and
// the map is at maxElements, the back entry is evicted and its slot is reused
// in place. It panics if key is NaN.
func (m *LinkedHashMap[K, V]) SetFirst(key K, value V) {
	if isNaN(key) {
		panic("linkedhashmap: key cannot be NaN")
	}
	m.ensureInit()
	if idx, ok := m.hashtable[key]; ok {
		m.entryPtr(idx).val = value
		m.moveToFront(idx)
		return
	}
	if len(m.hashtable) >= m.maxElements {
		idx := m.tail
		e := m.entryPtr(idx)
		delete(m.hashtable, e.key)
		e.key = key
		e.val = value
		m.hashtable[key] = idx
		m.moveToFront(idx)
		return
	}
	idx := m.allocSlot(key, value)
	m.hashtable[key] = idx
	m.trackPeak()
	m.pushFront(idx)
}

// SetLast inserts or updates key at the end of the map. If key is new and the
// map is at maxElements, the front entry is evicted and its slot is reused in
// place. It panics if key is NaN.
func (m *LinkedHashMap[K, V]) SetLast(key K, value V) {
	if isNaN(key) {
		panic("linkedhashmap: key cannot be NaN")
	}
	m.ensureInit()
	if idx, ok := m.hashtable[key]; ok {
		m.entryPtr(idx).val = value
		m.moveToBack(idx)
		return
	}
	_, _, _ = m.insertNewAtTail(key, value)
}

// PopFirst removes and returns the first key-value pair and reports whether
// the map was non-empty.
func (m *LinkedHashMap[K, V]) PopFirst() (K, V, bool) {
	if m.head == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	idx := m.head
	e := m.entryPtr(idx)
	k, v := e.key, e.val
	m.unlink(idx)
	delete(m.hashtable, k)
	m.freeSlot(idx)
	m.maybeShrink()
	return k, v, true
}

// PopLast removes and returns the last key-value pair and reports whether the
// map was non-empty.
func (m *LinkedHashMap[K, V]) PopLast() (K, V, bool) {
	if m.tail == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	idx := m.tail
	e := m.entryPtr(idx)
	k, v := e.key, e.val
	m.unlink(idx)
	delete(m.hashtable, k)
	m.freeSlot(idx)
	m.maybeShrink()
	return k, v, true
}

// Delete removes the mapping for key if present.
func (m *LinkedHashMap[K, V]) Delete(key K) {
	idx, ok := m.hashtable[key]
	if !ok {
		return
	}
	m.unlink(idx)
	delete(m.hashtable, key)
	m.freeSlot(idx)
	m.maybeShrink()
}

// Clear removes all key-value pairs from the map and releases backing storage.
func (m *LinkedHashMap[K, V]) Clear() {
	m.hashtable = nil
	m.pages = nil
	m.freePages = nil
	m.activePages = 0
	m.peakMapLen = 0
	m.head = 0
	m.tail = 0
}

// Get returns the value associated with key and reports whether it was found.
// If found and access order is enabled, the entry moves to the back.
func (m *LinkedHashMap[K, V]) Get(key K) (V, bool) {
	idx, ok := m.hashtable[key]
	if !ok {
		var zero V
		return zero, false
	}
	v := m.entryPtr(idx).val
	if m.accessOrder {
		m.moveToBack(idx)
	}
	return v, true
}

// Peek returns the value associated with key and reports whether it was found
// without updating access order.
func (m *LinkedHashMap[K, V]) Peek(key K) (V, bool) {
	idx, ok := m.hashtable[key]
	if !ok {
		var zero V
		return zero, false
	}
	return m.entryPtr(idx).val, true
}

// First returns the first key-value pair without removing it and reports
// whether the map is non-empty.
func (m *LinkedHashMap[K, V]) First() (K, V, bool) {
	if m.head == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	e := m.entryPtr(m.head)
	return e.key, e.val, true
}

// Last returns the last key-value pair without removing it and reports whether
// the map is non-empty.
func (m *LinkedHashMap[K, V]) Last() (K, V, bool) {
	if m.tail == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	e := m.entryPtr(m.tail)
	return e.key, e.val, true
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
		pages := m.pages
		cur := m.head
		if cur == 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		raw := cur - 1
		curPID := raw >> pageShift
		p := pages[curPID]
		for {
			e := &p.entries[raw&pageMask]
			next := e.next
			if !yield(e.key, e.val) || next == 0 {
				return
			}
			raw = next - 1
			if pid := raw >> pageShift; pid != curPID {
				curPID = pid
				p = pages[pid]
			}
		}
	}
}

// Keys returns an iterator over all keys in encounter order.
func (m *LinkedHashMap[K, V]) Keys() iter.Seq[K] {
	return func(yield func(K) bool) {
		pages := m.pages
		cur := m.head
		if cur == 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		raw := cur - 1
		curPID := raw >> pageShift
		p := pages[curPID]
		for {
			e := &p.entries[raw&pageMask]
			next := e.next
			if !yield(e.key) || next == 0 {
				return
			}
			raw = next - 1
			if pid := raw >> pageShift; pid != curPID {
				curPID = pid
				p = pages[pid]
			}
		}
	}
}

// Values returns an iterator over all values in encounter order.
func (m *LinkedHashMap[K, V]) Values() iter.Seq[V] {
	return func(yield func(V) bool) {
		pages := m.pages
		cur := m.head
		if cur == 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		raw := cur - 1
		curPID := raw >> pageShift
		p := pages[curPID]
		for {
			e := &p.entries[raw&pageMask]
			next := e.next
			if !yield(e.val) || next == 0 {
				return
			}
			raw = next - 1
			if pid := raw >> pageShift; pid != curPID {
				curPID = pid
				p = pages[pid]
			}
		}
	}
}

// Backward returns an iterator over key-value pairs in reverse encounter
// order.
func (m *LinkedHashMap[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		pages := m.pages
		cur := m.tail
		if cur == 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		raw := cur - 1
		curPID := raw >> pageShift
		p := pages[curPID]
		for {
			e := &p.entries[raw&pageMask]
			prev := e.prev
			if !yield(e.key, e.val) || prev == 0 {
				return
			}
			raw = prev - 1
			if pid := raw >> pageShift; pid != curPID {
				curPID = pid
				p = pages[pid]
			}
		}
	}
}

// BackwardKeys returns an iterator over keys in reverse encounter order.
func (m *LinkedHashMap[K, V]) BackwardKeys() iter.Seq[K] {
	return func(yield func(K) bool) {
		pages := m.pages
		cur := m.tail
		if cur == 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		raw := cur - 1
		curPID := raw >> pageShift
		p := pages[curPID]
		for {
			e := &p.entries[raw&pageMask]
			prev := e.prev
			if !yield(e.key) || prev == 0 {
				return
			}
			raw = prev - 1
			if pid := raw >> pageShift; pid != curPID {
				curPID = pid
				p = pages[pid]
			}
		}
	}
}

// BackwardValues returns an iterator over values in reverse encounter order.
func (m *LinkedHashMap[K, V]) BackwardValues() iter.Seq[V] {
	return func(yield func(V) bool) {
		pages := m.pages
		cur := m.tail
		if cur == 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		raw := cur - 1
		curPID := raw >> pageShift
		p := pages[curPID]
		for {
			e := &p.entries[raw&pageMask]
			prev := e.prev
			if !yield(e.val) || prev == 0 {
				return
			}
			raw = prev - 1
			if pid := raw >> pageShift; pid != curPID {
				curPID = pid
				p = pages[pid]
			}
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
	for cur := m.head; cur != 0; {
		raw := cur - 1
		e := &m.pages[raw>>pageShift].entries[raw&pageMask]
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		_, _ = fmt.Fprintf(&sb, "%v:%v", e.key, e.val)
		cur = e.next
	}
	sb.WriteByte(']')
	return sb.String()
}

func encodeIdx(pid int32, slot int) int32 {
	return ((pid << pageShift) | int32(slot)) + 1
}

func (m *LinkedHashMap[K, V]) entryPtr(idx int32) *entry[K, V] {
	raw := idx - 1
	return &m.pages[raw>>pageShift].entries[raw&pageMask]
}

func (m *LinkedHashMap[K, V]) ensureInit() {
	if m.hashtable == nil {
		m.hashtable = make(map[K]int32)
		if m.maxElements <= 0 {
			m.maxElements = math.MaxInt
		}
	}
}

func (m *LinkedHashMap[K, V]) allocSlot(key K, val V) int32 {
	if len(m.freePages) > 0 {
		pid := m.freePages[len(m.freePages)-1]
		p := m.pages[pid]
		if p == nil {
			p = &page[K, V]{inFree: true}
			m.pages[pid] = p
			m.activePages++
		}
		var slot int
		if p.freeHead != 0 {
			slot = int(p.freeHead - 1)
			p.freeHead = uint8(p.entries[slot].next)
		} else {
			slot = int(p.used)
			p.used++
		}
		p.entries[slot] = entry[K, V]{key: key, val: val}
		p.live++
		if p.used == pageSize && p.freeHead == 0 {
			m.freePages = m.freePages[:len(m.freePages)-1]
			p.inFree = false
		}
		return encodeIdx(pid, slot)
	}
	pid := int32(len(m.pages))
	p := &page[K, V]{used: 1, live: 1, inFree: true}
	p.entries[0] = entry[K, V]{key: key, val: val}
	m.pages = append(m.pages, p)
	m.freePages = append(m.freePages, pid)
	m.activePages++
	return encodeIdx(pid, 0)
}

func (m *LinkedHashMap[K, V]) freeSlot(idx int32) {
	raw := idx - 1
	pid := raw >> pageShift
	slot := int(raw & pageMask)
	p := m.pages[pid]
	p.entries[slot] = entry[K, V]{next: int32(p.freeHead)}
	p.freeHead = uint8(slot + 1)
	p.live--
	if p.live == 0 && len(m.freePages) > 1 {
		m.pages[pid] = nil
		m.activePages--
		return
	}
	if !p.inFree {
		p.inFree = true
		m.freePages = append(m.freePages, pid)
	}
}

func (m *LinkedHashMap[K, V]) unlink(idx int32) {
	e := m.entryPtr(idx)
	prev, next := e.prev, e.next
	if prev != 0 {
		m.entryPtr(prev).next = next
	} else {
		m.head = next
	}
	if next != 0 {
		m.entryPtr(next).prev = prev
	} else {
		m.tail = prev
	}
	e.prev = 0
	e.next = 0
}

func (m *LinkedHashMap[K, V]) pushBack(idx int32) {
	e := m.entryPtr(idx)
	e.prev = m.tail
	e.next = 0
	if m.tail != 0 {
		m.entryPtr(m.tail).next = idx
	} else {
		m.head = idx
	}
	m.tail = idx
}

func (m *LinkedHashMap[K, V]) pushFront(idx int32) {
	e := m.entryPtr(idx)
	e.prev = 0
	e.next = m.head
	if m.head != 0 {
		m.entryPtr(m.head).prev = idx
	} else {
		m.tail = idx
	}
	m.head = idx
}

func (m *LinkedHashMap[K, V]) moveToBack(idx int32) {
	if idx == m.tail {
		return
	}
	m.unlink(idx)
	m.pushBack(idx)
}

func (m *LinkedHashMap[K, V]) moveToFront(idx int32) {
	if idx == m.head {
		return
	}
	m.unlink(idx)
	m.pushFront(idx)
}

func (m *LinkedHashMap[K, V]) trackPeak() {
	if len(m.hashtable) > m.peakMapLen {
		m.peakMapLen = len(m.hashtable)
	}
}

func (m *LinkedHashMap[K, V]) maybeShrink() {
	n := len(m.hashtable)
	if n == 0 {
		if len(m.pages) > 1 {
			m.Clear()
		}
		return
	}
	if (m.activePages >= 4 && n*4 <= m.activePages*pageSize) ||
		(len(m.pages) >= 4 && m.activePages*4 <= len(m.pages)) {
		numPages := (n + pageSize - 1) / pageSize
		newPages := make([]*page[K, V], numPages)
		for i := range numPages {
			newPages[i] = &page[K, V]{}
		}
		newHT := make(map[K]int32, max(n*2, pageSize))
		dst := int32(0)
		for cur := m.head; cur != 0; {
			raw := cur - 1
			oldE := &m.pages[raw>>pageShift].entries[raw&pageMask]
			dp := newPages[dst>>pageShift]
			dSlot := int(dst & pageMask)
			var nextIdx int32
			if int(dst)+1 < n {
				nextIdx = dst + 2
			}
			dp.entries[dSlot] = entry[K, V]{
				key:  oldE.key,
				val:  oldE.val,
				prev: dst,
				next: nextIdx,
			}
			dp.used++
			dp.live++
			newHT[oldE.key] = dst + 1
			dst++
			cur = oldE.next
		}
		var newFree []int32
		last := newPages[numPages-1]
		if last.used < pageSize {
			last.inFree = true
			newFree = []int32{int32(numPages - 1)}
		}
		m.pages = newPages
		m.freePages = newFree
		m.activePages = numPages
		m.hashtable = newHT
		m.peakMapLen = n
		m.head = 1
		m.tail = int32(n)
		return
	}
	if m.peakMapLen >= 512 && n*8 <= m.peakMapLen {
		newHT := make(map[K]int32, max(n*2, pageSize))
		for cur := m.head; cur != 0; {
			raw := cur - 1
			e := &m.pages[raw>>pageShift].entries[raw&pageMask]
			newHT[e.key] = cur
			cur = e.next
		}
		m.hashtable = newHT
		m.peakMapLen = n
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
