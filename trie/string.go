package trie

import (
	"fmt"
	"iter"
	"slices"
	"strings"
)

var (
	_ fmt.Stringer = (*StringMap[int])(nil)
	_ fmt.Stringer = (*StringSet)(nil)
)

type stringNode[V any] struct {
	prefix   string
	edgeByte []byte
	children []*stringNode[V] // strictly sorted ascending by edgeByte
	value    V
	hasValue bool
}

// StringMap is a compressed radix-tree map for string keys. The zero value of
// StringMap is an empty map ready to use.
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

// StringSet is a compressed radix-tree set for string elements. The zero value
// of StringSet is an empty set ready to use.
type StringSet struct {
	m StringMap[struct{}]
}

func newStringMap[V any]() *StringMap[V] {
	return &StringMap[V]{}
}

func newStringSet() *StringSet {
	return &StringSet{}
}

func (m *StringMap[V]) ensureRoot() {
	if m.root == nil {
		m.root = &stringNode[V]{}
	}
}

// Set associates value with key in the map.
func (m *StringMap[V]) Set(key string, value V) {
	m.ensureRoot()
	node := m.root
	rem := key
	for len(rem) > 0 {
		idx, ok := findStringChild(node.edgeByte, rem[0])
		if !ok {
			leaf := &stringNode[V]{prefix: rem, value: value, hasValue: true}
			node.edgeByte = slices.Insert(node.edgeByte, idx, rem[0])
			node.children = slices.Insert(node.children, idx, leaf)
			m.size++
			return
		}
		child := node.children[idx]
		cpl := commonStringPrefix(child.prefix, rem)
		if cpl == len(child.prefix) {
			node = child
			rem = rem[cpl:]
			continue
		}
		// Partial edge match: split child at cpl. Clone substrings so
		// deleting the original long key releases its backing array.
		split := &stringNode[V]{prefix: strings.Clone(child.prefix[:cpl])}
		child.prefix = strings.Clone(child.prefix[cpl:])
		b1 := child.prefix[0]
		if cpl == len(rem) {
			split.hasValue = true
			split.value = value
			split.edgeByte = []byte{b1}
			split.children = []*stringNode[V]{child}
		} else {
			leaf := &stringNode[V]{prefix: rem[cpl:], value: value, hasValue: true}
			b2 := leaf.prefix[0]
			if b1 < b2 {
				split.edgeByte = []byte{b1, b2}
				split.children = []*stringNode[V]{child, leaf}
			} else {
				split.edgeByte = []byte{b2, b1}
				split.children = []*stringNode[V]{leaf, child}
			}
		}
		node.children[idx] = split
		m.size++
		return
	}
	if !node.hasValue {
		m.size++
		node.hasValue = true
	}
	node.value = value
}

// SetAll copies all key-value pairs from seq into the map, overwriting values
// for existing keys.
func (m *StringMap[V]) SetAll(seq iter.Seq2[string, V]) {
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
		m.Set(k, v)
	}
	for _, entry := range buf {
		m.Set(entry.key, entry.val)
	}
}

// Delete removes the mapping for key if present.
func (m *StringMap[V]) Delete(key string) {
	if m.root == nil {
		return
	}
	var parent, grandparent *stringNode[V]
	pIdx, gpIdx := -1, -1
	node := m.root
	rem := key
	for len(rem) > 0 {
		idx, ok := findStringChild(node.edgeByte, rem[0])
		if !ok {
			return
		}
		child := node.children[idx]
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
		only := node.children[0]
		only.prefix = node.prefix + only.prefix
		parent.children[pIdx] = only
		return
	}
	if len(node.children) == 0 {
		parent.edgeByte = slices.Delete(parent.edgeByte, pIdx, pIdx+1)
		parent.children = slices.Delete(parent.children, pIdx, pIdx+1)
		if parent != m.root && !parent.hasValue && len(parent.children) == 1 {
			only := parent.children[0]
			only.prefix = parent.prefix + only.prefix
			grandparent.children[gpIdx] = only
		}
	}
}

