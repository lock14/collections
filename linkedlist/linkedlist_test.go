package linkedlist

import (
	"slices"
	"testing"
)

func TestLinkedList_AddRemoveFrontBack(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T, *LinkedList[int])
	}{
		{
			name: "add_front",
			check: func(t *testing.T, l *LinkedList[int]) {
				l.AddFront(1)
				l.AddFront(2)
				if l.Size() != 2 || l.PeekFront() != 2 || l.PeekBack() != 1 {
					t.Errorf("unexpected state after AddFront")
				}
			},
		},
		{
			name: "add_back",
			check: func(t *testing.T, l *LinkedList[int]) {
				l.AddBack(1)
				l.AddBack(2)
				if l.PeekFront() != 1 || l.PeekBack() != 2 {
					t.Errorf("unexpected state after AddBack")
				}
			},
		},
		{
			name: "remove_front",
			check: func(t *testing.T, l *LinkedList[int]) {
				l.AddBack(1)
				l.AddBack(2)
				if val := l.RemoveFront(); val != 1 || l.Size() != 1 {
					t.Errorf("expected 1 and size 1, got %d", val)
				}
			},
		},
		{
			name: "remove_back",
			check: func(t *testing.T, l *LinkedList[int]) {
				l.AddBack(1)
				l.AddBack(2)
				if val := l.RemoveBack(); val != 2 || l.Size() != 1 {
					t.Errorf("expected 2 and size 1, got %d", val)
				}
			},
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			l := New[int]()
			tc.check(t, l)
		})
	}
}

func TestLinkedList_GetSetAndBounds(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		wantPanic bool
		check     func(*testing.T, *LinkedList[int])
	}{
		{
			name: "forward_and_backward_half_traversal",
			check: func(t *testing.T, l *LinkedList[int]) {
				// Eight elements ensure idx=2 exercises the cur.next loop
				// (idx < size/2) and idx=5 exercises the cur.prev loop
				// (idx >= size/2).
				l.AddAll(slices.Values([]int{10, 20, 30, 40, 50, 60, 70, 80}))
				for i := 0; i < 8; i++ {
					if got := l.Get(i); got != (i+1)*10 {
						t.Errorf("Get(%d) = %d, want %d", i, got, (i+1)*10)
					}
				}
				l.Set(2, 300)
				l.Set(5, 600)
				if l.Get(2) != 300 || l.Get(5) != 600 {
					t.Errorf("Set failed: got %d, %d", l.Get(2), l.Get(5))
				}
			},
		},
		{
			name:      "get_negative_panics",
			wantPanic: true,
			check:     func(_ *testing.T, l *LinkedList[int]) { _ = l.Get(-1) },
		},
		{
			name:      "get_out_of_bounds_panics",
			wantPanic: true,
			check:     func(_ *testing.T, l *LinkedList[int]) { _ = l.Get(0) },
		},
		{
			name:      "set_out_of_bounds_panics",
			wantPanic: true,
			check:     func(_ *testing.T, l *LinkedList[int]) { l.Set(0, 10) },
		},
		{
			name:      "remove_front_empty_panics",
			wantPanic: true,
			check:     func(_ *testing.T, l *LinkedList[int]) { _ = l.RemoveFront() },
		},
		{
			name:      "remove_back_empty_panics",
			wantPanic: true,
			check:     func(_ *testing.T, l *LinkedList[int]) { _ = l.RemoveBack() },
		},
		{
			name:      "remove_empty_panics",
			wantPanic: true,
			check:     func(_ *testing.T, l *LinkedList[int]) { _ = l.Remove() },
		},
		{
			name:      "pop_empty_panics",
			wantPanic: true,
			check:     func(_ *testing.T, l *LinkedList[int]) { _ = l.Pop() },
		},
		{
			name:      "peek_empty_panics",
			wantPanic: true,
			check:     func(_ *testing.T, l *LinkedList[int]) { _ = l.Peek() },
		},
		{
			name:      "peek_front_empty_panics",
			wantPanic: true,
			check:     func(_ *testing.T, l *LinkedList[int]) { _ = l.PeekFront() },
		},
		{
			name:      "peek_back_empty_panics",
			wantPanic: true,
			check:     func(_ *testing.T, l *LinkedList[int]) { _ = l.PeekBack() },
		},
		{
			name: "insert_and_remove_at_across_halves",
			check: func(t *testing.T, l *LinkedList[int]) {
				l.Insert(0, 20)
				l.Insert(0, 10)
				l.Insert(2, 60)
				l.Insert(1, 15) // first half
				l.Insert(3, 40) // second half
				l.Insert(4, 50) // second half
				want := []int{10, 15, 20, 40, 50, 60}
				if got := slices.Collect(l.All()); !slices.Equal(got, want) {
					t.Errorf("after Insert got %v, want %v", got, want)
				}
				if got := l.RemoveAt(0); got != 10 {
					t.Errorf("RemoveAt(0) = %d, want 10", got)
				}
				if got := l.RemoveAt(l.Size() - 1); got != 60 {
					t.Errorf("RemoveAt(last) = %d, want 60", got)
				}
				if got := l.RemoveAt(1); got != 20 {
					t.Errorf("RemoveAt(1) = %d, want 20", got)
				}
				if got := l.RemoveAt(2); got != 50 {
					t.Errorf("RemoveAt(2) = %d, want 50", got)
				}
				if got := slices.Collect(l.All()); !slices.Equal(got, []int{15, 40}) {
					t.Errorf("after RemoveAt got %v, want [15 40]", got)
				}
			},
		},
		{
			name:      "insert_negative_panics",
			wantPanic: true,
			check:     func(_ *testing.T, l *LinkedList[int]) { l.Insert(-1, 1) },
		},
		{
			name:      "insert_above_size_panics",
			wantPanic: true,
			check:     func(_ *testing.T, l *LinkedList[int]) { l.Insert(1, 1) },
		},
		{
			name:      "remove_at_negative_panics",
			wantPanic: true,
			check:     func(_ *testing.T, l *LinkedList[int]) { _ = l.RemoveAt(-1) },
		},
		{
			name:      "remove_at_out_of_bounds_panics",
			wantPanic: true,
			check:     func(_ *testing.T, l *LinkedList[int]) { _ = l.RemoveAt(0) },
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			l := New[int]()
			if tc.wantPanic {
				defer func() {
					if r := recover(); r == nil {
						t.Errorf("expected panic")
					}
				}()
			}
			tc.check(t, l)
		})
	}
}

