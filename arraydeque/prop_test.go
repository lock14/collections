package arraydeque

import (
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertRingInvariants[T comparable](t *rapid.T, d *ArrayDeque[T]) {
	t.Helper()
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

	proptest.Deque(t, proptest.DequeSpec[int]{
		New:  func() proptest.DequeContract[int] { return New[int]() },
		Elem: rapid.IntRange(-50, 50),
		CheckInternal: func(t *rapid.T, d proptest.DequeContract[int]) {
			assertRingInvariants(t, d.(*ArrayDeque[int]))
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
			"PushFront": func(t *rapid.T) {
				v := rapid.Int().Draw(t, "v")
				p := &v
				d.PushFront(p)
				model = append([]*int{p}, model...)
			},
			"PushBack": func(t *rapid.T) {
				v := rapid.Int().Draw(t, "v")
				p := &v
				d.PushBack(p)
				model = append(model, p)
			},
			"PopFront": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				got, ok := d.PopFront()
				proptest.True(t, "PopFront ok", ok)
				proptest.Equal(t, "PopFront", got, model[0])
				model = model[1:]
			},
			"PopBack": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				got, ok := d.PopBack()
				proptest.True(t, "PopBack ok", ok)
				proptest.Equal(t, "PopBack", got, model[len(model)-1])
				model = model[:len(model)-1]
			},
			"Clear": func(_ *rapid.T) {
				d.Clear()
				model = nil
			},
		})
	})

	proptest.Check(t, "GetSet/Matches_slice_model_across_wraparound", func(t *rapid.T) {
		capVal := rapid.IntRange(0, 8).Draw(t, "capacity")
		d := New[int](WithCapacity(capVal))
		var model []int

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertRingInvariants(t, d)
				proptest.Equal(t, "Len", d.Len(), len(model))
				for i, want := range model {
					proptest.Equal(t, "Get", d.Get(i), want)
				}
			},
			"PushFront": func(t *rapid.T) {
				v := rapid.IntRange(-100, 100).Draw(t, "v")
				d.PushFront(v)
				model = append([]int{v}, model...)
			},
			"PushBack": func(t *rapid.T) {
				v := rapid.IntRange(-100, 100).Draw(t, "v")
				d.PushBack(v)
				model = append(model, v)
			},
			"PopFront": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				got, ok := d.PopFront()
				proptest.True(t, "PopFront ok", ok)
				proptest.Equal(t, "PopFront", got, model[0])
				model = model[1:]
			},
			"PopBack": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				got, ok := d.PopBack()
				proptest.True(t, "PopBack ok", ok)
				proptest.Equal(t, "PopBack", got, model[len(model)-1])
				model = model[:len(model)-1]
			},
			"Set": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				i := rapid.IntRange(0, len(model)-1).Draw(t, "i")
				v := rapid.IntRange(-100, 100).Draw(t, "v")
				d.Set(i, v)
				model[i] = v
			},
			"Clear": func(_ *rapid.T) {
				d.Clear()
				model = nil
			},
		})
	})

	proptest.Check(t, "RingBuffer/Wrapped_growth_across_512_and_2048_thresholds", func(t *rapid.T) {
		capVal := rapid.SampledFrom([]int{0, 1, 4, 16}).Draw(t, "capacity")
		count := rapid.SampledFrom([]int{0, 17, 65, 520, 2100}).Draw(t, "count")
		d := New[int](WithCapacity(capVal))
		var model []int

		rotations := rapid.IntRange(0, 10).Draw(t, "rotations")
		for r := range rotations {
			d.PushBack(r)
			_, _ = d.PopFront()
		}
		for i := range count {
			if i%3 == 0 {
				d.PushFront(i)
				model = append([]int{i}, model...)
			} else {
				d.PushBack(i)
				model = append(model, i)
			}
		}
		assertRingInvariants(t, d)
		proptest.SliceEqual(t, "All after multi-threshold growth", proptest.CollectSeq(d.All()), model)
	})

	proptest.Check(t, "SelfAddAll/All_and_Backward_safe_self_concatenation", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 20).Draw(t, "xs")
		rotate := rapid.IntRange(0, 6).Draw(t, "rotate")

		makeDeque := func(init []int, capSize int) *ArrayDeque[int] {
			d := New[int](WithCapacity(capSize))
			for i := range rotate {
				d.PushBack(i)
				d.PopFront()
			}
			d.AddAll(slices.Values(init))
			return d
		}

		d1 := makeDeque(xs, 4)
		d1.AddAll(d1.All())
		assertRingInvariants(t, d1)
		proptest.SliceEqual(t, "AddAll(All)", proptest.CollectSeq(d1.All()), append(slices.Clone(xs), xs...))

		d2 := makeDeque(xs, 4)
		d2.AddAll(d2.Backward())
		assertRingInvariants(t, d2)
		rev := slices.Clone(xs)
		slices.Reverse(rev)
		proptest.SliceEqual(t, "AddAll(Backward)", proptest.CollectSeq(d2.All()), append(slices.Clone(xs), rev...))

		// Verify self-concatenation across the doublingThreshold (512).
		large := make([]int, 512)
		for i := range large {
			large[i] = i
		}
		d3 := New[int](WithCapacity(512))
		d3.AddAll(slices.Values(large))
		d3.AddAll(d3.All())
		assertRingInvariants(t, d3)
		wantLarge := append(slices.Clone(large), large...)
		proptest.SliceEqual(t, "large AddAll(All)", proptest.CollectSeq(d3.All()), wantLarge)

		d4 := New[int](WithCapacity(512))
		d4.AddAll(slices.Values(large))
		d4.AddAll(d4.Backward())
		assertRingInvariants(t, d4)
		revLarge := slices.Clone(large)
		slices.Reverse(revLarge)
		proptest.SliceEqual(t, "large AddAll(Backward)", proptest.CollectSeq(d4.All()), append(slices.Clone(large), revLarge...))
	})

	proptest.Check(t, "ZeroValue/Untouched_reads_comma_ok_and_mutations", func(t *rapid.T) {
		var d ArrayDeque[int]
		assertRingInvariants(t, &d)
		proptest.Equal(t, "untouched Len", d.Len(), 0)
		proptest.Equal(t, "untouched String", d.String(), "[]")
		proptest.SliceEqual(t, "untouched All", proptest.CollectSeq(d.All()), nil)
		proptest.SliceEqual(t, "untouched Backward", proptest.CollectSeq(d.Backward()), nil)
		_, ok := d.PeekFront()
		proptest.False(t, "untouched PeekFront", ok)
		_, ok = d.PeekBack()
		proptest.False(t, "untouched PeekBack", ok)
		_, ok = d.PopFront()
		proptest.False(t, "untouched PopFront", ok)
		_, ok = d.PopBack()
		proptest.False(t, "untouched PopBack", ok)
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
		d := New[int](WithCapacity(neg), WithCapacity(pos))
		proptest.Equal(t, "last option wins cap", len(d.slice), pos)
	})
}

