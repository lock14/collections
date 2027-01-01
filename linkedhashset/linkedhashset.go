// Package linkedhashset provides a generic hash-backed set preserving insertion
// or access order.
//
// [LinkedHashSet] implements [fmt.Stringer] by pairing a Go hash map with a
// paged, index-linked element arena. Choose linkedhashset for deterministic
// encounter-order iteration, explicit front and back placement, or bounded
// least recently used eviction. For unordered sets with lower overhead, use
// package hashset; for sorted order, use package treeset.
//
// # Complexity
//
//   - Add, AddEvict, AddFirst, AddLast, Delete, Has, PopFirst, PopLast:
//     average O(1) (amortized O(1) on Delete/Pop when arena compaction runs)
//   - First, Last, Len, Clear: O(1)
//   - All, Backward, DeleteFunc, RetainFunc: O(n)
//   - AddAll, HasAll, DeleteAll: average O(m) for input size m
//   - Union: average O(m) for *LinkedHashSet
//   - Intersect: average O(n) for *LinkedHashSet
//   - Difference, Equal: average O(min(n, m)) or O(n) for *LinkedHashSet
//
// # Construction and behavior
//
// Construct a set with [New] or an access-ordered bounded set with [NewLRU].
// The zero value of [LinkedHashSet] is an empty insertion-order set ready to
// use. [LinkedHashSet.Delete] acts as a silent no-op when absent.
//
// [New] and [NewLRU] panic if capacity is negative, maxElements is less than
// 1, or an option is nil. [LinkedHashSet.Add], [LinkedHashSet.AddEvict],
// [LinkedHashSet.AddFirst], and [LinkedHashSet.AddLast] panic if item is NaN.
// [LinkedHashSet.First], [LinkedHashSet.Last], [LinkedHashSet.PopFirst], and
// [LinkedHashSet.PopLast] return (zero, false) when empty. Evicting an element
// during bounded Add, AddEvict, AddFirst, or AddLast reuses the evicted arena
// slot in place for zero-allocation steady-state LRU operation.
//
// # Concurrency
//
// [LinkedHashSet] is not safe for concurrent use without external
// synchronization.
package linkedhashset

import (
	"fmt"
	"iter"
	"math"
	"strings"
)

var _ fmt.Stringer = (*LinkedHashSet[int])(nil)

const (
	pageShift = 6
	pageSize  = 1 << pageShift
	pageMask  = pageSize - 1
)

type config struct {
	accessOrder bool
	maxElements int
	capacity    int
}

// Option configures a LinkedHashSet.
type Option func(*config)

// WithAccessOrder configures the LinkedHashSet to move elements to the back
// whenever they are re-inserted via Add.
func WithAccessOrder() Option {
	return func(c *config) {
		c.accessOrder = true
	}
}

// WithInsertionOrder configures the LinkedHashSet to maintain elements in
// insertion order.
func WithInsertionOrder() Option {
	return func(c *config) {
		c.accessOrder = false
	}
}

// WithMaxElements configures the maximum number of elements the LinkedHashSet
// can hold before evicting the eldest element on insertion. New panics if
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

type setEntry[T comparable] struct {
	key  T
	prev int32 // 1-based global slot: ((pid << pageShift) | slot) + 1; 0 == none
	next int32 // 1-based global slot; 0 == none (or 1-based local free slot)
}

type setPage[T comparable] struct {
	entries  [pageSize]setEntry[T]
	used     uint8 // bump cursor 0..pageSize
	live     uint8 // live entries 0..pageSize
	freeHead uint8 // 1-based local free slot (1..pageSize); 0 == none
	inFree   bool  // true while this page index is queued in freePages
}

// LinkedHashSet represents a set of unique elements backed by a paged,
// index-linked arena that preserves insertion or access order. The zero value
// of LinkedHashSet is an empty insertion-order set ready to use.
type LinkedHashSet[T comparable] struct {
	hashtable   map[T]int32
	pages       []*setPage[T]
	freePages   []int32
	activePages int
	peakMapLen  int
	head        int32
	tail        int32
	accessOrder bool
	maxElements int
	inBulk      bool
	selfIter    bool
}

