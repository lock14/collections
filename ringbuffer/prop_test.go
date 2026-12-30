package ringbuffer

import (
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertRingBufferInvariants[T comparable](t *rapid.T, r *RingBuffer[T]) {
	t.Helper()
	proptest.True(t, "size bounds", r.size >= 0 && r.size <= len(r.data))
	proptest.True(t, "head bounds", len(r.data) == 0 || (r.head >= 0 && r.head < len(r.data)))

	// All unused slots must be zeroed.
	var zero T
	used := make([]bool, len(r.data))
	for i := range r.size {
		used[(r.head+i)%len(r.data)] = true
	}
	for i, v := range r.data {
		if !used[i] {
			proptest.Equal(t, "unused slot zeroed", v, zero)
		}
	}
}

func TestRingBuffer_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "RingBuffer/Bounded_FIFO_model", func(t *rapid.T) {
		capacity := rapid.IntRange(1, 16).Draw(t, "capacity")
		r := New[int](capacity)
		var model []int

		steps := rapid.IntRange(0, 120).Draw(t, "steps")
		for range steps {
			op := rapid.IntRange(0, 4).Draw(t, "op")
			switch op {
			case 0, 1: // Push
				v := rapid.IntRange(-50, 50).Draw(t, "v")
				ev, over := r.Push(v)
				if len(model) == capacity {
					proptest.True(t, "overwrite true", over)
					proptest.Equal(t, "evicted matches oldest", ev, model[0])
					model = append(model[1:], v)
				} else {
					proptest.True(t, "overwrite false", !over)
					model = append(model, v)
				}
			case 2: // PopFront
				got, ok := r.PopFront()
				if len(model) == 0 {
					proptest.True(t, "PopFront empty", !ok)
				} else {
					proptest.True(t, "PopFront non-empty", ok)
					proptest.Equal(t, "PopFront value", got, model[0])
					model = model[1:]
				}
			case 3: // PopBack
				got, ok := r.PopBack()
				if len(model) == 0 {
					proptest.True(t, "PopBack empty", !ok)
				} else {
					proptest.True(t, "PopBack non-empty", ok)
					proptest.Equal(t, "PopBack value", got, model[len(model)-1])
					model = model[:len(model)-1]
				}
			case 4: // Clear (rare)
				if rapid.IntRange(0, 10).Draw(t, "clearChance") == 0 {
					r.Clear()
					model = nil
				}
			}
			proptest.Equal(t, "Len matches", r.Len(), len(model))
			proptest.True(t, "All matches model", slices.Equal(slices.Collect(r.All()), model))
			assertRingBufferInvariants(t, r)
		}
	})
}

func TestRingBuffer_Complexity(t *testing.T) {
	r := New[int](1024)
	for i := range 1024 {
		r.Push(i)
	}

	if allocs := testing.AllocsPerRun(200, func() {
		_, _ = r.Push(42)
	}); allocs != 0 {
		t.Fatalf("Push overwrite allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		_ = r.Get(512)
	}); allocs != 0 {
		t.Fatalf("Get allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		_, _ = r.First()
		_, _ = r.Last()
	}); allocs != 0 {
		t.Fatalf("First/Last allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		for range r.All() {
			break
		}
	}); allocs != 0 {
		t.Fatalf("All early break allocated %.2f allocs/op, want 0", allocs)
	}
}

func TestRingBuffer_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	proptest.AssertBigO(t, "RingBuffer.PushOverwrite", proptest.BigO1, []int{256, 1024, 4096, 16384}, func(n int) func(iters int) {
		r := New[int](n)
		for i := range n {
			r.Push(i)
		}
		return func(iters int) {
			for i := range iters {
				_, _ = r.Push(i)
			}
		}
	})
}
