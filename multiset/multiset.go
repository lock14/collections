// Package multiset provides a generic hash-backed multiset (bag) tracking
// element multiplicities.
//
// [MultiSet] maps unique comparable elements to positive integer counts and
// implements [fmt.Stringer]. Choose multiset for histograms, token counters,
// inventory ledgers, or reference counting. For unique membership without
// counts, use package hashset.
//
// # Complexity
//
//   - Add, AddN, Delete, DeleteN, DeleteAll, SetCount, Count, Has, Len,
//     UniqueLen, Clear: O(1) average
//   - AddAll: O(k) average for k input elements
//   - Counts: O(u) where u is UniqueLen()
//   - All: O(n) where n is Len()
//
// # Construction and behavior
//
// Construct a multiset with [New] and optional non-generic [Option] values
// such as [WithCapacity]. The zero value is fully usable without
// initialization.
//
// [MultiSet.AddN], [MultiSet.DeleteN], and [MultiSet.SetCount] panic if n is
// negative. [MultiSet.Add], [MultiSet.AddN], and [MultiSet.SetCount] panic if
// elem is NaN.
// [MultiSet.Delete], [MultiSet.DeleteN], and [MultiSet.DeleteAll] act as
// silent no-ops when the element is absent, and delete the underlying entry
// once its count reaches zero. [MultiSet.Len] returns the total multiplicity
// across all elements; [MultiSet.UniqueLen] returns the number of distinct
// elements.
//
// # Concurrency
//
// [MultiSet] is not safe for concurrent use without external synchronization.
package multiset

import (
	"fmt"
	"iter"
	"math"
	"strings"
)

var _ fmt.Stringer = (*MultiSet[int])(nil)

// config holds configuration for a MultiSet.
type config struct {
	capacity int
}

// Option configures a MultiSet.
type Option func(*config)

// WithCapacity configures the initial preallocated unique-element capacity of
// the MultiSet. Passing a negative capacity causes [New] to panic.
func WithCapacity(capacity int) Option {
	return func(cfg *config) {
		cfg.capacity = capacity
	}
}

// MultiSet tracks comparable elements along with their positive integer
// multiplicities. Its zero value is ready to use.
type MultiSet[T comparable] struct {
	counts   map[T]int
	total    int
	inBulk   bool
	selfIter bool
}

// New creates a new MultiSet configured by opts. It panics if capacity is
// negative or an option is nil.
func New[T comparable](opts ...Option) *MultiSet[T] {
	cfg := &config{}
	for _, opt := range opts {
		if opt == nil {
			panic("multiset: option cannot be nil")
		}
		opt(cfg)
	}
	if cfg.capacity < 0 {
		panic("multiset: capacity cannot be negative")
	}
	return &MultiSet[T]{
		counts: make(map[T]int, cfg.capacity),
	}
}

func isNaN[T comparable](v T) bool {
	//nolint:gocritic // NaN is the only comparable value not equal to itself.
	return v != v
}

// Add increments the count of elem by 1. It panics if elem is NaN or if the
// total count overflows int.
func (s *MultiSet[T]) Add(elem T) {
	if isNaN(elem) {
		panic("multiset: element cannot be NaN")
	}
	if s.total == math.MaxInt {
		panic("multiset: count overflow")
	}
	if s.counts == nil {
		s.counts = make(map[T]int)
	}
	s.counts[elem]++
	s.total++
}

// AddN increments the count of elem by n. It panics if n < 0, elem is NaN, or
// the resulting total count overflows int.
func (s *MultiSet[T]) AddN(elem T, n int) {
	if n < 0 {
		panic("multiset: count cannot be negative")
	}
	if isNaN(elem) {
		panic("multiset: element cannot be NaN")
	}
	if n == 0 {
		return
	}
	if n > math.MaxInt-s.total {
		panic("multiset: count overflow")
	}
	if s.counts == nil {
		s.counts = make(map[T]int)
	}
	s.counts[elem] += n
	s.total += n
}

// AddAll adds every element yielded by seq. It is safe to pass s.All() to
// AddAll.
func (s *MultiSet[T]) AddAll(seq iter.Seq[T]) {
	prevBulk, prevSelf := s.inBulk, s.selfIter
	s.inBulk = true
	s.selfIter = false
	defer s.restoreBulk(prevBulk, prevSelf)

	var snapshot []T
	buffered := false
	for elem := range seq {
		if buffered || s.selfIter {
			buffered = true
			snapshot = append(snapshot, elem)
			continue
		}
		s.Add(elem)
	}
	for _, elem := range snapshot {
		s.Add(elem)
	}
}

