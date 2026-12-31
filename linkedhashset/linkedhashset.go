// Package linkedhashset provides a generic hash-backed set preserving insertion
// or access order.
//
// [LinkedHashSet] implements [fmt.Stringer] on top of
// [linkedhashmap.LinkedHashMap]. Choose linkedhashset for deterministic
// encounter-order iteration, explicit front and back placement, or bounded
// least recently used eviction. For unordered sets with lower overhead, use
// package hashset; for sorted order, use package treeset.
//
// # Complexity
//
//   - Add, AddEvict, AddFirst, AddLast, Delete, Has, PopFirst, PopLast:
//     average O(1)
//   - First, Last, Len, Clear: O(1)
//   - All, Backward, DeleteFunc, RetainFunc: O(n)
//   - AddAll, HasAll, DeleteAll: average O(m) for input size m
//   - Union: average O(m) for *LinkedHashSet
//   - Intersect, Difference, Equal: average O(min(n, m)) or O(n) for
//     *LinkedHashSet
//
// # Construction and behavior
//
// Construct a set with [New] or an access-ordered bounded set with [NewLRU].
// The zero value of [LinkedHashSet] is an empty insertion-order set ready to
// use. [LinkedHashSet.Delete] acts as a silent no-op when absent.
//
// [New] and [NewLRU] panic if capacity is negative, maxElements is less than
// 1, or an option is nil. [LinkedHashSet.First], [LinkedHashSet.Last],
// [LinkedHashSet.PopFirst], and [LinkedHashSet.PopLast] return (zero, false)
// when empty.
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

	"github.com/lock14/collections/linkedhashmap"
)

var _ fmt.Stringer = (*LinkedHashSet[int])(nil)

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

// LinkedHashSet represents a set of unique elements that preserves insertion
// or access order. The zero value of LinkedHashSet is an empty insertion-order
// set ready to use.
type LinkedHashSet[T comparable] struct {
	m        linkedhashmap.LinkedHashMap[T, struct{}]
	inBulk   bool
	selfIter bool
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
	mapOpts := []linkedhashmap.Option{
		linkedhashmap.WithCapacity(cfg.capacity),
		linkedhashmap.WithMaxElements(cfg.maxElements),
	}
	if cfg.accessOrder {
		mapOpts = append(mapOpts, linkedhashmap.WithAccessOrder())
	} else {
		mapOpts = append(mapOpts, linkedhashmap.WithInsertionOrder())
	}
	return &LinkedHashSet[T]{
		m: *linkedhashmap.New[T, struct{}](mapOpts...),
	}
}

// NewLRU creates a bounded, access-ordered LinkedHashSet holding at most
// maxElements entries. It panics if maxElements is less than 1, capacity is
// negative, or an option is nil.
func NewLRU[T comparable](maxElements int, opts ...Option) *LinkedHashSet[T] {
	allOpts := make([]Option, 0, len(opts)+2)
	allOpts = append(allOpts, WithAccessOrder(), WithMaxElements(maxElements))
	allOpts = append(allOpts, opts...)
	return New[T](allOpts...)
}

// Add inserts item into the set. If item already exists and access order is
// enabled, it moves to the back. If item is new and exceeds maxElements, the
// front element is evicted.
func (s *LinkedHashSet[T]) Add(item T) {
	s.m.Set(item, struct{}{})
}

// AddEvict inserts item into the set, returning the evicted eldest element and
// true if inserting a new element caused eviction at maxElements. If item
// already existed or no element was evicted, it returns (zero, false).
func (s *LinkedHashSet[T]) AddEvict(item T) (T, bool) {
	evicted, _, ok := s.m.SetEvict(item, struct{}{})
	return evicted, ok
}

// AddFirst inserts item at the front of the set. If item already exists, it
// moves to the front. If item is new and exceeds maxElements, the back element
// is evicted.
func (s *LinkedHashSet[T]) AddFirst(item T) {
	s.m.SetFirst(item, struct{}{})
}

// AddLast inserts item at the end of the set. If item already exists, it moves
// to the back. If item is new and exceeds maxElements, the front element is
// evicted.
func (s *LinkedHashSet[T]) AddLast(item T) {
	s.m.SetLast(item, struct{}{})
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
	k, _, ok := s.m.PopFirst()
	return k, ok
}

// PopLast removes and returns the last element and reports whether the set was
// non-empty.
func (s *LinkedHashSet[T]) PopLast() (T, bool) {
	k, _, ok := s.m.PopLast()
	return k, ok
}

