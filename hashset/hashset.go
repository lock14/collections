// Package hashset provides a generic hash-backed set of unique comparable
// elements.
//
// [HashSet] implements [fmt.Stringer] using map[T]struct{}. Choose hashset
// for average O(1) membership tests and set algebra when iteration order
// does not matter. For insertion or access ordering, use package
// linkedhashset; for sorted traversal and range queries, use package treeset;
// for dense non-negative integers, use package bitset.
//
// # Complexity
//
//   - Add, Delete, Has: average O(1)
//   - Len, Clear: O(1)
//   - All, DeleteFunc, RetainFunc: O(n) in unspecified iteration order
//   - AddAll, HasAll, DeleteAll: average O(m) for input size m
//   - Union: average O(m) for *HashSet
//   - Intersect, Difference, Equal: average O(min(n, m)) for *HashSet
//
// # Construction and behavior
//
// Construct an empty set with [New] and optional [WithCapacity]. The zero
// value of [HashSet] is an empty set ready to use and initializes lazily on
// first insertion. [HashSet.Delete] acts as a silent no-op when absent.
//
// [New] panics if capacity is negative or an option is nil. [HashSet.Add]
// panics if item is NaN.
//
// # Concurrency
//
// [HashSet] is not safe for concurrent use without external synchronization.
package hashset

import (
	"fmt"
	"iter"
	"maps"
	"strings"
)

var _ fmt.Stringer = (*HashSet[int])(nil)

// config holds configuration values for a HashSet.
type config struct {
	capacity int
}

// Option configures a HashSet.
type Option func(*config)

// WithCapacity configures the initial capacity hint of the HashSet. New panics
// if capacity is negative.
func WithCapacity(capacity int) Option {
	return func(c *config) {
		c.capacity = capacity
	}
}

// HashSet represents an unordered set of unique elements backed by a hash
// table. The zero value of HashSet is an empty set ready to use.
type HashSet[T comparable] struct {
	m map[T]struct{}
}

// New creates an empty HashSet configured with the given options. It panics if
// capacity is negative or an option is nil.
func New[T comparable](opts ...Option) *HashSet[T] {
	cfg := &config{}
	for _, opt := range opts {
		if opt == nil {
			panic("hashset: option cannot be nil")
		}
		opt(cfg)
	}
	if cfg.capacity < 0 {
		panic("hashset: capacity cannot be negative")
	}
	return &HashSet[T]{
		m: make(map[T]struct{}, cfg.capacity),
	}
}

func isNaN[T comparable](v T) bool {
	w := v
	return v != w
}

// Add inserts item into the set. It panics if item is NaN.
func (s *HashSet[T]) Add(item T) {
	if isNaN(item) {
		panic("hashset: element cannot be NaN")
	}
	if s.m == nil {
		s.m = make(map[T]struct{})
	}
	s.m[item] = struct{}{}
}

// AddAll inserts all elements from sequence into the set.
func (s *HashSet[T]) AddAll(sequence iter.Seq[T]) {
	for t := range sequence {
		s.Add(t)
	}
}

// Delete removes item from the set if present.
func (s *HashSet[T]) Delete(item T) {
	delete(s.m, item)
	if len(s.m) == 0 {
		s.m = nil
	}
}

// DeleteAll removes every element yielded by sequence from this set.
func (s *HashSet[T]) DeleteAll(sequence iter.Seq[T]) {
	if len(s.m) == 0 {
		return
	}
	for t := range sequence {
		delete(s.m, t)
	}
	if len(s.m) == 0 {
		s.m = nil
	}
}

// DeleteFunc removes every element for which del returns true. It panics if
// del is nil.
func (s *HashSet[T]) DeleteFunc(del func(T) bool) {
	if del == nil {
		panic("hashset: predicate cannot be nil")
	}
	for item := range s.m {
		if del(item) {
			delete(s.m, item)
		}
	}
	if len(s.m) == 0 {
		s.m = nil
	}
}

// RetainFunc retains only elements for which keep returns true. It panics if
// keep is nil.
func (s *HashSet[T]) RetainFunc(keep func(T) bool) {
	if keep == nil {
		panic("hashset: predicate cannot be nil")
	}
	for item := range s.m {
		if !keep(item) {
			delete(s.m, item)
		}
	}
	if len(s.m) == 0 {
		s.m = nil
	}
}

// Union adds every element present in other to s. A nil other set is treated
// as empty.
func (s *HashSet[T]) Union(other *HashSet[T]) {
	if other == nil || other == s || len(other.m) == 0 {
		return
	}
	if s.m == nil {
		s.m = make(map[T]struct{}, len(other.m))
	}
	for item := range other.m {
		s.m[item] = struct{}{}
	}
}

// Intersect retains only elements in s that are also present in other. A nil
// other set clears s.
func (s *HashSet[T]) Intersect(other *HashSet[T]) {
	if len(s.m) == 0 || other == s {
		return
	}
	if other == nil || len(other.m) == 0 {
		s.Clear()
		return
	}
	if len(other.m) <= (len(s.m)-1)/8 {
		keep := make(map[T]struct{}, len(other.m))
		for item := range other.m {
			if _, exists := s.m[item]; exists {
				keep[item] = struct{}{}
			}
		}
		if len(keep) == 0 {
			s.m = nil
		} else {
			s.m = keep
		}
		return
	}
	for item := range s.m {
		if _, exists := other.m[item]; !exists {
			delete(s.m, item)
		}
	}
	if len(s.m) == 0 {
		s.m = nil
	}
}

// Difference removes every element present in other from s. A nil other set is
// treated as empty.
func (s *HashSet[T]) Difference(other *HashSet[T]) {
	if len(s.m) == 0 || other == nil || len(other.m) == 0 {
		return
	}
	if other == s {
		s.Clear()
		return
	}
	if len(s.m) <= len(other.m) {
		for item := range s.m {
			if _, exists := other.m[item]; exists {
				delete(s.m, item)
			}
		}
		if len(s.m) == 0 {
			s.m = nil
		}
		return
	}
	for item := range other.m {
		delete(s.m, item)
	}
	if len(s.m) == 0 {
		s.m = nil
	}
}

// Equal reports whether s and other contain the exact same elements. A nil
// other set is treated as empty.
func (s *HashSet[T]) Equal(other *HashSet[T]) bool {
	if s == other {
		return true
	}
	if other == nil {
		return len(s.m) == 0
	}
	if len(s.m) != len(other.m) {
		return false
	}
	return maps.Equal(s.m, other.m)
}

// Clear removes all elements from the set.
func (s *HashSet[T]) Clear() {
	s.m = nil
}

// Has reports whether the set contains item.
func (s *HashSet[T]) Has(item T) bool {
	_, present := s.m[item]
	return present
}

// HasAll reports whether the set contains every element yielded by sequence.
func (s *HashSet[T]) HasAll(sequence iter.Seq[T]) bool {
	for item := range sequence {
		if !s.Has(item) {
			return false
		}
	}
	return true
}

// Len returns the number of elements in the set.
func (s *HashSet[T]) Len() int {
	return len(s.m)
}

// All returns an iterator over all elements in the set.
func (s *HashSet[T]) All() iter.Seq[T] {
	return maps.Keys(s.m)
}

// String returns a string representation of the set matching Go's built-in
// slice format.
func (s *HashSet[T]) String() string {
	if len(s.m) == 0 {
		return "[]"
	}
	var sb strings.Builder
	sb.WriteByte('[')
	first := true
	for item := range s.m {
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		_, _ = fmt.Fprintf(&sb, "%v", item)
	}
	sb.WriteByte(']')
	return sb.String()
}