func (s *MultiSet[T]) restoreBulk(prevBulk, prevSelf bool) {
	s.inBulk = prevBulk
	s.selfIter = prevSelf
}

// Delete decrements the count of elem by 1, removing it if its count reaches
// zero. It is a silent no-op if elem is absent.
func (s *MultiSet[T]) Delete(elem T) {
	c, ok := s.counts[elem]
	if !ok {
		return
	}
	if c == 1 {
		delete(s.counts, elem)
	} else {
		s.counts[elem] = c - 1
	}
	s.total--
	if s.total == 0 {
		s.counts = nil
	}
}

// DeleteN decrements the count of elem by up to n, removing it if its count
// reaches zero. It panics if n < 0 and is a silent no-op if elem is absent.
func (s *MultiSet[T]) DeleteN(elem T, n int) {
	if n < 0 {
		panic("multiset: count cannot be negative")
	}
	if n == 0 {
		return
	}
	c, ok := s.counts[elem]
	if !ok {
		return
	}
	if n >= c {
		delete(s.counts, elem)
		s.total -= c
		if s.total == 0 {
			s.counts = nil
		}
		return
	}
	s.counts[elem] = c - n
	s.total -= n
}

// DeleteAll removes all occurrences of elem. It is a silent no-op if elem is
// absent.
func (s *MultiSet[T]) DeleteAll(elem T) {
	c, ok := s.counts[elem]
	if !ok {
		return
	}
	delete(s.counts, elem)
	s.total -= c
	if s.total == 0 {
		s.counts = nil
	}
}

// SetCount sets the multiplicity of elem to n. If n == 0, elem is removed. It
// panics if n < 0, if elem is NaN, or if the resulting total count overflows
// int.
func (s *MultiSet[T]) SetCount(elem T, n int) {
	if n < 0 {
		panic("multiset: count cannot be negative")
	}
	if isNaN(elem) {
		panic("multiset: element cannot be NaN")
	}
	old := s.counts[elem]
	if n == 0 {
		if old > 0 {
			delete(s.counts, elem)
			s.total -= old
			if s.total == 0 {
				s.counts = nil
			}
		}
		return
	}
	if n > old && n-old > math.MaxInt-s.total {
		panic("multiset: count overflow")
	}
	if s.counts == nil {
		s.counts = make(map[T]int)
	}
	s.counts[elem] = n
	s.total += n - old
}

// Count returns the multiplicity of elem, or 0 if absent.
func (s *MultiSet[T]) Count(elem T) int {
	return s.counts[elem]
}

// Has reports whether elem is present with count > 0.
func (s *MultiSet[T]) Has(elem T) bool {
	return s.counts[elem] > 0
}

// Len returns the total number of elements including duplicates.
func (s *MultiSet[T]) Len() int {
	return s.total
}

// UniqueLen returns the number of distinct elements.
func (s *MultiSet[T]) UniqueLen() int {
	return len(s.counts)
}

// Clear removes all elements, resets total multiplicity to zero, and releases
// backing storage.
func (s *MultiSet[T]) Clear() {
	s.counts = nil
	s.total = 0
}

// All returns an iterator yielding each element repeated by its multiplicity.
// Order is unspecified. It stops immediately when yield returns false.
func (s *MultiSet[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		if s.inBulk {
			s.selfIter = true
		}
		for elem, c := range s.counts {
			for range c {
				if !yield(elem) {
					return
				}
			}
		}
	}
}

// Counts returns an iterator over distinct (element, count) pairs in
// unspecified order. It stops immediately when yield returns false.
func (s *MultiSet[T]) Counts() iter.Seq2[T, int] {
	return func(yield func(T, int) bool) {
		if s.inBulk {
			s.selfIter = true
		}
		for elem, c := range s.counts {
			if !yield(elem, c) {
				return
			}
		}
	}
}

// String returns elements formatted as [e1 e1 e2], or [] when empty.
func (s *MultiSet[T]) String() string {
	var b strings.Builder
	b.WriteByte('[')
	first := true
	for elem, c := range s.counts {
		for range c {
			if !first {
				b.WriteByte(' ')
			}
			first = false
			fmt.Fprint(&b, elem)
		}
	}
	b.WriteByte(']')
	return b.String()
}
