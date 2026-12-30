// Package comparator provides generic ordering functions for sorted and
// prioritized collections.
//
// A [Comparator] compares two values of type T and returns a negative number
// when t1 < t2, zero when t1 equals t2, and a positive number when t1 > t2,
// matching [cmp.Compare]. Pass a [Comparator] to NewFunc in packages heap,
// intervaltree, prioritymap, treemap, and treeset to define custom sort orders
// for structs or non-ordered types.
//
// # Helpers
//
//   - [NaturalOrder]: Returns [cmp.Compare] for any [cmp.Ordered] type.
//   - [Reverse]: Inverts any existing [Comparator] to sort in descending order.
//
// # Concurrency
//
// Comparators returned by [NaturalOrder] and [Reverse] are stateless and safe
// to share across goroutines when wrapping stateless functions.
package comparator

import "cmp"

// Comparator is a function that compares two elements. It returns a negative
// number if t1 < t2, a positive number if t1 > t2, and zero if they are equal.
type Comparator[T any] func(t1, t2 T) int

// NaturalOrder returns a comparator that orders elements using their natural
// ordering.
func NaturalOrder[T cmp.Ordered]() Comparator[T] {
	return cmp.Compare[T]
}

// Reverse returns a comparator that imposes the reverse ordering of cmpFunc.
// It panics if cmpFunc is nil.
func Reverse[T any](cmpFunc Comparator[T]) Comparator[T] {
	if cmpFunc == nil {
		panic("comparator: cmpFunc cannot be nil")
	}
	return func(t1, t2 T) int {
		return cmpFunc(t2, t1)
	}
}
