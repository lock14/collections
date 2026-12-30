// Package heap provides a generic binary heap priority queue.
//
// [Heap] implements [collections.Queue] and [fmt.Stringer] over a contiguous
// slice. Choose heap when repeatedly extracting the minimum or maximum element
// according to natural ordering or a custom [comparator.Comparator]. For full
// sorted iteration, range queries, or membership lookups, use package treeset.
//
// # Complexity
//
//   - Push, Pop: O(log n)
//   - AddAll: O(k) on an empty heap; O(k log(n + k)) otherwise
//   - Peek, Len: O(1)
//   - Clear, All: O(n)
//
// # Construction and behavior
//
// Construct a min-heap or max-heap for [cmp.Ordered] types with [New] or
// [NewMax], or supply a custom comparator via [NewFunc]. All constructors
// accept non-generic [Option] values such as [WithCapacity] (default
// [DefaultCapacity]). [Heap.All] yields elements in internal heap-slice order
// rather than sorted order.
//
// Zero-value reads (Len, Peek, Pop, All, Clear, String) behave safely as an
// empty heap. Mutating a zero-value [Heap] via Push or non-empty AddAll panics
// because no comparator is configured. [Heap.Peek] and [Heap.Pop] return
// (zero, false) when empty.
//
// # Concurrency
//
// [Heap] is not safe for concurrent use without external synchronization.
package heap

import (
	"cmp"
	"fmt"
	"iter"
	"strings"

	"github.com/lock14/collections"
	"github.com/lock14/collections/comparator"
)

var (
	_ collections.Queue[int] = (*Heap[int])(nil)
	_ fmt.Stringer           = (*Heap[int])(nil)
)

const (
	// DefaultCapacity is the default initial capacity for a Heap.
	DefaultCapacity = 10
)

// config holds configuration for a Heap.
type config struct {
	capacity int
}

// Option configures a Heap.
type Option func(*config)

// WithCapacity configures the initial preallocated capacity of the Heap.
// Passing a negative capacity causes constructors to panic.
func WithCapacity(capacity int) Option {
	return func(cfg *config) {
		cfg.capacity = capacity
	}
}

// Heap is a binary heap priority queue. Zero-value reads behave safely as an
// empty heap; construct with New, NewMax, or NewFunc before pushing elements.
type Heap[T any] struct {
	elements   []T
	comparator comparator.Comparator[T]
	inBulk     bool
	selfIter   bool
}

// New creates a min-heap for cmp.Ordered types using natural ordering. It
// panics if capacity is negative or an option is nil.
func New[T cmp.Ordered](opts ...Option) *Heap[T] {
	return NewFunc(comparator.NaturalOrder[T](), opts...)
}

// NewMax creates a max-heap for cmp.Ordered types using reversed natural
// ordering. It panics if capacity is negative or an option is nil.
func NewMax[T cmp.Ordered](opts ...Option) *Heap[T] {
	return NewFunc(comparator.Reverse(comparator.NaturalOrder[T]()), opts...)
}

// NewFunc creates a heap ordered by cmpFunc. It panics if cmpFunc is nil, if
// capacity is negative, or if an option is nil.
func NewFunc[T any](cmpFunc comparator.Comparator[T], opts ...Option) *Heap[T] {
	if cmpFunc == nil {
		panic("heap: comparator cannot be nil")
	}
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt == nil {
			panic("heap: option cannot be nil")
		}
		opt(cfg)
	}
	if cfg.capacity < 0 {
		panic("heap: capacity cannot be negative")
	}
	return &Heap[T]{
		elements:   make([]T, 0, cfg.capacity),
		comparator: cmpFunc,
	}
}

// Push inserts t into the heap. It panics if the heap was not initialized with
// a comparator.
func (h *Heap[T]) Push(t T) {
	if h.comparator == nil {
		panic("heap: comparator is nil; construct with New, NewMax, or NewFunc")
	}
	h.elements = append(h.elements, t)
	h.siftUp(len(h.elements) - 1)
}

