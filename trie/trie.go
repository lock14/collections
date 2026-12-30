// Package trie provides compressed radix-tree (Patricia trie) map and set
// implementations for string and slice keys.
//
// [Map] extends [collections.Map] and [fmt.Stringer] with prefix queries and
// [Map.DeletePrefix]. [Set] extends [collections.Set] and [fmt.Stringer] with
// prefix queries and [Set.DeletePrefix]. Choose trie for autocomplete,
// longest-prefix routing, or bulk prefix deletion. For sorted range queries
// without prefix operations, use package treemap or package treeset.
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
//   - Get, Set, Delete, Has, Add, HasPrefix: O(m)
//   - SetAll, AddAll: O(M) where M is the total length of input keys
//   - HasAll, DeleteAll: O(M) for input set keys of total length M
//   - RetainAll: O(s + L + n * C) when n <= other.Len() (where n is Len() and
//     C is other.Has cost), or O(M) otherwise
//   - LongestPrefixOf, ShortestPrefixOf: O(m)
//   - PrefixesOf: O(m) for string tries; O(m + L) for slice tries
//   - Values, ValuesWithPrefix, DeletePrefix: O(m + s)
//   - All, Keys, EntriesWithPrefix, KeysWithPrefix, ElementsWithPrefix:
//     O(m + s + L)
//   - Len, Clear: O(1)
//
// # Behavior
//
// Zero values of [StringMap], [StringSet], [SliceMap], and [SliceSet] are empty
// tries ready to use and initialize lazily on first write.
//
// # Concurrency
//
// Trie instances are not safe for concurrent use without external
// synchronization.
package trie

import (
	"fmt"
	"iter"

	"github.com/lock14/collections"
)

// Map is a prefix-tree map extending collections.Map with prefix queries and
// prefix deletion.
type Map[K any, V any] interface {
	collections.Map[K, V]
	fmt.Stringer

	// HasPrefix reports whether at least one key starts with prefix.
	HasPrefix(prefix K) bool

	// DeletePrefix removes all entries whose keys start with prefix.
	DeletePrefix(prefix K)

	// KeysWithPrefix returns an iterator over all keys starting with prefix.
	KeysWithPrefix(prefix K) iter.Seq[K]

	// ValuesWithPrefix returns an iterator over all values whose keys start
	// with prefix.
	ValuesWithPrefix(prefix K) iter.Seq[V]

	// EntriesWithPrefix returns an iterator over all entries whose keys start
	// with prefix.
	EntriesWithPrefix(prefix K) iter.Seq2[K, V]

	// LongestPrefixOf returns the longest key that is a prefix of query.
	LongestPrefixOf(query K) (K, V, bool)

	// ShortestPrefixOf returns the shortest key that is a prefix of query.
	ShortestPrefixOf(query K) (K, V, bool)

	// PrefixesOf returns an iterator over all entries whose keys are prefixes
	// of query.
	PrefixesOf(query K) iter.Seq2[K, V]
}

// Set is a prefix-tree set extending collections.Set with prefix queries and
// prefix deletion.
type Set[K any] interface {
	collections.Set[K]
	fmt.Stringer

	// HasPrefix reports whether at least one element starts with prefix.
	HasPrefix(prefix K) bool

	// DeletePrefix removes all elements starting with prefix.
	DeletePrefix(prefix K)

	// ElementsWithPrefix returns an iterator over all elements starting with
	// prefix.
	ElementsWithPrefix(prefix K) iter.Seq[K]

	// LongestPrefixOf returns the longest element that is a prefix of query.
	LongestPrefixOf(query K) (K, bool)

	// ShortestPrefixOf returns the shortest element that is a prefix of query.
	ShortestPrefixOf(query K) (K, bool)

	// PrefixesOf returns an iterator over all elements that are prefixes of
	// query.
	PrefixesOf(query K) iter.Seq[K]
}

// NewMap creates an empty trie map for string keys.
func NewMap[V any]() *StringMap[V] {
	return newStringMap[V]()
}

// NewSet creates an empty trie set for string elements.
func NewSet() *StringSet {
	return newStringSet()
}

// NewSliceMap creates an empty trie map for slice keys of comparable element
// type E.
func NewSliceMap[E comparable, V any]() *SliceMap[E, V] {
	return newSliceMap[E, V]()
}

// NewSliceSet creates an empty trie set for slice elements of comparable
// element type E.
func NewSliceSet[E comparable]() *SliceSet[E] {
	return newSliceSet[E]()
}

func setHasAll[K any](s Set[K], other collections.Set[K]) bool {
	if other == s {
		return true
	}
	for item := range other.All() {
		if !s.Has(item) {
			return false
		}
	}
	return true
}

func setDeleteAll[K any](s Set[K], other collections.Set[K]) {
	if s.Len() == 0 {
		return
	}
	if other == s {
		s.Clear()
		return
	}
	for t := range other.All() {
		s.Delete(t)
	}
}
