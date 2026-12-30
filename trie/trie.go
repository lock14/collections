// Package trie provides compressed radix-tree (Patricia trie) map and set
// implementations for string and slice keys.
//
// Read-only [Map] and [Set] extend [collections.Map] and [collections.Set] with
// prefix queries (HasPrefix, KeysWithPrefix, ValuesWithPrefix,
// EntriesWithPrefix, ElementsWithPrefix, LongestPrefixOf, ShortestPrefixOf, and
// PrefixesOf) and [fmt.Stringer]. [MutableMap] and [MutableSet] add mutation
// methods ([collections.MutableMap], [collections.MutableSet], and
// RemovePrefix). Choose trie for autocomplete, longest-prefix routing, or bulk
// prefix deletion. For general sorted range queries without prefix operations,
// use package treemap or package treeset.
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
// matched subtree (or the full trie for whole-collection operations), and L be
// the total length of visited terminal keys:
//
//   - Get, Put, Remove, ContainsKey, Add, Contains, HasPrefix: O(m)
//   - PutAll, AddAll: O(M) where M is the total length of input keys
//   - LongestPrefixOf, ShortestPrefixOf: O(m)
//   - PrefixesOf: O(m) for string tries; O(m + L) for slice tries
//   - Values, ValuesWithPrefix, RemovePrefix: O(m + s)
//   - All, Keys, EntriesWithPrefix, KeysWithPrefix, ElementsWithPrefix:
//     O(m + s + L)
//   - Size, Empty, Clear: O(1)
//
// # Behavior
//
// Remove on a [MutableSet] panics when the set is empty.
//
// # Concurrency
//
// Returned trie instances are not safe for concurrent use without external
// synchronization.
package trie

import (
	"fmt"
	"iter"

	"github.com/lock14/collections"
)

// Map is a read-only prefix tree that extends collections.Map with prefix
// queries and fmt.Stringer formatting.
type Map[K any, V any] interface {
	collections.Map[K, V]
	fmt.Stringer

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

// MutableMap is a modifiable prefix-tree map that extends Map and
// collections.MutableMap with prefix deletion.
type MutableMap[K any, V any] interface {
	Map[K, V]
	collections.MutableMap[K, V]

	// RemovePrefix removes all key-value pairs whose keys start with the
	// given prefix.
	RemovePrefix(prefix K)
}

// Set is a read-only prefix tree that extends collections.Set with prefix
// queries and fmt.Stringer formatting.
type Set[K any] interface {
	collections.Set[K]
	fmt.Stringer

	// HasPrefix returns true if at least one element in the set starts with
	// the given prefix.
	HasPrefix(prefix K) bool

	// ElementsWithPrefix returns an iterator over all elements that start
	// with the given prefix.
	ElementsWithPrefix(prefix K) iter.Seq[K]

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

// MutableSet is a modifiable prefix-tree set that extends Set and
// collections.MutableSet with prefix deletion.
type MutableSet[K any] interface {
	Set[K]
	collections.MutableSet[K]

	// RemovePrefix removes all elements that start with the given prefix.
	RemovePrefix(prefix K)
}

// NewMap creates an empty mutable trie map for string keys.
func NewMap[V any]() *StringMap[V] {
	return newStringMap[V]()
}

// NewSet creates an empty mutable trie set for string elements.
func NewSet() *StringSet {
	return newStringSet()
}

// NewSliceMap creates an empty mutable trie map for slice keys of any
// comparable element type.
func NewSliceMap[E comparable, V any]() *SliceMap[E, V] {
	return newSliceMap[E, V]()
}

// NewSliceSet creates an empty mutable trie set for slice elements of any
// comparable element type.
func NewSliceSet[E comparable]() *SliceSet[E] {
	return newSliceSet[E]()
}

func setContainsAll[K any](s Set[K], self any, other collections.Collection[K]) bool {
	if other == self {
		return true
	}
	for item := range other.All() {
		if !s.Contains(item) {
			return false
		}
	}
	return true
}

func setRemoveAll[K any](s MutableSet[K], self any, other collections.Collection[K]) {
	if s.Empty() {
		return
	}
	if other == self {
		s.Clear()
		return
	}
	for t := range other.All() {
		s.RemoveElement(t)
	}
}
