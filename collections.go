// Package collections defines nine generic collection interfaces for Go 1.24
// and later.
//
// Interfaces are intentionally flat with no read-only and mutable split:
//
//   - Sets: [Set], [SequencedSet], [SortedSet]
//   - Maps: [Map], [SequencedMap], [SortedMap]
//   - Sequences: [List], [Deque], [Queue]
//
// Concrete implementations live in dedicated subpackages under
// github.com/lock14/collections (arraydeque, arraylist, bimap, bitset, bloom,
// comparator, disjointset, graph, hashmap, hashset, heap, intervaltree,
// labeledgraph, linkedhashmap, linkedhashset, linkedlist, multiset,
// prioritymap, ringbuffer, treemap, treeset, and trie).
//
// # Shared contracts
//
// Implementations share Go-idiomatic runtime contracts:
//
//   - Iteration: Range-over-function iterators ([iter.Seq] and [iter.Seq2])
//     stop immediately when yield returns false.
//   - Zero-allocation reads: Read operations such as Get, Has, Peek, and Len
//     avoid heap allocations.
//   - Comma-OK empty semantics: Empty extractions and peeks (Pop, Peek,
//     PopFront, PopBack, PeekFront, PeekBack, First, Last, PopFirst, and
//     PopLast) return (zero, false) instead of panicking.
//   - Zero-value safety: Concrete types without a required comparator are
//     usable at their zero value. Comparator-backed and initialized-only types
//     (treemap, treeset, heap, bloom, prioritymap, ringbuffer, and
//     intervaltree) treat zero-value reads as empty and panic clearly on
//     mutation.
//   - Formatting: Concrete types implement fmt.Stringer matching Go slice or
//     map syntax.
//
// # Concurrency
//
// Implementations are single-threaded by contract and are not safe for
// concurrent use without external synchronization.
package collections

import "iter"

// Set represents a collection of unique elements.
type Set[T any] interface {
	// Len returns the number of elements in the set.
	Len() int
	// Clear removes all elements from the set.
	Clear()
	// All returns an iterator over all elements in the set.
	All() iter.Seq[T]
	// Add inserts the specified element into the set.
	Add(T)
	// AddAll inserts all elements from seq into the set.
	AddAll(iter.Seq[T])
	// Delete removes the specified element from the set if present.
	Delete(T)
	// Has reports whether the set contains the specified element.
	Has(T) bool
	// HasAll reports whether the set contains every element of other.
	HasAll(Set[T]) bool
	// DeleteAll removes every element of other from the set.
	DeleteAll(Set[T])
	// RetainAll retains only elements that are also contained in other.
	RetainAll(Set[T])
}

// SequencedSet represents a set with a defined encounter order.
type SequencedSet[T any] interface {
	Set[T]
	// First returns the first element and reports whether the set is non-empty.
	First() (T, bool)
	// Last returns the last element and reports whether the set is non-empty.
	Last() (T, bool)
	// PopFirst removes and returns the first element if present.
	PopFirst() (T, bool)
	// PopLast removes and returns the last element if present.
	PopLast() (T, bool)
	// AddFirst inserts the specified element at the front of the set.
	AddFirst(T)
	// AddLast inserts the specified element at the end of the set.
	AddLast(T)
	// Backward returns an iterator over the elements in reverse order.
	Backward() iter.Seq[T]
}

// SortedSet represents a set kept in ascending order with range and proximity
// queries.
type SortedSet[T any] interface {
	Set[T]
	// First returns the least element and reports whether the set is non-empty.
	First() (T, bool)
	// Last returns the greatest element and reports whether the set is
	// non-empty.
	Last() (T, bool)
	// PopFirst removes and returns the least element if present.
	PopFirst() (T, bool)
	// PopLast removes and returns the greatest element if present.
	PopLast() (T, bool)
	// Backward returns an iterator over the elements in descending order.
	Backward() iter.Seq[T]
	// From returns an iterator over elements greater than or equal to from.
	From(from T) iter.Seq[T]
	// To returns an iterator over elements strictly less than to.
	To(to T) iter.Seq[T]
	// Between returns an iterator over elements in the half-open interval
	// [from, to).
	Between(from, to T) iter.Seq[T]
	// Lower returns the greatest element strictly less than the target.
	Lower(T) (T, bool)
	// Floor returns the greatest element less than or equal to the target.
	Floor(T) (T, bool)
	// Ceiling returns the least element greater than or equal to the target.
	Ceiling(T) (T, bool)
	// Higher returns the least element strictly greater than the target.
	Higher(T) (T, bool)
}

// Map represents a collection of key-value pairs with unique keys.
type Map[K any, V any] interface {
	// Len returns the number of entries in the map.
	Len() int
	// Clear removes all entries from the map.
	Clear()
	// All returns an iterator over all key-value pairs in the map.
	All() iter.Seq2[K, V]
	// Keys returns an iterator over all keys in the map.
	Keys() iter.Seq[K]
	// Values returns an iterator over all values in the map.
	Values() iter.Seq[V]
	// Get returns the value for key and reports whether the key was found.
	Get(K) (V, bool)
	// Set associates value with key in the map.
	Set(K, V)
	// SetAll copies all key-value pairs from seq into the map.
	SetAll(iter.Seq2[K, V])
	// Delete removes the entry for key if present.
	Delete(K)
	// Has reports whether the map contains key.
	Has(K) bool
}