// AddAll inserts all elements from sequence into the heap. On an empty heap,
// it uses Floyd's O(k) bottom-up heapify. It panics if the heap has no
// comparator and sequence is non-empty.
func (h *Heap[T]) AddAll(sequence iter.Seq[T]) {
	if len(h.elements) == 0 {
		defer h.heapify()
		for t := range sequence {
			if h.comparator == nil {
				panic("heap: comparator is nil; construct with New, NewMax, or NewFunc")
			}
			h.elements = append(h.elements, t)
		}
		return
	}

	prevBulk, prevSelf := h.inBulk, h.selfIter
	h.inBulk = true
	h.selfIter = false
	defer h.restoreBulk(prevBulk, prevSelf)

	var buf []T
	buffered := false
	for t := range sequence {
		if buffered || h.selfIter {
			buffered = true
			buf = append(buf, t)
			continue
		}
		h.Push(t)
	}
	for _, t := range buf {
		h.Push(t)
	}
}

// Pop removes and returns the top element and reports whether the heap was
// non-empty.
func (h *Heap[T]) Pop() (T, bool) {
	if len(h.elements) == 0 {
		var zero T
		return zero, false
	}
	return h.popRoot(), true
}

// Clear removes all elements from the heap while retaining its capacity.
func (h *Heap[T]) Clear() {
	clear(h.elements)
	h.elements = h.elements[:0]
}

// Peek returns the top element without removing it and reports whether the
// heap is non-empty.
func (h *Heap[T]) Peek() (T, bool) {
	if len(h.elements) == 0 {
		var zero T
		return zero, false
	}
	return h.elements[0], true
}

// Len returns the number of elements in the heap.
func (h *Heap[T]) Len() int {
	return len(h.elements)
}

// All returns an iterator over all elements in the heap in internal slice
// order.
func (h *Heap[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		if h.inBulk {
			h.selfIter = true
		}
		for _, v := range h.elements {
			if !yield(v) {
				return
			}
		}
	}
}

// String returns a string representation of the heap elements matching Go
// slice formatting.
func (h *Heap[T]) String() string {
	if len(h.elements) == 0 {
		return "[]"
	}
	var sb strings.Builder
	sb.WriteByte('[')
	for i, v := range h.elements {
		if i > 0 {
			sb.WriteByte(' ')
		}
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

func (h *Heap[T]) popRoot() T {
	root := h.elements[0]
	last := len(h.elements) - 1
	h.elements[0] = h.elements[last]
	var zero T
	h.elements[last] = zero
	h.elements = h.elements[:last]
	if last > 0 {
		h.siftDown(0)
	}
	return root
}

func (h *Heap[T]) restoreBulk(prevBulk, prevSelf bool) {
	h.inBulk = prevBulk
	h.selfIter = prevSelf
}

func (h *Heap[T]) siftUp(cur int) {
	elements := h.elements
	item := elements[cur]
	for cur > 0 {
		p := (cur - 1) >> 1
		if h.comparator(item, elements[p]) < 0 {
			elements[cur] = elements[p]
			cur = p
		} else {
			break
		}
	}
	elements[cur] = item
}

func (h *Heap[T]) siftDown(cur int) {
	elements := h.elements
	n := len(elements)
	item := elements[cur]
	half := n >> 1
	for cur < half {
		child := 2*cur + 1
		right := child + 1
		if right < n && h.comparator(elements[right], elements[child]) <= 0 {
			child = right
		}
		if h.comparator(item, elements[child]) <= 0 {
			break
		}
		elements[cur] = elements[child]
		cur = child
	}
	elements[cur] = item
}

func (h *Heap[T]) heapify() {
	if len(h.elements) > 1 {
		for i := (len(h.elements) >> 1) - 1; i >= 0; i-- {
			h.siftDown(i)
		}
	}
}
