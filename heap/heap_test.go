package heap

import (
	"cmp"
	"slices"
	"testing"
)

func TestHeap_Constructors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		setup     func() *Heap[int]
		wantPanic bool
	}{
		{name: "min_default", setup: func() *Heap[int] { return New[int]() }},
		{name: "min_with_capacity", setup: func() *Heap[int] { return New[int](WithCapacity(32)) }},
		{name: "max_default", setup: func() *Heap[int] { return NewMax[int]() }},
		{name: "custom_func", setup: func() *Heap[int] { return NewFunc(cmp.Compare[int]) }},
		{name: "nil_comparator_panics", setup: func() *Heap[int] { return NewFunc[int](nil) }, wantPanic: true},
		{name: "nil_option_panics", setup: func() *Heap[int] { return New[int](nil) }, wantPanic: true},
		{name: "negative_capacity_panics", setup: func() *Heap[int] { return New[int](WithCapacity(-1)) }, wantPanic: true},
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
			h := tc.setup()
			if h.Len() != 0 {
				t.Fatalf("Len() = %d, want 0", h.Len())
			}
		})
	}
}

func TestHeap_Operations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T)
	}{
		{
			name: "zero_value_reads_and_mutation_panic",
			check: func(t *testing.T) {
				var h Heap[int]
				if h.Len() != 0 || h.String() != "[]" {
					t.Fatalf("unexpected zero state: len=%d str=%q", h.Len(), h.String())
				}
				if _, ok := h.Peek(); ok {
					t.Fatal("expected Peek false")
				}
				if _, ok := h.Pop(); ok {
					t.Fatal("expected Pop false")
				}
				h.Clear()
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("expected Push on zero Heap to panic")
					}
				}()
				h.Push(1)
			},
		},
		{
			name: "zero_value_nonempty_addall_panics",
			check: func(t *testing.T) {
				var h Heap[int]
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("expected non-empty AddAll on zero Heap to panic")
					}
				}()
				h.AddAll(slices.Values([]int{1}))
			},
		},
		{
			name: "floyd_addall_self_addall_early_break_and_clear",
			check: func(t *testing.T) {
				h := New[int]()
				h.AddAll(slices.Values([]int{5, 3, 4, 1, 2}))
				if v, ok := h.Peek(); !ok || v != 1 {
					t.Fatalf("Peek() = (%d, %v), want (1, true)", v, ok)
				}
				h.AddAll(h.All())
				if h.Len() != 10 {
					t.Fatalf("Len() = %d, want 10", h.Len())
				}
				c := 0
				for range h.All() {
					c++
					break
				}
				if c != 1 {
					t.Fatalf("early break count = %d, want 1", c)
				}
				if s := h.String(); s == "[]" {
					t.Fatalf("unexpected empty String()")
				}
				h.Clear()
				if h.Len() != 0 || h.String() != "[]" {
					t.Fatalf("Clear failed: len=%d", h.Len())
				}
			},
		},
		{
			name: "addall_empty_panic_recovery_heapifies",
			check: func(t *testing.T) {
				h := New[int]()
				var gotPanic any
				func() {
					defer func() { gotPanic = recover() }()
					h.AddAll(func(yield func(int) bool) {
						for _, v := range []int{5, 3, 1} {
							if !yield(v) {
								return
							}
						}
						panic("mid-stream failure")
					})
				}()
				if gotPanic != "mid-stream failure" {
					t.Fatalf("AddAll panic = %v, want mid-stream failure", gotPanic)
				}
				top, ok := h.Peek()
				if !ok || top != 1 || h.Len() != 3 {
					t.Fatalf("after panic recovery Peek()=(%d,%v) len=%d, want (1,true) len=3", top, ok, h.Len())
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
