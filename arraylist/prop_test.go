package arraylist

import (
	"slices"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertSpareCapacityZeroed[T comparable](t *rapid.T, l *ArrayList[T]) {
	t.Helper()
	var zero T
	full := l.slice[:cap(l.slice)]
	for i := len(l.slice); i < len(full); i++ {
		proptest.Equal(t, "spare slot zeroed", full[i], zero)
	}
}

func TestArrayList_Properties(t *testing.T) {
	t.Parallel()

	proptest.List(t, proptest.ListSpec[int]{
		New:  func() collections.List[int] { return New[int]() },
		Elem: rapid.IntRange(-50, 50),
		CheckInternal: func(t *rapid.T, l collections.List[int]) {
			sw := l.(*ArrayList[int])
			proptest.Equal(t, "Len == len(slice)", sw.Len(), len(sw.slice))
			assertSpareCapacityZeroed(t, sw)
		},
	})

	proptest.Check(t, "ArrayList/Pointer_GC_zeroing_and_Clear_capacity_retention", func(t *rapid.T) {
		capVal := rapid.IntRange(0, 32).Draw(t, "capacity")
		l := New[*int](WithCapacity(capVal))
		proptest.Equal(t, "initial cap", cap(l.slice), capVal)
		proptest.Equal(t, "initial Len", l.Len(), 0)

		var model []*int
		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertSpareCapacityZeroed(t, l)
				proptest.SliceEqual(t, "All", proptest.CollectSeq(l.All()), model)
			},
			"PushBack": func(t *rapid.T) {
				v := rapid.Int().Draw(t, "v")
				p := &v
				l.PushBack(p)
				model = append(model, p)
			},
			"PopBack": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				got, ok := l.PopBack()
				proptest.True(t, "PopBack ok", ok)
				proptest.Equal(t, "PopBack", got, model[len(model)-1])
				model = model[:len(model)-1]
			},
			"Insert": func(t *rapid.T) {
				idx := rapid.IntRange(0, len(model)).Draw(t, "idx")
				v := rapid.Int().Draw(t, "v")
				p := &v
				l.Insert(idx, p)
				model = slices.Insert(model, idx, p)
			},
			"RemoveAt": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				idx := rapid.IntRange(0, len(model)-1).Draw(t, "idx")
				proptest.Equal(t, "RemoveAt", l.RemoveAt(idx), model[idx])
				model = slices.Delete(model, idx, idx+1)
			},
			"Clear_retains_capacity": func(t *rapid.T) {
				capBefore := cap(l.slice)
				l.Clear()
				model = nil
				proptest.Equal(t, "Clear retains cap", cap(l.slice), capBefore)
			},
		})
	})

	proptest.Check(t, "SelfAddAll/Doubles_elements_with_and_without_spare_capacity", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 20).Draw(t, "xs")
		extraCap := rapid.IntRange(0, 30).Draw(t, "extraCap")
		l := New[int](WithCapacity(len(xs) + extraCap))
		l.AddAll(slices.Values(xs))
		l.AddAll(l.All())
		proptest.SliceEqual(t, "self AddAll", proptest.CollectSeq(l.All()), append(slices.Clone(xs), xs...))

		l2 := New[int](WithCapacity(len(xs) + extraCap))
		l2.AddAll(slices.Values(xs))
		l2.AddAll(l2.Backward())
		rev := slices.Clone(xs)
		slices.Reverse(rev)
		proptest.SliceEqual(t, "self AddAll(Backward)", proptest.CollectSeq(l2.All()), append(slices.Clone(xs), rev...))
	})

	proptest.Check(t, "Wrap/Aliasing_PopBack_and_Clear_zero_underlying_backing_array", func(t *rapid.T) {
		raw := rapid.SliceOfN(rapid.IntRange(1, 50), 0, 20).Draw(t, "raw")
		backing := slices.Clone(raw)
		l := Wrap(backing)
		proptest.Equal(t, "Len", l.Len(), len(raw))
		proptest.SliceEqual(t, "All", proptest.CollectSeq(l.All()), raw)

		if len(backing) > 0 {
			idx := rapid.IntRange(0, len(backing)-1).Draw(t, "idx")
			v := rapid.IntRange(100, 200).Draw(t, "v")
			l.Set(idx, v)
			proptest.Equal(t, "Set mutates backing slice", backing[idx], v)

			lastIdx := l.Len() - 1
			_, _ = l.PopBack()
			proptest.Equal(t, "PopBack zeroed backing slot", backing[lastIdx], 0)
		}

		l.Clear()
		for i := range backing {
			proptest.Equal(t, "Clear zeroed backing array", backing[i], 0)
		}

		nilWrapped := Wrap[int](nil)
		proptest.Equal(t, "Wrap(nil) empty", nilWrapped.Len(), 0)
		nilWrapped.PushBack(7)
		proptest.Equal(t, "Wrap(nil) after PushBack", nilWrapped.Get(0), 7)
	})

	proptest.Check(t, "ZeroValue_and_Options/Untouched_reads_comma_ok_and_precedence", func(t *rapid.T) {
		var l ArrayList[int]
		proptest.Equal(t, "untouched Len", l.Len(), 0)
		proptest.Equal(t, "untouched String", l.String(), "[]")
		proptest.SliceEqual(t, "untouched All", proptest.CollectSeq(l.All()), nil)
		proptest.Panics(t, "untouched Get(0)", func() { l.Get(0) })
		_, ok := l.PeekBack()
		proptest.False(t, "untouched PeekBack", ok)
		_, ok = l.PopBack()
		proptest.False(t, "untouched PopBack", ok)
		l.Clear()

		xs := rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 20).Draw(t, "xs")
		l.AddAll(slices.Values(xs))
		proptest.SliceEqual(t, "All", proptest.CollectSeq(l.All()), xs)

		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")
		pos := rapid.IntRange(0, 32).Draw(t, "pos")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New[int](WithCapacity(neg))
		})
		lOpt := New[int](WithCapacity(neg), WithCapacity(pos))
		proptest.Equal(t, "last option wins", cap(lOpt.slice), pos)
	})
}

