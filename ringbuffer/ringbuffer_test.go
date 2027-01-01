package ringbuffer

import (
	"slices"
	"testing"
)

func TestRingBuffer_Constructor(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		capacity  int
		wantPanic bool
	}{
		{name: "valid capacity 1", capacity: 1},
		{name: "valid capacity 8", capacity: 8},
		{name: "zero capacity panics", capacity: 0, wantPanic: true},
		{name: "negative capacity panics", capacity: -3, wantPanic: true},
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
			rb := New[int](tc.capacity)
			if rb.Cap() != tc.capacity || rb.Len() != 0 {
				t.Fatalf("Cap=%d Len=%d, want %d, 0", rb.Cap(), rb.Len(), tc.capacity)
			}
		})
	}
}

func TestRingBuffer_ZeroValue(t *testing.T) {
	t.Parallel()

	var rb RingBuffer[int]
	if rb.Len() != 0 || rb.Cap() != 0 {
		t.Fatalf("Len=%d Cap=%d, want 0, 0", rb.Len(), rb.Cap())
	}
	if _, ok := rb.PopFront(); ok {
		t.Fatalf("PopFront on zero value returned ok=true")
	}
	if _, ok := rb.PopBack(); ok {
		t.Fatalf("PopBack on zero value returned ok=true")
	}
	if _, ok := rb.First(); ok {
		t.Fatalf("First on zero value returned ok=true")
	}
	if _, ok := rb.Last(); ok {
		t.Fatalf("Last on zero value returned ok=true")
	}
	rb.Clear()
	if rb.String() != "[]" {
		t.Fatalf("String() = %q, want []", rb.String())
	}
	for range rb.All() {
		t.Fatalf("All yielded on zero value")
	}
	for range rb.Backward() {
		t.Fatalf("Backward yielded on zero value")
	}

	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic pushing to zero-value RingBuffer")
		}
	}()
	rb.Push(1)
}

func TestRingBuffer_OverwriteAndWrap(t *testing.T) {
	t.Parallel()

	rb := New[int](3)
	if _, over := rb.Push(1); over {
		t.Fatalf("unexpected overwrite on push 1")
	}
	if _, over := rb.Push(2); over {
		t.Fatalf("unexpected overwrite on push 2")
	}
	if _, over := rb.Push(3); over {
		t.Fatalf("unexpected overwrite on push 3")
	}
	if ev, over := rb.Push(4); !over || ev != 1 {
		t.Fatalf("Push(4) = (%d, %v), want (1, true)", ev, over)
	}
	if ev, over := rb.Push(5); !over || ev != 2 {
		t.Fatalf("Push(5) = (%d, %v), want (2, true)", ev, over)
	}
	// Logical contents: [3, 4, 5], wrapped across boundary.
	if got := slices.Collect(rb.All()); !slices.Equal(got, []int{3, 4, 5}) {
		t.Fatalf("All() = %v, want [3 4 5]", got)
	}
	if got := slices.Collect(rb.Backward()); !slices.Equal(got, []int{5, 4, 3}) {
		t.Fatalf("Backward() = %v, want [5 4 3]", got)
	}
	if rb.String() != "[3 4 5]" {
		t.Fatalf("String() = %q, want [3 4 5]", rb.String())
	}
	if f, ok := rb.First(); !ok || f != 3 {
		t.Fatalf("First() = (%d, %v), want (3, true)", f, ok)
	}
	if l, ok := rb.Last(); !ok || l != 5 {
		t.Fatalf("Last() = (%d, %v), want (5, true)", l, ok)
	}

	// Get/Set across wrapped index.
	if got := rb.Get(2); got != 5 {
		t.Fatalf("Get(2) = %d, want 5", got)
	}
	rb.Set(2, 50)
	if got := rb.Get(2); got != 50 {
		t.Fatalf("Get(2) after Set = %d, want 50", got)
	}

	// PushAll and wrap-around Clear.
	rb.PushAll(slices.Values([]int{6, 7}))
	if got := slices.Collect(rb.All()); !slices.Equal(got, []int{50, 6, 7}) {
		t.Fatalf("All() after PushAll = %v, want [50 6 7]", got)
	}

	// PopFront and PopBack covering wrap-around branches.
	if v, ok := rb.PopFront(); !ok || v != 50 {
		t.Fatalf("PopFront() = (%d, %v), want (50, true)", v, ok)
	}
	if v, ok := rb.PopBack(); !ok || v != 7 {
		t.Fatalf("PopBack() = (%d, %v), want (7, true)", v, ok)
	}
	// Trigger wrap-around push while not full.
	rb.Push(8)
	rb.Push(9)
	rb.PopFront()
	rb.Push(10)
	if rb.Len() != 3 {
		t.Fatalf("Len() = %d, want 3", rb.Len())
	}

	// Clear contiguous vs wrapped.
	rb.Clear()
	if rb.Len() != 0 {
		t.Fatalf("Len() after Clear = %d, want 0", rb.Len())
	}
	rb.Push(1)
	rb.Push(2)
	rb.Clear()
	if rb.Len() != 0 {
		t.Fatalf("Len() after second Clear = %d, want 0", rb.Len())
	}

	// Regression: deferred iterator snapshots at range time, not construction.
	rb.Push(10)
	rb.Push(20)
	it := rb.All()
	rb.Clear()
	if got := slices.Collect(it); got != nil {
		t.Fatalf("deferred All() after Clear = %v, want nil", got)
	}

	// Regression: nested PushAll inside self-iteration must keep outer
	// buffered.
	rb.PushAll(slices.Values([]int{1, 2, 3}))
	rb.PushAll(func(yield func(int) bool) {
		for v := range rb.All() {
			if !yield(v + 10) {
				return
			}
			rb.PushAll(slices.Values([]int{}))
		}
	})
	if got := slices.Collect(rb.All()); !slices.Equal(got, []int{11, 12, 13}) {
		t.Fatalf("nested PushAll result = %v, want [11 12 13]", got)
	}
}

