// Package hashset provides a generic hash-backed set of unique comparable
// elements.
//
// [HashSet] implements [collections.Set] and [fmt.Stringer] using
// map[T]struct{}. Choose hashset for average O(1) membership tests and set
// algebra when iteration order does not matter. For insertion or access
// ordering, use package linkedhashset; for sorted traversal and range queries,
// use package treeset; for dense non-negative integers, use package bitset.
//
// # Complexity
//
//   - Add, Delete, Has: average O(1)
//   - Len, Clear: O(1)
//   - All: O(n) in unspecified iteration order
//   - AddAll, HasAll, DeleteAll: average O(m) for input size m
//   - RetainAll: average O(min(n, m)) for *HashSet, O(n * C) for other Set
//     types (where C is other.Has cost)
//
// # Construction and behavior
//
// Construct an empty set with [New] and optional [WithCapacity]. The zero
// value of [HashSet] is an empty set ready to use and initializes lazily on
// first insertion. [HashSet.Delete] acts as a silent no-op when absent.
//
// [New] panics if capacity is negative or an option is nil.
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

	"github.com/lock14/collections"
)

var (
	_ collections.Set[int] = (*HashSet[int])(nil)
	_ fmt.Stringer         = (*HashSet[int])(nil)
)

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

// Add inserts item into the set.
func (s *HashSet[T]) Add(item T) {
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
}

// DeleteAll removes every element of other from this set.
func (s *HashSet[T]) DeleteAll(other collections.Set[T]) {
	if len(s.m) == 0 {
		return
	}
	if otherSet, ok := other.(*HashSet[T]); ok && otherSet == s {
		s.Clear()
		return
	}
	for t := range other.All() {
		delete(s.m, t)
	}
}

// RetainAll retains only elements in this set that are also in other.
func (s *HashSet[T]) RetainAll(other collections.Set[T]) {
	if len(s.m) == 0 {
		return
	}
	if otherSet, ok := other.(*HashSet[T]); ok && otherSet == s {
		return
	}
	if other.Len() == 0 {
		s.Clear()
		return
	}
	if otherSet, ok := other.(*HashSet[T]); ok {
		if len(otherSet.m) <= (len(s.m)-1)/8 {
			keep := make(map[T]struct{}, len(otherSet.m))
			for item := range otherSet.m {
				if _, exists := s.m[item]; exists {
					keep[item] = struct{}{}
				}
			}
			s.m = keep
			return
		}
	}
	for item := range s.m {
		if !other.Has(item) {
			delete(s.m, item)
		}
	}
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

// HasAll reports whether the set contains every element of other.
func (s *HashSet[T]) HasAll(other collections.Set[T]) bool {
	if otherSet, ok := other.(*HashSet[T]); ok && otherSet == s {
		return true
	}
	if other.Len() > len(s.m) {
		return false
	}
	for item := range other.All() {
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
