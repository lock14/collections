// Package arraydeque provides a generic double-ended queue backed by a circular
// slice.
//
// [ArrayDeque] implements [fmt.Stringer]. Choose arraydeque for FIFO queues,
// LIFO stacks, or indexed double-ended queues where contiguous memory layout
// and cache locality matter. For fixed-capacity overwriting buffers, use
// package ringbuffer.
//
// # Complexity
//
//   - PushFront, PushBack: amortized O(1)
//   - AddAll: amortized O(k) for k input elements
//   - PopFront, PopBack, PeekFront, PeekBack, Get, Set, Len: O(1)
//   - All, Backward, Clear: O(n)
//
// # Construction and behavior
//
// Construct a deque with [New] and optional [WithCapacity] (default
// [DefaultCapacity]). When full, the backing slice doubles below 512 elements,
// grows by 50% below 2048 elements, and grows by 25% thereafter. The zero value
// of [ArrayDeque] is an empty deque ready to use.
//
// [New] panics if capacity is negative or an option is nil.
// [ArrayDeque.PeekFront], [ArrayDeque.PeekBack], [ArrayDeque.PopFront], and
// [ArrayDeque.PopBack] return (zero, false) when empty. [ArrayDeque.Get] and
// [ArrayDeque.Set] panic if index is out of range.
//
// # Concurrency
//
// [ArrayDeque] is not safe for concurrent use without external synchronization.
package arraydeque

import (
	"fmt"
	"iter"
	"strings"
)

var _ fmt.Stringer = (*ArrayDeque[int])(nil)

const (
	// DefaultCapacity is the capacity assigned if no other is provided.
	DefaultCapacity       = 16
	doublingThreshold     = 512
	fiftyPercentThreshold = 2048
)

// config holds configuration values for an ArrayDeque.
type config struct {
	capacity int
}

// Option configures an ArrayDeque.
type Option func(*config)

// WithCapacity configures the initial capacity of the ArrayDeque.
// Passing a negative capacity causes New to panic.
func WithCapacity(capacity int) Option {
	return func(c *config) {
		c.capacity = capacity
	}
}

// ArrayDeque represents a double-ended queue backed by a circular slice.
// The zero value for ArrayDeque is an empty deque ready to use.
type ArrayDeque[T any] struct {
	slice []T
	front int
	back  int
	size  int
}

// New creates an empty ArrayDeque. It panics if a negative capacity or nil
// option is provided.
func New[T any](opts ...Option) *ArrayDeque[T] {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt == nil {
			panic("arraydeque: option cannot be nil")
		}
		opt(cfg)
	}
	if cfg.capacity < 0 {
		panic("arraydeque: capacity cannot be negative")
	}
	return &ArrayDeque[T]{
		slice: make([]T, cfg.capacity),
	}
}

// PushFront inserts t at the front of this deque.
func (d *ArrayDeque[T]) PushFront(t T) {
	if d.size == len(d.slice) {
		d.resize()
	}
	d.front--
	if d.front == -1 {
		d.front = len(d.slice) - 1
	}
	d.slice[d.front] = t
	d.size++
}

// PushBack inserts t at the back of this deque.
func (d *ArrayDeque[T]) PushBack(t T) {
	if d.size == len(d.slice) {
		d.resize()
	}
	d.slice[d.back] = t
	d.back++
	if d.back == len(d.slice) {
		d.back = 0
	}
	d.size++
}

// AddAll appends all elements from sequence to the back of this deque.
func (d *ArrayDeque[T]) AddAll(sequence iter.Seq[T]) {
	for t := range sequence {
		d.PushBack(t)
	}
}

// PopFront removes and returns the front element and reports whether the deque
// was non-empty.
func (d *ArrayDeque[T]) PopFront() (T, bool) {
	var zero T
	if d.size == 0 {
		return zero, false
	}
	t := d.slice[d.front]
	d.slice[d.front] = zero
	d.front++
	if d.front == len(d.slice) {
		d.front = 0
	}
	d.size--
	return t, true
}

// PopBack removes and returns the back element and reports whether the deque
// was non-empty.
func (d *ArrayDeque[T]) PopBack() (T, bool) {
	var zero T
	if d.size == 0 {
		return zero, false
	}
	d.back--
	if d.back == -1 {
		d.back = len(d.slice) - 1
	}
	t := d.slice[d.back]
	d.slice[d.back] = zero
	d.size--
	return t, true
}

