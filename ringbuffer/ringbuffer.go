// Package ringbuffer provides a generic fixed-capacity circular buffer that
// overwrites the oldest element when full.
//
// [RingBuffer] implements [fmt.Stringer] and stores elements in a single
// preallocated slice with zero heap allocations after construction. Choose
// ringbuffer for bounded event logs, sliding metrics windows, or recent-item
// histories. For a dynamically growing double-ended queue, use package
// arraydeque.
//
// # Complexity
//
//   - Push, PopFront, PopBack, First, Last, Get, Set, Len, Cap: O(1)
//   - PushAll: O(k) for k input elements
//   - Clear, All, Backward: O(n) where n is Len()
//
// # Construction and behavior
//
// Construct a ring buffer with [New] and a positive capacity. [New] panics if
// capacity <= 0.
//
// Zero-value reads (PopFront, PopBack, First, Last, Len, Cap, Clear, All,
// Backward, String) behave safely as an empty buffer. Calling Push or
// non-empty PushAll on a zero-value [RingBuffer] panics. [RingBuffer.Get] and
// [RingBuffer.Set] panic with an index error when out of bounds.
// [RingBuffer.PopFront], [RingBuffer.PopBack], [RingBuffer.First], and
// [RingBuffer.Last] return (zero, false) when empty.
//
// # Concurrency
//
// [RingBuffer] is not safe for concurrent use without external
// synchronization.
package ringbuffer

import (
	"fmt"
	"iter"
	"strings"
)

var _ fmt.Stringer = (*RingBuffer[int])(nil)

// RingBuffer is a fixed-capacity circular buffer that overwrites the oldest
// element when full. Zero-value reads behave safely as an empty buffer;
// construct with New before pushing elements.
type RingBuffer[T any] struct {
	data     []T
	head     int
	size     int
	inBulk   bool
	selfIter bool
}

// New creates a RingBuffer with the given fixed capacity. It panics if
// capacity <= 0.
func New[T any](capacity int) *RingBuffer[T] {
	if capacity <= 0 {
		panic("ringbuffer: capacity must be positive")
	}
	return &RingBuffer[T]{
		data: make([]T, capacity),
	}
}

func panicZeroCapacity() {
	panic("ringbuffer: capacity is zero; construct with New")
}

func panicIndexOutOfRange(index, size int) {
	panic(fmt.Sprintf("ringbuffer: index %d out of range [0, %d)", index, size))
}

// Push appends value to the back of the buffer. When the buffer is full, it
// overwrites the oldest element and returns (evicted, true); otherwise it
// returns (zero, false). It panics if the buffer has zero capacity.
func (r *RingBuffer[T]) Push(value T) (T, bool) {
	if len(r.data) == 0 {
		panicZeroCapacity()
	}
	if r.size == len(r.data) {
		evicted := r.data[r.head]
		r.data[r.head] = value
		r.head++
		if r.head == len(r.data) {
			r.head = 0
		}
		return evicted, true
	}
	idx := r.head + r.size
	if idx >= len(r.data) {
		idx -= len(r.data)
	}
	r.data[idx] = value
	r.size++
	var zero T
	return zero, false
}

// PushAll appends all values from seq to the buffer. It is safe to pass
// r.All() or r.Backward() to PushAll. It panics if the buffer has zero
// capacity and seq is non-empty.
func (r *RingBuffer[T]) PushAll(seq iter.Seq[T]) {
	prevBulk, prevSelf := r.inBulk, r.selfIter
	r.inBulk = true
	r.selfIter = false
	defer r.restoreBulk(prevBulk, prevSelf)

	var snapshot []T
	buffered := false
	for v := range seq {
		if buffered || r.selfIter {
			buffered = true
			if snapshot == nil {
				snapshot = make([]T, 0, r.size)
			}
			snapshot = append(snapshot, v)
			continue
		}
		r.Push(v)
	}
	for _, v := range snapshot {
		r.Push(v)
	}
}

func (r *RingBuffer[T]) restoreBulk(prevBulk, prevSelf bool) {
	r.inBulk = prevBulk
	r.selfIter = prevSelf
}

