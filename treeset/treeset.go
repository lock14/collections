// Package treeset provides a sorted set backed by a B-tree.
//
// [TreeSet] implements [fmt.Stringer] on top of [treemap.TreeMap]. Choose
// treeset when elements must stay sorted for half-open range scans
// ([TreeSet.From], [TreeSet.To], [TreeSet.Between]) or proximity queries
// ([TreeSet.Lower], [TreeSet.Floor], [TreeSet.Ceiling], [TreeSet.Higher]). For
// unordered O(1) membership tests, use package hashset; for dense non-negative
// integers, use package bitset.
//
// # Complexity
//
//   - Add, Delete, Has: O(log n)
//   - AddAll: O(k log(n + k)) for k input elements
//   - HasAll, DeleteAll: O(m log n) for input size m
//   - DeleteFunc, RetainFunc: O(n log n)
//   - Union, Difference: O(m log(n + m)) for *TreeSet
//   - Intersect: O(min(n, m) log max(n, m)) for *TreeSet
//   - Equal: O(n log n) when lengths match, O(1) otherwise
//   - First, Last, PopFirst, PopLast: O(log n)
//   - Lower, Floor, Ceiling, Higher: O(log n)
//   - From, To, Between: O(k + log n) for k yielded elements
//   - All, Backward: O(n)
//   - Len, Clear: O(1)
//
// # Construction and behavior
//
// Construct a set with [New] for [cmp.Ordered] elements, or with [NewFunc] for
// custom ordering. Both accept non-generic [Option] values such as
// [WithDegree] (default [DefaultDegree]).
//
// Zero-value reads behave safely as an empty set. Mutating a zero-value
// [TreeSet] via Add or non-empty AddAll panics because no comparator is
// configured. [New] and [NewFunc] panic if degree is less than 2, cmpFunc is
// nil, or an option is nil. [TreeSet.First], [TreeSet.Last],
// [TreeSet.PopFirst], and [TreeSet.PopLast] return (zero, false) when empty.
//
// # Concurrency
//
// [TreeSet] is not safe for concurrent use without external synchronization.
package treeset

import (
	"cmp"
	"fmt"
	"iter"
	"strings"

	"github.com/lock14/collections/treemap"
)

var _ fmt.Stringer = (*TreeSet[int])(nil)

const (
	// DefaultDegree is the default minimum degree (t) of the underlying B-tree.
	DefaultDegree = treemap.DefaultDegree
)

// config holds configuration values for constructing a TreeSet.
type config struct {
	degree int
}

// Option configures a TreeSet.
type Option func(*config)

// WithDegree configures the minimum degree (t) of the underlying B-tree.
// Constructors panic if degree is less than 2.
func WithDegree(degree int) Option {
	return func(c *config) {
		c.degree = degree
	}
}

// TreeSet represents a sorted set of unique elements backed by a B-tree.
// Zero-value reads behave safely as an empty set; construct with New or
// NewFunc before adding elements.
type TreeSet[T any] struct {
	m          treemap.TreeMap[T, struct{}]
	degree     int
	comparator func(a, b T) int
	inBulk     bool
	selfIter   bool
}

// New creates an empty TreeSet for cmp.Ordered elements using natural
// ascending order. It panics if degree is less than 2 or an option is nil.
func New[T cmp.Ordered](opts ...Option) *TreeSet[T] {
	return NewFunc(cmp.Compare[T], opts...)
}

// NewFunc creates an empty TreeSet ordered by cmpFunc. It panics if cmpFunc
// is nil, degree is less than 2, or an option is nil.
func NewFunc[T any](cmpFunc func(a, b T) int, opts ...Option) *TreeSet[T] {
	if cmpFunc == nil {
		panic("treeset: comparator cannot be nil")
	}
	cfg := &config{
		degree: DefaultDegree,
	}
	for _, option := range opts {
		if option == nil {
			panic("treeset: option cannot be nil")
		}
		option(cfg)
	}
	if cfg.degree < 2 {
		panic("treeset: degree must be at least 2")
	}
	return &TreeSet[T]{
		m:          *treemap.NewFunc[T, struct{}](cmpFunc, treemap.WithDegree(cfg.degree)),
		degree:     cfg.degree,
		comparator: cmpFunc,
	}
}