// Clear removes all elements from this deque while retaining its backing
// capacity.
func (d *ArrayDeque[T]) Clear() {
	if d.size > 0 {
		if d.front < d.back {
			clear(d.slice[d.front:d.back])
		} else {
			clear(d.slice[d.front:])
			clear(d.slice[:d.back])
		}
	}
	d.front = 0
	d.back = 0
	d.size = 0
}

// PeekFront returns the front element without removing it and reports whether
// the deque is non-empty.
func (d *ArrayDeque[T]) PeekFront() (T, bool) {
	if d.size == 0 {
		var zero T
		return zero, false
	}
	return d.slice[d.front], true
}

// PeekBack returns the back element without removing it and reports whether
// the deque is non-empty.
func (d *ArrayDeque[T]) PeekBack() (T, bool) {
	if d.size == 0 {
		var zero T
		return zero, false
	}
	i := d.back - 1
	if i < 0 {
		i = len(d.slice) - 1
	}
	return d.slice[i], true
}

// Get returns the element at logical index 0..Len()-1 from front to back.
// It panics if index is out of range.
func (d *ArrayDeque[T]) Get(index int) T {
	if index < 0 || index >= d.size {
		panicIndexOutOfRange(index, d.size)
	}
	return d.slice[d.physicalIndex(index)]
}

// Set replaces the element at logical index 0..Len()-1 from front to back.
// It panics if index is out of range.
func (d *ArrayDeque[T]) Set(index int, value T) {
	if index < 0 || index >= d.size {
		panicIndexOutOfRange(index, d.size)
	}
	d.slice[d.physicalIndex(index)] = value
}

func (d *ArrayDeque[T]) physicalIndex(index int) int {
	rem := len(d.slice) - d.front
	if index < rem {
		return d.front + index
	}
	return index - rem
}

func panicIndexOutOfRange(index, size int) {
	panic(fmt.Sprintf("arraydeque: index out of range [%d] with length %d", index, size))
}

// Len returns the number of elements in this deque.
func (d *ArrayDeque[T]) Len() int {
	return d.size
}

// All returns an iterator over all elements in this deque from front to back.
func (d *ArrayDeque[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		s, front, back, size := d.slice, d.front, d.back, d.size
		if size == 0 {
			return
		}
		if front < back {
			for _, v := range s[front:back] {
				if !yield(v) {
					return
				}
			}
			return
		}
		for _, v := range s[front:] {
			if !yield(v) {
				return
			}
		}
		for _, v := range s[:back] {
			if !yield(v) {
				return
			}
		}
	}
}

// Backward returns an iterator over all elements in this deque from back to
// front.
func (d *ArrayDeque[T]) Backward() iter.Seq[T] {
	return func(yield func(T) bool) {
		s, front, back, size := d.slice, d.front, d.back, d.size
		if size == 0 {
			return
		}
		if front < back {
			for i := back - 1; i >= front; i-- {
				if !yield(s[i]) {
					return
				}
			}
			return
		}
		for i := back - 1; i >= 0; i-- {
			if !yield(s[i]) {
				return
			}
		}
		for i := len(s) - 1; i >= front; i-- {
			if !yield(s[i]) {
				return
			}
		}
	}
}

// String returns a string representation of this deque matching Go slice
// formatting.
func (d *ArrayDeque[T]) String() string {
	if d.size == 0 {
		return "[]"
	}
	var sb strings.Builder
	sb.WriteByte('[')
	first := true
	for v := range d.All() {
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		fmt.Fprint(&sb, v)
	}
	sb.WriteByte(']')
	return sb.String()
}

func defaultConfig() *config {
	return &config{
		capacity: DefaultCapacity,
	}
}

func (d *ArrayDeque[T]) resize() {
	var newCap int
	switch {
	case len(d.slice) == 0:
		newCap = DefaultCapacity
	case d.size < doublingThreshold:
		newCap = len(d.slice) << 1
	case d.size < fiftyPercentThreshold:
		newCap = len(d.slice) + (len(d.slice) >> 1)
	default:
		newCap = len(d.slice) + (len(d.slice) >> 2)
	}
	s := make([]T, newCap)
	m := copy(s, d.slice[d.front:])
	copy(s[m:], d.slice[:d.front])
	d.slice = s
	d.front = 0
	d.back = d.size
}
