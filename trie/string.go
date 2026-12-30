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

type stringEdge[V any] struct {
	b     byte
	child *stringNode[V]
}

type stringNode[V any] struct {
	prefix   string
	children []stringEdge[V] // strictly sorted ascending by b
	value    V
	hasValue bool
}

// StringMap is a compressed radix-tree map for string keys. Do not use a
// zero-value StringMap directly; construct one with NewMap.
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

type stringIterFrame[V any] struct {
	node  *stringNode[V]
	depth int
}

type stringValFrame[V any] struct {
	node *stringNode[V]
	idx  int
}

// StringSet is a compressed radix-tree set for string elements. Do not use a
// zero-value StringSet directly; construct one with NewSet.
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
	rem := key
	for len(rem) > 0 {
		idx, ok := findStringChild(node.children, rem[0])
		if !ok {
			leaf := &stringNode[V]{prefix: rem, value: value, hasValue: true}
			node.children = slices.Insert(node.children, idx, stringEdge[V]{b: rem[0], child: leaf})
			m.size++
			return
		}
		child := node.children[idx].child
		cpl := commonStringPrefix(child.prefix, rem)
		if cpl == len(child.prefix) {
			node = child
			rem = rem[cpl:]
			continue
		}
		// Partial edge match: split child at cpl.
		split := &stringNode[V]{prefix: child.prefix[:cpl]}
		child.prefix = child.prefix[cpl:]
		e1 := stringEdge[V]{b: child.prefix[0], child: child}
		if cpl == len(rem) {
			split.hasValue = true
			split.value = value
			split.children = []stringEdge[V]{e1}
		} else {
			leaf := &stringNode[V]{prefix: rem[cpl:], value: value, hasValue: true}
			e2 := stringEdge[V]{b: leaf.prefix[0], child: leaf}
			if e1.b < e2.b {
				split.children = []stringEdge[V]{e1, e2}
			} else {
				split.children = []stringEdge[V]{e2, e1}
			}
		}
		node.children[idx].child = split
		m.size++
		return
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
	var parent, grandparent *stringNode[V]
	pIdx, gpIdx := -1, -1
	node := m.root
	rem := key
	for len(rem) > 0 {
		idx, ok := findStringChild(node.children, rem[0])
		if !ok {
			return
		}
		child := node.children[idx].child
		if len(rem) < len(child.prefix) || rem[:len(child.prefix)] != child.prefix {
			return
		}
		grandparent, gpIdx = parent, pIdx
		parent, pIdx = node, idx
		node = child
		rem = rem[len(child.prefix):]
	}
	if !node.hasValue {
		return
	}
	node.hasValue = false
	var zero V
	node.value = zero
	m.size--

	if node == m.root {
		return
	}
	if len(node.children) == 1 {
		only := node.children[0].child
		only.prefix = node.prefix + only.prefix
		parent.children[pIdx].child = only
		return
	}
	if len(node.children) == 0 {
		parent.children = slices.Delete(parent.children, pIdx, pIdx+1)
		if parent != m.root && !parent.hasValue && len(parent.children) == 1 {
			only := parent.children[0].child
			only.prefix = parent.prefix + only.prefix
			grandparent.children[gpIdx].child = only
		}
	}
}

