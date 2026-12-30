// Package hashmap provides a generic hash map wrapping Go's built-in map.
//
// [HashMap] implements [collections.MutableMap] and [fmt.Stringer]. Choose
// hashmap for average O(1) lookups and updates when iteration order does not
// matter. For insertion or least recently used ordering, use package
// linkedhashmap; for sorted keys and range queries, use package treemap.
//
// # Complexity
//
//   - Get, Put, Remove, ContainsKey: average O(1)
//   - PutAll: average O(k) for k input entries
//   - Size, Empty, Clear: O(1)
//   - All, Keys, Values: O(n) in unspecified Go map iteration order
//
// # Construction and behavior
//
// Construct an empty map with [New] and optional [WithCapacity], or wrap an
// existing built-in map in place with [Wrap] (mutations alias the provided map
// until [HashMap.Clear] is called; passing nil allocates a fresh map).
// [HashMap.Get] returns (zero, false) for absent keys, and [HashMap.Remove]
// acts as a silent no-op when a key is absent.
//
// [New] panics if capacity is negative. Do not write to a zero-value [HashMap].
//
// # Concurrency
//
// [HashMap] is not safe for concurrent use without external synchronization.
package hashmap

import (
	"fmt"
	"iter"
	"strings"

	"github.com/lock14/collections"
)

var (
	_ collections.MutableMap[int, int] = (*HashMap[int, int])(nil)
	_ fmt.Stringer                     = (*HashMap[int, int])(nil)
)

// config holds configuration values for a HashMap.
type config struct {
	capacity int
}

// Option configures a HashMap.
type Option func(*config)

// WithCapacity configures the initial capacity hint of the HashMap. New panics
// if capacity is negative.
func WithCapacity(capacity int) Option {
	return func(c *config) {
		c.capacity = capacity
	}
}

// HashMap wraps Go's built-in map to implement collections.MutableMap. Do not
// write to a zero-value HashMap; construct one with New or Wrap.
type HashMap[K comparable, V any] struct {
	m        map[K]V
	inBulk   bool
	selfIter bool
}

type kvPair[K, V any] struct {
	key K
	val V
}

// New creates an empty HashMap configured with the given options. It panics if
// configured with a negative capacity.
func New[K comparable, V any](opts ...Option) *HashMap[K, V] {
	cfg := &config{}
	for _, opt := range opts {
		if opt == nil {
			panic("hashmap: option cannot be nil")
		}
		opt(cfg)
	}
	if cfg.capacity < 0 {
		panic("hashmap: capacity cannot be negative")
	}
	return &HashMap[K, V]{
		m: make(map[K]V, cfg.capacity),
	}
}

// Wrap wraps an existing built-in map without copying its entries. Mutations
// through the returned HashMap directly modify raw (and vice versa) until
// Clear is called, which allocates a fresh backing map. If raw is nil, a new
// empty map is allocated so that subsequent writes do not panic.
func Wrap[K comparable, V any](raw map[K]V) *HashMap[K, V] {
	if raw == nil {
		raw = make(map[K]V)
	}
	return &HashMap[K, V]{
		m: raw,
	}
}

// Put associates the specified value with the specified key in the map.
func (m *HashMap[K, V]) Put(key K, value V) {
	m.m[key] = value
}

// PutAll copies all key-value pairs from seq into the map, overwriting values
// for existing keys.
func (m *HashMap[K, V]) PutAll(seq iter.Seq2[K, V]) {
	prevBulk, prevSelf := m.inBulk, m.selfIter
	m.inBulk = true
	m.selfIter = false
	defer m.restoreBulk(prevBulk, prevSelf)

	var buf []kvPair[K, V]
	buffered := false
	for k, v := range seq {
		if buffered || m.selfIter {
			buffered = true
			buf = append(buf, kvPair[K, V]{key: k, val: v})
			continue
		}
		m.m[k] = v
	}
	for _, entry := range buf {
		m.m[entry.key] = entry.val
	}
}

// Remove removes the mapping for the specified key from the map if present.
func (m *HashMap[K, V]) Remove(key K) {
	delete(m.m, key)
}

// Clear removes all key-value pairs from the map.
func (m *HashMap[K, V]) Clear() {
	m.m = make(map[K]V)
}

// Get returns the value associated with the specified key and a boolean
// indicating whether it was found.
func (m *HashMap[K, V]) Get(key K) (V, bool) {
	v, ok := m.m[key]
	return v, ok
}

// ContainsKey returns true if the map contains a mapping for the specified key.
func (m *HashMap[K, V]) ContainsKey(key K) bool {
	_, ok := m.m[key]
	return ok
}

// Size returns the number of key-value pairs in the map.
func (m *HashMap[K, V]) Size() int {
	return len(m.m)
}

// Empty returns true if the map contains no key-value pairs.
func (m *HashMap[K, V]) Empty() bool {
	return len(m.m) == 0
}

// All returns an iterator over all key-value pairs in the map.
func (m *HashMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if m.inBulk {
			m.selfIter = true
		}
		for k, v := range m.m {
			if !yield(k, v) {
				return
			}
		}
	}
}

// Keys returns an iterator over all keys in the map.
func (m *HashMap[K, V]) Keys() iter.Seq[K] {
	return func(yield func(K) bool) {
		if m.inBulk {
			m.selfIter = true
		}
		for k := range m.m {
			if !yield(k) {
				return
			}
		}
	}
}

// Values returns an iterator over all values in the map.
func (m *HashMap[K, V]) Values() iter.Seq[V] {
	return func(yield func(V) bool) {
		if m.inBulk {
			m.selfIter = true
		}
		for _, v := range m.m {
			if !yield(v) {
				return
			}
		}
	}
}

// String returns a string representation of the map matching Go's built-in map
// format.
func (m *HashMap[K, V]) String() string {
	if len(m.m) == 0 {
		return "map[]"
	}
	var sb strings.Builder
	sb.WriteString("map[")
	first := true
	for k, v := range m.m {
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		_, _ = fmt.Fprintf(&sb, "%v:%v", k, v)
	}
	sb.WriteByte(']')
	return sb.String()
}

func (m *HashMap[K, V]) restoreBulk(prevBulk, prevSelf bool) {
	m.inBulk = prevBulk
	m.selfIter = prevSelf
}