func TestArrayDeque_Complexity(t *testing.T) {
	const n = 100_000
	d := New[int](WithCapacity(n + 16))
	for i := range n {
		d.PushBack(i)
	}

	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "PeekFront", func() { sink, sinkBool = d.PeekFront() })
	proptest.AssertZeroAllocs(t, "PeekBack", func() { sink, sinkBool = d.PeekBack() })
	proptest.AssertZeroAllocs(t, "Len", func() { sink = d.Len() })
	proptest.AssertZeroAllocs(t, "Preallocated_PushBack_PopFront", func() {
		d.PushBack(42)
		sink, sinkBool = d.PopFront()
	})
	proptest.AssertZeroAllocsIter(t, "All_EarlyBreak", func() int {
		n := 0
		for v := range d.All() {
			sink = v
			n++
			break
		}
		return n
	})
	proptest.AssertZeroAllocsIter(t, "Backward_EarlyBreak", func() int {
		n := 0
		for v := range d.Backward() {
			sink = v
			n++
			break
		}
		return n
	})
	_, _ = sink, sinkBool

	proptest.AssertMaxAllocs(t, "GeometricGrowth_100k", 40, func() {
		g := New[int]()
		for i := range n {
			g.PushBack(i)
		}
	})
}

func TestArrayDeque_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	var sinkOK bool
	proptest.AssertBigO(t, "PushBack_PopFront", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		d := New[int](WithCapacity(n * 2))
		for i := range n {
			d.PushBack(i)
		}
		return func(iters int) {
			for i := range iters {
				d.PushBack(i)
				sink, sinkOK = d.PopFront()
			}
		}
	})

	proptest.AssertBigO(t, "PeekFront", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		d := New[int](WithCapacity(n))
		for i := range n {
			d.PushBack(i)
		}
		return func(iters int) {
			for range iters {
				sink, sinkOK = d.PeekFront()
			}
		}
	})

	proptest.AssertBigO(t, "All", proptest.BigON, proptest.StandardSizes, func(n int) func(int) {
		d := New[int](WithCapacity(n))
		for i := range n {
			d.PushBack(i)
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
	_, _ = sink, sinkOK
}
