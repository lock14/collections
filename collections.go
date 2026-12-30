// Package collections defines composable generic collection interfaces for Go
// 1.23 and later.
//
// Interfaces are split into read-only and mutable layers following the
// Interface Segregation Principle so concrete types only expose operations they
// support:
//
//   - Sequences: [Iterable], [Collection], [List], [Queue], [Stack], [Deque],
//     and their Mutable counterparts.
//   - Sets: [Set], [SequencedSet], [SortedSet], [NavigableSet], and their
//     Mutable counterparts.
//   - Maps: [Map], [SequencedMap], [SortedMap], [NavigableMap], and their
//     Mutable counterparts.
//
// Concrete implementations live in dedicated subpackages under
// github.com/lock14/collections (such as arraydeque, arraylist, bitset,
// hashmap, hashset, heap, linkedhashmap, linkedhashset, linkedlist, treemap,
// treeset, trie, graph, labeledgraph, and comparator).
//
// # Shared contracts
//
// Implementations in this module share consistent runtime contracts matching
// built-in Go slices and maps:
//
//   - Iteration: Range-over-function iterators ([iter.Seq] and [iter.Seq2])
//     stop immediately when yield returns false.
//   - Zero-allocation reads: Read operations such as Get, Contains, Peek, Size,
//     and Empty avoid heap allocations.
//   - Panic semantics: Out-of-bounds indexing and positional extraction on
//     empty collections panic. Missing map lookups return (zero, false), and
//     targeted deletions act as silent no-ops when absent.
//   - Formatting: Concrete types implement fmt.Stringer matching Go slice or
//     map syntax.
//
// # Concurrency
//
// Implementations are single-threaded by contract and are not safe for
// concurrent use without external synchronization.
package collections

import (
	"iter"
)

// Iterable denotes a type that supports range-over-function iteration via All.
type Iterable[T any] interface {
	// All returns an iterator over all elements of this iterable.
	All() iter.Seq[T]
}

// Collection represents a group of elements.
type Collection[T any] interface {
	Iterable[T]
	// Size returns the number of elements in the collection.
	Size() int
	// Empty returns true if the collection contains no elements.
	Empty() bool
}

// MutableCollection represents a collection that can be modified.
type MutableCollection[T any] interface {
	Collection[T]
	// Add inserts the specified element into the collection.
	Add(t T)
	// Remove removes and returns a single element from the collection. It
	// panics if the collection is empty.
	Remove() T
	// AddAll inserts all elements from the given sequence into the collection.
	AddAll(iter.Seq[T])
	// Clear removes all elements from the collection.
	Clear()
}

// List represents an ordered collection (also known as a sequence).
type List[T any] interface {
	Collection[T]
	// Get returns the element at the specified index. It panics if idx is out
	// of bounds.
	Get(idx int) T
	// Backward returns an iterator over the elements in reverse index order.
	Backward() iter.Seq[T]
}

// MutableList represents an ordered collection that can be modified.
type MutableList[T any] interface {
	List[T]
	MutableCollection[T]
	// Set replaces the element at the specified index with the given element.
	// It panics if idx is out of bounds.
	Set(idx int, t T)
	// Insert inserts the given element at the specified index, shifting
	// subsequent elements to the right. It panics if idx < 0 or idx > Size().
	Insert(idx int, t T)
	// RemoveAt removes and returns the element at the specified index, shifting
	// subsequent elements to the left. It panics if idx < 0 or idx >= Size().
	RemoveAt(idx int) T
}

// Queue represents a collection that holds elements prior to processing.
// It shares the same structural method set as [Stack] and differs in FIFO or
// priority ordering semantics.
type Queue[T any] interface {
	Collection[T]
	// Peek returns the element at the front of the queue without removing it.
	// It panics if the queue is empty.
	Peek() T
}

// MutableQueue represents a queue that can be modified.
type MutableQueue[T any] interface {
	Queue[T]
	MutableCollection[T]
}

// Stack represents a last-in, first-out (LIFO) stack of elements.
// It shares the same structural method set as [Queue] and differs in LIFO
// ordering semantics.
type Stack[T any] interface {
	Collection[T]
	// Peek returns the element at the top of the stack without removing it. It
	// panics if the stack is empty.
	Peek() T
}