// SequencedMap represents a map with a defined encounter order.
type SequencedMap[K any, V any] interface {
	Map[K, V]
	// First returns the first entry and reports whether the map is non-empty.
	First() (K, V, bool)
	// Last returns the last entry and reports whether the map is non-empty.
	Last() (K, V, bool)
	// PopFirst removes and returns the first entry if present.
	PopFirst() (K, V, bool)
	// PopLast removes and returns the last entry if present.
	PopLast() (K, V, bool)
	// SetFirst inserts or moves the entry to the front of the map.
	SetFirst(K, V)
	// SetLast inserts or moves the entry to the end of the map.
	SetLast(K, V)
	// Backward returns an iterator over entries in reverse order.
	Backward() iter.Seq2[K, V]
	// BackwardKeys returns an iterator over keys in reverse order.
	BackwardKeys() iter.Seq[K]
	// BackwardValues returns an iterator over values in reverse order.
	BackwardValues() iter.Seq[V]
}

// SortedMap represents a map kept in ascending key order with range and
// proximity queries.
type SortedMap[K any, V any] interface {
	Map[K, V]
	// First returns the least entry and reports whether the map is non-empty.
	First() (K, V, bool)
	// Last returns the greatest entry and reports whether the map is non-empty.
	Last() (K, V, bool)
	// PopFirst removes and returns the least entry if present.
	PopFirst() (K, V, bool)
	// PopLast removes and returns the greatest entry if present.
	PopLast() (K, V, bool)
	// Backward returns an iterator over entries in descending key order.
	Backward() iter.Seq2[K, V]
	// BackwardKeys returns an iterator over keys in descending order.
	BackwardKeys() iter.Seq[K]
	// BackwardValues returns an iterator over values in descending key order.
	BackwardValues() iter.Seq[V]
	// From returns an iterator over entries with keys greater than or equal to
	// from.
	From(from K) iter.Seq2[K, V]
	// To returns an iterator over entries with keys strictly less than to.
	To(to K) iter.Seq2[K, V]
	// Between returns an iterator over entries in the half-open key interval
	// [from, to).
	Between(from, to K) iter.Seq2[K, V]
	// Lower returns the entry with the greatest key strictly less than key.
	Lower(K) (K, V, bool)
	// Floor returns the entry with the greatest key less than or equal to key.
	Floor(K) (K, V, bool)
	// Ceiling returns the entry with the least key greater than or equal to
	// key.
	Ceiling(K) (K, V, bool)
	// Higher returns the entry with the least key strictly greater than key.
	Higher(K) (K, V, bool)
}

// List represents an indexed sequence of elements.
type List[T any] interface {
	// Len returns the number of elements in the list.
	Len() int
	// Clear removes all elements from the list.
	Clear()
	// All returns an iterator over the elements in index order.
	All() iter.Seq[T]
	// Backward returns an iterator over the elements in reverse index order.
	Backward() iter.Seq[T]
	// Get returns the element at idx. It panics if idx is out of bounds.
	Get(idx int) T
	// Set replaces the element at idx. It panics if idx is out of bounds.
	Set(idx int, v T)
	// Insert inserts v at idx, shifting subsequent elements right. It panics if
	// idx < 0 or idx > Len().
	Insert(idx int, v T)
	// RemoveAt removes and returns the element at idx, shifting subsequent
	// elements left. It panics if idx < 0 or idx >= Len().
	RemoveAt(idx int) T
	// PushBack appends v to the end of the list.
	PushBack(T)
	// PopBack removes and returns the last element if present.
	PopBack() (T, bool)
	// PeekBack returns the last element without removing it if present.
	PeekBack() (T, bool)
	// AddAll appends all elements from seq to the end of the list.
	AddAll(iter.Seq[T])
}

// Deque represents a double-ended queue supporting insertion and removal at
// both ends.
type Deque[T any] interface {
	// Len returns the number of elements in the deque.
	Len() int
	// Clear removes all elements from the deque.
	Clear()
	// All returns an iterator over the elements from front to back.
	All() iter.Seq[T]
	// Backward returns an iterator over the elements from back to front.
	Backward() iter.Seq[T]
	// PushFront inserts v at the front of the deque.
	PushFront(T)
	// PushBack inserts v at the back of the deque.
	PushBack(T)
	// PopFront removes and returns the front element if present.
	PopFront() (T, bool)
	// PopBack removes and returns the back element if present.
	PopBack() (T, bool)
	// PeekFront returns the front element without removing it if present.
	PeekFront() (T, bool)
	// PeekBack returns the back element without removing it if present.
	PeekBack() (T, bool)
	// AddAll appends all elements from seq to the back of the deque.
	AddAll(iter.Seq[T])
}

// Queue represents a FIFO or priority queue.
type Queue[T any] interface {
	// Len returns the number of elements in the queue.
	Len() int
	// Clear removes all elements from the queue.
	Clear()
	// All returns an iterator over all elements in the queue.
	All() iter.Seq[T]
	// Push inserts v into the queue.
	Push(T)
	// Pop removes and returns the next element if present.
	Pop() (T, bool)
	// Peek returns the next element without removing it if present.
	Peek() (T, bool)
	// AddAll inserts all elements from seq into the queue.
	AddAll(iter.Seq[T])
}
