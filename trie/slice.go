package trie

import (
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/lock14/collections"
)

var (
	_ Map[[]int, int]                    = (*SliceMap[int, int])(nil)
	_ MutableMap[[]int, int]             = (*SliceMap[int, int])(nil)
	_ collections.MutableMap[[]int, int] = (*SliceMap[int, int])(nil)
	_ fmt.Stringer                       = (*SliceMap[int, int])(nil)

	_ Set[[]int]                    = (*SliceSet[int])(nil)
	_ MutableSet[[]int]             = (*SliceSet[int])(nil)
	_ collections.MutableSet[[]int] = (*SliceSet[int])(nil)
	_ fmt.Stringer                  = (*SliceSet[int])(nil)
)

type sliceNode[E comparable, V any] struct {
	children map[E]*sliceNode[E, V]
	value    V
	hasValue bool
}

// SliceMap is a prefix-tree map for comparable slice keys. Do not use a
// zero-value SliceMap directly; construct one with NewSliceMap.
type SliceMap[E comparable, V any] struct {
	root     *sliceNode[E, V]
	size     int
	inBulk   bool
	selfIter bool
}

type sliceEntry[E comparable, V any] struct {
	key []E
	val V
}

type slicePathStep[E comparable, V any] struct {
	parent *sliceNode[E, V]
	elem   E
}

type sliceIterFrame[E comparable, V any] struct {
	node  *sliceNode[E, V]
	elem  E
	depth int
}

// SliceSet is a prefix-tree set for comparable slice elements. Do not use a
// zero-value SliceSet directly; construct one with NewSliceSet.
type SliceSet[E comparable] struct {
	m *SliceMap[E, struct{}]
}

func newSliceMap[E comparable, V any]() *SliceMap[E, V] {
	return &SliceMap[E, V]{
		root: &sliceNode[E, V]{},
	}
}

func newSliceSet[E comparable]() *SliceSet[E] {
	return &SliceSet[E]{
		m: newSliceMap[E, struct{}](),
	}
}

// Put associates the specified value with the specified key in the map.
func (m *SliceMap[E, V]) Put(key []E, value V) {
	node := m.root
	for i := 0; i < len(key); i++ {
		if node.children == nil {
			node.children = make(map[E]*sliceNode[E, V])
		}
		elem := key[i]
		next, ok := node.children[elem]
		if !ok {
			next = &sliceNode[E, V]{}
			node.children[elem] = next
		}
		node = next
	}
	if !node.hasValue {
		m.size++
		node.hasValue = true
	}
	node.value = value
}

// PutAll copies all key-value pairs from seq into the map, overwriting values
// for existing keys.
func (m *SliceMap[E, V]) PutAll(seq iter.Seq2[[]E, V]) {
	prevBulk, prevSelf := m.inBulk, m.selfIter
	m.inBulk = true
	m.selfIter = false
	defer m.restoreBulk(prevBulk, prevSelf)

	var buf []sliceEntry[E, V]
	buffered := false
	for k, v := range seq {
		if buffered || m.selfIter {
			buffered = true
			buf = append(buf, sliceEntry[E, V]{key: slices.Clone(k), val: v})
			continue
		}
		m.Put(k, v)
	}
	for _, entry := range buf {
		m.Put(entry.key, entry.val)
	}
}

// Remove removes the mapping for the specified key from the map if present.
func (m *SliceMap[E, V]) Remove(key []E) {
	var pathBuf [64]slicePathStep[E, V]
	path := pathBuf[:0]
	node := m.root
	for i := 0; i < len(key); i++ {
		if node.children == nil {
			return
		}
		elem := key[i]
		next, ok := node.children[elem]
		if !ok {
			return
		}
		path = append(path, slicePathStep[E, V]{parent: node, elem: elem})
		node = next
	}
	if !node.hasValue {
		return
	}
	node.hasValue = false
	var zero V
	node.value = zero
	m.size--
	for i := len(path) - 1; i >= 0; i-- {
		step := path[i]
		child := step.parent.children[step.elem]
		if child.hasValue || len(child.children) > 0 {
			break
		}
		delete(step.parent.children, step.elem)
	}
}