// New creates an empty LinkedHashSet configured with opts. By default, it
// maintains insertion order and has unbounded size. It panics if capacity is
// negative, maxElements is less than 1, or an option is nil.
func New[T comparable](opts ...Option) *LinkedHashSet[T] {
	cfg := &config{
		maxElements: math.MaxInt,
	}
	for _, opt := range opts {
		if opt == nil {
			panic("linkedhashset: option cannot be nil")
		}
		opt(cfg)
	}
	if cfg.capacity < 0 {
		panic("linkedhashset: capacity cannot be negative")
	}
	if cfg.maxElements <= 0 {
		panic("linkedhashset: maxElements must be at least 1")
	}
	s := &LinkedHashSet[T]{
		accessOrder: cfg.accessOrder,
		maxElements: cfg.maxElements,
	}
	if cfg.capacity > 0 {
		s.hashtable = make(map[T]int32, cfg.capacity)
	}
	return s
}

// NewLRU creates a bounded, access-ordered LinkedHashSet holding at most
// maxElements entries. Access ordering and maxElements take precedence over
// conflicting options in opts. It panics if maxElements is less than 1,
// capacity is negative, or an option is nil.
func NewLRU[T comparable](maxElements int, opts ...Option) *LinkedHashSet[T] {
	allOpts := make([]Option, 0, len(opts)+2)
	allOpts = append(allOpts, opts...)
	allOpts = append(allOpts, WithAccessOrder(), WithMaxElements(maxElements))
	return New[T](allOpts...)
}

// Add inserts item into the set. If item already exists and access order is
// enabled, it moves to the back. If item is new and exceeds maxElements, the
// front element is evicted.
func (s *LinkedHashSet[T]) Add(item T) {
	_, _ = s.AddEvict(item)
}

func isNaN[T comparable](v T) bool {
	w := v
	return v != w
}

// AddEvict inserts item into the set, returning the evicted eldest element and
// true if inserting a new element caused eviction at maxElements. If item
// already existed or no element was evicted, it returns (zero, false). It
// panics if item is NaN.
func (s *LinkedHashSet[T]) AddEvict(item T) (T, bool) {
	if isNaN(item) {
		panic("linkedhashset: element cannot be NaN")
	}
	var zero T
	s.ensureInit()
	if idx, ok := s.hashtable[item]; ok {
		if s.accessOrder {
			s.moveToBack(idx)
		}
		return zero, false
	}
	return s.insertNewAtTail(item)
}

func (s *LinkedHashSet[T]) insertNewAtTail(item T) (T, bool) {
	if len(s.hashtable) >= s.maxElements {
		idx := s.head
		e := s.entryPtr(idx)
		evicted := e.key
		delete(s.hashtable, evicted)
		e.key = item
		s.hashtable[item] = idx
		s.moveToBack(idx)
		return evicted, true
	}
	idx := s.allocSlot(item)
	s.hashtable[item] = idx
	s.trackPeak()
	s.pushBack(idx)
	var zero T
	return zero, false
}

// AddFirst inserts item at the front of the set. If item already exists, it
// moves to the front. If item is new and exceeds maxElements, the back element
// is evicted. It panics if item is NaN.
func (s *LinkedHashSet[T]) AddFirst(item T) {
	if isNaN(item) {
		panic("linkedhashset: element cannot be NaN")
	}
	s.ensureInit()
	if idx, ok := s.hashtable[item]; ok {
		s.moveToFront(idx)
		return
	}
	if len(s.hashtable) >= s.maxElements {
		idx := s.tail
		e := s.entryPtr(idx)
		delete(s.hashtable, e.key)
		e.key = item
		s.hashtable[item] = idx
		s.moveToFront(idx)
		return
	}
	idx := s.allocSlot(item)
	s.hashtable[item] = idx
	s.trackPeak()
	s.pushFront(idx)
}

// AddLast inserts item at the end of the set. If item already exists, it moves
// to the back. If item is new and exceeds maxElements, the front element is
// evicted. It panics if item is NaN.
func (s *LinkedHashSet[T]) AddLast(item T) {
	if isNaN(item) {
		panic("linkedhashset: element cannot be NaN")
	}
	s.ensureInit()
	if idx, ok := s.hashtable[item]; ok {
		s.moveToBack(idx)
		return
	}
	_, _ = s.insertNewAtTail(item)
}

// AddAll inserts all elements from sequence into the set.
func (s *LinkedHashSet[T]) AddAll(sequence iter.Seq[T]) {
	prevBulk, prevSelf := s.inBulk, s.selfIter
	s.inBulk = true
	s.selfIter = false
	defer s.restoreBulk(prevBulk, prevSelf)

	var buf []T
	buffered := false
	for t := range sequence {
		if buffered || s.selfIter {
			buffered = true
			buf = append(buf, t)
			continue
		}
		s.Add(t)
	}
	for _, t := range buf {
		s.Add(t)
	}
}