// MutableStack represents a stack that can be modified.
type MutableStack[T any] interface {
	Stack[T]
	MutableCollection[T]
	// Push adds the specified element to the top of the stack.
	Push(t T)
	// Pop removes and returns the element at the top of the stack. It panics
	// if the stack is empty.
	Pop() T
}

// Deque represents a linear collection supporting insertion and removal at
// both ends.
type Deque[T any] interface {
	Stack[T]
	Queue[T]
	// PeekFront returns the element at the front of the deque without removing
	// it. It panics if the deque is empty.
	PeekFront() T
	// PeekBack returns the element at the back of the deque without removing
	// it. It panics if the deque is empty.
	PeekBack() T
	// Backward returns an iterator over the elements in reverse order from
	// back to front.
	Backward() iter.Seq[T]
}

// MutableDeque represents a deque that can be modified.
type MutableDeque[T any] interface {
	Deque[T]
	MutableCollection[T]
	MutableStack[T]
	MutableQueue[T]
	// AddFront inserts the specified element at the front of the deque.
	AddFront(t T)
	// RemoveFront removes and returns the element at the front of the deque.
	// It panics if the deque is empty.
	RemoveFront() T
	// AddBack inserts the specified element at the back of the deque.
	AddBack(t T)
	// RemoveBack removes and returns the element at the back of the deque. It
	// panics if the deque is empty.
	RemoveBack() T
}

// Set represents a collection that contains no duplicate elements.
type Set[T any] interface {
	Collection[T]
	// Contains returns true if this set contains the specified element.
	Contains(T) bool
	// ContainsAll returns true if this set contains all elements of the
	// specified collection.
	ContainsAll(Collection[T]) bool
}

// MutableSet represents a set that can be modified.
type MutableSet[T any] interface {
	MutableCollection[T]
	Set[T]
	// RemoveElement removes the specified element from the set if present.
	RemoveElement(T)
	// RemoveAll removes all elements of the specified collection from this set.
	RemoveAll(Collection[T])
	// RetainAll retains only the elements in this set that are contained in
	// the specified collection.
	RetainAll(Collection[T])
}

// Map represents a collection of key-value pairs where each key is unique.
type Map[K any, V any] interface {
	// Get returns the value associated with the specified key and reports
	// whether the key was found.
	Get(K) (V, bool)
	// Size returns the number of key-value pairs in the map.
	Size() int
	// Empty returns true if the map contains no key-value pairs.
	Empty() bool
	// ContainsKey returns true if the map contains a mapping for the key.
	ContainsKey(K) bool
	// All returns an iterator over all key-value pairs in the map.
	All() iter.Seq2[K, V]
	// Keys returns an iterator over all keys in the map.
	Keys() iter.Seq[K]
	// Values returns an iterator over all values in the map.
	Values() iter.Seq[V]
}

// MutableMap represents a map that can be modified.
type MutableMap[K any, V any] interface {
	Map[K, V]
	// Put associates the specified value with the specified key in the map.
	Put(K, V)
	// PutAll copies all key-value pairs from the given sequence into the map,
	// overwriting values for keys that already exist.
	PutAll(iter.Seq2[K, V])
	// Remove removes the mapping for the specified key from the map if present.
	Remove(K)
	// Clear removes all key-value pairs from the map.
	Clear()
}

// SequencedSet represents a set with a defined encounter order.
type SequencedSet[T any] interface {
	Set[T]
	// First returns the first element in the set. It panics if empty.
	First() T
	// Last returns the last element in the set. It panics if empty.
	Last() T
	// Backward returns an iterator over the elements in reverse order.
	Backward() iter.Seq[T]
}

// MutableSequencedSet represents a sequenced set that can be modified.
type MutableSequencedSet[T any] interface {
	SequencedSet[T]
	MutableSet[T]
	// PollFirst removes and returns the first element in the set. It panics if
	// the set is empty.
	PollFirst() T
	// PollLast removes and returns the last element in the set. It panics if
	// the set is empty.
	PollLast() T
	// AddFirst inserts the specified element at the front of the set.
	AddFirst(T)
	// AddLast inserts the specified element at the end of the set.
	AddLast(T)
}

