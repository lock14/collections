// Package trie provides prefix-tree map and set implementations for string and
// slice keys.
//
// [Map] extends [collections.MutableMap] and [Set] extends
// [collections.MutableSet] with prefix queries (HasPrefix, KeysWithPrefix,
// ValuesWithPrefix, EntriesWithPrefix, ElementsWithPrefix, RemovePrefix,
// LongestPrefixOf, ShortestPrefixOf, and PrefixesOf). Choose trie for
// autocomplete, longest-prefix routing, or bulk prefix deletion. For general
// sorted range queries without prefix operations, use package treemap or
// package treeset.
//
// # Variants and ordering
//
//   - String tries ([NewMap] and [NewSet]): Index string keys byte by byte and
//     iterate in deterministic lexicographical byte order.
//   - Slice tries ([NewSliceMap] and [NewSliceSet]): Index []E keys for any
//     comparable element type E, iterate in unspecified map order, and yield
//     cloned slices so caller mutations cannot modify internal trie state.
//
// # Complexity
//
// Let m be the length of the key or prefix, s be the number of nodes in the
// matched subtree, and L be the total length of yielded keys:
//
//   - Get, Put, Remove, ContainsKey, Add, Contains, HasPrefix: O(m)
//   - LongestPrefixOf, ShortestPrefixOf: O(m)
//   - PrefixesOf: O(m) for string tries; O(m + L) for slice tries
//   - ValuesWithPrefix, RemovePrefix: O(m + s)
//   - KeysWithPrefix, EntriesWithPrefix, ElementsWithPrefix: O(m + s + L)
//   - Size, Empty, Clear: O(1)
//
// # Concurrency
//
// Returned trie instances are not safe for concurrent use without external
// synchronization.
package trie

import (
	"iter"

	"github.com/lock14/collections"
)

// Map is a trie that implements collections.MutableMap and provides prefix
// operations.
type Map[K any, V any] interface {
	collections.MutableMap[K, V]

	// HasPrefix returns true if at least one key in the map starts with the
	// given prefix.
	HasPrefix(prefix K) bool

	// KeysWithPrefix returns an iterator over all keys that start with the
	// given prefix.
	KeysWithPrefix(prefix K) iter.Seq[K]

	// ValuesWithPrefix returns an iterator over all values whose keys start
	// with the given prefix.
	ValuesWithPrefix(prefix K) iter.Seq[V]

	// EntriesWithPrefix returns an iterator over all key-value pairs whose
	// keys start with the given prefix.
	EntriesWithPrefix(prefix K) iter.Seq2[K, V]

	// RemovePrefix removes all key-value pairs whose keys start with the
	// given prefix.
	RemovePrefix(prefix K)

	// LongestPrefixOf returns the longest key in the map that is a prefix
	// of the given query.
	LongestPrefixOf(query K) (K, V, bool)

	// ShortestPrefixOf returns the shortest key in the map that is a prefix
	// of the given query.
	ShortestPrefixOf(query K) (K, V, bool)

	// PrefixesOf returns an iterator over all key-value pairs in the map
	// whose keys are a prefix of the given query.
	PrefixesOf(query K) iter.Seq2[K, V]
}

// Set is a trie that implements collections.MutableSet and provides prefix
// operations.
type Set[K any] interface {
	collections.MutableSet[K]

	// HasPrefix returns true if at least one element in the set starts with
	// the given prefix.
	HasPrefix(prefix K) bool

	// ElementsWithPrefix returns an iterator over all elements that start
	// with the given prefix.
	ElementsWithPrefix(prefix K) iter.Seq[K]

	// RemovePrefix removes all elements that start with the given prefix.
	RemovePrefix(prefix K)

	// LongestPrefixOf returns the longest element in the set that is a
	// prefix of the given query.
	LongestPrefixOf(query K) (K, bool)

	// ShortestPrefixOf returns the shortest element in the set that is a
	// prefix of the given query.
	ShortestPrefixOf(query K) (K, bool)

	// PrefixesOf returns an iterator over all elements in the set that are
	// a prefix of the given query.
	PrefixesOf(query K) iter.Seq[K]
}

// NewMap creates an empty trie map for string keys.
func NewMap[V any]() Map[string, V] {
	return newStringMap[V]()
}

// NewSet creates an empty trie set for string elements.
func NewSet() Set[string] {
	return newStringSet()
}

// NewSliceMap creates an empty trie map for slice keys of any comparable
// element type.
func NewSliceMap[E comparable, V any]() Map[[]E, V] {
	return newSliceMap[E, V]()
}

// NewSliceSet creates an empty trie set for slice elements of any comparable
// element type.
func NewSliceSet[E comparable]() Set[[]E] {
	return newSliceSet[E]()
}
