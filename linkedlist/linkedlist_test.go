package linkedlist

import (
	"slices"
	"testing"
)

func TestLinkedList_Operations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T)
	}{
		{
			name: "zero_value_and_empty_comma_ok",
			check: func(t *testing.T) {
				var l LinkedList[int]
				if l.Len() != 0 || l.String() != "[]" {
					t.Fatalf("unexpected zero state: len=%d str=%q", l.Len(), l.String())
				}
				if _, ok := l.PeekFront(); ok {
					t.Fatal("expected PeekFront false")
				}
				if _, ok := l.PeekBack(); ok {
					t.Fatal("expected PeekBack false")
				}
				if _, ok := l.PopFront(); ok {
					t.Fatal("expected PopFront false")
				}
				if _, ok := l.PopBack(); ok {
					t.Fatal("expected PopBack false")
				}
				l.noCopy.Lock()
				defer l.noCopy.Unlock()
				l.PushFront(1)
				l.PushBack(2)
				if got := l.String(); got != "[1 2]" {
					t.Fatalf("String() = %q, want [1 2]", got)
				}
			},
		},
		{
			name: "list_deque_iter_and_clear",
			check: func(t *testing.T) {
				l := New[int]()
				l.AddAll(slices.Values([]int{1, 3, 5}))
				l.Insert(0, 0)
				l.Insert(4, 4)
				l.Insert(2, 2)
				l.Set(5, 50)
				if got := slices.Collect(l.All()); !slices.Equal(got, []int{0, 1, 2, 3, 5, 50}) {
					t.Fatalf("All() = %v", got)
				}
				if got := slices.Collect(l.Backward()); !slices.Equal(got, []int{50, 5, 3, 2, 1, 0}) {
					t.Fatalf("Backward() = %v", got)
				}
				if v := l.Get(1); v != 1 {
					t.Fatalf("Get(1) = %d", v)
				}
				if v := l.Get(4); v != 5 {
					t.Fatalf("Get(4) = %d", v)
				}
				if v := l.RemoveAt(2); v != 2 {
					t.Fatalf("RemoveAt(2) = %d", v)
				}
				c := 0
				for range l.All() {
					c++
					break
				}
				for range l.Backward() {
					c++
					break
				}
				if c != 2 {
					t.Fatalf("early break count = %d, want 2", c)
				}
				l.Clear()
				if l.Len() != 0 || l.String() != "[]" {
					t.Fatalf("Clear failed: len=%d", l.Len())
				}
			},
		},
		{
			name: "out_of_bounds_panics",
			check: func(t *testing.T) {
				l := New[int]()
				mustPanic := func(label string, fn func()) {
					t.Helper()
					defer func() {
						if r := recover(); r == nil {
							t.Fatalf("%s: expected panic", label)
						}
					}()
					fn()
				}
				mustPanic("Get(0)", func() { _ = l.Get(0) })
				mustPanic("Set(0)", func() { l.Set(0, 1) })
				mustPanic("Insert(-1)", func() { l.Insert(-1, 1) })
				mustPanic("RemoveAt(0)", func() { _ = l.RemoveAt(0) })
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
