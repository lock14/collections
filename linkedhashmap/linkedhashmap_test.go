package linkedhashmap

import (
	"maps"
	"slices"
	"testing"
)

func TestLinkedHashMap_Constructors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		setup     func() *LinkedHashMap[string, int]
		wantPanic bool
	}{
		{name: "default", setup: func() *LinkedHashMap[string, int] { return New[string, int]() }},
		{name: "insertion_order", setup: func() *LinkedHashMap[string, int] { return New[string, int](WithInsertionOrder()) }},
		{name: "access_order", setup: func() *LinkedHashMap[string, int] { return New[string, int](WithAccessOrder()) }},
		{name: "with_capacity", setup: func() *LinkedHashMap[string, int] { return New[string, int](WithCapacity(16)) }},
		{name: "with_max_elements", setup: func() *LinkedHashMap[string, int] { return New[string, int](WithMaxElements(8)) }},
		{name: "new_lru", setup: func() *LinkedHashMap[string, int] { return NewLRU[string, int](8, WithCapacity(8)) }},
		{name: "nil_option_panics", setup: func() *LinkedHashMap[string, int] { return New[string, int](nil) }, wantPanic: true},
		{name: "negative_capacity_panics", setup: func() *LinkedHashMap[string, int] { return New[string, int](WithCapacity(-1)) }, wantPanic: true},
		{name: "zero_max_elements_panics", setup: func() *LinkedHashMap[string, int] { return New[string, int](WithMaxElements(0)) }, wantPanic: true},
		{name: "new_lru_zero_panics", setup: func() *LinkedHashMap[string, int] { return NewLRU[string, int](0) }, wantPanic: true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.wantPanic {
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("expected panic")
					}
				}()
				_ = tc.setup()
				return
			}
			m := tc.setup()
			if m.Len() != 0 {
				t.Fatalf("Len() = %d, want 0", m.Len())
			}
		})
	}
}

