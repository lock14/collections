// Package trie provides compressed radix-tree (Patricia trie) map and set
// implementations for string and slice keys.
//
// [StringMap], [StringSet], [SliceMap], and [SliceSet] implement
// [fmt.Stringer] and expose prefix queries alongside DeletePrefix. Choose trie
// for autocomplete, longest-prefix routing, or bulk prefix deletion. For
// sorted range queries without prefix operations, use package treemap or
// package treeset.
//
// # Variants and ordering
//
//   - String tries ([NewMap] and [NewSet]): Index string keys byte by byte and
//     iterate in deterministic lexicographical byte order. Unsplit keys are
//     stored directly; partial edge splits clone substrings so deleting a
//     longer key releases its backing array.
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
//   - Get, GetBytes, Set, Delete, Has, HasBytes, Add, HasPrefix,
//     HasPrefixBytes: O(m)
//   - SetAll, AddAll, HasAll, DeleteAll: O(M) where M is the total length of
//     input keys
//   - DeleteFunc, RetainFunc: O(s + L)
//   - Union, Intersect, Difference, Equal: O(s + L) for same-type sets
//   - LongestPrefixOf, LongestPrefixOfBytes, ShortestPrefixOf,
//     ShortestPrefixOfBytes: O(m)
//   - PrefixesOf: O(m) for string tries; O(m + L) for slice tries
//   - Values, ValuesWithPrefix, DeletePrefix: O(m + s)
//   - All, Keys, EntriesWithPrefix, KeysWithPrefix, ElementsWithPrefix:
//     O(m + s + L)
//   - Len, Clear: O(1)
//
// # Behavior
//
// Zero values of [StringMap], [StringSet], [SliceMap], and [SliceSet] are empty
// tries ready to use and initialize lazily on first write. Inserting a slice
// key containing NaN into [SliceMap] or [SliceSet] panics.
//
// # Concurrency
//
// Trie instances are not safe for concurrent use without external
// synchronization.
package trie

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