// RemovePrefix removes all key-value pairs whose keys start with the given
// prefix.
func (m *SliceMap[E, V]) RemovePrefix(prefix []E) {
	if len(prefix) == 0 {
		m.Clear()
		return
	}
	var pathBuf [64]slicePathStep[E, V]
	path := pathBuf[:0]
	node := m.root
	for i := 0; i < len(prefix)-1; i++ {
		if node.children == nil {
			return
		}
		elem := prefix[i]
		next, ok := node.children[elem]
		if !ok {
			return
		}
		path = append(path, slicePathStep[E, V]{parent: node, elem: elem})
		node = next
	}
	if node.children == nil {
		return
	}
	lastElem := prefix[len(prefix)-1]
	target, ok := node.children[lastElem]
	if !ok {
		return
	}
	m.size -= countSliceValues(target)
	delete(node.children, lastElem)
	for i := len(path) - 1; i >= 0; i-- {
		step := path[i]
		child := step.parent.children[step.elem]
		if child.hasValue || len(child.children) > 0 {
			break
		}
		delete(step.parent.children, step.elem)
	}
}

// Clear removes all key-value pairs from the map.
func (m *SliceMap[E, V]) Clear() {
	m.root = &sliceNode[E, V]{}
	m.size = 0
}

// Get returns the value associated with the specified key, and a boolean
// indicating whether it was found.
func (m *SliceMap[E, V]) Get(key []E) (V, bool) {
	node := m.getNode(key)
	if node != nil && node.hasValue {
		return node.value, true
	}
	var zero V
	return zero, false
}

// ContainsKey returns true if the map contains a mapping for the specified key.
func (m *SliceMap[E, V]) ContainsKey(key []E) bool {
	node := m.getNode(key)
	return node != nil && node.hasValue
}

// Size returns the number of key-value pairs in the map.
func (m *SliceMap[E, V]) Size() int {
	return m.size
}

// Empty returns true if the map contains no key-value pairs.
func (m *SliceMap[E, V]) Empty() bool {
	return m.size == 0
}

// HasPrefix returns true if at least one key in the map starts with the given
// prefix.
func (m *SliceMap[E, V]) HasPrefix(prefix []E) bool {
	if len(prefix) == 0 {
		return m.size > 0
	}
	return m.getNode(prefix) != nil
}

// LongestPrefixOf returns the longest key in the map that is a prefix of the
// given query.
func (m *SliceMap[E, V]) LongestPrefixOf(query []E) ([]E, V, bool) {
	node := m.root
	longestLen := -1
	var longestVal V

	if node.hasValue {
		longestLen = 0
		longestVal = node.value
	}

	for i := 0; i < len(query); i++ {
		if node.children == nil {
			break
		}
		next, ok := node.children[query[i]]
		if !ok {
			break
		}
		node = next
		if node.hasValue {
			longestLen = i + 1
			longestVal = node.value
		}
	}

	if longestLen < 0 {
		var zero V
		return nil, zero, false
	}
	longestKey := make([]E, longestLen)
	copy(longestKey, query[:longestLen])
	return longestKey, longestVal, true
}

// ShortestPrefixOf returns the shortest key in the map that is a prefix of the
// given query.
func (m *SliceMap[E, V]) ShortestPrefixOf(query []E) ([]E, V, bool) {
	node := m.root
	if node.hasValue {
		return []E{}, node.value, true
	}
	for i := 0; i < len(query); i++ {
		if node.children == nil {
			break
		}
		next, ok := node.children[query[i]]
		if !ok {
			break
		}
		node = next
		if node.hasValue {
			keyCopy := make([]E, i+1)
			copy(keyCopy, query[:i+1])
			return keyCopy, node.value, true
		}
	}
	var zero V
	return nil, zero, false
}

// All returns an iterator over all key-value pairs in the map.
func (m *SliceMap[E, V]) All() iter.Seq2[[]E, V] {
	return func(yield func([]E, V) bool) {
		if m.size == 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		m.iterate(m.root, nil, yield)
	}
}

// Keys returns an iterator over all keys in the map.
func (m *SliceMap[E, V]) Keys() iter.Seq[[]E] {
	return func(yield func([]E) bool) {
		for k := range m.All() {
			if !yield(k) {
				return
			}
		}
	}
}

// Values returns an iterator over all values in the map.
func (m *SliceMap[E, V]) Values() iter.Seq[V] {
	return func(yield func(V) bool) {
		if m.size == 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		m.iterateValues(m.root, yield)
	}
}