func TestLinkedHashMap_Operations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T)
	}{
		{
			name: "zero_value_safe_reads_and_writes",
			check: func(t *testing.T) {
				var m LinkedHashMap[string, int]
				if m.Len() != 0 || m.String() != "map[]" {
					t.Fatalf("unexpected zero state: len=%d str=%q", m.Len(), m.String())
				}
				if _, ok := m.Get("a"); ok || m.Has("a") {
					t.Fatal("expected absent")
				}
				if _, ok := m.Peek("a"); ok {
					t.Fatal("expected Peek false")
				}
				if _, _, ok := m.First(); ok {
					t.Fatal("expected First false")
				}
				if _, _, ok := m.Last(); ok {
					t.Fatal("expected Last false")
				}
				if _, _, ok := m.PopFirst(); ok {
					t.Fatal("expected PopFirst false")
				}
				if _, _, ok := m.PopLast(); ok {
					t.Fatal("expected PopLast false")
				}
				if slices.Collect(m.Keys()) != nil || slices.Collect(m.Values()) != nil {
					t.Fatal("expected empty iterators")
				}
				if slices.Collect(m.BackwardKeys()) != nil || slices.Collect(m.BackwardValues()) != nil {
					t.Fatal("expected empty backward iterators")
				}
				for range m.All() {
					t.Fatal("unexpected element in zero All")
				}
				for range m.Backward() {
					t.Fatal("unexpected element in zero Backward")
				}
				m.Delete("a")
				m.Set("a", 1)
				if v, ok := m.Get("a"); !ok || v != 1 {
					t.Fatalf("Get(a) = (%d, %v)", v, ok)
				}
			},
		},
		{
			name: "lru_eviction_reuses_nodes_and_iter_breaks",
			check: func(t *testing.T) {
				m := NewLRU[string, int](2, WithCapacity(2))
				m.Set("a", 1)
				m.Set("b", 2)
				// Touch "a" via Get -> order becomes [b, a].
				if v, ok := m.Get("a"); !ok || v != 1 {
					t.Fatalf("Get(a) = (%d, %v)", v, ok)
				}
				// Insert "c" -> evicts "b".
				m.Set("c", 3)
				if m.Has("b") || !m.Has("a") || !m.Has("c") {
					t.Fatalf("unexpected LRU state: %s", m.String())
				}
				// Update existing in access order.
				m.Set("a", 10)
				if k, v, ok := m.Last(); !ok || k != "a" || v != 10 {
					t.Fatalf("Last() = (%q, %d, %v)", k, v, ok)
				}
				// SetFirst evicts back entry ("a").
				m.SetFirst("d", 4)
				if m.Has("a") || !m.Has("d") || !m.Has("c") {
					t.Fatalf("unexpected state after SetFirst evict: %s", m.String())
				}
				// SetFirst/SetLast existing relocation.
				m.SetFirst("c", 30)
				m.SetLast("c", 31)
				m.SetLast("e", 5)
				// Self SetAll and early break on all 6 iterators.
				m.SetAll(m.All())
				m.SetAll(maps.All(map[string]int{"c": 32}))
				m.SetAll(func(yield func(string, int) bool) {
					for range m.Keys() {
						break
					}
					for range m.Values() {
						break
					}
					for range m.BackwardKeys() {
						break
					}
					for range m.BackwardValues() {
						break
					}
					_ = yield("c", 32)
				})
				var zeroClear LinkedHashMap[string, int]
				zeroClear.Clear()
				c := 0
				for range m.All() {
					c++
					break
				}
				for range m.Keys() {
					c++
					break
				}
				for range m.Values() {
					c++
					break
				}
				for range m.Backward() {
					c++
					break
				}
				for range m.BackwardKeys() {
					c++
					break
				}
				for range m.BackwardValues() {
					c++
					break
				}
				if c != 6 {
					t.Fatalf("early break count = %d, want 6", c)
				}
				m.Delete("c")
				if _, _, ok := m.PopFirst(); !ok {
					t.Fatal("PopFirst failed")
				}
				m.Set("z", 99)
				if m.Len() != 1 {
					t.Fatalf("expected non-empty before Clear, got len=%d", m.Len())
				}
				m.Clear()
				if m.Len() != 0 || m.String() != "map[]" {
					t.Fatalf("Clear failed: len=%d", m.Len())
				}
			},
		},
		{
			name: "peek_and_set_evict",
			check: func(t *testing.T) {
				m := NewLRU[string, int](2, WithCapacity(2))
				if _, _, evicted := m.SetEvict("a", 1); evicted {
					t.Fatal("unexpected eviction on first insert")
				}
				if _, _, evicted := m.SetEvict("b", 2); evicted {
					t.Fatal("unexpected eviction on second insert")
				}
				// Peek must not promote "a".
				if v, ok := m.Peek("a"); !ok || v != 1 {
					t.Fatalf("Peek(a) = (%d, %v), want (1, true)", v, ok)
				}
				if fk, fv, ok := m.First(); !ok || fk != "a" || fv != 1 {
					t.Fatalf("Peek promoted a: First() = (%q, %d, %v), want (a, 1, true)", fk, fv, ok)
				}
				if _, ok := m.Peek("missing"); ok {
					t.Fatal("expected Peek(missing) false")
				}
				// Updating existing key must not evict.
				if _, _, evicted := m.SetEvict("a", 10); evicted {
					t.Fatal("unexpected eviction updating existing key")
				}
				// Inserting new key evicts "b" (oldest after "a" update).
				ek, ev, evicted := m.SetEvict("c", 3)
				if !evicted || ek != "b" || ev != 2 {
					t.Fatalf("SetEvict(c) = (%q, %d, %v), want (b, 2, true)", ek, ev, evicted)
				}
				if v, ok := m.Peek("a"); !ok || v != 10 {
					t.Fatalf("Peek(a) = (%d, %v), want (10, true)", v, ok)
				}
			},
		},
		{
			name: "clear_mid_iteration_terminates",
			check: func(t *testing.T) {
				populate := func() *LinkedHashMap[int, int] {
					m := New[int, int]()
					m.Set(1, 10)
					m.Set(2, 20)
					m.Set(3, 30)
					return m
				}
				m := populate()
				seen := 0
				for range m.All() {
					seen++
					m.Clear()
				}
				if seen != 3 {
					t.Fatalf("All after Clear seen=%d, want 3", seen)
				}
				m = populate()
				seen = 0
				for range m.Keys() {
					seen++
					m.Clear()
				}
				if seen != 3 {
					t.Fatalf("Keys after Clear seen=%d, want 3", seen)
				}
				m = populate()
				seen = 0
				for range m.Values() {
					seen++
					m.Clear()
				}
				if seen != 3 {
					t.Fatalf("Values after Clear seen=%d, want 3", seen)
				}
				m = populate()
				seen = 0
				for range m.Backward() {
					seen++
					m.Clear()
				}
				if seen != 3 {
					t.Fatalf("Backward after Clear seen=%d, want 3", seen)
				}
				m = populate()
				seen = 0
				for range m.BackwardKeys() {
					seen++
					m.Clear()
				}
				if seen != 3 {
					t.Fatalf("BackwardKeys after Clear seen=%d, want 3", seen)
				}
				m = populate()
				seen = 0
				for range m.BackwardValues() {
					seen++
					m.Clear()
				}
				if seen != 3 {
					t.Fatalf("BackwardValues after Clear seen=%d, want 3", seen)
				}
			},
		},
		{
			name: "new_lru_precedence",
			check: func(t *testing.T) {
				m := NewLRU[string, int](2, WithMaxElements(10), WithInsertionOrder())
				m.Set("a", 1)
				m.Set("b", 2)
				// Access-order must still promote "a" on Get.
				if v, ok := m.Get("a"); !ok || v != 1 {
					t.Fatalf("Get(a) = (%d, %v)", v, ok)
				}
				// MaxElements=2 must still evict "b".
				m.Set("c", 3)
				if m.Len() != 2 || m.Has("b") || !m.Has("a") || !m.Has("c") {
					t.Fatalf("NewLRU options were overridden: %s", m.String())
				}
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("expected panic for NewLRU(0, WithMaxElements(5))")
					}
				}()
				_ = NewLRU[string, int](0, WithMaxElements(5))
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.check(t)
		})
	}
}
