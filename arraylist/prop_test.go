package arraylist

import (
	"slices"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertSpareCapacityZeroed[T comparable](t *rapid.T, l *SliceWrapper[T]) {
	t.Helper()
	var zero T
	full := l.slice[:cap(l.slice)]
	for i := len(l.slice); i < len(full); i++ {
		proptest.Equal(t, "spare slot zeroed", full[i], zero)
	}
}

func TestSliceWrapper_Properties(t *testing.T) {
	t.Parallel()

	proptest.MutableList(t, proptest.ListSpec[int]{
		New:            func() collections.MutableList[int] { return New[int]() },
		Elem:           rapid.IntRange(-50, 50),
		RemoveFromBack: true,
		CheckInternal: func(t *rapid.T, l collections.MutableList[int]) {
			sw := l.(*SliceWrapper[int])
			proptest.Equal(t, "Size == len(slice)", sw.Size(), len(sw.slice))
			assertSpareCapacityZeroed(t, sw)
		},
	})

	proptest.MutableStack(t, proptest.StackSpec[int]{
		New:  func() collections.MutableStack[int] { return New[int]() },
		Elem: rapid.IntRange(-50, 50),
		CheckInternal: func(t *rapid.T, s collections.MutableStack[int]) {
			assertSpareCapacityZeroed(t, s.(*SliceWrapper[int]))
		},
	})

	proptest.Check(t, "SliceWrapper/Pointer_slots_zeroed_for_GC", func(t *rapid.T) {
		l := New[*int]()
		var model []*int
		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertSpareCapacityZeroed(t, l)
				proptest.SliceEqual(t, "All", proptest.CollectSeq(l.All()), model)
			},
			"Add": func(t *rapid.T) {
				v := rapid.Int().Draw(t, "v")
				p := &v
				l.Add(p)
				model = append(model, p)
			},
			"Remove": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				proptest.Equal(t, "Remove", l.Remove(), model[len(model)-1])
				model = model[:len(model)-1]
			},
			"Clear": func(_ *rapid.T) {
				l.Clear()
				model = nil
			},
		})
	})

	proptest.Check(t, "Wrap/Reflects_and_aliases_underlying_slice", func(t *rapid.T) {
		raw := rapid.SliceOfN(rapid.IntRange(-50, 50), 0, 25).Draw(t, "raw")
		l := Wrap(raw)
		proptest.Equal(t, "Size", l.Size(), len(raw))
		proptest.SliceEqual(t, "All", proptest.CollectSeq(l.All()), raw)
		if len(raw) > 0 {
			idx := rapid.IntRange(0, len(raw)-1).Draw(t, "idx")
			v := rapid.Int().Draw(t, "v")
			l.Set(idx, v)
			proptest.Equal(t, "underlying slice mutated by Set", raw[idx], v)
		}

		// Wrap(nil) is empty and usable.
		nilWrapped := Wrap[int](nil)
		proptest.True(t, "Wrap(nil) empty", nilWrapped.Empty())
		nilWrapped.Add(1)
		proptest.Equal(t, "Wrap(nil) after Add", nilWrapped.Get(0), 1)
	})

	proptest.Check(t, "ZeroValue/Matches_New_behavior", func(t *rapid.T) {
		var l SliceWrapper[int]
		xs := rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 25).Draw(t, "xs")
		l.AddAll(slices.Values(xs))
		proptest.SliceEqual(t, "All", proptest.CollectSeq(l.All()), xs)
	})

	proptest.Check(t, "Options/Negative_capacity_panics", func(t *rapid.T) {
		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New[int](WithCapacity(neg))
		})
	})
}
