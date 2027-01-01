package arraydeque

import (
	"slices"
	"testing"
)

func TestArrayDeque_New(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		opts      []Option
		wantCap   int
		wantPanic bool
	}{
		{name: "default", wantCap: DefaultCapacity},
		{name: "custom_capacity", opts: []Option{WithCapacity(8)}, wantCap: 8},
		{name: "zero_capacity", opts: []Option{WithCapacity(0)}, wantCap: 0},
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
			d := New[int](tc.opts...)
			if len(d.slice) != tc.wantCap {
				t.Fatalf("len(slice) = %d, want %d", len(d.slice), tc.wantCap)
			}
		})
	}
}

func TestArrayDeque_Operations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T)
	}{
		{
			name: "zero_value_and_empty_comma_ok",
			check: func(t *testing.T) {
				var d ArrayDeque[int]
				if d.Len() != 0 || d.String() != "[]" {
					t.Fatalf("unexpected zero state: len=%d str=%q", d.Len(), d.String())
				}
				if _, ok := d.PeekFront(); ok {
					t.Fatal("expected PeekFront false")
				}
				if _, ok := d.PeekBack(); ok {
					t.Fatal("expected PeekBack false")
				}
				if _, ok := d.PopFront(); ok {
					t.Fatal("expected PopFront false")
				}
				if _, ok := d.PopBack(); ok {
					t.Fatal("expected PopBack false")
				}
				d.PushFront(1)
				d.PushBack(2)
				if got := d.String(); got != "[1 2]" {
					t.Fatalf("String() = %q, want [1 2]", got)
				}
			},
		},
		{
			name: "wraparound_clear_and_iter_early_break",
			check: func(t *testing.T) {
				d := New[int](WithCapacity(4))
				d.AddAll(slices.Values([]int{1, 2, 3, 4}))
				if v, ok := d.PopFront(); !ok || v != 1 {
					t.Fatalf("PopFront() = (%d, %v)", v, ok)
				}
				if v, ok := d.PopFront(); !ok || v != 2 {
					t.Fatalf("PopFront() = (%d, %v)", v, ok)
				}
				d.PushBack(5)
				d.PushBack(6)
				if got := slices.Collect(d.All()); !slices.Equal(got, []int{3, 4, 5, 6}) {
					t.Fatalf("All() = %v", got)
				}
				if got := slices.Collect(d.Backward()); !slices.Equal(got, []int{6, 5, 4, 3}) {
					t.Fatalf("Backward() = %v", got)
				}
				if v, ok := d.PeekBack(); !ok || v != 6 {
					t.Fatalf("PeekBack() = (%d, %v)", v, ok)
				}
				if v, ok := d.PopBack(); !ok || v != 6 {
					t.Fatalf("PopBack() = (%d, %v)", v, ok)
				}
				// Clear when wrapped (front >= back).
				d.PushBack(7)
				d.PushBack(8)
				d.Clear()
				if d.Len() != 0 || d.String() != "[]" {
					t.Fatalf("Clear wrapped failed: len=%d", d.Len())
				}
				// Clear when contiguous (front < back).
				d.PushBack(10)
				d.PushBack(20)
				c := 0
				for range d.All() {
					c++
					break
				}
				for range d.Backward() {
					c++
					break
				}
				if c != 2 {
					t.Fatalf("early break count = %d, want 2", c)
				}
				d.Clear()
				if d.Len() != 0 {
					t.Fatalf("Clear contiguous failed: len=%d", d.Len())
				}
			},
		},
		{
			name: "resize_all_growth_regimes",
			check: func(t *testing.T) {
				d := New[int](WithCapacity(1))
				for i := 0; i < 2500; i++ {
					d.PushBack(i)
				}
				if d.Len() != 2500 {
					t.Fatalf("Len() = %d, want 2500", d.Len())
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

func TestArrayDeque_GetSet(t *testing.T) {
	t.Parallel()

	// Contiguous layout (front < back).
	d := New[int](WithCapacity(8))
	for i := range 5 {
		d.PushBack(i * 10)
	}
	for i := range 5 {
		if got := d.Get(i); got != i*10 {
			t.Fatalf("contiguous Get(%d) = %d, want %d", i, got, i*10)
		}
	}
	d.Set(2, 99)
	if got := d.Get(2); got != 99 {
		t.Fatalf("contiguous Get(2) after Set = %d, want 99", got)
	}

	// Wrapped layout (front >= back) with exact seam check.
	w := New[int](WithCapacity(4))
	w.PushBack(1)
	w.PushBack(2)
	w.PushBack(3)
	_, _ = w.PopFront()
	_, _ = w.PopFront()
	// Now front=2, back=3, size=1 ([3]).
	w.PushBack(4) // front=2, back=0, size=2 ([3, 4])
	w.PushBack(5) // front=2, back=1, size=3 ([3, 4, 5])
	w.PushBack(6) // front=2, back=2, size=4 ([3, 4, 5, 6])
	want := []int{3, 4, 5, 6}
	for i, exp := range want {
		if got := w.Get(i); got != exp {
			t.Fatalf("wrapped Get(%d) = %d, want %d (front=%d)", i, got, exp, w.front)
		}
	}
	// Mutate across wrap seam (rem = 4 - 2 = 2 -> indices 1 and 2).
	w.Set(1, 40)
	w.Set(2, 50)
	if w.Get(1) != 40 || w.Get(2) != 50 {
		t.Fatalf("wrapped seam Set failed: got [%d, %d], want [40, 50]", w.Get(1), w.Get(2))
	}

	// Resize preserves logical Get order.
	w.PushBack(7)
	wantAfterResize := []int{3, 40, 50, 6, 7}
	for i, exp := range wantAfterResize {
		if got := w.Get(i); got != exp {
			t.Fatalf("after resize Get(%d) = %d, want %d", i, got, exp)
		}
	}

	// Out-of-bounds panics including zero value.
	var zero ArrayDeque[int]
	panicCases := []struct {
		name string
		fn   func()
	}{
		{"zero_Get_0", func() { _ = zero.Get(0) }},
		{"zero_Set_0", func() { zero.Set(0, 1) }},
		{"Get_neg", func() { _ = w.Get(-1) }},
		{"Get_len", func() { _ = w.Get(w.Len()) }},
		{"Set_neg", func() { w.Set(-1, 0) }},
		{"Set_len", func() { w.Set(w.Len(), 0) }},
	}
	for _, tc := range panicCases {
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