// Delete removes item from the set if present.
func (s *LinkedHashSet[T]) Delete(item T) {
	s.m.Delete(item)
}

// DeleteAll removes every element yielded by sequence from this set.
func (s *LinkedHashSet[T]) DeleteAll(sequence iter.Seq[T]) {
	if s.Len() == 0 {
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
// del is nil.
func (s *LinkedHashSet[T]) DeleteFunc(del func(T) bool) {
	if del == nil {
		panic("linkedhashset: predicate cannot be nil")
	}
	for k := range s.m.Keys() {
		if del(k) {
			s.Delete(k)
		}
	}
}

// RetainFunc retains only elements for which keep returns true. It panics if
// keep is nil.
func (s *LinkedHashSet[T]) RetainFunc(keep func(T) bool) {
	if keep == nil {
		panic("linkedhashset: predicate cannot be nil")
	}
	for k := range s.m.Keys() {
		if !keep(k) {
			s.Delete(k)
		}
	}
}

// Union adds every element present in other to s. A nil other set is treated
// as empty.
func (s *LinkedHashSet[T]) Union(other *LinkedHashSet[T]) {
	if other == nil || other == s || other.Len() == 0 {
		return
	}
	for k := range other.m.Keys() {
		s.Add(k)
	}
}

// Intersect retains only elements in s that are also present in other. A nil
// other set clears s.
func (s *LinkedHashSet[T]) Intersect(other *LinkedHashSet[T]) {
	if s.Len() == 0 || other == s {
		return
	}
	if other == nil || other.Len() == 0 {
		s.Clear()
		return
	}
	for k := range s.m.Keys() {
		if !other.Has(k) {
			s.Delete(k)
		}
	}
}

// Difference removes every element present in other from s. A nil other set is
// treated as empty.
func (s *LinkedHashSet[T]) Difference(other *LinkedHashSet[T]) {
	if s.Len() == 0 || other == nil || other.Len() == 0 {
		return
	}
	if other == s {
		s.Clear()
		return
	}
	if s.Len() <= other.Len() {
		for k := range s.m.Keys() {
			if other.Has(k) {
				s.Delete(k)
			}
		}
		return
	}
	for k := range other.m.Keys() {
		s.Delete(k)
	}
}

// Equal reports whether s and other contain the exact same elements regardless
// of encounter order. A nil other set is treated as empty.
func (s *LinkedHashSet[T]) Equal(other *LinkedHashSet[T]) bool {
	if s == other {
		return true
	}
	if other == nil {
		return s.Len() == 0
	}
	if s.Len() != other.Len() {
		return false
	}
	for k := range s.m.Keys() {
		if !other.Has(k) {
			return false
		}
	}
	return true
}

// Clear removes all elements from the set.
func (s *LinkedHashSet[T]) Clear() {
	s.m.Clear()
}

// First returns the first element without removing it and reports whether the
// set is non-empty.
func (s *LinkedHashSet[T]) First() (T, bool) {
	k, _, ok := s.m.First()
	return k, ok
}

// Last returns the last element without removing it and reports whether the
// set is non-empty.
func (s *LinkedHashSet[T]) Last() (T, bool) {
	k, _, ok := s.m.Last()
	return k, ok
}

// Has reports whether item is in the set.
func (s *LinkedHashSet[T]) Has(item T) bool {
	return s.m.Has(item)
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
	return s.m.Len()
}

// All returns an iterator over the elements in encounter order.
func (s *LinkedHashSet[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		if s.inBulk {
			s.selfIter = true
		}
		for k := range s.m.Keys() {
			if !yield(k) {
				return
			}
		}
	}
}

// Backward returns an iterator over the elements in reverse encounter order.
func (s *LinkedHashSet[T]) Backward() iter.Seq[T] {
	return func(yield func(T) bool) {
		if s.inBulk {
			s.selfIter = true
		}
		for k := range s.m.BackwardKeys() {
			if !yield(k) {
				return
			}
		}
	}
}

// String returns a string representation of the set in encounter order,
// matching Go's built-in slice format.
func (s *LinkedHashSet[T]) String() string {
	if s.Len() == 0 {
		return "[]"
	}
	var sb strings.Builder
	sb.WriteByte('[')
	first := true
	for item := range s.All() {
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		_, _ = fmt.Fprintf(&sb, "%v", item)
	}
	sb.WriteByte(']')
	return sb.String()
}

func (s *LinkedHashSet[T]) restoreBulk(prevBulk, prevSelf bool) {
	s.inBulk = prevBulk
	s.selfIter = prevSelf
}
