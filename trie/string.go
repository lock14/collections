package trie

import (
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/lock14/collections"
)

var (
	_ Map[string, int]                    = (*StringMap[int])(nil)
	_ MutableMap[string, int]             = (*StringMap[int])(nil)
	_ collections.MutableMap[string, int] = (*StringMap[int])(nil)
	_ fmt.Stringer                        = (*StringMap[int])(nil)

	_ Set[string]                    = (*StringSet)(nil)
	_ MutableSet[string]             = (*StringSet)(nil)
	_ collections.MutableSet[string] = (*StringSet)(nil)
	_ fmt.Stringer                   = (*StringSet)(nil)
)

type stringNode[V any] struct {
	children map[byte]*stringNode[V]
	value    V
	hasValue bool
}

// StringMap is a prefix-tree map for string keys. Do not use a zero-value
// StringMap directly; construct one with NewMap.
type StringMap[V any] struct {
	root     *stringNode[V]
	size     int
	inBulk   bool
	selfIter bool
}

type stringEntry[V any] struct {
	key string
	val V
}

type stringPathStep[V any] struct {
	parent *stringNode[V]
	b      byte
}

type stringIterFrame[V any] struct {
	node  *stringNode[V]
	b     byte
	depth int
}

// StringSet is a prefix-tree set for string elements. Do not use a zero-value
// StringSet directly; construct one with NewSet.
type StringSet struct {
	m *StringMap[struct{}]
}

func newStringMap[V any]() *StringMap[V] {
	return &StringMap[V]{
		root: &stringNode[V]{},
	}
}

func newStringSet() *StringSet {
	return &StringSet{
		m: newStringMap[struct{}](),
	}
}

