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

	proptest.Check(t, "RingBuffer/WithCapacity_and_resize_thresholds", func(t *rapid.T) {
		capVal := rapid.IntRange(0, 32).Draw(t, "capacity")
		count := rapid.IntRange(0, 600).Draw(t, "count")
		d := New[int](WithCapacity(capVal))
		var model []int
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
		proptest.SliceEqual(t, "All after growth", proptest.CollectSeq(d.All()), model)
	})

	proptest.Check(t, "ZeroValue/Matches_New_behavior", func(t *rapid.T) {
		var d ArrayDeque[int]
		xs := rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 30).Draw(t, "xs")
		d.AddAll(slices.Values(xs))
		assertRingInvariants(t, &d)
		proptest.SliceEqual(t, "All", proptest.CollectSeq(d.All()), xs)
	})

	proptest.Check(t, "Options/Negative_capacity_panics", func(t *rapid.T) {
		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New[int](WithCapacity(neg))
		})
	})
}
