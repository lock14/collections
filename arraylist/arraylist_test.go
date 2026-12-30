package arraylist

import (
	"slices"
	"testing"
)

func TestArrayList_NewAndWrap(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		setup     func() *ArrayList[int]
		wantLen   int
		wantCap   int
		wantPanic bool
	}{
		{
			name:    "default_new",
			setup:   func() *ArrayList[int] { return New[int]() },
			wantLen: 0,
			wantCap: 0,
		},
		{
			name:    "with_capacity",
			setup:   func() *ArrayList[int] { return New[int](WithCapacity(16)) },
			wantLen: 0,
			wantCap: 16,
		},
		{
			name:      "negative_capacity_panics",
			setup:     func() *ArrayList[int] { return New[int](WithCapacity(-1)) },
			wantPanic: true,
		},
		{
			name:      "nil_option_panics",
			setup:     func() *ArrayList[int] { return New[int](nil) },
			wantPanic: true,
		},
		{
			name:    "wrap_existing_slice",
			setup:   func() *ArrayList[int] { return Wrap([]int{1, 2, 3}) },
			wantLen: 3,
			wantCap: 3,
		},
		{
			name:    "wrap_nil_slice",
			setup:   func() *ArrayList[int] { return Wrap[int](nil) },
			wantLen: 0,
			wantCap: 0,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.wantPanic {
				defer func() {
					if r := recover(); r == nil {
						t.Fatalf("expected panic")
					}
				}()
				_ = tc.setup()
				return
			}
			l := tc.setup()
			if got := l.Len(); got != tc.wantLen {
				t.Fatalf("Len() = %d, want %d", got, tc.wantLen)
			}
			if got := cap(l.slice); got != tc.wantCap {
				t.Fatalf("cap = %d, want %d", got, tc.wantCap)
			}
		})
	}
}

func TestArrayList_Operations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T)
	}{
		{
			name: "zero_value_and_empty_comma_ok",
			check: func(t *testing.T) {
				var l ArrayList[int]
				if l.Len() != 0 || l.String() != "[]" {
					t.Fatalf("unexpected zero state: len=%d str=%q", l.Len(), l.String())
				}
				if _, ok := l.PopBack(); ok {
					t.Fatal("expected PopBack false on empty list")
				}
				if _, ok := l.PeekBack(); ok {
					t.Fatal("expected PeekBack false on empty list")
				}
				l.PushBack(10)
				if v, ok := l.PeekBack(); !ok || v != 10 {
					t.Fatalf("PeekBack() = (%d, %v), want (10, true)", v, ok)
				}
				if v, ok := l.PopBack(); !ok || v != 10 || l.Len() != 0 {
					t.Fatalf("PopBack() = (%d, %v), len=%d", v, ok, l.Len())
				}
			},
		},
		{
			name: "push_insert_set_remove_clear_and_iterators",
			check: func(t *testing.T) {
				l := New[int](WithCapacity(4))
				l.AddAll(slices.Values([]int{1, 3, 4}))
				l.Insert(1, 2)
				l.Set(0, 10)
				if got := l.String(); got != "[10 2 3 4]" {
					t.Fatalf("String() = %q, want [10 2 3 4]", got)
				}
				if v := l.Get(2); v != 3 {
					t.Fatalf("Get(2) = %d, want 3", v)
				}
				if v := l.RemoveAt(1); v != 2 {
					t.Fatalf("RemoveAt(1) = %d, want 2", v)
				}
				if got := slices.Collect(l.All()); !slices.Equal(got, []int{10, 3, 4}) {
					t.Fatalf("All() = %v", got)
				}
				if got := slices.Collect(l.Backward()); !slices.Equal(got, []int{4, 3, 10}) {
					t.Fatalf("Backward() = %v", got)
				}
				c := 0
				for range l.Backward() {
					c++
					break
				}
				if c != 1 {
					t.Fatalf("Backward early break count = %d, want 1", c)
				}
				l.Clear()
				if l.Len() != 0 || l.String() != "[]" {
					t.Fatalf("Clear failed: len=%d str=%q", l.Len(), l.String())
				}
			},
		},
		{
			name: "insert_out_of_bounds_panics",
			check: func(t *testing.T) {
				l := Wrap([]int{1, 2})
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("expected panic on Insert(3, 9)")
					}
				}()
				l.Insert(3, 9)
			},
		},
		{
			name: "remove_at_out_of_bounds_panics",
			check: func(t *testing.T) {
				l := Wrap([]int{1, 2})
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("expected panic on RemoveAt(-1)")
					}
				}()
				_ = l.RemoveAt(-1)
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