// SequencedMap represents a map with a defined encounter order.
type SequencedMap[K any, V any] interface {
	Map[K, V]
	// First returns the first key-value pair in the map. It panics if empty.
	First() (K, V)
	// Last returns the last key-value pair in the map. It panics if empty.
	Last() (K, V)
	// Backward returns an iterator over the key-value pairs in reverse order.
	Backward() iter.Seq2[K, V]
	// BackwardKeys returns an iterator over the keys in reverse order.
	BackwardKeys() iter.Seq[K]
	// BackwardValues returns an iterator over the values in reverse order.
	BackwardValues() iter.Seq[V]
}

// MutableSequencedMap represents a sequenced map that can be modified.
type MutableSequencedMap[K any, V any] interface {
	SequencedMap[K, V]
	MutableMap[K, V]
	// PollFirst removes and returns the first key-value pair in the map. It
	// panics if the map is empty.
	PollFirst() (K, V)
	// PollLast removes and returns the last key-value pair in the map. It
	// panics if the map is empty.
	PollLast() (K, V)
	// PutFirst inserts the specified key-value pair at the front of the map.
	PutFirst(K, V)
	// PutLast inserts the specified key-value pair at the end of the map.
	PutLast(K, V)
}

// SortedSet represents a set that maintains its elements in ascending order.
type SortedSet[T any] interface {
	SequencedSet[T]
	// From returns an iterator over the elements greater than or equal to from.
	From(from T) iter.Seq[T]
	// To returns an iterator over the elements strictly less than to.
	To(to T) iter.Seq[T]
	// Between returns an iterator over the elements in the half-open interval
	// [from, to).
	Between(from, to T) iter.Seq[T]
}

// MutableSortedSet represents a sorted set that can be modified.
type MutableSortedSet[T any] interface {
	SortedSet[T]
	MutableSet[T]
	// PollFirst removes and returns the first element in the set. It panics if
	// the set is empty.
	PollFirst() T
	// PollLast removes and returns the last element in the set. It panics if
	// the set is empty.
	PollLast() T
}

// SortedMap represents a map that maintains its entries in ascending key order.
type SortedMap[K any, V any] interface {
	SequencedMap[K, V]
	// From returns an iterator over entries with keys greater than or equal to
	// from.
	From(from K) iter.Seq2[K, V]
	// To returns an iterator over entries with keys strictly less than to.
	To(to K) iter.Seq2[K, V]
	// Between returns an iterator over entries whose keys fall in the
	// half-open interval [from, to).
	Between(from, to K) iter.Seq2[K, V]
}

// MutableSortedMap represents a sorted map that can be modified.
type MutableSortedMap[K any, V any] interface {
	SortedMap[K, V]
	MutableMap[K, V]
	// PollFirst removes and returns the first key-value pair in the map. It
	// panics if the map is empty.
	PollFirst() (K, V)
	// PollLast removes and returns the last key-value pair in the map. It
	// panics if the map is empty.
	PollLast() (K, V)
}

// NavigableSet represents a sorted set with proximity search methods.
type NavigableSet[T any] interface {
	SortedSet[T]
	// Lower returns the greatest element strictly less than the given element
	// and reports whether one exists.
	Lower(T) (T, bool)
	// Floor returns the greatest element less than or equal to the given
	// element and reports whether one exists.
	Floor(T) (T, bool)
	// Ceiling returns the least element greater than or equal to the given
	// element and reports whether one exists.
	Ceiling(T) (T, bool)
	// Higher returns the least element strictly greater than the given element
	// and reports whether one exists.
	Higher(T) (T, bool)
}

// MutableNavigableSet represents a navigable set that can be modified.
type MutableNavigableSet[T any] interface {
	NavigableSet[T]
	MutableSortedSet[T]
}

// NavigableMap represents a sorted map with proximity key search methods.
type NavigableMap[K any, V any] interface {
	SortedMap[K, V]
	// Lower returns the entry for the greatest key strictly less than the
	// given key and reports whether one exists.
	Lower(K) (K, V, bool)
	// Floor returns the entry for the greatest key less than or equal to the
	// given key and reports whether one exists.
	Floor(K) (K, V, bool)
	// Ceiling returns the entry for the least key greater than or equal to the
	// given key and reports whether one exists.
	Ceiling(K) (K, V, bool)
	// Higher returns the entry for the least key strictly greater than the
	// given key and reports whether one exists.
	Higher(K) (K, V, bool)
}

// MutableNavigableMap represents a navigable map that can be modified.
type MutableNavigableMap[K any, V any] interface {
	NavigableMap[K, V]
	MutableSortedMap[K, V]
}