// PopFirst removes and returns the first element and reports whether the set
// was non-empty.
func (s *LinkedHashSet[T]) PopFirst() (T, bool) {
	if s.head == 0 {
		var zero T
		return zero, false
	}
	idx := s.head
	key := s.entryPtr(idx).key
	s.unlink(idx)
	delete(s.hashtable, key)
	s.freeSlot(idx)
	s.maybeShrink()
	return key, true
}

// PopLast removes and returns the last element and reports whether the set was
// non-empty.
func (s *LinkedHashSet[T]) PopLast() (T, bool) {
	if s.tail == 0 {
		var zero T
		return zero, false
	}
	idx := s.tail
	key := s.entryPtr(idx).key
	s.unlink(idx)
	delete(s.hashtable, key)
	s.freeSlot(idx)
	s.maybeShrink()
	return key, true
}

// Delete removes item from the set if present.
func (s *LinkedHashSet[T]) Delete(item T) {
	idx, ok := s.hashtable[item]
	if !ok {
		return
	}
	s.unlink(idx)
	delete(s.hashtable, item)
	s.freeSlot(idx)
	s.maybeShrink()
}

// DeleteAll removes every element yielded by sequence from this set.
func (s *LinkedHashSet[T]) DeleteAll(sequence iter.Seq[T]) {
	if len(s.hashtable) == 0 {
		return
	}
	prevBulk, prevSelf := s.inBulk, s.selfIter
	s.inBulk = true
	s.selfIter = false
	defer s.restoreBulk(prevBulk, prevSelf)

	var buf []T
	buffered := false
	for t := range sequence {
		if buffered || s.selfIter {
			buffered = true
			buf = append(buf, t)
			continue
		}
		s.Delete(t)
	}
	for _, t := range buf {
		s.Delete(t)
	}
}

// DeleteFunc removes every element for which del returns true. It panics if
// del is nil. The predicate must not mutate the set.
func (s *LinkedHashSet[T]) DeleteFunc(del func(T) bool) {
	if del == nil {
		panic("linkedhashset: predicate cannot be nil")
	}
	pages := s.pages
	for cur := s.head; cur != 0; {
		raw := cur - 1
		e := &pages[raw>>pageShift].entries[raw&pageMask]
		next := e.next
		if del(e.key) {
			s.Delete(e.key)
		}
		cur = next
	}
}

// RetainFunc retains only elements for which keep returns true. It panics if
// keep is nil. The predicate must not mutate the set.
func (s *LinkedHashSet[T]) RetainFunc(keep func(T) bool) {
	if keep == nil {
		panic("linkedhashset: predicate cannot be nil")
	}
	pages := s.pages
	for cur := s.head; cur != 0; {
		raw := cur - 1
		e := &pages[raw>>pageShift].entries[raw&pageMask]
		next := e.next
		if !keep(e.key) {
			s.Delete(e.key)
		}
		cur = next
	}
}

// Union adds every element present in other to s. A nil other set is treated
// as empty.
func (s *LinkedHashSet[T]) Union(other *LinkedHashSet[T]) {
	if other == nil || other == s || len(other.hashtable) == 0 {
		return
	}
	for cur := other.head; cur != 0; {
		raw := cur - 1
		e := &other.pages[raw>>pageShift].entries[raw&pageMask]
		s.Add(e.key)
		cur = e.next
	}
}

// Intersect retains only elements in s that are also present in other. A nil
// other set clears s.
func (s *LinkedHashSet[T]) Intersect(other *LinkedHashSet[T]) {
	if len(s.hashtable) == 0 || other == s {
		return
	}
	if other == nil || len(other.hashtable) == 0 {
		s.Clear()
		return
	}
	pages := s.pages
	for cur := s.head; cur != 0; {
		raw := cur - 1
		e := &pages[raw>>pageShift].entries[raw&pageMask]
		next := e.next
		if _, ok := other.hashtable[e.key]; !ok {
			s.Delete(e.key)
		}
		cur = next
	}
}

// Difference removes every element present in other from s. A nil other set is
// treated as empty.
func (s *LinkedHashSet[T]) Difference(other *LinkedHashSet[T]) {
	if len(s.hashtable) == 0 || other == nil || len(other.hashtable) == 0 {
		return
	}
	if other == s {
		s.Clear()
		return
	}
	if len(s.hashtable) <= len(other.hashtable) {
		pages := s.pages
		for cur := s.head; cur != 0; {
			raw := cur - 1
			e := &pages[raw>>pageShift].entries[raw&pageMask]
			next := e.next
			if _, ok := other.hashtable[e.key]; ok {
				s.Delete(e.key)
			}
			cur = next
		}
		return
	}
	for cur := other.head; cur != 0; {
		raw := cur - 1
		e := &other.pages[raw>>pageShift].entries[raw&pageMask]
		s.Delete(e.key)
		cur = e.next
	}
}