func TestLinkedList_InterfacesIteratorsAndZeroValue(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T)
	}{
		{
			name: "queue_and_stack_interfaces",
			check: func(t *testing.T) {
				l := New[int]()
				l.Add(1)
				l.Add(2)
				if l.Peek() != 1 || l.Remove() != 1 {
					t.Errorf("queue interface mismatch")
				}
				l.Clear()
				l.Push(10)
				l.Push(20)
				if l.Pop() != 20 || !slices.Equal(slices.Collect(l.All()), []int{10}) {
					t.Errorf("stack interface mismatch")
				}
			},
		},
		{
			name: "string_empty_and_non_empty",
			check: func(t *testing.T) {
				l := New[int]()
				if l.String() != "[]" {
					t.Errorf("got %q, want []", l.String())
				}
				l.AddAll(slices.Values([]int{1, 2, 3}))
				if l.String() != "[1 2 3]" {
					t.Errorf("got %q, want [1 2 3]", l.String())
				}
			},
		},
		{
			name: "self_iteration_add_all_and_backward",
			check: func(t *testing.T) {
				l := New[int]()
				l.AddAll(slices.Values([]int{1, 2, 3}))
				l.AddAll(l.All())
				if got := slices.Collect(l.All()); !slices.Equal(got, []int{1, 2, 3, 1, 2, 3}) {
					t.Errorf("AddAll(All) = %v", got)
				}
				l.AddAll(l.Backward())
				want := []int{1, 2, 3, 1, 2, 3, 3, 2, 1, 3, 2, 1}
				if got := slices.Collect(l.All()); !slices.Equal(got, want) {
					t.Errorf("AddAll(Backward) = %v, want %v", got, want)
				}
			},
		},
		{
			name: "all_and_backward_with_early_break",
			check: func(t *testing.T) {
				l := New[int]()
				l.AddAll(slices.Values([]int{1, 2, 3, 4, 5}))
				if got := slices.Collect(l.Backward()); !slices.Equal(got, []int{5, 4, 3, 2, 1}) {
					t.Errorf("Backward() = %v", got)
				}
				var fwd []int
				for v := range l.All() {
					fwd = append(fwd, v)
					if v == 2 {
						break
					}
				}
				if !slices.Equal(fwd, []int{1, 2}) {
					t.Errorf("All break = %v", fwd)
				}
				var bwd []int
				for v := range l.Backward() {
					bwd = append(bwd, v)
					if v == 4 {
						break
					}
				}
				if !slices.Equal(bwd, []int{5, 4}) {
					t.Errorf("Backward break = %v", bwd)
				}
			},
		},
		{
			name: "zero_value_operations",
			check: func(t *testing.T) {
				var z LinkedList[int]
				if !z.Empty() || z.Size() != 0 || z.String() != "[]" {
					t.Errorf("unexpected zero-value state")
				}
				if len(slices.Collect(z.All())) != 0 || len(slices.Collect(z.Backward())) != 0 {
					t.Errorf("expected empty iterators on zero value")
				}
				z.AddFront(2)
				z.AddFront(1)
				z.AddBack(3)
				if !slices.Equal(slices.Collect(z.All()), []int{1, 2, 3}) {
					t.Errorf("zero value after adds failed")
				}
			},
		},
		{
			name: "recovered_panic_in_range_leaves_list_usable",
			check: func(t *testing.T) {
				l := New[int]()
				l.AddAll(slices.Values([]int{1, 2, 3}))
				func() {
					defer func() { _ = recover() }()
					for v := range l.All() {
						if v == 2 {
							panic("boom")
						}
					}
				}()
				l.AddAll(l.All())
				if got := slices.Collect(l.All()); !slices.Equal(got, []int{1, 2, 3, 1, 2, 3}) {
					t.Errorf("after recovered panic AddAll(All) = %v", got)
				}
			},
		},
		{
			name: "remove_at_zeros_unlinked_node_pointers",
			check: func(t *testing.T) {
				l := New[*int]()
				a, b, c := 1, 2, 3
				l.AddBack(&a)
				l.AddBack(&b)
				l.AddBack(&c)

				victimAt := l.get(1)
				if got := l.RemoveAt(1); *got != 2 {
					t.Errorf("RemoveAt(1) = %d, want 2", *got)
				}
				if victimAt.prev != nil || victimAt.next != nil || victimAt.data != nil {
					t.Errorf("RemoveAt did not zero unlinked node fields")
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