func TestArrayList_Complexity(t *testing.T) {
	const n = 100_000
	l := New[int](WithCapacity(n + 16))
	for i := range n {
		l.PushBack(i)
	}

	var sink int
	var sinkOK bool
	proptest.AssertZeroAllocs(t, "Get", func() { sink = l.Get(n / 2) })
	proptest.AssertZeroAllocs(t, "Set", func() { l.Set(n/2, 99) })
	proptest.AssertZeroAllocs(t, "PeekBack", func() { sink, sinkOK = l.PeekBack() })
	proptest.AssertZeroAllocs(t, "Preallocated_PushBack_PopBack", func() {
		l.PushBack(42)
		sink, sinkOK = l.PopBack()
	})
	proptest.AssertZeroAllocs(t, "Preallocated_Insert_RemoveAt", func() {
		l.Insert(n-4, 42)
		sink = l.RemoveAt(n - 4)
	})
	proptest.AssertZeroAllocsIter(t, "All_EarlyBreak", func() {
		for v := range l.All() {
			sink = v
			break
		}
	})
	proptest.AssertZeroAllocsIter(t, "Backward_EarlyBreak", func() {
		for v := range l.Backward() {
			sink = v
			break
		}
	})
	_, _ = sink, sinkOK

	proptest.AssertMaxAllocs(t, "GeometricGrowth_100k", 40, func() {
		g := New[int]()
		for i := range n {
			g.PushBack(i)
		}
	})
}

func TestArrayList_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	var sinkOK bool
	proptest.AssertBigO(t, "Get", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		l := New[int](WithCapacity(n))
		for i := range n {
			l.PushBack(i)
		}
		return func(iters int) {
			for i := range iters {
				sink = l.Get(i % n)
			}
		}
	})

	proptest.AssertBigO(t, "PushBack_PopBack", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		l := New[int](WithCapacity(n + 16))
		for i := range n {
			l.PushBack(i)
		}
		return func(iters int) {
			for i := range iters {
				l.PushBack(i)
				sink, sinkOK = l.PopBack()
			}
		}
	})

	proptest.AssertBigO(t, "All", proptest.BigON, proptest.StandardSizes, func(n int) func(int) {
		l := New[int](WithCapacity(n))
		for i := range n {
			l.PushBack(i)
		}
		return func(iters int) {
			for range iters {
				sum := 0
				for v := range l.All() {
					sum += v
				}
				sink = sum
			}
		}
	})
	_, _ = sink, sinkOK
}
