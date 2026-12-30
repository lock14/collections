// Package arraylist provides a generic slice-backed dynamic list and stack.
//
// [ArrayList] implements [collections.MutableList], [collections.MutableStack],
// and [fmt.Stringer] around a built-in Go slice. Choose arraylist for O(1)
// indexed access and LIFO stack operations when interoperating with Go slices.
// For efficient insertions and removals at both ends, use package arraydeque or
// package linkedlist.
//
// # Complexity
//
//   - Get, Set, Peek, Remove, Pop, Size, Empty: O(1)
//   - Add, Push: amortized O(1)
//   - AddAll: amortized O(k) for k input elements
//   - Insert, RemoveAt, Clear, All, Backward: O(n)
//
// # Construction and behavior
//
// Create an empty list with [New] and optional [WithCapacity], or adapt an
// existing slice in place with [Wrap] (mutations modify the shared backing
// array until appending beyond cap(slice) allocates a larger array). The zero
// value of [ArrayList] is an empty list ready to use. [ArrayList.Remove],
// [ArrayList.RemoveAt], and [ArrayList.Clear] zero vacated slots for garbage
// collection while retaining capacity.
//
// [New] panics if capacity is negative. [ArrayList.Get], [ArrayList.Set],
// [ArrayList.Insert], and [ArrayList.RemoveAt] panic on out-of-bounds indices.
// [ArrayList.Remove], [ArrayList.Pop], and [ArrayList.Peek] panic when the list
// is empty.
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
	_ collections.MutableList[int]  = (*ArrayList[int])(nil)
	_ collections.MutableStack[int] = (*ArrayList[int])(nil)
	_ fmt.Stringer                  = (*ArrayList[int])(nil)
)

// config holds the configuration options for an ArrayList.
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

// ArrayList wraps a built-in slice to implement collections.MutableList and
// collections.MutableStack. The zero value for ArrayList is an empty list ready
// to use.
type ArrayList[T any] struct {
	slice []T
}

// New creates a new empty ArrayList with optional configuration. It panics if a
// negative capacity is provided via WithCapacity.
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

// Add appends the given element to the end of the list.
func (l *ArrayList[T]) Add(t T) {
	l.slice = append(l.slice, t)
}

// Push adds the given element to the top of the stack (end of the list).
func (l *ArrayList[T]) Push(t T) {
	l.Add(t)
}

// AddAll appends all elements from the given sequence to the end of the list.
func (l *ArrayList[T]) AddAll(sequence iter.Seq[T]) {
	for t := range sequence {
		l.Add(t)
	}
}

// Set replaces the element at the specified index with the given item. It
// panics if index is out of bounds (index < 0 || index >= Size()).
func (l *ArrayList[T]) Set(index int, item T) {
	l.slice[index] = item
}

// Insert inserts the given item at the specified index, shifting subsequent
// elements to the right. It panics if index is out of bounds (index < 0 ||
// index > Size()).
func (l *ArrayList[T]) Insert(index int, item T) {
	if index < 0 || index > len(l.slice) {
		panic("arraylist: index out of bounds")
	}
	l.slice = slices.Insert(l.slice, index, item)
}

// RemoveAt removes and returns the element at the specified index, shifting
// subsequent elements to the left. It panics if index is out of bounds
// (index < 0 || index >= Size()).
func (l *ArrayList[T]) RemoveAt(index int) T {
	if index < 0 || index >= len(l.slice) {
		panic("arraylist: index out of bounds")
	}
	item := l.slice[index]
	l.slice = slices.Delete(l.slice, index, index+1)
	return item
}

// Remove removes and returns the last element from the list. It panics if the
// list is empty.
func (l *ArrayList[T]) Remove() T {
	if len(l.slice) == 0 {
		panic("arraylist: cannot remove from an empty list")
	}
	idx := len(l.slice) - 1
	t := l.slice[idx]
	var zero T
	l.slice[idx] = zero
	l.slice = l.slice[:idx]
	return t
}

// Pop removes and returns the element at the top of the stack (end of the
// list). It panics if the stack is empty.
func (l *ArrayList[T]) Pop() T {
	return l.Remove()
}

// Clear removes all elements from the list while retaining its capacity.
func (l *ArrayList[T]) Clear() {
	clear(l.slice)
	l.slice = l.slice[:0]
}

// Get returns the element at the specified index. It panics if index is out of
// bounds (index < 0 || index >= Size()).
func (l *ArrayList[T]) Get(index int) T {
	return l.slice[index]
}

// Peek returns the element at the top of the stack (end of the list) without
// removing it. It panics if the stack is empty.
func (l *ArrayList[T]) Peek() T {
	if len(l.slice) == 0 {
		panic("arraylist: cannot peek from an empty list")
	}
	return l.slice[len(l.slice)-1]
}

// Size returns the number of elements in the list.
func (l *ArrayList[T]) Size() int {
	return len(l.slice)
}

// Empty returns true if the list contains no elements.
func (l *ArrayList[T]) Empty() bool {
	return len(l.slice) == 0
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
	if l.Empty() {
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