func TestRingBuffer_BoundsAndEarlyBreak(t *testing.T) {
	t.Parallel()

	rb := New[int](3)
	rb.Push(10)
	rb.Push(20)

	// Early breaks on All and Backward.
	n := 0
	for range rb.All() {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("All early break count = %d, want 1", n)
	}
	n = 0
	for range rb.Backward() {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("Backward early break count = %d, want 1", n)
	}

	cases := []struct {
		name string
		fn   func()
	}{
		{name: "Get negative", fn: func() { _ = rb.Get(-1) }},
		{name: "Get equal Len", fn: func() { _ = rb.Get(2) }},
		{name: "Set negative", fn: func() { rb.Set(-1, 99) }},
		{name: "Set equal Len", fn: func() { rb.Set(2, 99) }},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil {
					t.Fatalf("expected out-of-bounds panic")
				}
			}()
			tc.fn()
		})
	}
}

func TestRingBuffer_SelfIterationAndGCZeroing(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		fn   func(*RingBuffer[int])
		want []int
	}{
		{
			name: "PushAll All partial",
			fn: func(rb *RingBuffer[int]) {
				rb.Push(1)
				rb.Push(2)
				rb.PushAll(rb.All())
			},
			want: []int{2, 1, 2},
		},
		{
			name: "PushAll All full wrapped",
			fn: func(rb *RingBuffer[int]) {
				rb.Push(1)
				rb.Push(2)
				rb.Push(3)
				rb.Push(4)
				rb.PushAll(rb.All())
			},
			want: []int{2, 3, 4},
		},
		{
			name: "PushAll Backward full",
			fn: func(rb *RingBuffer[int]) {
				rb.Push(1)
				rb.Push(2)
				rb.Push(3)
				rb.PushAll(rb.Backward())
			},
			want: []int{3, 2, 1},
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rb := New[int](3)
			tc.fn(rb)
			if got := slices.Collect(rb.All()); !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}

	// Verify pointer zeroing on PopFront, PopBack, and Clear.
	p1, p2, p3 := new(int), new(int), new(int)
	rp := New[*int](3)
	rp.Push(p1)
	rp.Push(p2)
	rp.Push(p3)
	_, _ = rp.PopFront()
	_, _ = rp.PopBack()
	if rp.data[0] != nil || rp.data[2] != nil {
		t.Fatalf("popped pointer slots were not zeroed")
	}
	rp.Clear()
	for i, p := range rp.data {
		if p != nil {
			t.Fatalf("slot %d not zeroed after Clear", i)
		}
	}

	// Zero-value PushAll with empty sequence is a safe no-op.
	var z RingBuffer[int]
	z.PushAll(slices.Values([]int{}))
	if z.Len() != 0 {
		t.Fatalf("expected Len() == 0 after empty zero-value PushAll, got %d", z.Len())
	}

	// Zero-value PushAll with non-empty sequence panics.
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic for non-empty PushAll on zero value")
		}
	}()
	z.PushAll(slices.Values([]int{1}))
}
