// Package linkedlist provides a generic doubly linked list implementation.
//
// [LinkedList] implements [collections.List], [collections.Deque], and
// [fmt.Stringer] using a circular doubly linked list with an embedded sentinel
// node. Choose linkedlist when O(1) front and back updates without slice
// reallocations are required. For better cache locality on queue or deque
// workloads, prefer package arraydeque; for O(1) indexed access, prefer
// package arraylist.
//
// # Complexity
//
//   - PushFront, PushBack, PopFront, PopBack, PeekFront, PeekBack, Len,
//     Clear: O(1)
//   - Get, Set, Insert, RemoveAt: O(n) (traverses from the nearer end; O(1) at
//     the front or back)
//   - All, Backward: O(n)
//
// # Construction and behavior
//
// Construct a list with [New]. The zero value of [LinkedList] is an empty list
// ready to use and initializes lazily on first insertion.
//
// [LinkedList.Get], [LinkedList.Set], [LinkedList.Insert], and
// [LinkedList.RemoveAt] panic when the index is out of bounds.
// [LinkedList.PeekFront], [LinkedList.PeekBack], [LinkedList.PopFront], and
// [LinkedList.PopBack] return (zero, false) when empty.
//
// # Concurrency
//
// [LinkedList] is not safe for concurrent use without external synchronization.
package linkedlist

import (
	"fmt"
	"iter"
	"strings"

	"github.com/lock14/collections"
)

var (
	_ collections.List[int]  = (*LinkedList[int])(nil)
	_ collections.Deque[int] = (*LinkedList[int])(nil)
	_ fmt.Stringer           = (*LinkedList[int])(nil)
)

// LinkedList is a doubly linked list implementation.
// The zero value for LinkedList is an empty list ready to use.
// A LinkedList must not be copied after first use.
type LinkedList[T any] struct {
	noCopy noCopy
	list   node[T]
	size   int
}

// noCopy may be added to structs which must not be copied after first use.
type noCopy struct{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

type node[T any] struct {
	data T
	prev *node[T]
	next *node[T]
}

// New creates an empty LinkedList.
func New[T any]() *LinkedList[T] {
	l := &LinkedList[T]{}
	l.list.next = &l.list
	l.list.prev = &l.list
	return l
}

// PushFront inserts t at the front of the list.
func (l *LinkedList[T]) PushFront(t T) {
	l.lazyInit()
	insertBefore(l.list.next, t)
	l.size++
}

// PushBack inserts t at the back of the list.
func (l *LinkedList[T]) PushBack(t T) {
	l.lazyInit()
	insertBefore(&l.list, t)
	l.size++
}

// AddAll appends all elements from sequence to the back of the list.
func (l *LinkedList[T]) AddAll(sequence iter.Seq[T]) {
	for t := range sequence {
		l.PushBack(t)
	}
}

// Set replaces the element at idx with t. It panics if idx is out of bounds
// (idx < 0 || idx >= Len()).
func (l *LinkedList[T]) Set(idx int, t T) {
	if n := l.get(idx); n != nil {
		n.data = t
		return
	}
	panic("linkedlist: index out of bounds")
}

// Insert inserts t at idx, shifting subsequent elements to the right. It panics
// if idx is out of bounds (idx < 0 || idx > Len()).
func (l *LinkedList[T]) Insert(idx int, t T) {
	if idx < 0 || idx > l.size {
		panic("linkedlist: index out of bounds")
	}
	if idx == l.size {
		l.PushBack(t)
		return
	}
	if idx == 0 {
		l.PushFront(t)
		return
	}
	insertBefore(l.get(idx), t)
	l.size++
}

// RemoveAt removes and returns the element at idx, shifting subsequent
// elements to the left. It panics if idx is out of bounds (idx < 0 ||
// idx >= Len()).
func (l *LinkedList[T]) RemoveAt(idx int) T {
	n := l.get(idx)
	if n == nil {
		panic("linkedlist: index out of bounds")
	}
	val := n.data
	unlink(n)
	l.size--
	return val
}

// PopFront removes and returns the front element and reports whether the list
// was non-empty.
func (l *LinkedList[T]) PopFront() (T, bool) {
	if l.size == 0 {
		var zero T
		return zero, false
	}
	n := l.list.next
	val := n.data
	unlink(n)
	l.size--
	return val, true
}

// PopBack removes and returns the back element and reports whether the list
// was non-empty.
func (l *LinkedList[T]) PopBack() (T, bool) {
	if l.size == 0 {
		var zero T
		return zero, false
	}
	n := l.list.prev
	val := n.data
	unlink(n)
	l.size--
	return val, true
}

// Clear removes all elements from the list.
func (l *LinkedList[T]) Clear() {
	l.list.next = &l.list
	l.list.prev = &l.list
	l.size = 0
}

// Get returns the element at idx. It panics if idx is out of bounds
// (idx < 0 || idx >= Len()).
func (l *LinkedList[T]) Get(idx int) T {
	if n := l.get(idx); n != nil {
		return n.data
	}
	panic("linkedlist: index out of bounds")
}

// PeekFront returns the front element without removing it and reports whether
// the list is non-empty.
func (l *LinkedList[T]) PeekFront() (T, bool) {
	if l.size == 0 {
		var zero T
		return zero, false
	}
	return l.list.next.data, true
}

// PeekBack returns the back element without removing it and reports whether
// the list is non-empty.
func (l *LinkedList[T]) PeekBack() (T, bool) {
	if l.size == 0 {
		var zero T
		return zero, false
	}
	return l.list.prev.data, true
}

// Len returns the number of elements in the list.
func (l *LinkedList[T]) Len() int {
	return l.size
}

// All returns an iterator over all elements of the list from front to back.
func (l *LinkedList[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		if l.size == 0 {
			return
		}
		rem := l.size
		cur := l.list.next
		for range rem {
			if !yield(cur.data) {
				return
			}
			cur = cur.next
		}
	}
}

// Backward returns an iterator over all elements of the list in reverse order
// from back to front.
func (l *LinkedList[T]) Backward() iter.Seq[T] {
	return func(yield func(T) bool) {
		if l.size == 0 {
			return
		}
		rem := l.size
		cur := l.list.prev
		for range rem {
			if !yield(cur.data) {
				return
			}
			cur = cur.prev
		}
	}
}

// String returns a string representation of the list matching Go slice
// formatting.
func (l *LinkedList[T]) String() string {
	if l.size == 0 {
		return "[]"
	}
	var sb strings.Builder
	sb.WriteByte('[')
	first := true
	for v := range l.All() {
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		fmt.Fprint(&sb, v)
	}
	sb.WriteByte(']')
	return sb.String()
}

func (l *LinkedList[T]) lazyInit() {
	if l.list.next == nil {
		l.list.next = &l.list
		l.list.prev = &l.list
	}
}

func (l *LinkedList[T]) get(idx int) *node[T] {
	if idx < 0 || idx >= l.size {
		return nil
	}
	if idx < l.size/2 {
		cur := l.list.next
		for i := 0; i < idx; i++ {
			cur = cur.next
		}
		return cur
	}
	cur := l.list.prev
	for i := l.size - 1; i > idx; i-- {
		cur = cur.prev
	}
	return cur
}

func insertBefore[T any](n *node[T], t T) {
	newNode := &node[T]{
		data: t,
		prev: n.prev,
		next: n,
	}
	n.prev.next = newNode
	n.prev = newNode
}

func unlink[T any](n *node[T]) {
	var zero T
	n.prev.next = n.next
	n.next.prev = n.prev
	n.prev = nil
	n.next = nil
	n.data = zero
}
