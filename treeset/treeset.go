// Package treeset provides a sorted, navigable set backed by a B-tree.
//
// [TreeSet] implements [collections.MutableNavigableSet] and [fmt.Stringer] on
// top of [treemap.TreeMap]. Choose treeset when elements must stay sorted for
// half-open range scans ([TreeSet.From], [TreeSet.To], [TreeSet.Between]) or
// proximity queries ([TreeSet.Lower], [TreeSet.Floor], [TreeSet.Ceiling],
// [TreeSet.Higher]). For unordered O(1) membership tests, use package hashset;
// for dense non-negative integers, use package bitset.
//
// # Complexity
//
//   - Add, Remove, RemoveElement, Contains: O(log n)
//   - AddAll: O(k log(n + k)) for k input elements
//   - ContainsAll, RemoveAll: O(m log n) for input size m
//   - RetainAll: O(n * C) for Set arguments when n <= m (where C is
//     other.Contains cost), or O(m log n) otherwise (with O(min(n, m)) space)
//   - First, Last, PollFirst, PollLast: O(log n)
//   - Lower, Floor, Ceiling, Higher: O(log n)
//   - From, To, Between: O(k + log n) for k yielded elements
//   - All, Backward: O(n)
//   - Size, Empty, Clear: O(1)
//
// # Construction and behavior
//
// Construct a set with [NewOrdered] for [cmp.Ordered] elements, or with [New]
// and [WithComparator] for custom ordering. Tune B-tree branching with
// [WithDegree] (default [DefaultDegree]).
//
// [New] panics if degree is less than 2 or if no non-nil comparator is
// configured. [TreeSet.Remove], [TreeSet.First], [TreeSet.Last],
// [TreeSet.PollFirst], and [TreeSet.PollLast] panic when the set is empty. Do
// not use a zero-value [TreeSet] directly.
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

	"github.com/lock14/collections"
	"github.com/lock14/collections/comparator"
	"github.com/lock14/collections/treemap"
)

var (
	_ collections.MutableNavigableSet[int] = (*TreeSet[int])(nil)
	_ fmt.Stringer                         = (*TreeSet[int])(nil)
)

const (
	// DefaultDegree is the default minimum degree (t) of the underlying B-tree.
	DefaultDegree = treemap.DefaultDegree
)

// config holds configuration values for constructing a TreeSet.
type config[T any] struct {
	degree     int
	comparator comparator.Comparator[T]
}

// Option configures a TreeSet.
type Option[T any] func(*config[T])

// WithDegree configures the minimum degree (t) of the underlying B-tree.
// New panics if degree is less than 2.
func WithDegree[T any](degree int) Option[T] {
	return func(c *config[T]) {
		c.degree = degree
	}
}

// WithComparator configures the comparator used by the TreeSet.
// New panics if cmpFunc is nil.
func WithComparator[T any](cmpFunc comparator.Comparator[T]) Option[T] {
	return func(c *config[T]) {
		c.comparator = cmpFunc
	}
}

// TreeSet represents a sorted set of unique elements backed by a B-tree. Do not
// use a zero-value TreeSet directly; construct one with New or NewOrdered.
type TreeSet[T any] struct {
	m          *treemap.TreeMap[T, struct{}]
	degree     int
	comparator comparator.Comparator[T]
	inBulk     bool
	selfIter   bool
}

