package linkedhashset

import (
	"slices"
	"testing"
)

func TestLinkedHashSet_Constructors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		setup     func() *LinkedHashSet[int]
		wantPanic bool
	}{
		{name: "default", setup: func() *LinkedHashSet[int] { return New[int]() }},
		{name: "insertion_order", setup: func() *LinkedHashSet[int] { return New[int](WithInsertionOrder()) }},
		{name: "access_order", setup: func() *LinkedHashSet[int] { return New[int](WithAccessOrder()) }},
		{name: "with_capacity", setup: func() *LinkedHashSet[int] { return New[int](WithCapacity(8)) }},
		{name: "with_max_elements", setup: func() *LinkedHashSet[int] { return New[int](WithMaxElements(4)) }},
		{name: "new_lru", setup: func() *LinkedHashSet[int] { return NewLRU[int](4, WithCapacity(4)) }},
		{name: "nil_option_panics", setup: func() *LinkedHashSet[int] { return New[int](nil) }, wantPanic: true},
		{name: "negative_capacity_panics", setup: func() *LinkedHashSet[int] { return New[int](WithCapacity(-1)) }, wantPanic: true},
		{name: "zero_max_elements_panics", setup: func() *LinkedHashSet[int] { return New[int](WithMaxElements(0)) }, wantPanic: true},
		{name: "new_lru_zero_panics", setup: func() *LinkedHashSet[int] { return NewLRU[int](0) }, wantPanic: true},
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
			s := tc.setup()
			if s.Len() != 0 {
				t.Fatalf("Len() = %d, want 0", s.Len())
			}
		})
	}
}

func TestLinkedHashSet_Operations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T)
	}{
		{
			name: "zero_value_and_empty_comma_ok",
			check: func(t *testing.T) {
				var s LinkedHashSet[int]
				if s.Len() != 0 || s.String() != "[]" || s.Has(1) {
					t.Fatalf("unexpected zero state")
				}
				if _, ok := s.First(); ok {
					t.Fatal("expected First false")
				}
				if _, ok := s.Last(); ok {
					t.Fatal("expected Last false")
				}
				if _, ok := s.PopFirst(); ok {
					t.Fatal("expected PopFirst false")
				}
				if _, ok := s.PopLast(); ok {
					t.Fatal("expected PopLast false")
				}
				s.Delete(1)
				s.DeleteAll(s.All())
				s.Intersect(&s)
				s.Union(nil)
				s.Difference(nil)
				if !s.Equal(nil) {
					t.Fatal("expected zero Equal(nil)")
				}
				s.Add(1)
				s.AddFirst(0)
				s.AddLast(2)
				if got := s.String(); got != "[0 1 2]" {
					t.Fatalf("String() = %q, want [0 1 2]", got)
				}
			},
		},
		{
			name: "bulk_self_iter_and_early_break",
			check: func(t *testing.T) {
				s := New[int]()
				s.AddAll(slices.Values([]int{1, 2, 3}))
				s.AddAll(s.All())
				if !s.HasAll(s.All()) || s.Len() != 3 {
					t.Fatalf("unexpected state: %s", s.String())
				}
				other := New[int]()
				other.Add(2)
				other.Add(4)
				if s.HasAll(other.All()) {
					t.Fatal("expected HasAll false")
				}
				s.Intersect(other)
				if s.Len() != 1 || !s.Has(2) {
					t.Fatalf("Intersect failed: %s", s.String())
				}
				s.Union(other)
				if s.Len() != 2 || !s.Equal(other) {
					t.Fatalf("Union/Equal failed: %s", s.String())
				}
				s.Difference(other)
				if s.Len() != 0 {
					t.Fatalf("Difference failed: %s", s.String())
				}
				s.AddAll(slices.Values([]int{5, 6, 7, 8}))
				s.DeleteFunc(func(v int) bool { return v%2 == 0 })
				if s.Len() != 2 || !s.Has(5) || !s.Has(7) {
					t.Fatalf("DeleteFunc failed: %s", s.String())
				}
				s.RetainFunc(func(v int) bool { return v == 7 })
				if s.Len() != 1 || !s.Has(7) {
					t.Fatalf("RetainFunc failed: %s", s.String())
				}
				s.AddAll(slices.Values([]int{5, 6}))
				c := 0
				for range s.All() {
					c++
					break
				}
				for range s.Backward() {
					c++
					break
				}
				if c != 2 {
					t.Fatalf("early break count = %d, want 2", c)
				}
				s.Intersect(s)
				s.DeleteAll(s.All())
				if s.Len() != 0 || s.String() != "[]" {
					t.Fatalf("DeleteAll(self) failed")
				}
			},
		},
		{
			name: "add_evict",
			check: func(t *testing.T) {
				s := NewLRU[string](2, WithCapacity(2))
				if _, evicted := s.AddEvict("a"); evicted {
					t.Fatal("unexpected eviction on first insert")
				}
				if _, evicted := s.AddEvict("b"); evicted {
					t.Fatal("unexpected eviction on second insert")
				}
				if _, evicted := s.AddEvict("a"); evicted {
					t.Fatal("unexpected eviction on re-insert")
				}
				ev, evicted := s.AddEvict("c")
				if !evicted || ev != "b" {
					t.Fatalf("AddEvict(c) = (%q, %v), want (b, true)", ev, evicted)
				}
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

func TestLinkedHashSet_MidIterationClear(t *testing.T) {
	t.Parallel()

	s := New[string]()
	s.Add("a")
	s.Add("b")
	s.Add("c")
	seen := 0
	for range s.All() {
		seen++
		s.Clear()
	}
	if seen != 3 || s.Len() != 0 {
		t.Fatalf("All mid-iter Clear: seen=%d len=%d", seen, s.Len())
	}

	s.Add("a")
	s.Add("b")
	s.Add("c")
	seen = 0
	for range s.Backward() {
		seen++
		s.Clear()
	}
	if seen != 3 || s.Len() != 0 {
		t.Fatalf("Backward mid-iter Clear: seen=%d len=%d", seen, s.Len())
	}
}
