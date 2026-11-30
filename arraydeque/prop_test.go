package arraydeque

import (
	"iter"
	"slices"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertRingInvariants[T comparable](t *rapid.T, d *ArrayDeque[T]) {
	t.Helper()
	proptest.Equal(t, "iterDepth quiescent", d.iterDepth, 0)
	proptest.True(t, "0 <= size <= len(slice)", d.size >= 0 && d.size <= len(d.slice))
	if len(d.slice) == 0 {
		proptest.Equal(t, "empty slice front", d.front, 0)
		proptest.Equal(t, "empty slice back", d.back, 0)
		proptest.Equal(t, "empty slice size", d.size, 0)
		return
	}
	proptest.True(t, "0 <= front < len(slice)", d.front >= 0 && d.front < len(d.slice))
	proptest.True(t, "0 <= back < len(slice)", d.back >= 0 && d.back < len(d.slice))
	proptest.Equal(t, "(front+size)%len == back", (d.front+d.size)%len(d.slice), d.back)

	// Every inactive ring slot must hold the zero value for GC safety.
	var zero T
	active := make([]bool, len(d.slice))
	for i := range d.size {
		active[(d.front+i)%len(d.slice)] = true
	}
	for i, used := range active {
		if !used {
			proptest.Equal(t, "inactive slot zeroed", d.slice[i], zero)
		}
	}
}

func TestArrayDeque_Properties(t *testing.T) {
	t.Parallel()

	proptest.MutableDeque(t, proptest.DequeSpec[int]{
		New:      func() collections.MutableDeque[int] { return New[int]() },
		Elem:     rapid.IntRange(-50, 50),
		Backward: func(d collections.MutableDeque[int]) iter.Seq[int] { return d.(*ArrayDeque[int]).Backward() },
		CheckInternal: func(t *rapid.T, d collections.MutableDeque[int]) {
			assertRingInvariants(t, d.(*ArrayDeque[int]))
		},
	})

	proptest.MutableQueue(t, proptest.QueueSpec[int]{
		New:  func() collections.MutableQueue[int] { return New[int]() },
		Elem: rapid.IntRange(-50, 50),
		CheckInternal: func(t *rapid.T, q collections.MutableQueue[int]) {
			assertRingInvariants(t, q.(*ArrayDeque[int]))
		},
	})

	proptest.MutableStack(t, proptest.StackSpec[int]{
		New:  func() collections.MutableStack[int] { return New[int]() },
		Elem: rapid.IntRange(-50, 50),
		CheckInternal: func(t *rapid.T, s collections.MutableStack[int]) {
			assertRingInvariants(t, s.(*ArrayDeque[int]))
		},
	})

	proptest.Check(t, "RingBuffer/Pointer_slots_zeroed_for_GC", func(t *rapid.T) {
		capVal := rapid.IntRange(0, 12).Draw(t, "capacity")
		d := New[*int](WithCapacity(capVal))
		var model []*int

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertRingInvariants(t, d)
				proptest.SliceEqual(t, "All", proptest.CollectSeq(d.All()), model)
			},
			"AddFront": func(t *rapid.T) {
				v := rapid.Int().Draw(t, "v")
				p := &v
				d.AddFront(p)
				model = append([]*int{p}, model...)
			},
			"AddBack": func(t *rapid.T) {
				v := rapid.Int().Draw(t, "v")
				p := &v
				d.AddBack(p)
				model = append(model, p)
			},
			"RemoveFront": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				proptest.Equal(t, "RemoveFront", d.RemoveFront(), model[0])
				model = model[1:]
			},
			"RemoveBack": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				proptest.Equal(t, "RemoveBack", d.RemoveBack(), model[len(model)-1])
				model = model[:len(model)-1]
			},
			"Clear": func(_ *rapid.T) {
				d.Clear()
				model = nil
			},
		})
	})

	proptest.Check(t, "RingBuffer/Wrapped_growth_across_512_and_2048_thresholds", func(t *rapid.T) {
		capVal := rapid.SampledFrom([]int{0, 1, 4, 16}).Draw(t, "capacity")
		// Draw across all growth regimes (<512 2x, <2048 1.5x, >=2048 1.25x).
		count := rapid.SampledFrom([]int{0, 17, 65, 520, 2100}).Draw(t, "count")
		d := New[int](WithCapacity(capVal))
		var model []int

		// Rotate front before growing so resize() linearizes wrapped rings.
		rotations := rapid.IntRange(0, 10).Draw(t, "rotations")
		for r := range rotations {
			d.AddBack(r)
			_ = d.RemoveFront()
		}
		for i := range count {
			if i%3 == 0 {
				d.AddFront(i)
				model = append([]int{i}, model...)
			} else {
				d.AddBack(i)
				model = append(model, i)
			}
		}
		assertRingInvariants(t, d)
		proptest.SliceEqual(t, "All after multi-threshold growth", proptest.CollectSeq(d.All()), model)
	})

	proptest.Check(t, "SelfAddAll/All_and_Backward_safe_self_concatenation", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 20).Draw(t, "xs")

		d1 := New[int](WithCapacity(4))
		d1.AddAll(slices.Values(xs))
		d1.AddAll(d1.All())
		assertRingInvariants(t, d1)
		proptest.SliceEqual(t, "AddAll(All)", proptest.CollectSeq(d1.All()), append(slices.Clone(xs), xs...))

		d2 := New[int](WithCapacity(4))
		d2.AddAll(slices.Values(xs))
		d2.AddAll(d2.Backward())
		assertRingInvariants(t, d2)
		rev := slices.Clone(xs)
		slices.Reverse(rev)
		proptest.SliceEqual(t, "AddAll(Backward)", proptest.CollectSeq(d2.All()), append(slices.Clone(xs), rev...))
	})

	proptest.Check(t, "ZeroValue/Untouched_reads_panics_and_mutations", func(t *rapid.T) {
		var d ArrayDeque[int]
		assertRingInvariants(t, &d)
		proptest.Equal(t, "untouched Size", d.Size(), 0)
		proptest.True(t, "untouched Empty", d.Empty())
		proptest.Equal(t, "untouched String", d.String(), "[]")
		proptest.SliceEqual(t, "untouched All", proptest.CollectSeq(d.All()), nil)
		proptest.SliceEqual(t, "untouched Backward", proptest.CollectSeq(d.Backward()), nil)
		proptest.Panics(t, "untouched Peek", func() { d.Peek() })
		proptest.Panics(t, "untouched PeekBack", func() { d.PeekBack() })
		proptest.Panics(t, "untouched RemoveFront", func() { d.RemoveFront() })
		proptest.Panics(t, "untouched RemoveBack", func() { d.RemoveBack() })
		d.Clear()
		assertRingInvariants(t, &d)

		xs := rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 25).Draw(t, "xs")
		d.AddAll(slices.Values(xs))
		assertRingInvariants(t, &d)
		proptest.SliceEqual(t, "All after ZeroValue AddAll", proptest.CollectSeq(d.All()), xs)
	})

	proptest.Check(t, "Options/Capacity_precedence_and_negative_panic", func(t *rapid.T) {
		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")
		pos := rapid.IntRange(0, 64).Draw(t, "pos")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New[int](WithCapacity(neg))
		})
		proptest.Panics(t, "last option negative panics", func() {
			New[int](WithCapacity(pos), WithCapacity(neg))
		})
		// Later valid option overrides earlier negative option.
		d := New[int](WithCapacity(neg), WithCapacity(pos))
		proptest.Equal(t, "last option wins cap", len(d.slice), pos)
	})
}

