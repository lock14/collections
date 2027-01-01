// Package bimap provides a generic bidirectional 1-to-1 hash map.
//
// [BiMap] maintains unique keys and unique values in lockstep, implementing
// [fmt.Stringer]. Choose bimap when callers need O(1) lookup or deletion by
// either key or value (for example string interning, symbol tables, or
// ID-to-name registries).
//
// # Complexity
//
//   - Set, Delete, DeleteValue, Get, GetKey, Has, HasValue, Len, Clear: O(1)
//   - SetAll: O(k) average for k input pairs
//   - All, Keys, Values, Clone: O(n)
//
// # Construction and behavior
//
// Construct a map with [New] and optional non-generic [Option] values such as
// [WithCapacity]. The zero value is fully usable without initialization.
//
// [BiMap.Set] enforces the 1-to-1 bijection atomically: if either key or value
// already belongs to an existing pair, the displaced opposite entry is removed
// before inserting the new association. It panics if key or value is NaN.
// [BiMap.Get] and [BiMap.GetKey] return (zero, false) when absent.
// [BiMap.Delete] and [BiMap.DeleteValue] are silent no-ops when absent.
//
// # Concurrency
//
// [BiMap] is not safe for concurrent use without external synchronization.
package bimap

import (
	"fmt"
	"iter"
	"maps"
	"strings"
)

var _ fmt.Stringer = (*BiMap[int, string])(nil)

// config holds configuration for a BiMap.
type config struct {
	capacity int
}

// Option configures a BiMap.
type Option func(*config)

// WithCapacity configures the initial preallocated capacity of the BiMap.
// Passing a negative capacity causes [New] to panic.
func WithCapacity(capacity int) Option {
	return func(cfg *config) {
		cfg.capacity = capacity
	}
}

type pair[K, V comparable] struct {
	k K
	v V
}

// BiMap is a bidirectional 1-to-1 map between unique comparable keys and
// unique comparable values. Its zero value is ready to use.
type BiMap[K, V comparable] struct {
	fwd      map[K]V
	inv      map[V]K
	inBulk   bool
	selfIter bool
}

// New creates a new BiMap configured by opts. It panics if capacity is
// negative or an option is nil.
func New[K, V comparable](opts ...Option) *BiMap[K, V] {
	cfg := &config{}
	for _, opt := range opts {
		if opt == nil {
			panic("bimap: option cannot be nil")
		}
		opt(cfg)
	}
	if cfg.capacity < 0 {
		panic("bimap: capacity cannot be negative")
	}
	return &BiMap[K, V]{
		fwd: make(map[K]V, cfg.capacity),
		inv: make(map[V]K, cfg.capacity),
	}
}

func isNaN[T comparable](v T) bool {
	//nolint:gocritic // NaN is the only comparable value not equal to itself.
	return v != v
}

// Set inserts the bijection (key, value). Any existing pair sharing key or
// value is atomically displaced to preserve uniqueness on both sides. It
// panics if key or value is NaN.
func (m *BiMap[K, V]) Set(key K, value V) {
	if isNaN(key) {
		panic("bimap: key cannot be NaN")
	}
	if isNaN(value) {
		panic("bimap: value cannot be NaN")
	}
	if m.fwd == nil {
		m.fwd = make(map[K]V)
		m.inv = make(map[V]K)
	}
	if oldV, ok := m.fwd[key]; ok {
		if oldV == value {
			return
		}
		delete(m.inv, oldV)
	}
	if oldK, ok := m.inv[value]; ok {
		delete(m.fwd, oldK)
	}
	m.fwd[key] = value
	m.inv[value] = key
}