// DeletePrefix removes all entries whose keys start with prefix.
func (m *StringMap[V]) DeletePrefix(prefix string) {
	if m.root == nil {
		return
	}
	if prefix == "" {
		m.Clear()
		return
	}
	var parent *stringNode[V]
	pIdx := -1
	node := m.root
	rem := prefix
	for {
		idx, ok := findStringChild(node.edgeByte, rem[0])
		if !ok {
			return
		}
		child := node.children[idx]
		if len(rem) <= len(child.prefix) {
			if child.prefix[:len(rem)] != rem {
				return
			}
			m.size -= countStringValues(child)
			node.edgeByte = slices.Delete(node.edgeByte, idx, idx+1)
			node.children = slices.Delete(node.children, idx, idx+1)
			if node != m.root && !node.hasValue && len(node.children) == 1 {
				only := node.children[0]
				only.prefix = node.prefix + only.prefix
				parent.children[pIdx] = only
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
	m.root = nil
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

// GetBytes returns the value associated with key without allocating.
func (m *StringMap[V]) GetBytes(key []byte) (V, bool) {
	node := m.findExactBytes(key)
	if node != nil && node.hasValue {
		return node.value, true
	}
	var zero V
	return zero, false
}

// Has reports whether the map contains key.
func (m *StringMap[V]) Has(key string) bool {
	node := m.findExact(key)
	return node != nil && node.hasValue
}

// HasBytes reports whether the map contains key without allocating.
func (m *StringMap[V]) HasBytes(key []byte) bool {
	node := m.findExactBytes(key)
	return node != nil && node.hasValue
}

// Len returns the number of key-value pairs in the map.
func (m *StringMap[V]) Len() int {
	return m.size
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

// HasPrefixBytes returns true if at least one key in the map starts with
// prefix without allocating.
func (m *StringMap[V]) HasPrefixBytes(prefix []byte) bool {
	if len(prefix) == 0 {
		return m.size > 0
	}
	return m.findPrefixBytes(prefix) != nil
}

// LongestPrefixOf returns the longest key in the map that is a prefix of the
// given query.
func (m *StringMap[V]) LongestPrefixOf(query string) (string, V, bool) {
	node := m.root
	var longestKey string
	var longestVal V
	var found bool
	if node == nil {
		return longestKey, longestVal, false
	}

	if node.hasValue {
		longestKey = ""
		longestVal = node.value
		found = true
	}

	pos := 0
	for pos < len(query) {
		idx, ok := findStringChild(node.edgeByte, query[pos])
		if !ok {
			break
		}
		child := node.children[idx]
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

// LongestPrefixOfBytes returns the longest key in the map that is a prefix of
// query without allocating. The returned slice aliases query.
func (m *StringMap[V]) LongestPrefixOfBytes(query []byte) ([]byte, V, bool) {
	node := m.root
	var longestVal V
	if node == nil {
		return nil, longestVal, false
	}
	longestLen := -1
	if node.hasValue {
		longestLen = 0
		longestVal = node.value
	}
	pos := 0
	for pos < len(query) {
		idx, ok := findStringChild(node.edgeByte, query[pos])
		if !ok {
			break
		}
		child := node.children[idx]
		if len(query)-pos < len(child.prefix) || string(query[pos:pos+len(child.prefix)]) != child.prefix {
			break
		}
		pos += len(child.prefix)
		node = child
		if node.hasValue {
			longestLen = pos
			longestVal = node.value
		}
	}
	if longestLen < 0 {
		return nil, longestVal, false
	}
	return query[:longestLen], longestVal, true
}

// ShortestPrefixOf returns the shortest key in the map that is a prefix of the
// given query.
func (m *StringMap[V]) ShortestPrefixOf(query string) (string, V, bool) {
	node := m.root
	if node == nil {
		var zero V
		return "", zero, false
	}
	if node.hasValue {
		return "", node.value, true
	}
	pos := 0
	for pos < len(query) {
		idx, ok := findStringChild(node.edgeByte, query[pos])
		if !ok {
			break
		}
		child := node.children[idx]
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

// ShortestPrefixOfBytes returns the shortest key in the map that is a prefix
// of query without allocating. The returned slice aliases query.
func (m *StringMap[V]) ShortestPrefixOfBytes(query []byte) ([]byte, V, bool) {
	node := m.root
	if node == nil {
		var zero V
		return nil, zero, false
	}
	if node.hasValue {
		return query[:0], node.value, true
	}
	pos := 0
	for pos < len(query) {
		idx, ok := findStringChild(node.edgeByte, query[pos])
		if !ok {
			break
		}
		child := node.children[idx]
		if len(query)-pos < len(child.prefix) || string(query[pos:pos+len(child.prefix)]) != child.prefix {
			break
		}
		pos += len(child.prefix)
		node = child
		if node.hasValue {
			return query[:pos], node.value, true
		}
	}
	var zero V
	return nil, zero, false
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
		if node == nil {
			return
		}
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
			idx, ok := findStringChild(node.edgeByte, query[pos])
			if !ok {
				break
			}
			child := node.children[idx]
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

// Add inserts item into the set.
func (s *StringSet) Add(item string) {
	s.m.Set(item, struct{}{})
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

// Delete removes item from the set if present.
func (s *StringSet) Delete(item string) {
	s.m.Delete(item)
}

// DeleteAll removes every element yielded by sequence from this set.
func (s *StringSet) DeleteAll(sequence iter.Seq[string]) {
	if s.Len() == 0 {
		return
	}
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
		s.Delete(t)
	}
	for _, t := range buf {
		s.Delete(t)
	}
}

// DeleteFunc removes every element for which del returns true. It panics if
// del is nil.
func (s *StringSet) DeleteFunc(del func(string) bool) {
	if del == nil {
		panic("trie: predicate cannot be nil")
	}
	if s.Len() == 0 {
		return
	}
	var drop []string
	for t := range s.All() {
		if del(t) {
			drop = append(drop, t)
		}
	}
	for _, t := range drop {
		s.Delete(t)
	}
}

// RetainFunc retains only elements for which keep returns true. It panics if
// keep is nil.
func (s *StringSet) RetainFunc(keep func(string) bool) {
	if keep == nil {
		panic("trie: predicate cannot be nil")
	}
	if s.Len() == 0 {
		return
	}
	var drop []string
	for t := range s.All() {
		if !keep(t) {
			drop = append(drop, t)
		}
	}
	for _, t := range drop {
		s.Delete(t)
	}
}

// Union adds every element present in other to s. A nil other set is treated
// as empty.
func (s *StringSet) Union(other *StringSet) {
	if other == nil || other == s || other.Len() == 0 {
		return
	}
	for t := range other.All() {
		s.Add(t)
	}
}

// Intersect retains only elements in s that are also present in other. A nil
// other set clears s.
func (s *StringSet) Intersect(other *StringSet) {
	if s.Len() == 0 || other == s {
		return
	}
	if other == nil || other.Len() == 0 {
		s.Clear()
		return
	}
	if s.Len() <= other.Len() {
		var drop []string
		for t := range s.All() {
			if !other.Has(t) {
				drop = append(drop, t)
			}
		}
		for _, t := range drop {
			s.Delete(t)
		}
		return
	}
	newMap := newStringMap[struct{}]()
	for t := range other.All() {
		if s.Has(t) {
			newMap.Set(t, struct{}{})
		}
	}
	s.m = *newMap
}

// Difference removes every element present in other from s. A nil other set is
// treated as empty.
func (s *StringSet) Difference(other *StringSet) {
	if s.Len() == 0 || other == nil || other.Len() == 0 {
		return
	}
	if other == s {
		s.Clear()
		return
	}
	if s.Len() < other.Len() {
		var drop []string
		for t := range s.All() {
			if other.Has(t) {
				drop = append(drop, t)
			}
		}
		for _, t := range drop {
			s.Delete(t)
		}
		return
	}
	for t := range other.All() {
		s.Delete(t)
	}
}

// Equal reports whether s and other contain the exact same elements. A nil
// other set is treated as empty.
func (s *StringSet) Equal(other *StringSet) bool {
	if s == other {
		return true
	}
	if other == nil {
		return s.Len() == 0
	}
	if s.Len() != other.Len() {
		return false
	}
	return s.HasAll(other.All())
}

// DeletePrefix removes all elements starting with prefix.
func (s *StringSet) DeletePrefix(prefix string) {
	s.m.DeletePrefix(prefix)
}

// Clear removes all elements from the set.
func (s *StringSet) Clear() {
	s.m.Clear()
}

// Has reports whether item is in the set.
func (s *StringSet) Has(item string) bool {
	return s.m.Has(item)
}

// HasBytes reports whether item is in the set without allocating.
func (s *StringSet) HasBytes(item []byte) bool {
	return s.m.HasBytes(item)
}

// HasAll reports whether this set contains every element yielded by sequence.
func (s *StringSet) HasAll(sequence iter.Seq[string]) bool {
	for item := range sequence {
		if !s.Has(item) {
			return false
		}
	}
	return true
}

// Len returns the number of elements in the set.
func (s *StringSet) Len() int {
	return s.m.Len()
}

// HasPrefix returns true if at least one element in the set starts with the
// given prefix.
func (s *StringSet) HasPrefix(prefix string) bool {
	return s.m.HasPrefix(prefix)
}

// HasPrefixBytes returns true if at least one element in the set starts with
// prefix without allocating.
func (s *StringSet) HasPrefixBytes(prefix []byte) bool {
	return s.m.HasPrefixBytes(prefix)
}

// LongestPrefixOf returns the longest element in the set that is a prefix of
// the given query.
func (s *StringSet) LongestPrefixOf(query string) (string, bool) {
	k, _, ok := s.m.LongestPrefixOf(query)
	return k, ok
}

// LongestPrefixOfBytes returns the longest element in the set that is a prefix
// of query without allocating. The returned slice aliases query.
func (s *StringSet) LongestPrefixOfBytes(query []byte) ([]byte, bool) {
	k, _, ok := s.m.LongestPrefixOfBytes(query)
	return k, ok
}

// ShortestPrefixOf returns the shortest element in the set that is a prefix of
// the given query.
func (s *StringSet) ShortestPrefixOf(query string) (string, bool) {
	k, _, ok := s.m.ShortestPrefixOf(query)
	return k, ok
}

// ShortestPrefixOfBytes returns the shortest element in the set that is a
// prefix of query without allocating. The returned slice aliases query.
func (s *StringSet) ShortestPrefixOfBytes(query []byte) ([]byte, bool) {
	k, _, ok := s.m.ShortestPrefixOfBytes(query)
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
	if s.Len() == 0 {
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
	if node == nil {
		return nil
	}
	rem := key
	for len(rem) > 0 {
		idx, ok := findStringChild(node.edgeByte, rem[0])
		if !ok {
			return nil
		}
		child := node.children[idx]
		if len(rem) < len(child.prefix) || rem[:len(child.prefix)] != child.prefix {
			return nil
		}
		node = child
		rem = rem[len(child.prefix):]
	}
	return node
}

func (m *StringMap[V]) findExactBytes(key []byte) *stringNode[V] {
	node := m.root
	if node == nil {
		return nil
	}
	rem := key
	for len(rem) > 0 {
		idx, ok := findStringChild(node.edgeByte, rem[0])
		if !ok {
			return nil
		}
		child := node.children[idx]
		if len(rem) < len(child.prefix) || string(rem[:len(child.prefix)]) != child.prefix {
			return nil
		}
		node = child
		rem = rem[len(child.prefix):]
	}
	return node
}

func (m *StringMap[V]) findPrefix(prefix string) (*stringNode[V], string) {
	node := m.root
	if node == nil {
		return nil, ""
	}
	rem := prefix
	for len(rem) > 0 {
		idx, ok := findStringChild(node.edgeByte, rem[0])
		if !ok {
			return nil, ""
		}
		child := node.children[idx]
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

func (m *StringMap[V]) findPrefixBytes(prefix []byte) *stringNode[V] {
	node := m.root
	if node == nil {
		return nil
	}
	rem := prefix
	for len(rem) > 0 {
		idx, ok := findStringChild(node.edgeByte, rem[0])
		if !ok {
			return nil
		}
		child := node.children[idx]
		if len(rem) <= len(child.prefix) {
			if child.prefix[:len(rem)] != string(rem) {
				return nil
			}
			return child
		}
		if string(rem[:len(child.prefix)]) != child.prefix {
			return nil
		}
		node = child
		rem = rem[len(child.prefix):]
	}
	return node
}

func findStringChild(edges []byte, b byte) (int, bool) {
	lo, hi := 0, len(edges)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if edges[mid] < b {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(edges) && edges[lo] == b {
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
		stack = append(stack, node.children...)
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
			child := node.children[j]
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
		child := top.node.children[top.idx]
		top.idx++
		if child.hasValue && !yield(child.value) {
			return
		}
		if len(child.children) > 0 {
			stack = append(stack, stringValFrame[V]{node: child})
		}
	}
}