func TestArrayDeque_Complexity(t *testing.T) {
	const n = 100_000
	d := New[int](WithCapacity(n + 16))
	for i := range n {
		d.AddBack(i)
	}

	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "PeekFront", func() { sink = d.PeekFront() })
	proptest.AssertZeroAllocs(t, "PeekBack", func() { sink = d.PeekBack() })
	proptest.AssertZeroAllocs(t, "Size_and_Empty", func() { sink = d.Size(); sinkBool = d.Empty() })
	proptest.AssertZeroAllocs(t, "Preallocated_AddBack_RemoveFront", func() {
		d.AddBack(42)
		sink = d.RemoveFront()
	})
	proptest.AssertZeroAllocsIter(t, "All_EarlyBreak", func() {
		for v := range d.All() {
			sink = v
			break
		}
	})
	proptest.AssertZeroAllocsIter(t, "Backward_EarlyBreak", func() {
		for v := range d.Backward() {
			sink = v
			break
		}
	})
	_, _ = sink, sinkBool

	proptest.AssertMaxAllocs(t, "GeometricGrowth_100k", 40, func() {
		g := New[int]()
		for i := range n {
			g.AddBack(i)
		}
	})
}

func TestArrayDeque_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	proptest.AssertBigO(t, "AddBack_RemoveFront", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		d := New[int](WithCapacity(n * 2))
		for i := range n {
			d.AddBack(i)
		}
		return func(iters int) {
			for i := range iters {
				d.AddBack(i)
				sink = d.RemoveFront()
			}
		}
	})

	proptest.AssertBigO(t, "PeekFront", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		d := New[int](WithCapacity(n))
		for i := range n {
			d.AddBack(i)
		}
		return func(iters int) {
			for range iters {
				sink = d.PeekFront()
			}
		}
	})

	proptest.AssertBigO(t, "All", proptest.BigON, proptest.StandardSizes, func(n int) func(int) {
		d := New[int](WithCapacity(n))
		for i := range n {
			d.AddBack(i)
		}
		return func(iters int) {
			for range iters {
				sum := 0
				for v := range d.All() {
					sum += v
				}
				sink = sum
			}
		}
	})

	// Clear zeroes only active elements (size=3), not unused capacity (n).
	proptest.AssertBigOBatch(t, "Clear_SparseHighCapacity", proptest.BigO1, proptest.StandardSizes, 32, func(n, batch int) func() {
		deques := make([]*ArrayDeque[*int], batch)
		val := 7
		for i := range deques {
			dq := New[*int](WithCapacity(n))
			dq.AddBack(&val)
			dq.AddBack(&val)
			dq.AddBack(&val)
			deques[i] = dq
		}
		return func() {
			for _, dq := range deques {
				dq.Clear()
			}
		}
	})
	_ = sink
}
