package ringbuffer

import (
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertRingBufferInvariants[T comparable](t *rapid.T, r *RingBuffer[T]) {
	t.Helper()
	proptest.True(t, "bulk flags quiescent", !r.inBulk && !r.selfIter)
	proptest.True(t, "size bounds", r.size >= 0 && r.size <= len(r.data))
	proptest.True(t, "head bounds", len(r.data) == 0 || (r.head >= 0 && r.head < len(r.data)))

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
		valGen := rapid.IntRange(-50, 50)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertRingBufferInvariants(t, r)
				proptest.Equal(t, "Len matches", r.Len(), len(model))
				proptest.Equal(t, "Cap matches", r.Cap(), capacity)
				gotAll := slices.Collect(r.All())
				proptest.True(t, "All matches model", slices.Equal(gotAll, model))
				wantRev := slices.Clone(model)
				slices.Reverse(wantRev)
				gotRev := slices.Collect(r.Backward())
				proptest.True(t, "Backward matches reverse model", slices.Equal(gotRev, wantRev))
			},
			"Push": func(t *rapid.T) {
				v := valGen.Draw(t, "v")
				ev, over := r.Push(v)
				if len(model) == capacity {
					proptest.True(t, "overwrite true", over)
					proptest.Equal(t, "evicted matches oldest", ev, model[0])
					model = append(model[1:], v)
				} else {
					proptest.False(t, "overwrite false", over)
					model = append(model, v)
				}
			},
			"PopFront": func(t *rapid.T) {
				got, ok := r.PopFront()
				if len(model) == 0 {
					proptest.False(t, "PopFront empty", ok)
					return
				}
				proptest.True(t, "PopFront non-empty", ok)
				proptest.Equal(t, "PopFront value", got, model[0])
				model = model[1:]
			},
			"PopBack": func(t *rapid.T) {
				got, ok := r.PopBack()
				if len(model) == 0 {
					proptest.False(t, "PopBack empty", ok)
					return
				}
				proptest.True(t, "PopBack non-empty", ok)
				proptest.Equal(t, "PopBack value", got, model[len(model)-1])
				model = model[:len(model)-1]
			},
			"Get_Set": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				idx := rapid.IntRange(0, len(model)-1).Draw(t, "idx")
				proptest.Equal(t, "Get matches", r.Get(idx), model[idx])
				nv := valGen.Draw(t, "nv")
				r.Set(idx, nv)
				model[idx] = nv
			},
			"First_Last": func(t *rapid.T) {
				f, fOk := r.First()
				l, lOk := r.Last()
				proptest.Equal(t, "First ok", fOk, len(model) > 0)
				proptest.Equal(t, "Last ok", lOk, len(model) > 0)
				if len(model) > 0 {
					proptest.Equal(t, "First val", f, model[0])
					proptest.Equal(t, "Last val", l, model[len(model)-1])
				}
			},
			"PushAll": func(t *rapid.T) {
				vs := rapid.SliceOfN(valGen, 0, 5).Draw(t, "vs")
				r.PushAll(slices.Values(vs))
				for _, v := range vs {
					if len(model) == capacity {
						model = append(model[1:], v)
					} else {
						model = append(model, v)
					}
				}
			},
			"Clear": func(_ *rapid.T) {
				r.Clear()
				model = nil
			},
		})
	})

	proptest.Check(t, "RingBuffer/Stateful_pointer_GC_zeroing", func(t *rapid.T) {
		capacity := rapid.IntRange(1, 12).Draw(t, "capacity")
		r := New[*int](capacity)
		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertRingBufferInvariants(t, r)
			},
			"Push": func(t *rapid.T) {
				v := rapid.Int().Draw(t, "v")
				_, _ = r.Push(&v)
			},
			"PopFront": func(_ *rapid.T) {
				_, _ = r.PopFront()
			},
			"PopBack": func(_ *rapid.T) {
				_, _ = r.PopBack()
			},
			"Clear": func(_ *rapid.T) {
				r.Clear()
			},
		})
	})

	wWrap := proptest.NewWitness(t, "wrapped", "unwrapped")
	proptest.Check(t, "RingBuffer/SelfPushAll_All_and_Backward_preserves_order", func(t *rapid.T) {
		capacity := rapid.IntRange(1, 16).Draw(t, "capacity")
		xs := rapid.SliceOfN(rapid.IntRange(-50, 50), 0, capacity*2).Draw(t, "xs")
		if len(xs) > capacity {
			wWrap.Hit("wrapped")
		} else {
			wWrap.Hit("unwrapped")
		}
		initial := slices.Clone(xs[max(0, len(xs)-capacity):])

		r1 := New[int](capacity)
		r1.PushAll(slices.Values(xs))
		proptest.SliceEqual(t, "initial All()", slices.Collect(r1.All()), initial)
		want1 := slices.Clone(initial)
		for _, v := range initial {
			if len(want1) == capacity {
				want1 = append(want1[1:], v)
			} else {
				want1 = append(want1, v)
			}
		}
		r1.PushAll(r1.All())
		assertRingBufferInvariants(t, r1)
		proptest.SliceEqual(t, "PushAll(All())", slices.Collect(r1.All()), want1)

		r2 := New[int](capacity)
		r2.PushAll(slices.Values(xs))
		rev := slices.Clone(initial)
		slices.Reverse(rev)
		proptest.SliceEqual(t, "initial Backward()", slices.Collect(r2.Backward()), rev)
		want2 := slices.Clone(initial)
		for _, v := range rev {
			if len(want2) == capacity {
				want2 = append(want2[1:], v)
			} else {
				want2 = append(want2, v)
			}
		}
		r2.PushAll(r2.Backward())
		assertRingBufferInvariants(t, r2)
		proptest.SliceEqual(t, "PushAll(Backward())", slices.Collect(r2.All()), want2)
	})
	wWrap.Verify()

	proptest.Check(t, "RingBuffer/MidIterationPanic_resets_bulk_flags", func(t *rapid.T) {
		capacity := rapid.IntRange(2, 8).Draw(t, "capacity")
		n := rapid.IntRange(1, capacity).Draw(t, "n")
		r := New[int](capacity)
		for i := range n {
			r.Push(i + 1)
		}
		proptest.Panics(t, "panic during PushAll", func() {
			r.PushAll(func(yield func(int) bool) {
				for v := range r.Backward() {
					if !yield(v) {
						return
					}
					panic("boom")
				}
			})
		})
		assertRingBufferInvariants(t, r)
	})
}