// SetAll inserts all key-value pairs yielded by seq. It is safe to pass
// m.All() to SetAll.
func (m *BiMap[K, V]) SetAll(seq iter.Seq2[K, V]) {
	prevBulk, prevSelf := m.inBulk, m.selfIter
	m.inBulk = true
	m.selfIter = false
	defer m.restoreBulk(prevBulk, prevSelf)

	var snapshot []pair[K, V]
	buffered := false
	for k, v := range seq {
		if buffered || m.selfIter {
			buffered = true
			snapshot = append(snapshot, pair[K, V]{k: k, v: v})
			continue
		}
		m.Set(k, v)
	}
	for _, p := range snapshot {
		m.Set(p.k, p.v)
	}
}

func (m *BiMap[K, V]) restoreBulk(prevBulk, prevSelf bool) {
	m.inBulk = prevBulk
	m.selfIter = prevSelf
}

// Get returns the value associated with key and reports whether key was
// present.
func (m *BiMap[K, V]) Get(key K) (V, bool) {
	v, ok := m.fwd[key]
	return v, ok
}

// GetKey returns the key associated with value and reports whether value was
// present.
func (m *BiMap[K, V]) GetKey(value V) (K, bool) {
	k, ok := m.inv[value]
	return k, ok
}

// Has reports whether key is present in the map.
func (m *BiMap[K, V]) Has(key K) bool {
	_, ok := m.fwd[key]
	return ok
}

// HasValue reports whether value is present in the map.
func (m *BiMap[K, V]) HasValue(value V) bool {
	_, ok := m.inv[value]
	return ok
}

// Delete removes the pair with the specified key. It is a silent no-op if key
// is absent.
func (m *BiMap[K, V]) Delete(key K) {
	v, ok := m.fwd[key]
	if !ok {
		return
	}
	delete(m.fwd, key)
	delete(m.inv, v)
}

// DeleteValue removes the pair with the specified value. It is a silent no-op
// if value is absent.
func (m *BiMap[K, V]) DeleteValue(value V) {
	k, ok := m.inv[value]
	if !ok {
		return
	}
	delete(m.inv, value)
	delete(m.fwd, k)
}

// Len returns the number of key-value pairs in the map.
func (m *BiMap[K, V]) Len() int {
	return len(m.fwd)
}

// Clear removes all pairs from the map and releases backing storage.
func (m *BiMap[K, V]) Clear() {
	m.fwd = nil
	m.inv = nil
}

// Clone returns a shallow copy of the BiMap.
func (m *BiMap[K, V]) Clone() *BiMap[K, V] {
	if len(m.fwd) == 0 {
		return New[K, V](WithCapacity(0))
	}
	return &BiMap[K, V]{
		fwd: maps.Clone(m.fwd),
		inv: maps.Clone(m.inv),
	}
}

// All returns an iterator over all key-value pairs in unspecified order. It
// stops immediately when yield returns false.
func (m *BiMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if m.inBulk {
			m.selfIter = true
		}
		for k, v := range m.fwd {
			if !yield(k, v) {
				return
			}
		}
	}
}

// Keys returns an iterator over all keys in unspecified order. It stops
// immediately when yield returns false.
func (m *BiMap[K, V]) Keys() iter.Seq[K] {
	return func(yield func(K) bool) {
		if m.inBulk {
			m.selfIter = true
		}
		for k := range m.fwd {
			if !yield(k) {
				return
			}
		}
	}
}

// Values returns an iterator over all values in unspecified order. It stops
// immediately when yield returns false.
func (m *BiMap[K, V]) Values() iter.Seq[V] {
	return func(yield func(V) bool) {
		if m.inBulk {
			m.selfIter = true
		}
		for _, v := range m.fwd {
			if !yield(v) {
				return
			}
		}
	}
}

// String returns the map formatted as map[k1:v1 k2:v2].
func (m *BiMap[K, V]) String() string {
	var b strings.Builder
	b.WriteString("map[")
	first := true
	for k, v := range m.fwd {
		if !first {
			b.WriteByte(' ')
		}
		first = false
		fmt.Fprintf(&b, "%v:%v", k, v)
	}
	b.WriteByte(']')
	return b.String()
}
