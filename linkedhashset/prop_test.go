package linkedhashset

import (
	"fmt"
	"iter"
	"slices"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

type sliceCol[T any] struct {
	items []T
}

func (c sliceCol[T]) All() iter.Seq[T] { return slices.Values(c.items) }
func (c sliceCol[T]) Size() int        { return len(c.items) }
func (c sliceCol[T]) Empty() bool      { return len(c.items) == 0 }

func TestLinkedHashSet_Properties(t *testing.T) {
	t.Parallel()

	proptest.MutableSequencedSet(t, proptest.SequencedSetSpec[int]{
		New:  func() collections.MutableSequencedSet[int] { return New[int]() },
		Elem: rapid.IntRange(-30, 30),
	})

	proptest.Check(t, "OrderAndEviction/Four_mode_stateful_model", func(t *rapid.T) {
		accessOrder := rapid.Bool().Draw(t, "accessOrder")
		bounded := rapid.Bool().Draw(t, "bounded")
		limit := 0
		var opts []Option
		if accessOrder {
			opts = append(opts, WithAccessOrder())
		} else {
			opts = append(opts, WithInsertionOrder())
		}
		if bounded {
			limit = rapid.IntRange(1, 8).Draw(t, "maxElements")
			opts = append(opts, WithMaxElements(limit))
		}

		s := New[int](opts...)
		var order []int
		elemGen := rapid.IntRange(0, 12)

		removeOrder := func(v int) {
			if idx := slices.Index(order, v); idx >= 0 {
				order = slices.Delete(order, idx, idx+1)
			}
		}

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				proptest.Equal(t, "Size", s.Size(), len(order))
				proptest.Equal(t, "Empty", s.Empty(), len(order) == 0)
				if bounded {
					proptest.True(t, "Size <= maxElements", s.Size() <= limit)
				}
				proptest.SliceEqual(t, "All", proptest.CollectSeq(s.All()), order)
				rev := slices.Clone(order)
				slices.Reverse(rev)
				proptest.SliceEqual(t, "Backward", proptest.CollectSeq(s.Backward()), rev)
				if len(order) > 0 {
					proptest.Equal(t, "First", s.First(), order[0])
					proptest.Equal(t, "Last", s.Last(), order[len(order)-1])
				}
				proptest.Equal(t, "String", s.String(), fmt.Sprint(order))
			},
			"Add": func(t *rapid.T) {
				v := elemGen.Draw(t, "v")
				s.Add(v)
				if idx := slices.Index(order, v); idx >= 0 {
					if accessOrder {
						order = append(slices.Delete(order, idx, idx+1), v)
					}
				} else {
					order = append(order, v)
					if bounded && len(order) > limit {
						order = order[1:]
					}
				}
			},
			"AddFirst": func(t *rapid.T) {
				v := elemGen.Draw(t, "v")
				s.AddFirst(v)
				removeOrder(v)
				order = append([]int{v}, order...)
				if bounded && len(order) > limit {
					order = order[:len(order)-1]
				}
			},
			"AddLast": func(t *rapid.T) {
				v := elemGen.Draw(t, "v")
				s.AddLast(v)
				removeOrder(v)
				order = append(order, v)
				if bounded && len(order) > limit {
					order = order[1:]
				}
			},
			"Contains_never_reorders": func(t *rapid.T) {
				v := elemGen.Draw(t, "v")
				proptest.Equal(t, "Contains", s.Contains(v), slices.Contains(order, v))
			},
			"PollFirst": func(t *rapid.T) {
				if len(order) == 0 {
					proptest.Panics(t, "PollFirst on empty", func() { s.PollFirst() })
					return
				}
				want := order[0]
				order = order[1:]
				proptest.Equal(t, "PollFirst", s.PollFirst(), want)
			},
			"PollLast": func(t *rapid.T) {
				if len(order) == 0 {
					proptest.Panics(t, "PollLast on empty", func() { s.PollLast() })
					return
				}
				want := order[len(order)-1]
				order = order[:len(order)-1]
				proptest.Equal(t, "PollLast", s.PollLast(), want)
			},
			"RemoveElement": func(t *rapid.T) {
				v := elemGen.Draw(t, "v")
				s.RemoveElement(v)
				removeOrder(v)
			},
			"RetainAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(elemGen, 0, 8).Draw(t, "xs")
				useSet := rapid.Bool().Draw(t, "useSet")
				if useSet {
					other := New[int]()
					other.AddAll(slices.Values(xs))
					s.RetainAll(other)
				} else {
					s.RetainAll(sliceCol[int]{items: xs})
				}
				order = slices.DeleteFunc(order, func(v int) bool {
					return !slices.Contains(xs, v)
				})
			},
			"Clear_preserves_options": func(_ *rapid.T) {
				s.Clear()
				order = nil
			},
		})
	})

	proptest.Check(t, "Options/Invalid_capacity_and_maxElements_panic", func(t *rapid.T) {
		negCap := rapid.IntRange(-1000, -1).Draw(t, "negCap")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New[int](WithCapacity(negCap))
		})
		badMax := rapid.IntRange(-1000, 0).Draw(t, "badMax")
		proptest.Panics(t, "WithMaxElements(<=0)", func() {
			New[int](WithMaxElements(badMax))
		})
	})
}