// Add inserts item into the set. It panics if the set was not initialized with
// a comparator.
func (s *TreeSet[T]) Add(item T) {
	if s.comparator == nil {
		panic("treeset: comparator is nil; construct with New or NewFunc")
	}
	s.m.Set(item, struct{}{})
}

// AddAll inserts all elements from sequence into the set. It panics if the set
// has no comparator and sequence is non-empty.
func (s *TreeSet[T]) AddAll(sequence iter.Seq[T]) {
	prevBulk, prevSelf := s.inBulk, s.selfIter
	s.inBulk = true
	s.selfIter = false
	defer s.restoreBulk(prevBulk, prevSelf)

	var buf []T
	buffered := false
	for t := range sequence {
		if s.comparator == nil {
			panic("treeset: comparator is nil; construct with New or NewFunc")
		}
		if buffered || s.selfIter {
			buffered = true
			buf = append(buf, t)
			continue
		}
		s.m.Set(t, struct{}{})
	}
	for _, t := range buf {
		s.m.Set(t, struct{}{})
	}
}

// PopFirst removes and returns the smallest element and reports whether the
// set was non-empty.
func (s *TreeSet[T]) PopFirst() (T, bool) {
	k, _, ok := s.m.PopFirst()
	return k, ok
}

// PopLast removes and returns the largest element and reports whether the set
// was non-empty.
func (s *TreeSet[T]) PopLast() (T, bool) {
	k, _, ok := s.m.PopLast()
	return k, ok
}

// Delete removes item from the set if present.
func (s *TreeSet[T]) Delete(item T) {
	s.m.Delete(item)
}

