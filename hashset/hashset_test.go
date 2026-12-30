package hashset

import (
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
				s.DeleteAll(&s)
				s.RetainAll(&s)
				s.Add(1)
				s.AddAll(slices.Values([]int{2, 3}))
				if !s.Has(1) || !s.HasAll(&s) || s.Len() != 3 {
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
			name: "bulk_self_and_sparse_retain",
			check: func(t *testing.T) {
				s := New[int]()
				for i := 0; i < 40; i++ {
					s.Add(i)
				}
				small := New[int]()
				small.Add(5)
				small.Add(99)
				s.RetainAll(small)
				if s.Len() != 1 || !s.Has(5) {
					t.Fatalf("sparse RetainAll failed: %s", s.String())
				}
				s.RetainAll(s)
				s.DeleteAll(s)
				if s.Len() != 0 {
					t.Fatalf("DeleteAll(self) failed: len=%d", s.Len())
				}
				other := New[int]()
				other.Add(1)
				other.Add(2)
				s.AddAll(slices.Values([]int{2, 3}))
				s.RetainAll(other)
				if s.Len() != 1 || !s.Has(2) {
					t.Fatalf("RetainAll(other) failed: %s", s.String())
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