func TestRingBuffer_Complexity(t *testing.T) {
	r := New[int](1024)
	for i := range 1024 {
		r.Push(i)
	}

	var sinkInt int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Push_Overwrite", func() { sinkInt, sinkBool = r.Push(42) })
	proptest.AssertZeroAllocs(t, "PopFront_Push", func() {
		v, _ := r.PopFront()
		sinkInt, sinkBool = r.Push(v)
	})
	proptest.AssertZeroAllocs(t, "Get", func() { sinkInt = r.Get(512) })
	proptest.AssertZeroAllocs(t, "Set", func() { r.Set(512, 99) })
	proptest.AssertZeroAllocs(t, "First", func() { sinkInt, sinkBool = r.First() })
	proptest.AssertZeroAllocs(t, "Last", func() { sinkInt, sinkBool = r.Last() })
	proptest.AssertZeroAllocsIter(t, "All_FullScan", func() int {
		sum, cnt := 0, 0
		for v := range r.All() {
			sum += v
			cnt++
		}
		sinkInt = sum
		return cnt
	})
	proptest.AssertZeroAllocsIter(t, "Backward_FullScan", func() int {
		sum, cnt := 0, 0
		for v := range r.Backward() {
			sum += v
			cnt++
		}
		sinkInt = sum
		return cnt
	})
	proptest.AssertZeroAllocs(t, "Clear", func() {
		r.Clear()
		_, _ = r.Push(1)
	})
	_, _ = sinkInt, sinkBool
}

func TestRingBuffer_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sinkInt int
	var sinkBool bool
	proptest.AssertBigO(t, "PushOverwrite", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		r := New[int](n)
		for i := range n {
			r.Push(i)
		}
		return func(iters int) {
			for i := range iters {
				sinkInt, sinkBool = r.Push(i)
			}
		}
	})

	proptest.AssertBigO(t, "Get", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		r := New[int](n)
		for i := range n {
			r.Push(i)
		}
		return func(iters int) {
			for i := range iters {
				sinkInt = r.Get(i % n)
			}
		}
	})
	_, _ = sinkInt, sinkBool
}