// RemovePrefix removes all key-value pairs whose keys start with the given
// prefix.
func (m *StringMap[V]) RemovePrefix(prefix string) {
	if prefix == "" {
		m.Clear()
		return
	}
	var parent *stringNode[V]
	pIdx := -1
	node := m.root
	rem := prefix
	for {
		idx, ok := findStringChild(node.children, rem[0])
		if !ok {
			return
		}
		child := node.children[idx].child
		if len(rem) <= len(child.prefix) {
			if child.prefix[:len(rem)] != rem {
				return
			}
			m.size -= countStringValues(child)
			node.children = slices.Delete(node.children, idx, idx+1)
			if node != m.root && !node.hasValue && len(node.children) == 1 {
				only := node.children[0].child
				only.prefix = node.prefix + only.prefix
				parent.children[pIdx].child = only
			}
			return
		}
		if rem[:len(child.prefix)] != child.prefix {
			return
		}
		parent, pIdx = node, idx
		node = child
		rem = rem[len(child.prefix):]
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
	node := m.findExact(key)
	if node != nil && node.hasValue {
		return node.value, true
	}
	var zero V
	return zero, false
}

// ContainsKey returns true if the map contains a mapping for the specified key.
func (m *StringMap[V]) ContainsKey(key string) bool {
	node := m.findExact(key)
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
	node, _ := m.findPrefix(prefix)
	return node != nil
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

	pos := 0
	for pos < len(query) {
		idx, ok := findStringChild(node.children, query[pos])
		if !ok {
			break
		}
		child := node.children[idx].child
		if len(query)-pos < len(child.prefix) || query[pos:pos+len(child.prefix)] != child.prefix {
			break
		}
		pos += len(child.prefix)
		node = child
		if node.hasValue {
			longestKey = query[:pos]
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
	pos := 0
	for pos < len(query) {
		idx, ok := findStringChild(node.children, query[pos])
		if !ok {
			break
		}
		child := node.children[idx].child
		if len(query)-pos < len(child.prefix) || query[pos:pos+len(child.prefix)] != child.prefix {
			break
		}
		pos += len(child.prefix)
		node = child
		if node.hasValue {
			return query[:pos], node.value, true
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
		m.iterate(m.root, "", "", yield)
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
		node, extra := m.findPrefix(prefix)
		if node == nil {
			return
		}
		if m.inBulk {
			m.selfIter = true
		}
		m.iterate(node, prefix, extra, yield)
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
		node, _ := m.findPrefix(prefix)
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
		pos := 0
		for pos < len(query) {
			idx, ok := findStringChild(node.children, query[pos])
			if !ok {
				break
			}
			child := node.children[idx].child
			if len(query)-pos < len(child.prefix) || query[pos:pos+len(child.prefix)] != child.prefix {
				break
			}
			pos += len(child.prefix)
			node = child
			if node.hasValue {
				if !yield(query[:pos], node.value) {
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

func (m *StringMap[V]) findExact(key string) *stringNode[V] {
	node := m.root
	rem := key
	for len(rem) > 0 {
		idx, ok := findStringChild(node.children, rem[0])
		if !ok {
			return nil
		}
		child := node.children[idx].child
		if len(rem) < len(child.prefix) || rem[:len(child.prefix)] != child.prefix {
			return nil
		}
		node = child
		rem = rem[len(child.prefix):]
	}
	return node
}

func (m *StringMap[V]) findPrefix(prefix string) (*stringNode[V], string) {
	node := m.root
	rem := prefix
	for len(rem) > 0 {
		idx, ok := findStringChild(node.children, rem[0])
		if !ok {
			return nil, ""
		}
		child := node.children[idx].child
		if len(rem) <= len(child.prefix) {
			if child.prefix[:len(rem)] != rem {
				return nil, ""
			}
			return child, child.prefix[len(rem):]
		}
		if rem[:len(child.prefix)] != child.prefix {
			return nil, ""
		}
		node = child
		rem = rem[len(child.prefix):]
	}
	return node, ""
}

func findStringChild[V any](edges []stringEdge[V], b byte) (int, bool) {
	lo, hi := 0, len(edges)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if edges[mid].b < b {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(edges) && edges[lo].b == b {
		return lo, true
	}
	return lo, false
}

func commonStringPrefix(a, b string) int {
	limit := min(len(a), len(b))
	i := 0
	for i < limit && a[i] == b[i] {
		i++
	}
	return i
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
		for _, e := range node.children {
			stack = append(stack, e.child)
		}
	}
	return count
}

func (m *StringMap[V]) iterate(start *stringNode[V], prefix, extra string, yield func(string, V) bool) {
	baseLen := len(prefix) + len(extra)
	var stackBuf [64]stringIterFrame[V]
	stack := append(stackBuf[:0], stringIterFrame[V]{node: start, depth: baseLen})
	var bufArr [64]byte
	var buf []byte
	if baseLen <= len(bufArr) {
		buf = append(bufArr[:0], prefix...)
		buf = append(buf, extra...)
	} else {
		buf = make([]byte, 0, baseLen+16)
		buf = append(buf, prefix...)
		buf = append(buf, extra...)
	}

	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		node := f.node
		if f.depth > baseLen {
			buf = append(buf[:f.depth-len(node.prefix)], node.prefix...)
		}
		if node.hasValue {
			if !yield(string(buf), node.value) {
				return
			}
		}
		for j := len(node.children) - 1; j >= 0; j-- {
			child := node.children[j].child
			stack = append(stack, stringIterFrame[V]{node: child, depth: f.depth + len(child.prefix)})
		}
	}
}

func (m *StringMap[V]) iterateValues(start *stringNode[V], yield func(V) bool) {
	if start.hasValue && !yield(start.value) {
		return
	}
	var stackBuf [64]stringValFrame[V]
	stack := append(stackBuf[:0], stringValFrame[V]{node: start})

	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.idx >= len(top.node.children) {
			stack = stack[:len(stack)-1]
			continue
		}
		child := top.node.children[top.idx].child
		top.idx++
		if child.hasValue && !yield(child.value) {
			return
		}
		if len(child.children) > 0 {
			stack = append(stack, stringValFrame[V]{node: child})
		}
	}
}