// Equal reports whether s and other contain the exact same elements regardless
// of encounter order. A nil other set is treated as empty.
func (s *LinkedHashSet[T]) Equal(other *LinkedHashSet[T]) bool {
	if s == other {
		return true
	}
	if other == nil {
		return len(s.hashtable) == 0
	}
	if len(s.hashtable) != len(other.hashtable) {
		return false
	}
	for cur := s.head; cur != 0; {
		raw := cur - 1
		e := &s.pages[raw>>pageShift].entries[raw&pageMask]
		if _, ok := other.hashtable[e.key]; !ok {
			return false
		}
		cur = e.next
	}
	return true
}

// Clear removes all elements from the set and releases backing storage.
func (s *LinkedHashSet[T]) Clear() {
	s.hashtable = nil
	s.pages = nil
	s.freePages = nil
	s.activePages = 0
	s.peakMapLen = 0
	s.head = 0
	s.tail = 0
}

// First returns the first element without removing it and reports whether the
// set is non-empty.
func (s *LinkedHashSet[T]) First() (T, bool) {
	if s.head == 0 {
		var zero T
		return zero, false
	}
	return s.entryPtr(s.head).key, true
}

// Last returns the last element without removing it and reports whether the
// set is non-empty.
func (s *LinkedHashSet[T]) Last() (T, bool) {
	if s.tail == 0 {
		var zero T
		return zero, false
	}
	return s.entryPtr(s.tail).key, true
}

// Has reports whether item is in the set.
func (s *LinkedHashSet[T]) Has(item T) bool {
	_, ok := s.hashtable[item]
	return ok
}

// HasAll reports whether every element yielded by sequence is in the set.
func (s *LinkedHashSet[T]) HasAll(sequence iter.Seq[T]) bool {
	for item := range sequence {
		if !s.Has(item) {
			return false
		}
	}
	return true
}

// Len returns the number of elements in the set.
func (s *LinkedHashSet[T]) Len() int {
	return len(s.hashtable)
}