// DeleteAll removes every element yielded by sequence from this set.
func (s *TreeSet[T]) DeleteAll(sequence iter.Seq[T]) {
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
func (s *TreeSet[T]) DeleteFunc(del func(T) bool) {
	if del == nil {
		panic("treeset: predicate cannot be nil")
	}
	if s.Len() == 0 {
		return
	}
	var drop []T
	for item := range s.All() {
		if del(item) {
			drop = append(drop, item)
		}
	}
	for _, item := range drop {
		s.Delete(item)
	}
}

// RetainFunc retains only elements for which keep returns true. It panics if
// keep is nil.
func (s *TreeSet[T]) RetainFunc(keep func(T) bool) {
	if keep == nil {
		panic("treeset: predicate cannot be nil")
	}
	if s.Len() == 0 {
		return
	}
	var drop []T
	for item := range s.All() {
		if !keep(item) {
			drop = append(drop, item)
		}
	}
	for _, item := range drop {
		s.Delete(item)
	}
}

// Union adds every element present in other to s. A nil other set is treated
// as empty. It panics if s has no comparator and other is non-empty.
func (s *TreeSet[T]) Union(other *TreeSet[T]) {
	if other == nil || other == s || other.Len() == 0 {
		return
	}
	for item := range other.All() {
		s.Add(item)
	}
}

// Intersect retains only elements in s that are also present in other. A nil
// other set clears s.
func (s *TreeSet[T]) Intersect(other *TreeSet[T]) {
	if s.Len() == 0 || other == s {
		return
	}
	if other == nil || other.Len() == 0 {
		s.Clear()
		return
	}
	if s.Len() <= other.Len() {
		var drop []T
		for item := range s.All() {
			if !other.Has(item) {
				drop = append(drop, item)
			}
		}
		for _, item := range drop {
			s.Delete(item)
		}
		return
	}
	kept := treemap.NewFunc[T, struct{}](s.comparator, treemap.WithDegree(s.degree))
	for t := range other.All() {
		if k, _, ok := s.m.Floor(t); ok && s.comparator(k, t) == 0 {
			kept.Set(k, struct{}{})
		}
	}
	s.m = *kept
}

// Difference removes every element present in other from s. A nil other set is
// treated as empty.
func (s *TreeSet[T]) Difference(other *TreeSet[T]) {
	if s.Len() == 0 || other == nil || other.Len() == 0 {
		return
	}
	if other == s {
		s.Clear()
		return
	}
	for item := range other.All() {
		s.Delete(item)
	}
}

// Equal reports whether s and other contain the exact same elements. A nil
// other set is treated as empty.
func (s *TreeSet[T]) Equal(other *TreeSet[T]) bool {
	if s == other {
		return true
	}
	if other == nil {
		return s.Len() == 0
	}
	if s.Len() != other.Len() {
		return false
	}
	return s.HasAll(other.All()) && other.HasAll(s.All())
}

// Clear removes all elements from the set.
func (s *TreeSet[T]) Clear() {
	s.m.Clear()
}

// Has reports whether this set contains item.
func (s *TreeSet[T]) Has(item T) bool {
	return s.m.Has(item)
}

// HasAll reports whether this set contains every element yielded by sequence.
func (s *TreeSet[T]) HasAll(sequence iter.Seq[T]) bool {
	for item := range sequence {
		if !s.Has(item) {
			return false
		}
	}
	return true
}

// Len returns the number of elements in the set.
func (s *TreeSet[T]) Len() int {
	return s.m.Len()
}

// First returns the smallest element without removing it and reports whether
// the set is non-empty.
func (s *TreeSet[T]) First() (T, bool) {
	k, _, ok := s.m.First()
	return k, ok
}

// Last returns the largest element without removing it and reports whether the
// set is non-empty.
func (s *TreeSet[T]) Last() (T, bool) {
	k, _, ok := s.m.Last()
	return k, ok
}

// Lower returns the greatest element strictly less than item.
func (s *TreeSet[T]) Lower(item T) (T, bool) {
	k, _, ok := s.m.Lower(item)
	return k, ok
}

// Floor returns the greatest element less than or equal to item.
func (s *TreeSet[T]) Floor(item T) (T, bool) {
	k, _, ok := s.m.Floor(item)
	return k, ok
}

// Ceiling returns the least element greater than or equal to item.
func (s *TreeSet[T]) Ceiling(item T) (T, bool) {
	k, _, ok := s.m.Ceiling(item)
	return k, ok
}

// Higher returns the least element strictly greater than item.
func (s *TreeSet[T]) Higher(item T) (T, bool) {
	k, _, ok := s.m.Higher(item)
	return k, ok
}

// All returns an iterator over all elements in ascending order.
func (s *TreeSet[T]) All() iter.Seq[T] {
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

// Backward returns an iterator over elements in descending order.
func (s *TreeSet[T]) Backward() iter.Seq[T] {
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

// From returns an iterator over elements greater than or equal to from.
func (s *TreeSet[T]) From(from T) iter.Seq[T] {
	return func(yield func(T) bool) {
		if s.inBulk {
			s.selfIter = true
		}
		for k := range s.m.From(from) {
			if !yield(k) {
				return
			}
		}
	}
}

// To returns an iterator over elements strictly less than to.
func (s *TreeSet[T]) To(to T) iter.Seq[T] {
	return func(yield func(T) bool) {
		if s.inBulk {
			s.selfIter = true
		}
		for k := range s.m.To(to) {
			if !yield(k) {
				return
			}
		}
	}
}

// Between returns an iterator over elements in the half-open interval
// [from, to).
func (s *TreeSet[T]) Between(from, to T) iter.Seq[T] {
	return func(yield func(T) bool) {
		if s.inBulk {
			s.selfIter = true
		}
		for k := range s.m.Between(from, to) {
			if !yield(k) {
				return
			}
		}
	}
}

// String returns a string representation of the set matching Go slice
// formatting.
func (s *TreeSet[T]) String() string {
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

func (s *TreeSet[T]) restoreBulk(prevBulk, prevSelf bool) {
	s.inBulk = prevBulk
	s.selfIter = prevSelf
}