// PopFront removes and returns the oldest element, or (zero, false) if empty.
func (r *RingBuffer[T]) PopFront() (T, bool) {
	if r.size == 0 {
		var zero T
		return zero, false
	}
	val := r.data[r.head]
	var zero T
	r.data[r.head] = zero
	r.head++
	if r.head == len(r.data) {
		r.head = 0
	}
	r.size--
	return val, true
}

// PopBack removes and returns the newest element, or (zero, false) if empty.
func (r *RingBuffer[T]) PopBack() (T, bool) {
	if r.size == 0 {
		var zero T
		return zero, false
	}
	idx := r.head + r.size - 1
	if idx >= len(r.data) {
		idx -= len(r.data)
	}
	val := r.data[idx]
	var zero T
	r.data[idx] = zero
	r.size--
	return val, true
}

// First returns the oldest element without removing it, or (zero, false) if
// empty.
func (r *RingBuffer[T]) First() (T, bool) {
	if r.size == 0 {
		var zero T
		return zero, false
	}
	return r.data[r.head], true
}

// Last returns the newest element without removing it, or (zero, false) if
// empty.
func (r *RingBuffer[T]) Last() (T, bool) {
	if r.size == 0 {
		var zero T
		return zero, false
	}
	idx := r.head + r.size - 1
	if idx >= len(r.data) {
		idx -= len(r.data)
	}
	return r.data[idx], true
}

// Get returns the element at logical index 0..Len()-1 from oldest to newest.
// It panics if index is out of bounds.
func (r *RingBuffer[T]) Get(index int) T {
	if index < 0 || index >= r.size {
		panicIndexOutOfRange(index, r.size)
	}
	idx := r.head + index
	if idx >= len(r.data) {
		idx -= len(r.data)
	}
	return r.data[idx]
}

// Set replaces the element at logical index 0..Len()-1 from oldest to newest.
// It panics if index is out of bounds.
func (r *RingBuffer[T]) Set(index int, value T) {
	if index < 0 || index >= r.size {
		panicIndexOutOfRange(index, r.size)
	}
	idx := r.head + index
	if idx >= len(r.data) {
		idx -= len(r.data)
	}
	r.data[idx] = value
}

// Len returns the number of elements currently stored.
func (r *RingBuffer[T]) Len() int {
	return r.size
}

// Cap returns the fixed capacity of the buffer.
func (r *RingBuffer[T]) Cap() int {
	return len(r.data)
}

// Clear removes all elements and zeroes active slots for garbage collection.
func (r *RingBuffer[T]) Clear() {
	if r.size == 0 {
		return
	}
	end := r.head + r.size
	if end <= len(r.data) {
		clear(r.data[r.head:end])
	} else {
		clear(r.data[r.head:])
		clear(r.data[:end-len(r.data)])
	}
	r.head = 0
	r.size = 0
}

// All returns an iterator over elements from oldest to newest. It stops
// immediately when yield returns false.
func (r *RingBuffer[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		if r.inBulk {
			r.selfIter = true
		}
		if r.size == 0 {
			return
		}
		data, head, end := r.data, r.head, r.head+r.size
		for _, v := range data[head:min(end, len(data))] {
			if !yield(v) {
				return
			}
		}
		for _, v := range data[:max(0, end-len(data))] {
			if !yield(v) {
				return
			}
		}
	}
}

// Backward returns an iterator over elements from newest to oldest. It stops
// immediately when yield returns false.
func (r *RingBuffer[T]) Backward() iter.Seq[T] {
	return func(yield func(T) bool) {
		if r.inBulk {
			r.selfIter = true
		}
		if r.size == 0 {
			return
		}
		data, head, end := r.data, r.head, r.head+r.size
		for i := end - len(data) - 1; i >= 0; i-- {
			if !yield(data[i]) {
				return
			}
		}
		for i := min(end, len(data)) - 1; i >= head; i-- {
			if !yield(data[i]) {
				return
			}
		}
	}
}

// String returns the elements from oldest to newest formatted as [e1 e2 e3].
func (r *RingBuffer[T]) String() string {
	var b strings.Builder
	b.WriteByte('[')
	for i := range r.size {
		if i > 0 {
			b.WriteByte(' ')
		}
		idx := r.head + i
		if idx >= len(r.data) {
			idx -= len(r.data)
		}
		fmt.Fprint(&b, r.data[idx])
	}
	b.WriteByte(']')
	return b.String()
}
