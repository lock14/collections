package bimap

import (
	"math"
	"testing"
)

func TestBiMap_ConstructorsAndOptions(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		fn        func()
		wantPanic bool
	}{
		{name: "New default", fn: func() { _ = New[string, int]() }},
		{name: "New with capacity", fn: func() { _ = New[string, int](WithCapacity(32)) }},
		{name: "New with zero capacity", fn: func() { _ = New[string, int](WithCapacity(0)) }},
		{name: "New nil option panics", fn: func() { _ = New[string, int](nil) }, wantPanic: true},
		{name: "New negative capacity panics", fn: func() { _ = New[string, int](WithCapacity(-1)) }, wantPanic: true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				r := recover()
				if tc.wantPanic && r == nil {
					t.Fatalf("expected panic, got nil")
				}
				if !tc.wantPanic && r != nil {
					t.Fatalf("unexpected panic: %v", r)
				}
			}()
			tc.fn()
		})
	}
}

func TestBiMap_ZeroValue(t *testing.T) {
	t.Parallel()

	var m BiMap[string, int]
	if m.Len() != 0 {
		t.Fatalf("Len() = %d, want 0", m.Len())
	}
	if v, ok := m.Get("a"); ok || v != 0 {
		t.Fatalf("Get() = (%d, %v), want (0, false)", v, ok)
	}
	if k, ok := m.GetKey(1); ok || k != "" {
		t.Fatalf("GetKey() = (%q, %v), want (\"\", false)", k, ok)
	}
	if m.Has("a") || m.HasValue(1) {
		t.Fatalf("expected Has/HasValue false on zero value")
	}
	m.Delete("a")
	m.DeleteValue(1)
	m.Clear()
	if m.String() != "map[]" {
		t.Fatalf("String() = %q, want map[]", m.String())
	}
	if c := m.Clone(); c.Len() != 0 {
		t.Fatalf("Clone().Len() = %d, want 0", c.Len())
	}
	for range m.All() {
		t.Fatalf("All yielded on zero value")
	}
	for range m.Keys() {
		t.Fatalf("Keys yielded on zero value")
	}
	for range m.Values() {
		t.Fatalf("Values yielded on zero value")
	}

	// Directly usable for writes.
	m.Set("one", 1)
	if v, ok := m.Get("one"); !ok || v != 1 {
		t.Fatalf("Get(one) = (%d, %v), want (1, true)", v, ok)
	}
	if k, ok := m.GetKey(1); !ok || k != "one" {
		t.Fatalf("GetKey(1) = (%q, %v), want (\"one\", true)", k, ok)
	}
}

func TestBiMap_BijectionAndOperations(t *testing.T) {
	t.Parallel()

	m := New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	m.Set("c", 3)

	// No-op setting same pair.
	m.Set("a", 1)
	if m.Len() != 3 {
		t.Fatalf("Len() = %d, want 3", m.Len())
	}

	// Overwrite by key displaces old value.
	m.Set("a", 4)
	if m.HasValue(1) || !m.HasValue(4) || m.Len() != 3 {
		t.Fatalf("key overwrite did not displace old value")
	}

	// Overwrite by value displaces old key.
	m.Set("d", 2)
	if m.Has("b") || !m.Has("d") || m.Len() != 3 {
		t.Fatalf("value overwrite did not displace old key")
	}

	// Delete & DeleteValue (present and absent).
	m.Delete("missing")
	m.DeleteValue(999)
	m.Delete("c")
	m.DeleteValue(4)
	if m.Len() != 1 || !m.Has("d") || !m.HasValue(2) {
		t.Fatalf("unexpected state after deletions: len=%d", m.Len())
	}

	// Clone independence.
	cl := m.Clone()
	cl.Set("x", 99)
	if m.Has("x") || !cl.Has("x") {
		t.Fatalf("Clone is not independent")
	}

	// SetAll (both external and self-iteration).
	m.SetAll(m.All())
	m.SetAll(func(yield func(string, int) bool) {
		yield("e", 5)
		yield("f", 6)
	})
	if m.Len() != 3 {
		t.Fatalf("Len() after SetAll = %d, want 3", m.Len())
	}

	// String contains map[...].
	s := m.String()
	if len(s) < 6 || s[:4] != "map[" || s[len(s)-1] != ']' {
		t.Fatalf("String() = %q, want map[...]", s)
	}

	// Full & early-break iteration on All, Keys, Values.
	n := 0
	for range m.All() {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("All early break count = %d, want 1", n)
	}
	n = 0
	for range m.Keys() {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("Keys early break count = %d, want 1", n)
	}
	n = 0
	for range m.Values() {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("Values early break count = %d, want 1", n)
	}

	// Exhaustive iteration via Keys/Values inside SetAll.
	wantByKey := map[string]int{"d": 101, "e": 102, "f": 103}
	m.SetAll(func(yield func(string, int) bool) {
		for k := range m.Keys() {
			if !yield(k, wantByKey[k]) {
				return
			}
		}
	})
	if m.inBulk || m.selfIter {
		t.Fatalf("flags leaked after Keys SetAll: inBulk=%v selfIter=%v", m.inBulk, m.selfIter)
	}
	if m.Len() != 3 {
		t.Fatalf("Len after Keys SetAll = %d, want 3", m.Len())
	}
	for k, wantV := range wantByKey {
		if got, ok := m.Get(k); !ok || got != wantV {
			t.Fatalf("Get(%q) after Keys SetAll = (%d, %v), want (%d, true)", k, got, ok, wantV)
		}
	}

	m.SetAll(func(yield func(string, int) bool) {
		for v := range m.Values() {
			if !yield("v"+string(rune('0'+v%10)), v+100) {
				return
			}
		}
	})
	if m.inBulk || m.selfIter {
		t.Fatalf("flags leaked after Values SetAll: inBulk=%v selfIter=%v", m.inBulk, m.selfIter)
	}
	if m.Len() != 6 {
		t.Fatalf("Len after Values SetAll = %d, want 6", m.Len())
	}
	for _, wantV := range []int{201, 202, 203} {
		if !m.HasValue(wantV) {
			t.Fatalf("expected value %d after Values SetAll, got %s", wantV, m.String())
		}
	}

	m.Clear()
	if m.Len() != 0 || m.String() != "map[]" {
		t.Fatalf("unexpected state after Clear: len=%d str=%q", m.Len(), m.String())
	}
}