// Put associates the specified value with the specified key in the map.
func (m *StringMap[V]) Put(key string, value V) {
	node := m.root
	for i := 0; i < len(key); i++ {
		if node.children == nil {
			node.children = make(map[byte]*stringNode[V])
		}
		b := key[i]
		next, ok := node.children[b]
		if !ok {
			next = &stringNode[V]{}
			node.children[b] = next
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
func (m *StringMap[V]) PutAll(seq iter.Seq2[string, V]) {
	prevBulk, prevSelf := m.inBulk, m.selfIter
	m.inBulk = true
	m.selfIter = false
	defer m.restoreBulk(prevBulk, prevSelf)

	var buf []stringEntry[V]
	buffered := false
	for k, v := range seq {
		if buffered || m.selfIter {
			buffered = true
			buf = append(buf, stringEntry[V]{key: k, val: v})
			continue
		}
		m.Put(k, v)
	}
	for _, entry := range buf {
		m.Put(entry.key, entry.val)
	}
}

// Remove removes the mapping for the specified key from the map if present.
func (m *StringMap[V]) Remove(key string) {
	var pathBuf [64]stringPathStep[V]
	path := pathBuf[:0]
	node := m.root
	for i := 0; i < len(key); i++ {
		if node.children == nil {
			return
		}
		b := key[i]
		next, ok := node.children[b]
		if !ok {
			return
		}
		path = append(path, stringPathStep[V]{parent: node, b: b})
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
		child := step.parent.children[step.b]
		if child.hasValue || len(child.children) > 0 {
			break
		}
		delete(step.parent.children, step.b)
	}
}

// RemovePrefix removes all key-value pairs whose keys start with the given
// prefix.
func (m *StringMap[V]) RemovePrefix(prefix string) {
	if prefix == "" {
		m.Clear()
		return
	}
	var pathBuf [64]stringPathStep[V]
	path := pathBuf[:0]
	node := m.root
	for i := 0; i < len(prefix)-1; i++ {
		if node.children == nil {
			return
		}
		b := prefix[i]
		next, ok := node.children[b]
		if !ok {
			return
		}
		path = append(path, stringPathStep[V]{parent: node, b: b})
		node = next
	}
	if node.children == nil {
		return
	}
	lastByte := prefix[len(prefix)-1]
	target, ok := node.children[lastByte]
	if !ok {
		return
	}
	m.size -= countStringValues(target)
	delete(node.children, lastByte)
	for i := len(path) - 1; i >= 0; i-- {
		step := path[i]
		child := step.parent.children[step.b]
		if child.hasValue || len(child.children) > 0 {
			break
		}
		delete(step.parent.children, step.b)
	}
}

// Clear removes all key-value pairs from the map.
func (m *StringMap[V]) Clear() {
	m.root = &stringNode[V]{}
	m.size = 0
}

// Get returns the value associated with the specified key, and a boolean
// indicating whether it was found.
func (m *StringMap[V]) Get(key string) (V, bool) {
	node := m.getNode(key)
	if node != nil && node.hasValue {
		return node.value, true
	}
	var zero V
	return zero, false
}

// ContainsKey returns true if the map contains a mapping for the specified key.
func (m *StringMap[V]) ContainsKey(key string) bool {
	node := m.getNode(key)
	return node != nil && node.hasValue
}

// Size returns the number of key-value pairs in the map.
func (m *StringMap[V]) Size() int {
	return m.size
}

// Empty returns true if the map contains no key-value pairs.
func (m *StringMap[V]) Empty() bool {
	return m.size == 0
}

// HasPrefix returns true if at least one key in the map starts with the given
// prefix.
func (m *StringMap[V]) HasPrefix(prefix string) bool {
	if prefix == "" {
		return m.size > 0
	}
	return m.getNode(prefix) != nil
}

// LongestPrefixOf returns the longest key in the map that is a prefix of the
// given query.
func (m *StringMap[V]) LongestPrefixOf(query string) (string, V, bool) {
	node := m.root
	var longestKey string
	var longestVal V
	var found bool

	if node.hasValue {
		longestKey = ""
		longestVal = node.value
		found = true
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
			longestKey = query[:i+1]
			longestVal = node.value
			found = true
		}
	}
	return longestKey, longestVal, found
}

// ShortestPrefixOf returns the shortest key in the map that is a prefix of the
// given query.
func (m *StringMap[V]) ShortestPrefixOf(query string) (string, V, bool) {
	node := m.root
	if node.hasValue {
		return "", node.value, true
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
			return query[:i+1], node.value, true
		}
	}
	var zero V
	return "", zero, false
}

// All returns an iterator over all key-value pairs in the map in
// lexicographical key order.
func (m *StringMap[V]) All() iter.Seq2[string, V] {
	return func(yield func(string, V) bool) {
		if m.size == 0 {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		m.iterate(m.root, "", yield)
	}
}

// Keys returns an iterator over all keys in the map in lexicographical order.
func (m *StringMap[V]) Keys() iter.Seq[string] {
	return func(yield func(string) bool) {
		for k := range m.All() {
			if !yield(k) {
				return
			}
		}
	}
}

// Values returns an iterator over all values in the map in lexicographical key
// order.
func (m *StringMap[V]) Values() iter.Seq[V] {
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
func (m *StringMap[V]) EntriesWithPrefix(prefix string) iter.Seq2[string, V] {
	return func(yield func(string, V) bool) {
		node := m.getNode(prefix)
		if node == nil {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		m.iterate(node, prefix, yield)
	}
}

// KeysWithPrefix returns an iterator over all keys that start with the given
// prefix.
func (m *StringMap[V]) KeysWithPrefix(prefix string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for k := range m.EntriesWithPrefix(prefix) {
			if !yield(k) {
				return
			}
		}
	}
}

// ValuesWithPrefix returns an iterator over all values whose keys start with
// the given prefix.
func (m *StringMap[V]) ValuesWithPrefix(prefix string) iter.Seq[V] {
	return func(yield func(V) bool) {
		node := m.getNode(prefix)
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
func (m *StringMap[V]) PrefixesOf(query string) iter.Seq2[string, V] {
	return func(yield func(string, V) bool) {
		node := m.root
		if m.inBulk {
			m.selfIter = true
		}
		if node.hasValue {
			if !yield("", node.value) {
				return
			}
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
				if !yield(query[:i+1], node.value) {
					return
				}
			}
		}
	}
}

// String returns the string representation of the map.
func (m *StringMap[V]) String() string {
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
		sb.WriteString(k)
		sb.WriteByte(':')
		fmt.Fprint(&sb, v)
	}
	sb.WriteByte(']')
	return sb.String()
}

// Add inserts the specified element into the set.
func (s *StringSet) Add(item string) {
	s.m.Put(item, struct{}{})
}

// AddAll inserts all elements from the given sequence into the set.
func (s *StringSet) AddAll(sequence iter.Seq[string]) {
	prevBulk, prevSelf := s.m.inBulk, s.m.selfIter
	s.m.inBulk = true
	s.m.selfIter = false
	defer s.m.restoreBulk(prevBulk, prevSelf)

	var buf []string
	buffered := false
	for t := range sequence {
		if buffered || s.m.selfIter {
			buffered = true
			buf = append(buf, t)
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
func (s *StringSet) Remove() string {
	for k := range s.m.Keys() {
		s.m.Remove(k)
		return k
	}
	panic("trie: cannot remove from an empty set")
}

// RemoveElement removes the specified element from the set if present.
func (s *StringSet) RemoveElement(item string) {
	s.m.Remove(item)
}

// RemoveAll removes all elements of the specified collection from this set.
func (s *StringSet) RemoveAll(other collections.Collection[string]) {
	setRemoveAll(s, s, other)
}

// RetainAll retains only the elements in this set that are contained in the
// specified collection.
func (s *StringSet) RetainAll(other collections.Collection[string]) {
	if s.Empty() {
		return
	}
	if otherSet, ok := other.(*StringSet); ok && otherSet == s {
		return
	}
	newMap := newStringMap[struct{}]()
	for t := range other.All() {
		if s.Contains(t) {
			newMap.Put(t, struct{}{})
		}
	}
	s.m = newMap
}

// RemovePrefix removes all elements that start with the given prefix.
func (s *StringSet) RemovePrefix(prefix string) {
	s.m.RemovePrefix(prefix)
}

// Clear removes all elements from the set.
func (s *StringSet) Clear() {
	s.m.Clear()
}

// Contains returns true if this set contains the specified element.
func (s *StringSet) Contains(item string) bool {
	return s.m.ContainsKey(item)
}

// ContainsAll returns true if this set contains all elements of the specified
// collection.
func (s *StringSet) ContainsAll(other collections.Collection[string]) bool {
	return setContainsAll(s, s, other)
}

// Size returns the number of elements in the set.
func (s *StringSet) Size() int {
	return s.m.Size()
}

// Empty returns true if the set contains no elements.
func (s *StringSet) Empty() bool {
	return s.m.Empty()
}

// HasPrefix returns true if at least one element in the set starts with the
// given prefix.
func (s *StringSet) HasPrefix(prefix string) bool {
	return s.m.HasPrefix(prefix)
}

// LongestPrefixOf returns the longest element in the set that is a prefix of
// the given query.
func (s *StringSet) LongestPrefixOf(query string) (string, bool) {
	k, _, ok := s.m.LongestPrefixOf(query)
	return k, ok
}

// ShortestPrefixOf returns the shortest element in the set that is a prefix of
// the given query.
func (s *StringSet) ShortestPrefixOf(query string) (string, bool) {
	k, _, ok := s.m.ShortestPrefixOf(query)
	return k, ok
}

// All returns an iterator over all elements in the set in lexicographical
// order.
func (s *StringSet) All() iter.Seq[string] {
	return s.m.Keys()
}

// ElementsWithPrefix returns an iterator over all elements that start with the
// given prefix.
func (s *StringSet) ElementsWithPrefix(prefix string) iter.Seq[string] {
	return s.m.KeysWithPrefix(prefix)
}

// PrefixesOf returns an iterator over all elements in the set that are a
// prefix of the given query.
func (s *StringSet) PrefixesOf(query string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for k := range s.m.PrefixesOf(query) {
			if !yield(k) {
				return
			}
		}
	}
}

// String returns the string representation of the set.
func (s *StringSet) String() string {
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
		sb.WriteString(item)
	}
	sb.WriteByte(']')
	return sb.String()
}

func (m *StringMap[V]) restoreBulk(prevBulk, prevSelf bool) {
	m.inBulk = prevBulk
	m.selfIter = prevSelf
}

func (m *StringMap[V]) getNode(prefix string) *stringNode[V] {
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

func countStringValues[V any](start *stringNode[V]) int {
	var stackBuf [64]*stringNode[V]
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

func (m *StringMap[V]) iterate(start *stringNode[V], prefix string, yield func(string, V) bool) {
	var stackBuf [64]stringIterFrame[V]
	stack := append(stackBuf[:0], stringIterFrame[V]{node: start, depth: len(prefix)})
	var bufArr [64]byte
	var buf []byte
	if len(prefix) <= len(bufArr) {
		buf = append(bufArr[:0], prefix...)
	} else {
		buf = []byte(prefix)
	}
	var keys [256]byte

	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if f.depth > len(prefix) {
			buf = append(buf[:f.depth-1], f.b)
		}
		node := f.node
		if node.hasValue {
			if !yield(string(buf), node.value) {
				return
			}
		}
		n := len(node.children)
		if n == 1 {
			for b, next := range node.children {
				stack = append(stack, stringIterFrame[V]{node: next, b: b, depth: f.depth + 1})
			}
		} else if n > 1 {
			i := 0
			for b := range node.children {
				keys[i] = b
				i++
			}
			slices.Sort(keys[:n])
			for j := n - 1; j >= 0; j-- {
				b := keys[j]
				stack = append(stack, stringIterFrame[V]{node: node.children[b], b: b, depth: f.depth + 1})
			}
		}
	}
}

func (m *StringMap[V]) iterateValues(start *stringNode[V], yield func(V) bool) {
	var stackBuf [64]*stringNode[V]
	stack := append(stackBuf[:0], start)
	var keys [256]byte

	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if node.hasValue {
			if !yield(node.value) {
				return
			}
		}
		n := len(node.children)
		if n == 1 {
			for _, next := range node.children {
				stack = append(stack, next)
			}
		} else if n > 1 {
			i := 0
			for b := range node.children {
				keys[i] = b
				i++
			}
			slices.Sort(keys[:n])
			for j := n - 1; j >= 0; j-- {
				stack = append(stack, node.children[keys[j]])
			}
		}
	}
}
