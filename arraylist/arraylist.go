// Package arraylist provides a generic slice-backed dynamic list.
//
// [ArrayList] implements [collections.List] and [fmt.Stringer] around a
// built-in Go slice. Choose arraylist when you need a collections.List with
// O(1) indexed access or zero-copy slice wrapping via [Wrap]; for simple
// slice code, prefer a built-in []T directly.
//
// # Complexity
//
//   - Get, Set, PeekBack, PopBack, Len: O(1)
//   - PushBack: amortized O(1)
//   - AddAll: amortized O(k) for k input elements
//   - Insert, RemoveAt, Clear, All, Backward: O(n)
//
// # Construction and behavior
//
// Create an empty list with [New] and optional [WithCapacity], or adapt an
// existing slice in place with [Wrap] (mutations share the backing array until
// appending beyond cap(slice) allocates a larger array). The zero value of
// [ArrayList] is an empty list ready to use. [ArrayList.PopBack],
// [ArrayList.RemoveAt], and [ArrayList.Clear] zero vacated slots for garbage
// collection while retaining capacity.
//
// [New] panics if capacity is negative or an option is nil. [ArrayList.Get],
// [ArrayList.Set], [ArrayList.Insert], and [ArrayList.RemoveAt] panic on
// out-of-bounds indices. [ArrayList.PopBack] and [ArrayList.PeekBack] return
// (zero, false) when empty.
//
// # Concurrency
//
// [ArrayList] is not safe for concurrent use without external synchronization.
package arraylist

import (
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/lock14/collections"
)

var (
	_ collections.List[int] = (*ArrayList[int])(nil)
	_ fmt.Stringer          = (*ArrayList[int])(nil)
)

// config holds configuration options for an ArrayList.
type config struct {
	capacity int
}

// Option configures an ArrayList.
type Option func(*config)

// WithCapacity configures the initial capacity of the ArrayList.
// New panics if capacity is negative.
func WithCapacity(capacity int) Option {
	return func(c *config) {
		c.capacity = capacity
	}
}

// ArrayList wraps a built-in slice to implement collections.List.
// The zero value for ArrayList is an empty list ready to use.
type ArrayList[T any] struct {
	slice []T
}

// New creates an empty ArrayList with optional configuration. It panics if a
// negative capacity or nil option is provided.
func New[T any](opts ...Option) *ArrayList[T] {
	cfg := &config{}
	for _, opt := range opts {
		if opt == nil {
			panic("arraylist: option cannot be nil")
		}
		opt(cfg)
	}
	if cfg.capacity < 0 {
		panic("arraylist: capacity cannot be negative")
	}
	return &ArrayList[T]{
		slice: make([]T, 0, cfg.capacity),
	}
}

// Wrap creates an ArrayList backed by slice without copying its elements.
// In-place mutations modify slice's backing array until appending beyond
// cap(slice) allocates a new array. If slice is nil, the returned ArrayList is
// empty and ready to use.
func Wrap[T any](slice []T) *ArrayList[T] {
	return &ArrayList[T]{
		slice: slice,
	}
}

// PushBack appends v to the end of the list.
func (l *ArrayList[T]) PushBack(v T) {
	l.slice = append(l.slice, v)
}

// AddAll appends all elements from sequence to the end of the list.
func (l *ArrayList[T]) AddAll(sequence iter.Seq[T]) {
	for t := range sequence {
		l.PushBack(t)
	}
}

// Set replaces the element at idx with item. It panics if idx is out of bounds
// (idx < 0 || idx >= Len()).
func (l *ArrayList[T]) Set(idx int, item T) {
	l.slice[idx] = item
}

// Insert inserts item at idx, shifting subsequent elements to the right. It
// panics if idx is out of bounds (idx < 0 || idx > Len()).
func (l *ArrayList[T]) Insert(idx int, item T) {
	if idx < 0 || idx > len(l.slice) {
		panic("arraylist: index out of bounds")
	}
	l.slice = slices.Insert(l.slice, idx, item)
}

// RemoveAt removes and returns the element at idx, shifting subsequent
// elements to the left. It panics if idx is out of bounds (idx < 0 ||
// idx >= Len()).
func (l *ArrayList[T]) RemoveAt(idx int) T {
	if idx < 0 || idx >= len(l.slice) {
		panic("arraylist: index out of bounds")
	}
	item := l.slice[idx]
	l.slice = slices.Delete(l.slice, idx, idx+1)
	return item
}

// PopBack removes and returns the last element and reports whether the list
// was non-empty.
func (l *ArrayList[T]) PopBack() (T, bool) {
	var zero T
	if len(l.slice) == 0 {
		return zero, false
	}
	idx := len(l.slice) - 1
	t := l.slice[idx]
	l.slice[idx] = zero
	l.slice = l.slice[:idx]
	return t, true
}

// Clear removes all elements from the list while retaining its capacity.
func (l *ArrayList[T]) Clear() {
	clear(l.slice)
	l.slice = l.slice[:0]
}

// Get returns the element at idx. It panics if idx is out of bounds
// (idx < 0 || idx >= Len()).
func (l *ArrayList[T]) Get(idx int) T {
	return l.slice[idx]
}

// PeekBack returns the last element without removing it and reports whether
// the list is non-empty.
func (l *ArrayList[T]) PeekBack() (T, bool) {
	if len(l.slice) == 0 {
		var zero T
		return zero, false
	}
	return l.slice[len(l.slice)-1], true
}

// Len returns the number of elements in the list.
func (l *ArrayList[T]) Len() int {
	return len(l.slice)
}

// All returns an iterator over all elements in the list from first to last.
func (l *ArrayList[T]) All() iter.Seq[T] {
	return slices.Values(l.slice)
}

// Backward returns an iterator over all elements in the list in reverse order
// from last to first.
func (l *ArrayList[T]) Backward() iter.Seq[T] {
	return func(yield func(T) bool) {
		s := l.slice
		for i := len(s) - 1; i >= 0; i-- {
			if !yield(s[i]) {
				return
			}
		}
	}
}

// String returns a string representation of the list matching Go slice
// formatting.
func (l *ArrayList[T]) String() string {
	if len(l.slice) == 0 {
		return "[]"
	}
	var sb strings.Builder
	sb.WriteByte('[')
	for i, v := range l.slice {
		if i > 0 {
			sb.WriteByte(' ')
		}
		fmt.Fprint(&sb, v)
	}
	sb.WriteByte(']')
	return sb.String()
}