// EntriesWithPrefix returns an iterator over all key-value pairs whose keys
// start with the given prefix.
func (m *SliceMap[E, V]) EntriesWithPrefix(prefix []E) iter.Seq2[[]E, V] {
	prefixSnap := make([]E, len(prefix))
	copy(prefixSnap, prefix)
	return func(yield func([]E, V) bool) {
		node := m.getNode(prefixSnap)
		if node == nil {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		m.iterate(node, prefixSnap, yield)
	}
}

// KeysWithPrefix returns an iterator over all keys that start with the given
// prefix.
func (m *SliceMap[E, V]) KeysWithPrefix(prefix []E) iter.Seq[[]E] {
	entries := m.EntriesWithPrefix(prefix)
	return func(yield func([]E) bool) {
		for k := range entries {
			if !yield(k) {
				return
			}
		}
	}
}

// ValuesWithPrefix returns an iterator over all values whose keys start with
// the given prefix.
func (m *SliceMap[E, V]) ValuesWithPrefix(prefix []E) iter.Seq[V] {
	prefixSnap := make([]E, len(prefix))
	copy(prefixSnap, prefix)
	return func(yield func(V) bool) {
		node := m.getNode(prefixSnap)
		if node == nil {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		m.iterateValues(node, yield)
	}
}

// PrefixesOf returns an iterator over all key-value pairs in the map whose
// keys are a prefix of the given query.
func (m *SliceMap[E, V]) PrefixesOf(query []E) iter.Seq2[[]E, V] {
	querySnap := make([]E, len(query))
	copy(querySnap, query)
	return func(yield func([]E, V) bool) {
		node := m.root
		if m.inBulk {
			m.selfIter = true
		}
		if node.hasValue {
			if !yield([]E{}, node.value) {
				return
			}
		}
		for i := 0; i < len(querySnap); i++ {
			if node.children == nil {
				break
			}
			next, ok := node.children[querySnap[i]]
			if !ok {
				break
			}
			node = next
			if node.hasValue {
				keyCopy := make([]E, i+1)
				copy(keyCopy, querySnap[:i+1])
				if !yield(keyCopy, node.value) {
					return
				}
			}
		}
	}
}

// String returns the string representation of the map.
func (m *SliceMap[E, V]) String() string {
	if m.size == 0 {
		return "map[]"
	}
	var sb strings.Builder
	sb.WriteString("map[")
	first := true
	for k, v := range m.All() {
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		fmt.Fprintf(&sb, "%v:%v", k, v)
	}
	sb.WriteByte(']')
	return sb.String()
}

// Add inserts the specified element into the set.
func (s *SliceSet[E]) Add(item []E) {
	s.m.Put(item, struct{}{})
}

// AddAll inserts all elements from the given sequence into the set.
func (s *SliceSet[E]) AddAll(sequence iter.Seq[[]E]) {
	prevBulk, prevSelf := s.m.inBulk, s.m.selfIter
	s.m.inBulk = true
	s.m.selfIter = false
	defer s.m.restoreBulk(prevBulk, prevSelf)

	var buf [][]E
	buffered := false
	for t := range sequence {
		if buffered || s.m.selfIter {
			buffered = true
			buf = append(buf, slices.Clone(t))
			continue
		}
		s.Add(t)
	}
	for _, t := range buf {
		s.Add(t)
	}
}

// Remove removes and returns an element from the set.
// It panics if the set is empty.
func (s *SliceSet[E]) Remove() []E {
	for k := range s.m.Keys() {
		s.m.Remove(k)
		return k
	}
	panic("trie: cannot remove from an empty set")
}

// RemoveElement removes the specified element from the set if present.
func (s *SliceSet[E]) RemoveElement(item []E) {
	s.m.Remove(item)
}

// RemoveAll removes all elements of the specified collection from this set.
func (s *SliceSet[E]) RemoveAll(other collections.Collection[[]E]) {
	setRemoveAll(s, s, other)
}

// RetainAll retains only the elements in this set that are contained in the
// specified collection.
func (s *SliceSet[E]) RetainAll(other collections.Collection[[]E]) {
	if s.Empty() {
		return
	}
	if otherSet, ok := other.(*SliceSet[E]); ok && otherSet == s {
		return
	}
	newMap := newSliceMap[E, struct{}]()
	for t := range other.All() {
		if s.Contains(t) {
			newMap.Put(t, struct{}{})
		}
	}
	s.m = newMap
}

// RemovePrefix removes all elements that start with the given prefix.
func (s *SliceSet[E]) RemovePrefix(prefix []E) {
	s.m.RemovePrefix(prefix)
}

// Clear removes all elements from the set.
func (s *SliceSet[E]) Clear() {
	s.m.Clear()
}

// Contains returns true if this set contains the specified element.
func (s *SliceSet[E]) Contains(item []E) bool {
	return s.m.ContainsKey(item)
}

// ContainsAll returns true if this set contains all elements of the specified
// collection.
func (s *SliceSet[E]) ContainsAll(other collections.Collection[[]E]) bool {
	return setContainsAll(s, s, other)
}

// Size returns the number of elements in the set.
func (s *SliceSet[E]) Size() int {
	return s.m.Size()
}

// Empty returns true if the set contains no elements.
func (s *SliceSet[E]) Empty() bool {
	return s.m.Empty()
}

// HasPrefix returns true if at least one element in the set starts with the
// given prefix.
func (s *SliceSet[E]) HasPrefix(prefix []E) bool {
	return s.m.HasPrefix(prefix)
}

// LongestPrefixOf returns the longest element in the set that is a prefix of
// the given query.
func (s *SliceSet[E]) LongestPrefixOf(query []E) ([]E, bool) {
	k, _, ok := s.m.LongestPrefixOf(query)
	return k, ok
}

// ShortestPrefixOf returns the shortest element in the set that is a prefix of
// the given query.
func (s *SliceSet[E]) ShortestPrefixOf(query []E) ([]E, bool) {
	k, _, ok := s.m.ShortestPrefixOf(query)
	return k, ok
}

// All returns an iterator over all elements in the set.
func (s *SliceSet[E]) All() iter.Seq[[]E] {
	return s.m.Keys()
}

// ElementsWithPrefix returns an iterator over all elements that start with the
// given prefix.
func (s *SliceSet[E]) ElementsWithPrefix(prefix []E) iter.Seq[[]E] {
	return s.m.KeysWithPrefix(prefix)
}

// PrefixesOf returns an iterator over all elements in the set that are a
// prefix of the given query.
func (s *SliceSet[E]) PrefixesOf(query []E) iter.Seq[[]E] {
	entries := s.m.PrefixesOf(query)
	return func(yield func([]E) bool) {
		for k := range entries {
			if !yield(k) {
				return
			}
		}
	}
}

// String returns the string representation of the set.
func (s *SliceSet[E]) String() string {
	if s.Empty() {
		return "[]"
	}
	var sb strings.Builder
	sb.WriteByte('[')
	first := true
	for item := range s.All() {
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		fmt.Fprint(&sb, item)
	}
	sb.WriteByte(']')
	return sb.String()
}

func (m *SliceMap[E, V]) restoreBulk(prevBulk, prevSelf bool) {
	m.inBulk = prevBulk
	m.selfIter = prevSelf
}

func (m *SliceMap[E, V]) getNode(prefix []E) *sliceNode[E, V] {
	node := m.root
	for i := 0; i < len(prefix); i++ {
		if node.children == nil {
			return nil
		}
		next, ok := node.children[prefix[i]]
		if !ok {
			return nil
		}
		node = next
	}
	return node
}

func countSliceValues[E comparable, V any](start *sliceNode[E, V]) int {
	var stackBuf [64]*sliceNode[E, V]
	stack := append(stackBuf[:0], start)
	count := 0
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if node.hasValue {
			count++
		}
		for _, child := range node.children {
			stack = append(stack, child)
		}
	}
	return count
}

func (m *SliceMap[E, V]) iterate(start *sliceNode[E, V], prefix []E, yield func([]E, V) bool) {
	var stackBuf [64]sliceIterFrame[E, V]
	stack := append(stackBuf[:0], sliceIterFrame[E, V]{node: start, depth: len(prefix)})
	buf := make([]E, len(prefix), len(prefix)+8)
	copy(buf, prefix)

	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if f.depth > len(prefix) {
			buf = append(buf[:f.depth-1], f.elem)
		}
		node := f.node
		if node.hasValue {
			keyCopy := make([]E, len(buf))
			copy(keyCopy, buf)
			if !yield(keyCopy, node.value) {
				return
			}
		}
		for k, next := range node.children {
			stack = append(stack, sliceIterFrame[E, V]{node: next, elem: k, depth: f.depth + 1})
		}
	}
}

func (m *SliceMap[E, V]) iterateValues(start *sliceNode[E, V], yield func(V) bool) {
	var stackBuf [64]*sliceNode[E, V]
	stack := append(stackBuf[:0], start)

	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if node.hasValue {
			if !yield(node.value) {
				return
			}
		}
		for _, next := range node.children {
			stack = append(stack, next)
		}
	}
}