func TestBiMap_SimultaneousDisplacement(t *testing.T) {
	t.Parallel()

	m := New[string, int]()
	m.Set("k1", 1)
	m.Set("k2", 2)
	// Setting ("k1", 2) must displace both ("k1", 1) and ("k2", 2).
	m.Set("k1", 2)

	if m.Len() != 1 || m.Has("k2") || m.HasValue(1) {
		t.Fatalf("expected simultaneous displacement, got len=%d str=%s", m.Len(), m.String())
	}
	if v, ok := m.Get("k1"); !ok || v != 2 {
		t.Fatalf("Get(k1) = (%d, %v), want (2, true)", v, ok)
	}
	if k, ok := m.GetKey(2); !ok || k != "k1" {
		t.Fatalf("GetKey(2) = (%q, %v), want (k1, true)", k, ok)
	}
}

func TestBiMap_NestedSetAllSelfIteration(t *testing.T) {
	t.Parallel()

	m := New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	nested := false
	m.SetAll(func(yield func(string, int) bool) {
		for k, v := range m.All() {
			if !nested {
				nested = true
				m.SetAll(func(inner func(string, int) bool) {
					_ = inner("c", 3)
				})
				if !m.inBulk || !m.selfIter {
					t.Fatalf("outer bulk flags clobbered by nested SetAll: inBulk=%v selfIter=%v", m.inBulk, m.selfIter)
				}
			}
			if !yield(k, v+10) {
				return
			}
		}
		// Yield a new key after nested SetAll so buffering is exercised.
		_ = yield("d", 40)
	})
	if m.inBulk || m.selfIter {
		t.Fatalf("flags leaked: inBulk=%v selfIter=%v", m.inBulk, m.selfIter)
	}
	if m.Len() != 4 {
		t.Fatalf("Len() = %d, want 4", m.Len())
	}
	if v, ok := m.Get("a"); !ok || v != 11 {
		t.Fatalf("Get(a) = (%d, %v), want (11, true)", v, ok)
	}
	if v, ok := m.Get("b"); !ok || v != 12 {
		t.Fatalf("Get(b) = (%d, %v), want (12, true)", v, ok)
	}
	if v, ok := m.Get("c"); !ok || (v != 3 && v != 13) {
		t.Fatalf("Get(c) = (%d, %v), want (3 or 13, true)", v, ok)
	}
	if v, ok := m.Get("d"); !ok || v != 40 {
		t.Fatalf("Get(d) = (%d, %v), want (40, true)", v, ok)
	}
}

func TestBiMap_NaNPanics(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		fn   func()
	}{
		{name: "NaN_key", fn: func() { New[float64, int]().Set(math.NaN(), 1) }},
		{name: "NaN_value", fn: func() { New[int, float64]().Set(1, math.NaN()) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				if r := recover(); r == nil {
					t.Fatalf("expected panic for %s", tc.name)
				}
			}()
			tc.fn()
		})
	}
}