// All returns an iterator over the elements in encounter order.
func (s *LinkedHashSet[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		pages := s.pages
		cur := s.head
		if cur == 0 {
			return
		}
		if s.inBulk {
			s.selfIter = true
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

// Backward returns an iterator over the elements in reverse encounter order.
func (s *LinkedHashSet[T]) Backward() iter.Seq[T] {
	return func(yield func(T) bool) {
		pages := s.pages
		cur := s.tail
		if cur == 0 {
			return
		}
		if s.inBulk {
			s.selfIter = true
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

// String returns a string representation of the set in encounter order,
// matching Go's built-in slice format.
func (s *LinkedHashSet[T]) String() string {
	if len(s.hashtable) == 0 {
		return "[]"
	}
	var sb strings.Builder
	sb.WriteByte('[')
	first := true
	for cur := s.head; cur != 0; {
		raw := cur - 1
		e := &s.pages[raw>>pageShift].entries[raw&pageMask]
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		_, _ = fmt.Fprintf(&sb, "%v", e.key)
		cur = e.next
	}
	sb.WriteByte(']')
	return sb.String()
}

func encodeIdx(pid int32, slot int) int32 {
	return ((pid << pageShift) | int32(slot)) + 1
}

func (s *LinkedHashSet[T]) entryPtr(idx int32) *setEntry[T] {
	raw := idx - 1
	return &s.pages[raw>>pageShift].entries[raw&pageMask]
}

func (s *LinkedHashSet[T]) ensureInit() {
	if s.hashtable == nil {
		s.hashtable = make(map[T]int32)
		if s.maxElements <= 0 {
			s.maxElements = math.MaxInt
		}
	}
}

func (s *LinkedHashSet[T]) allocSlot(key T) int32 {
	if len(s.freePages) > 0 {
		pid := s.freePages[len(s.freePages)-1]
		p := s.pages[pid]
		if p == nil {
			p = &setPage[T]{inFree: true}
			s.pages[pid] = p
			s.activePages++
		}
		var slot int
		if p.freeHead != 0 {
			slot = int(p.freeHead - 1)
			p.freeHead = uint8(p.entries[slot].next)
		} else {
			slot = int(p.used)
			p.used++
		}
		p.entries[slot] = setEntry[T]{key: key}
		p.live++
		if p.used == pageSize && p.freeHead == 0 {
			s.freePages = s.freePages[:len(s.freePages)-1]
			p.inFree = false
		}
		return encodeIdx(pid, slot)
	}
	pid := int32(len(s.pages))
	p := &setPage[T]{used: 1, live: 1, inFree: true}
	p.entries[0] = setEntry[T]{key: key}
	s.pages = append(s.pages, p)
	s.freePages = append(s.freePages, pid)
	s.activePages++
	return encodeIdx(pid, 0)
}

func (s *LinkedHashSet[T]) freeSlot(idx int32) {
	raw := idx - 1
	pid := raw >> pageShift
	slot := int(raw & pageMask)
	p := s.pages[pid]
	p.entries[slot] = setEntry[T]{next: int32(p.freeHead)}
	p.freeHead = uint8(slot + 1)
	p.live--
	if p.live == 0 && len(s.freePages) > 1 {
		s.pages[pid] = nil
		s.activePages--
		return
	}
	if !p.inFree {
		p.inFree = true
		s.freePages = append(s.freePages, pid)
	}
}

func (s *LinkedHashSet[T]) unlink(idx int32) {
	e := s.entryPtr(idx)
	prev, next := e.prev, e.next
	if prev != 0 {
		s.entryPtr(prev).next = next
	} else {
		s.head = next
	}
	if next != 0 {
		s.entryPtr(next).prev = prev
	} else {
		s.tail = prev
	}
	e.prev = 0
	e.next = 0
}

func (s *LinkedHashSet[T]) pushBack(idx int32) {
	e := s.entryPtr(idx)
	e.prev = s.tail
	e.next = 0
	if s.tail != 0 {
		s.entryPtr(s.tail).next = idx
	} else {
		s.head = idx
	}
	s.tail = idx
}

func (s *LinkedHashSet[T]) pushFront(idx int32) {
	e := s.entryPtr(idx)
	e.prev = 0
	e.next = s.head
	if s.head != 0 {
		s.entryPtr(s.head).prev = idx
	} else {
		s.tail = idx
	}
	s.head = idx
}

func (s *LinkedHashSet[T]) moveToBack(idx int32) {
	if idx == s.tail {
		return
	}
	s.unlink(idx)
	s.pushBack(idx)
}

func (s *LinkedHashSet[T]) moveToFront(idx int32) {
	if idx == s.head {
		return
	}
	s.unlink(idx)
	s.pushFront(idx)
}

func (s *LinkedHashSet[T]) trackPeak() {
	if len(s.hashtable) > s.peakMapLen {
		s.peakMapLen = len(s.hashtable)
	}
}

func (s *LinkedHashSet[T]) maybeShrink() {
	n := len(s.hashtable)
	if n == 0 {
		if len(s.pages) > 1 {
			s.Clear()
		}
		return
	}
	if (s.activePages >= 4 && n*4 <= s.activePages*pageSize) ||
		(len(s.pages) >= 4 && s.activePages*4 <= len(s.pages)) {
		numPages := (n + pageSize - 1) / pageSize
		newPages := make([]*setPage[T], numPages)
		for i := range numPages {
			newPages[i] = &setPage[T]{}
		}
		newHT := make(map[T]int32, max(n*2, pageSize))
		dst := int32(0)
		for cur := s.head; cur != 0; {
			raw := cur - 1
			oldE := &s.pages[raw>>pageShift].entries[raw&pageMask]
			dp := newPages[dst>>pageShift]
			dSlot := int(dst & pageMask)
			var nextIdx int32
			if int(dst)+1 < n {
				nextIdx = dst + 2
			}
			dp.entries[dSlot] = setEntry[T]{
				key:  oldE.key,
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
		s.pages = newPages
		s.freePages = newFree
		s.activePages = numPages
		s.hashtable = newHT
		s.peakMapLen = n
		s.head = 1
		s.tail = int32(n)
		return
	}
	if s.peakMapLen >= 512 && n*8 <= s.peakMapLen {
		newHT := make(map[T]int32, max(n*2, pageSize))
		for cur := s.head; cur != 0; {
			raw := cur - 1
			e := &s.pages[raw>>pageShift].entries[raw&pageMask]
			newHT[e.key] = cur
			cur = e.next
		}
		s.hashtable = newHT
		s.peakMapLen = n
	}
}

func (s *LinkedHashSet[T]) restoreBulk(prevBulk, prevSelf bool) {
	s.inBulk = prevBulk
	s.selfIter = prevSelf
}
