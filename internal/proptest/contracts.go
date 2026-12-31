package proptest

import "iter"

// SetContract describes the standard method contract for concrete set types.
type SetContract[T any, S any] interface {
	Len() int
	Clear()
	All() iter.Seq[T]
	Add(T)
	AddAll(iter.Seq[T])
	Delete(T)
	DeleteAll(iter.Seq[T])
	DeleteFunc(func(T) bool)
	RetainFunc(func(T) bool)
	Has(T) bool
	HasAll(iter.Seq[T]) bool
	Union(S)
	Intersect(S)
	Difference(S)
	Equal(S) bool
}

// SequencedSetContract describes the contract for encounter-ordered sets.
type SequencedSetContract[T any, S any] interface {
	SetContract[T, S]
	First() (T, bool)
	Last() (T, bool)
	PopFirst() (T, bool)
	PopLast() (T, bool)
	AddFirst(T)
	AddLast(T)
	Backward() iter.Seq[T]
}

// SortedSetContract describes the contract for sorted sets with range and
// proximity queries.
type SortedSetContract[T any, S any] interface {
	SetContract[T, S]
	First() (T, bool)
	Last() (T, bool)
	PopFirst() (T, bool)
	PopLast() (T, bool)
	Backward() iter.Seq[T]
	From(from T) iter.Seq[T]
	To(to T) iter.Seq[T]
	Between(from, to T) iter.Seq[T]
	Lower(T) (T, bool)
	Floor(T) (T, bool)
	Ceiling(T) (T, bool)
	Higher(T) (T, bool)
}

// MapContract describes the standard method contract for concrete map types.
type MapContract[K, V any] interface {
	Len() int
	Clear()
	All() iter.Seq2[K, V]
	Keys() iter.Seq[K]
	Values() iter.Seq[V]
	Get(K) (V, bool)
	Set(K, V)
	SetAll(iter.Seq2[K, V])
	Delete(K)
	Has(K) bool
}

// SequencedMapContract describes the contract for encounter-ordered maps.
type SequencedMapContract[K, V any] interface {
	MapContract[K, V]
	First() (K, V, bool)
	Last() (K, V, bool)
	PopFirst() (K, V, bool)
	PopLast() (K, V, bool)
	SetFirst(K, V)
	SetLast(K, V)
	Backward() iter.Seq2[K, V]
	BackwardKeys() iter.Seq[K]
	BackwardValues() iter.Seq[V]
}

// SortedMapContract describes the contract for sorted maps with range and
// proximity queries.
type SortedMapContract[K, V any] interface {
	MapContract[K, V]
	First() (K, V, bool)
	Last() (K, V, bool)
	PopFirst() (K, V, bool)
	PopLast() (K, V, bool)
	Backward() iter.Seq2[K, V]
	BackwardKeys() iter.Seq[K]
	BackwardValues() iter.Seq[V]
	From(from K) iter.Seq2[K, V]
	To(to K) iter.Seq2[K, V]
	Between(from, to K) iter.Seq2[K, V]
	Lower(K) (K, V, bool)
	Floor(K) (K, V, bool)
	Ceiling(K) (K, V, bool)
	Higher(K) (K, V, bool)
}

// DequeContract describes the contract for double-ended queues.
type DequeContract[T any] interface {
	Len() int
	Clear()
	All() iter.Seq[T]
	Backward() iter.Seq[T]
	PushFront(T)
	PushBack(T)
	PopFront() (T, bool)
	PopBack() (T, bool)
	PeekFront() (T, bool)
	PeekBack() (T, bool)
	AddAll(iter.Seq[T])
}

// QueueContract describes the contract for FIFO or priority queues.
type QueueContract[T any] interface {
	Len() int
	Clear()
	All() iter.Seq[T]
	Push(T)
	Pop() (T, bool)
	Peek() (T, bool)
	AddAll(iter.Seq[T])
}