// New creates an empty TreeSet configured with the given options.
// It panics if degree is less than 2 or if no non-nil comparator is provided.
func New[T any](opts ...Option[T]) *TreeSet[T] {
	cfg := &config[T]{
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
	if cfg.comparator == nil {
		panic("treeset: comparator must be provided or use NewOrdered")
	}

	return &TreeSet[T]{
		m: treemap.New[T, struct{}](
			treemap.WithDegree[T](cfg.degree),
			treemap.WithComparator[T](cfg.comparator),
		),
		degree:     cfg.degree,
		comparator: cfg.comparator,
	}
}

// NewOrdered creates an empty TreeSet for cmp.Ordered elements using natural
// ascending order. Any options provided in opts are applied after the default
// natural-order comparator.
func NewOrdered[T cmp.Ordered](opts ...Option[T]) *TreeSet[T] {
	allOpts := make([]Option[T], 0, len(opts)+1)
	allOpts = append(allOpts, WithComparator(comparator.NaturalOrder[T]()))
	allOpts = append(allOpts, opts...)
	return New[T](allOpts...)
}

// Add inserts the specified element into the set.
func (s *TreeSet[T]) Add(item T) {
	s.m.Put(item, struct{}{})
}

// AddAll inserts all elements from the given sequence into the set.
func (s *TreeSet[T]) AddAll(sequence iter.Seq[T]) {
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

// Remove removes and returns the smallest element in the set.
// It panics if the set is empty.
func (s *TreeSet[T]) Remove() T {
	return s.PollFirst()
}

// PollFirst removes and returns the smallest element in the set.
// It panics if the set is empty.
func (s *TreeSet[T]) PollFirst() T {
	k, _ := s.m.PollFirst()
	return k
}

// PollLast removes and returns the largest element in the set.
// It panics if the set is empty.
func (s *TreeSet[T]) PollLast() T {
	k, _ := s.m.PollLast()
	return k
}

// RemoveElement removes the specified element from the set if present.
func (s *TreeSet[T]) RemoveElement(item T) {
	s.m.Remove(item)
}

// RemoveAll removes all elements of the specified collection from this set.
func (s *TreeSet[T]) RemoveAll(other collections.Collection[T]) {
	if s.Empty() {
		return
	}
	if otherSet, ok := other.(*TreeSet[T]); ok && otherSet == s {
		s.Clear()
		return
	}
	for t := range other.All() {
		s.RemoveElement(t)
	}
}

// RetainAll retains only the elements in this set that are contained in the
// specified collection.
func (s *TreeSet[T]) RetainAll(other collections.Collection[T]) {
	if s.Empty() {
		return
	}
	if otherSet, ok := other.(*TreeSet[T]); ok && otherSet == s {
		return
	}
	if otherSet, ok := other.(collections.Set[T]); ok && s.Size() <= otherSet.Size() {
		var drop []T
		for item := range s.All() {
			if !otherSet.Contains(item) {
				drop = append(drop, item)
			}
		}
		for _, item := range drop {
			s.RemoveElement(item)
		}
		return
	}
	kept := treemap.New[T, struct{}](
		treemap.WithDegree[T](s.degree),
		treemap.WithComparator[T](s.comparator),
	)
	for t := range other.All() {
		if k, _, ok := s.m.Floor(t); ok && s.comparator(k, t) == 0 {
			kept.Put(k, struct{}{})
		}
	}
	s.m = kept
}

// Clear removes all elements from the set.
func (s *TreeSet[T]) Clear() {
	s.m.Clear()
}

// Contains returns true if this set contains the specified element.
func (s *TreeSet[T]) Contains(item T) bool {
	return s.m.ContainsKey(item)
}

// ContainsAll returns true if this set contains all elements of the specified
// collection.
func (s *TreeSet[T]) ContainsAll(other collections.Collection[T]) bool {
	if otherSet, ok := other.(*TreeSet[T]); ok && otherSet == s {
		return true
	}
	for item := range other.All() {
		if !s.Contains(item) {
			return false
		}
	}
	return true
}

// Size returns the number of elements in the set.
func (s *TreeSet[T]) Size() int {
	return s.m.Size()
}

// Empty returns true if the set contains no elements.
func (s *TreeSet[T]) Empty() bool {
	return s.m.Empty()
}

// First returns the smallest element in the set without removing it.
// It panics if the set is empty.
func (s *TreeSet[T]) First() T {
	k, _ := s.m.First()
	return k
}

// Last returns the largest element in the set without removing it.
// It panics if the set is empty.
func (s *TreeSet[T]) Last() T {
	k, _ := s.m.Last()
	return k
}

// Lower returns the greatest element strictly less than item, or false if not
// found.
func (s *TreeSet[T]) Lower(item T) (T, bool) {
	k, _, ok := s.m.Lower(item)
	return k, ok
}

// Floor returns the greatest element less than or equal to item, or false if
// not found.
func (s *TreeSet[T]) Floor(item T) (T, bool) {
	k, _, ok := s.m.Floor(item)
	return k, ok
}

// Ceiling returns the least element greater than or equal to item, or false if
// not found.
func (s *TreeSet[T]) Ceiling(item T) (T, bool) {
	k, _, ok := s.m.Ceiling(item)
	return k, ok
}

// Higher returns the least element strictly greater than item, or false if not
// found.
func (s *TreeSet[T]) Higher(item T) (T, bool) {
	k, _, ok := s.m.Higher(item)
	return k, ok
}

// All returns an iterator over all elements of this set in ascending order.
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

// Backward returns an iterator over the elements in descending order.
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

// From returns an iterator over the elements greater than or equal to from in
// ascending order.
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

// To returns an iterator over the elements strictly less than to in ascending
// order.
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

// Between returns an iterator over the elements in the half-open interval
// [from, to) in ascending order.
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
	if s.Empty() {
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
