package multiset

import (
	"math"
	"slices"
	"testing"
)

func TestMultiSet_ConstructorsAndOptions(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		fn        func()
		wantPanic bool
	}{
		{name: "New default", fn: func() { _ = New[string]() }},
		{name: "New with capacity", fn: func() { _ = New[string](WithCapacity(32)) }},
		{name: "New with zero capacity", fn: func() { _ = New[string](WithCapacity(0)) }},
		{name: "New nil option panics", fn: func() { _ = New[string](nil) }, wantPanic: true},
		{name: "New negative capacity panics", fn: func() { _ = New[string](WithCapacity(-1)) }, wantPanic: true},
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

func TestMultiSet_ZeroValue(t *testing.T) {
	t.Parallel()

	var s MultiSet[string]
	if s.Len() != 0 || s.UniqueLen() != 0 {
		t.Fatalf("Len=%d UniqueLen=%d, want 0, 0", s.Len(), s.UniqueLen())
	}
	if s.Count("a") != 0 || s.Has("a") {
		t.Fatalf("expected Count=0 Has=false on zero value")
	}
	s.Delete("a")
	s.DeleteN("a", 2)
	s.DeleteAll("a")
	s.SetCount("a", 0)
	s.AddN("a", 0)
	s.Clear()
	if s.String() != "[]" {
		t.Fatalf("String() = %q, want []", s.String())
	}
	for range s.All() {
		t.Fatalf("All yielded on zero value")
	}
	for range s.Counts() {
		t.Fatalf("Counts yielded on zero value")
	}

	// Zero value usable for writes.
	s.Add("a")
	s.AddN("b", 2)
	s.SetCount("c", 3)
	if s.Len() != 6 || s.UniqueLen() != 3 {
		t.Fatalf("Len=%d UniqueLen=%d, want 6, 3", s.Len(), s.UniqueLen())
	}
	var sz MultiSet[string]
	sz.AddN("x", 2)
	if sz.Count("x") != 2 {
		t.Fatalf("zero-value AddN failed: got %d", sz.Count("x"))
	}
	var sc MultiSet[string]
	sc.SetCount("y", 4)
	if sc.Count("y") != 4 {
		t.Fatalf("zero-value SetCount failed: got %d", sc.Count("y"))
	}
}

func TestMultiSet_OperationsAndPanics(t *testing.T) {
	t.Parallel()

	s := New[string]()
	s.Add("a")
	s.AddN("a", 2)
	s.Add("b")
	s.Add("c")
	s.Add("c")
	if s.Count("a") != 3 || s.Count("b") != 1 || s.Count("c") != 2 || s.Len() != 6 || s.UniqueLen() != 3 {
		t.Fatalf("unexpected counts: a=%d b=%d c=%d len=%d u=%d",
			s.Count("a"), s.Count("b"), s.Count("c"), s.Len(), s.UniqueLen())
	}

	// Delete decrements or removes.
	s.Delete("missing")
	s.Delete("b")
	if s.Has("b") || s.UniqueLen() != 2 {
		t.Fatalf("Delete(b) did not remove entry")
	}
	s.Delete("a")
	if s.Count("a") != 2 {
		t.Fatalf("Count(a) = %d, want 2", s.Count("a"))
	}

	// DeleteN partial, exact/over, zero, absent.
	s.DeleteN("a", 0)
	s.DeleteN("missing", 3)
	s.DeleteN("a", 1)
	if s.Count("a") != 1 {
		t.Fatalf("Count(a) after DeleteN(1) = %d, want 1", s.Count("a"))
	}
	s.DeleteN("a", 5)
	if s.Has("a") {
		t.Fatalf("DeleteN(5) should remove a")
	}

	// SetCount update and remove.
	s.SetCount("c", 5)
	if s.Count("c") != 5 || s.Len() != 5 {
		t.Fatalf("SetCount(c, 5): count=%d len=%d", s.Count("c"), s.Len())
	}
	s.SetCount("c", 0)
	if s.Has("c") || s.Len() != 0 {
		t.Fatalf("SetCount(c, 0) did not clear c")
	}
	s.DeleteAll("missing")
	s.AddN("z", 3)
	s.DeleteAll("z")
	if s.Len() != 0 || s.UniqueLen() != 0 {
		t.Fatalf("DeleteAll(z) did not clear z")
	}

	// AddAll external and self-iteration.
	s.AddAll(slices.Values([]string{"x", "x", "y"}))
	s.AddAll(s.All())
	if s.Count("x") != 4 || s.Count("y") != 2 || s.Len() != 6 {
		t.Fatalf("after self AddAll: x=%d y=%d len=%d", s.Count("x"), s.Count("y"), s.Len())
	}

	// Counts self-iter inside AddAll.
	s.AddAll(func(yield func(string) bool) {
		for k := range s.Counts() {
			if !yield(k) {
				return
			}
		}
	})
	if s.Count("x") != 5 || s.Count("y") != 3 {
		t.Fatalf("after Counts self-iter: x=%d y=%d", s.Count("x"), s.Count("y"))
	}

	// Early breaks.
	n := 0
	for range s.All() {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("All early break = %d, want 1", n)
	}
	n = 0
	for range s.Counts() {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("Counts early break = %d, want 1", n)
	}

	str := s.String()
	if len(str) < 2 || str[0] != '[' || str[len(str)-1] != ']' {
		t.Fatalf("String() = %q, want [...]", str)
	}

	s.Clear()
	if s.Len() != 0 || s.UniqueLen() != 0 || s.String() != "[]" {
		t.Fatalf("unexpected state after Clear: len=%d u=%d str=%q", s.Len(), s.UniqueLen(), s.String())
	}

	// Negative count and overflow panics.
	cases := []struct {
		name string
		fn   func()
	}{
		{name: "AddN negative", fn: func() { s.AddN("a", -1) }},
		{name: "DeleteN negative", fn: func() { s.DeleteN("a", -1) }},
		{name: "SetCount negative", fn: func() { s.SetCount("a", -1) }},
		{
			name: "AddN overflow",
			fn: func() {
				ms := New[string]()
				ms.AddN("a", math.MaxInt)
				ms.AddN("a", 1)
			},
		},
		{
			name: "SetCount overflow",
			fn: func() {
				ms := New[string]()
				ms.AddN("a", math.MaxInt)
				ms.SetCount("b", 1)
			},
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil {
					t.Fatalf("expected panic for negative count")
				}
			}()
			tc.fn()
		})
	}
}

