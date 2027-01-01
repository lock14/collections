package hashset

import (
	"math"
	"slices"
	"testing"
)

func TestHashSet_New(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		opts      []Option
		wantPanic bool
	}{
		{name: "default"},
		{name: "with_capacity", opts: []Option{WithCapacity(16)}},
		{name: "negative_capacity_panics", opts: []Option{WithCapacity(-1)}, wantPanic: true},
		{name: "nil_option_panics", opts: []Option{nil}, wantPanic: true},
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
				_ = New[int](tc.opts...)
				return
			}
			s := New[int](tc.opts...)
			if s.Len() != 0 {
				t.Fatalf("Len() = %d, want 0", s.Len())
			}
		})
	}
}

func TestHashSet_Operations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T)
	}{
		{
			name: "zero_value_and_basic_ops",
			check: func(t *testing.T) {
				var s HashSet[int]
				if s.Len() != 0 || s.String() != "[]" || s.Has(1) {
					t.Fatalf("unexpected zero state")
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
				s.AddAll(slices.Values([]int{2, 3}))
				if !s.Has(1) || !s.HasAll(s.All()) || s.Len() != 3 {
					t.Fatalf("unexpected set state: %s", s.String())
				}
				str := s.String()
				if len(str) < 5 {
					t.Fatalf("unexpected String(): %q", str)
				}
				s.Delete(2)
				if s.Has(2) || s.Len() != 2 {
					t.Fatalf("Delete failed")
				}
				s.Clear()
				if s.Len() != 0 || s.String() != "[]" {
					t.Fatalf("Clear failed")
				}
			},
		},
		{
			name: "bulk_self_and_sparse_intersect",
			check: func(t *testing.T) {
				s := New[int]()
				for i := 0; i < 40; i++ {
					s.Add(i)
				}
				small := New[int]()
				small.Add(5)
				small.Add(99)
				s.Intersect(small)
				if s.Len() != 1 || !s.Has(5) {
					t.Fatalf("sparse Intersect failed: %s", s.String())
				}
				s.Intersect(s)
				s.DeleteAll(s.All())
				if s.Len() != 0 {
					t.Fatalf("DeleteAll(self) failed: len=%d", s.Len())
				}
				other := New[int]()
				other.Add(1)
				other.Add(2)
				s.AddAll(slices.Values([]int{2, 3}))
				s.Intersect(other)
				if s.Len() != 1 || !s.Has(2) {
					t.Fatalf("Intersect(other) failed: %s", s.String())
				}
				s.Union(other)
				if s.Len() != 2 || !s.Equal(other) {
					t.Fatalf("Union/Equal failed: %s", s.String())
				}
				s.Difference(other)
				if s.Len() != 0 {
					t.Fatalf("Difference failed: %s", s.String())
				}
				s.AddAll(slices.Values([]int{1, 2, 3, 4}))
				s.DeleteFunc(func(v int) bool { return v%2 == 0 })
				if s.Len() != 2 || !s.Has(1) || !s.Has(3) {
					t.Fatalf("DeleteFunc failed: %s", s.String())
				}
				s.RetainFunc(func(v int) bool { return v == 3 })
				if s.Len() != 1 || !s.Has(3) {
					t.Fatalf("RetainFunc failed: %s", s.String())
				}
				s.Intersect(nil)
				if s.Len() != 0 {
					t.Fatalf("Intersect(nil) failed: %s", s.String())
				}
			},
		},
		{
			name: "deletefunc_nil_panics",
			check: func(t *testing.T) {
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("expected panic for nil DeleteFunc predicate")
					}
				}()
				New[int]().DeleteFunc(nil)
			},
		},
		{
			name: "retainfunc_nil_panics",
			check: func(t *testing.T) {
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("expected panic for nil RetainFunc predicate")
					}
				}()
				New[int]().RetainFunc(nil)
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

func TestHashSet_IntersectShrinkThreshold(t *testing.T) {
	other := New[int]()
	other.Add(1)

	// (len(s)-1)/8 == 0 for n=8 (in-place delete) and 1 for n=9 (sparse rebuild).
	makeSet := func(n int) *HashSet[int] {
		s := New[int](WithCapacity(n))
		for i := range n {
			s.Add(i)
		}
		return s
	}

	s8 := []*HashSet[int]{makeSet(8), makeSet(8)}
	i8 := 0
	if a := testing.AllocsPerRun(1, func() { s8[i8].Intersect(other); i8++ }); a != 0 {
		t.Fatalf("Intersect(len=8, other=1) allocated %v, want 0 (in-place delete)", a)
	}
	if s8[1].Len() != 1 || !s8[1].Has(1) {
		t.Fatalf("Intersect(len=8, other=1) = %s, want [1]", s8[1].String())
	}

	s9 := []*HashSet[int]{makeSet(9), makeSet(9)}
	i9 := 0
	if a := testing.AllocsPerRun(1, func() { s9[i9].Intersect(other); i9++ }); a == 0 {
		t.Fatalf("Intersect(len=9, other=1) allocated 0, want >0 (sparse rebuild)")
	}
	if s9[1].Len() != 1 || !s9[1].Has(1) {
		t.Fatalf("Intersect(len=9, other=1) = %s, want [1]", s9[1].String())
	}
}

func TestHashSet_NaNPanicAndIntersectReclaim(t *testing.T) {
	t.Parallel()

	s := New[int]()
	other := New[int]()
	for i := range 20 {
		s.Add(i)
	}
	for i := 20; i < 30; i++ {
		other.Add(i)
	}
	s.Intersect(other)
	if s.Len() != 0 || s.m != nil {
		t.Fatalf("expected emptied set with nil map after disjoint Intersect, got len=%d m==nil:%v", s.Len(), s.m == nil)
	}

	t.Run("Add_NaN", func(t *testing.T) {
		t.Parallel()
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected panic on Add(NaN)")
			}
		}()
		New[float64]().Add(math.NaN())
	})
}

func TestHashSet_DrainNilsMap(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		fn   func(*HashSet[int])
	}{
		{"Delete", func(s *HashSet[int]) { s.Delete(1) }},
		{"DeleteAll", func(s *HashSet[int]) { s.DeleteAll(slices.Values([]int{1})) }},
		{"DeleteFunc", func(s *HashSet[int]) { s.DeleteFunc(func(int) bool { return true }) }},
		{"RetainFunc", func(s *HashSet[int]) { s.RetainFunc(func(int) bool { return false }) }},
		{"Difference_Small", func(s *HashSet[int]) {
			other := New[int]()
			other.Add(1)
			other.Add(2)
			s.Difference(other)
		}},
		{"Difference_Large", func(s *HashSet[int]) {
			other := New[int]()
			other.Add(1)
			s.Difference(other)
		}},
	}
	for _, tc := range cases {
		s := New[int]()
		s.Add(1)
		tc.fn(s)
		if s.Len() != 0 || s.m != nil {
			t.Errorf("%s: got len=%d m==nil:%v, want 0 and true", tc.name, s.Len(), s.m == nil)
		}
	}

	// Small-other fast path in Intersect (len(other) <= (len(s)-1)/8) also nils map when disjoint.
	big := New[int]()
	for i := range 16 {
		big.Add(i)
	}
	small := New[int]()
	small.Add(99)
	big.Intersect(small)
	if big.Len() != 0 || big.m != nil {
		t.Errorf("Intersect small-other disjoint: got len=%d m==nil:%v, want 0 and true", big.Len(), big.m == nil)
	}
}
