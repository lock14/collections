// Package linkedlist provides a generic doubly linked list implementation.
//
// [LinkedList] implements [collections.MutableList],
// [collections.MutableDeque], and [fmt.Stringer] using a circular doubly linked
// list with an embedded sentinel node. Choose linkedlist when O(1) front and
// back updates without slice reallocations are required. For better cache
// locality on queue or deque workloads, prefer package arraydeque; for O(1)
// indexed access, prefer package arraylist.
//
// # Complexity
//
//   - AddFront, AddBack, Add, Push: O(1)
//   - RemoveFront, RemoveBack, Remove, Pop: O(1)
//   - PeekFront, PeekBack, Peek, Size, Empty, Clear: O(1)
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
// [LinkedList.Peek], [LinkedList.PeekFront], [LinkedList.PeekBack],
// [LinkedList.Remove], [LinkedList.RemoveFront], [LinkedList.RemoveBack], and
// [LinkedList.Pop] panic when the list is empty.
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
	_ collections.MutableList[int]  = (*LinkedList[int])(nil)
	_ collections.MutableDeque[int] = (*LinkedList[int])(nil)
	_ fmt.Stringer                  = (*LinkedList[int])(nil)
)

// LinkedList is a doubly linked list implementation.
// The zero value for LinkedList is an empty list ready to use.
// A LinkedList must not be copied after first use.
type LinkedList[T any] struct {
	noCopy noCopy
	list   node[T]
	size   int
}

// noCopy may be added to structs which must not be copied after the first use.
// See https://golang.org/issues/8005#issuecomment-190753527 for details.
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

// Add appends the specified element to the end of the list.
// It is an alias for AddBack.
func (l *LinkedList[T]) Add(t T) {
	l.AddBack(t)
}

// AddFront inserts the specified element at the front of the list.
func (l *LinkedList[T]) AddFront(t T) {
	l.lazyInit()
	insertBefore(l.list.next, t)
	l.size++
}

// AddBack inserts the specified element at the back of the list.
func (l *LinkedList[T]) AddBack(t T) {
	l.lazyInit()
	insertBefore(&l.list, t)
	l.size++
}

// Push adds the specified element to the front of the list.
// It is an alias for AddFront.
func (l *LinkedList[T]) Push(t T) {
	l.AddFront(t)
}

// AddAll appends all elements from the given sequence to the back of the list.
func (l *LinkedList[T]) AddAll(sequence iter.Seq[T]) {
	for t := range sequence {
		l.Add(t)
	}
}

// Set replaces the element at the specified index with the given element.
// It panics if idx is out of bounds (idx < 0 || idx >= Size()).
func (l *LinkedList[T]) Set(idx int, t T) {
	if n := l.get(idx); n != nil {
		n.data = t
		return
	}
	panic("linkedlist: index out of bounds")
}

// Insert inserts the given element at the specified index, shifting subsequent
// elements to the right. It panics if idx is out of bounds (idx < 0 ||
// idx > Size()).
func (l *LinkedList[T]) Insert(idx int, t T) {
	if idx < 0 || idx > l.size {
		panic("linkedlist: index out of bounds")
	}
	if idx == l.size {
		l.AddBack(t)
		return
	}
	if idx == 0 {
		l.AddFront(t)
		return
	}
	insertBefore(l.get(idx), t)
	l.size++
}

// RemoveAt removes and returns the element at the specified index, shifting
// subsequent elements to the left. It panics if idx is out of bounds (idx < 0
// || idx >= Size()).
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

// Remove removes and returns the element at the front of the list.
// It is an alias for RemoveFront. It panics if the list is empty.
func (l *LinkedList[T]) Remove() T {
	return l.RemoveFront()
}

// RemoveFront removes and returns the element at the front of the list.
// It panics if the list is empty.
func (l *LinkedList[T]) RemoveFront() T {
	if l.Empty() {
		panic("linkedlist: cannot remove from an empty list")
	}
	n := l.list.next
	val := n.data
	unlink(n)
	l.size--
	return val
}

// RemoveBack removes and returns the element at the back of the list.
// It panics if the list is empty.
func (l *LinkedList[T]) RemoveBack() T {
	if l.Empty() {
		panic("linkedlist: cannot remove from an empty list")
	}
	n := l.list.prev
	val := n.data
	unlink(n)
	l.size--
	return val
}

// Pop removes and returns the element at the front of the list.
// It is an alias for RemoveFront. It panics if the list is empty.
func (l *LinkedList[T]) Pop() T {
	return l.RemoveFront()
}

// Clear removes all elements from the list.
func (l *LinkedList[T]) Clear() {
	l.list.next = &l.list
	l.list.prev = &l.list
	l.size = 0
}

// Get returns the element at the specified index.
// It panics if idx is out of bounds (idx < 0 || idx >= Size()).
func (l *LinkedList[T]) Get(idx int) T {
	if n := l.get(idx); n != nil {
		return n.data
	}
	panic("linkedlist: index out of bounds")
}

// Peek returns the element at the front of the list without removing it.
// It is an alias for PeekFront. It panics if the list is empty.
func (l *LinkedList[T]) Peek() T {
	return l.PeekFront()
}

// PeekFront returns the element at the front of the list without removing it.
// It panics if the list is empty.
func (l *LinkedList[T]) PeekFront() T {
	if l.Empty() {
		panic("linkedlist: cannot peek from an empty list")
	}
	return l.list.next.data
}

// PeekBack returns the element at the back of the list without removing it.
// It panics if the list is empty.
func (l *LinkedList[T]) PeekBack() T {
	if l.Empty() {
		panic("linkedlist: cannot peek from an empty list")
	}
	return l.list.prev.data
}

// Size returns the number of elements in the list.
func (l *LinkedList[T]) Size() int {
	return l.size
}

// Empty returns true if the list contains no elements.
func (l *LinkedList[T]) Empty() bool {
	return l.size == 0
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
	if l.Empty() {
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