func TestMultiSet_SetCountTransitions(t *testing.T) {
	t.Parallel()

	s := New[string]()
	s.SetCount("a", 3)
	s.SetCount("a", 3) // unchanged
	if s.Count("a") != 3 || s.Len() != 3 {
		t.Fatalf("unchanged SetCount failed: count=%d len=%d", s.Count("a"), s.Len())
	}
	s.SetCount("a", 7) // increase
	if s.Count("a") != 7 || s.Len() != 7 {
		t.Fatalf("increase SetCount failed: count=%d len=%d", s.Count("a"), s.Len())
	}
	s.SetCount("a", 2) // decrease
	if s.Count("a") != 2 || s.Len() != 2 {
		t.Fatalf("decrease SetCount failed: count=%d len=%d", s.Count("a"), s.Len())
	}
	s.SetCount("a", 0) // remove
	if s.Has("a") || s.Len() != 0 || s.UniqueLen() != 0 {
		t.Fatalf("zero SetCount failed: len=%d unique=%d", s.Len(), s.UniqueLen())
	}
}

func TestMultiSet_AddOverflowAndNestedAddAll(t *testing.T) {
	t.Parallel()

	s := New[string]()
	s.AddN("a", math.MaxInt)
	func() {
		defer func() {
			if rec := recover(); rec == nil {
				t.Fatal("expected panic on Add overflow")
			}
		}()
		s.Add("a")
	}()
	if s.Count("a") != math.MaxInt || s.Len() != math.MaxInt {
		t.Fatalf("state corrupted after overflow: count=%d len=%d", s.Count("a"), s.Len())
	}

	ms := New[string]()
	ms.Add("x")
	ms.Add("y")
	nested := false
	ms.AddAll(func(yield func(string) bool) {
		for e := range ms.All() {
			if !nested {
				nested = true
				ms.AddAll(func(inner func(string) bool) {
					_ = inner("z")
				})
			}
			if !yield(e) {
				return
			}
		}
	})
	if ms.inBulk || ms.selfIter {
		t.Fatalf("flags leaked: inBulk=%v selfIter=%v", ms.inBulk, ms.selfIter)
	}
	if ms.Count("x") != 2 || ms.Count("y") != 2 || (ms.Count("z") != 1 && ms.Count("z") != 2) {
		t.Fatalf("unexpected counts after nested AddAll: %s", ms.String())
	}
}

func TestMultiSet_NaNAndTruncatedSelfAddAll(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		fn   func()
	}{
		{name: "Add_NaN", fn: func() { New[float64]().Add(math.NaN()) }},
		{name: "AddN_NaN", fn: func() { New[float64]().AddN(math.NaN(), 2) }},
		{name: "AddN_NaN_zero", fn: func() { New[float64]().AddN(math.NaN(), 0) }},
		{name: "SetCount_NaN", fn: func() { New[float64]().SetCount(math.NaN(), 2) }},
		{name: "SetCount_NaN_zero", fn: func() { New[float64]().SetCount(math.NaN(), 0) }},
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

	// High-multiplicity truncated self-iter must not preallocate s.total elements.
	ms := New[int]()
	ms.AddN(1, 1_000_000)
	ms.AddAll(func(yield func(int) bool) {
		for e := range ms.All() {
			if !yield(e) {
				return
			}
			break
		}
	})
	if ms.Count(1) != 1_000_001 || ms.Len() != 1_000_001 {
		t.Fatalf("after truncated self AddAll: count=%d len=%d", ms.Count(1), ms.Len())
	}
}

func TestMultiSet_DrainNilsCounts(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		fn   func(*MultiSet[int])
	}{
		{"Delete", func(s *MultiSet[int]) { s.Delete(1) }},
		{"DeleteN", func(s *MultiSet[int]) { s.DeleteN(1, 5) }},
		{"DeleteAll", func(s *MultiSet[int]) { s.DeleteAll(1) }},
		{"SetCountZero", func(s *MultiSet[int]) { s.SetCount(1, 0) }},
	}
	for _, tc := range cases {
		s := New[int]()
		s.Add(1)
		tc.fn(s)
		if s.Len() != 0 || s.counts != nil {
			t.Errorf("%s: got len=%d counts==nil:%v, want 0 and true", tc.name, s.Len(), s.counts == nil)
		}
	}
}
