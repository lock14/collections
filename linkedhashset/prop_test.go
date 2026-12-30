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
		CheckInternal: func(t *rapid.T, s collections.MutableSequencedSet[int]) {
			lhs := s.(*LinkedHashSet[int])
			proptest.True(t, "bulk flags quiescent", !lhs.inBulk && !lhs.selfIter)
		},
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
			limit = rapid.IntRange(1, 6).Draw(t, "maxElements")
			opts = append(opts, WithMaxElements(limit))
		}

		s := New[int](opts...)
		var order []int
		elemGen := rapid.IntRange(0, 10)

		removeOrder := func(v int) {
			if idx := slices.Index(order, v); idx >= 0 {
				order = slices.Delete(order, idx, idx+1)
			}
		}
		modelAdd := func(v int) {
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
		}

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				proptest.True(t, "bulk flags quiescent", !s.inBulk && !s.selfIter)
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
				modelAdd(v)
			},
			"AddAll_including_overflow": func(t *rapid.T) {
				xs := rapid.SliceOfN(elemGen, 0, 12).Draw(t, "xs")
				s.AddAll(slices.Values(xs))
				for _, x := range xs {
					modelAdd(x)
				}
			},
			"Self_AddAll_All": func(_ *rapid.T) {
				snap := slices.Clone(order)
				s.AddAll(s.All())
				for _, x := range snap {
					modelAdd(x)
				}
			},
			"Self_AddAll_Backward": func(_ *rapid.T) {
				snap := slices.Clone(order)
				slices.Reverse(snap)
				s.AddAll(s.Backward())
				for _, x := range snap {
					modelAdd(x)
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
			"ReadOnly_never_reorders": func(t *rapid.T) {
				v := elemGen.Draw(t, "v")
				proptest.Equal(t, "Contains", s.Contains(v), slices.Contains(order, v))
				_ = s.ContainsAll(sliceCol[int]{items: order})
				if len(order) > 0 {
					_ = s.First()
					_ = s.Last()
				}
				_ = proptest.CollectSeq(s.All())
				_ = proptest.CollectSeq(s.Backward())
				_ = s.String()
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
			"Remove": func(t *rapid.T) {
				if len(order) == 0 {
					proptest.Panics(t, "Remove on empty", func() { s.Remove() })
					return
				}
				want := order[0]
				order = order[1:]
				proptest.Equal(t, "Remove", s.Remove(), want)
			},
			"RemoveElement": func(t *rapid.T) {
				v := elemGen.Draw(t, "v")
				s.RemoveElement(v)
				removeOrder(v)
			},
			"RemoveAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(elemGen, 0, 6).Draw(t, "xs")
				s.RemoveAll(sliceCol[int]{items: xs})
				order = slices.DeleteFunc(order, func(v int) bool {
					return slices.Contains(xs, v)
				})
			},
			"RetainAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(elemGen, 0, 8).Draw(t, "xs")
				if rapid.Bool().Draw(t, "useSet") {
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

	proptest.Check(t, "Iteration/RemoveElement_current_during_All_and_Backward", func(t *rapid.T) {
		xs := rapid.SliceOfNDistinct(rapid.IntRange(-40, 40), 0, 20, rapid.ID[int]).Draw(t, "xs")
		s := New[int]()
		s.AddAll(slices.Values(xs))

		var visited []int
		for v := range s.All() {
			visited = append(visited, v)
			if v%2 == 0 {
				s.RemoveElement(v)
			}
		}
		proptest.SliceEqual(t, "visited all during forward delete", visited, xs)

		var remain []int
		for _, x := range xs {
			if x%2 != 0 {
				remain = append(remain, x)
			}
		}
		slices.Reverse(remain)
		var visitedBack []int
		for v := range s.Backward() {
			visitedBack = append(visitedBack, v)
			s.RemoveElement(v)
		}
		proptest.SliceEqual(t, "visited remaining during backward delete", visitedBack, remain)
		proptest.True(t, "empty after removing all", s.Empty())
	})

	proptest.Check(t, "Options/Capacity_independence_precedence_and_panics", func(t *rapid.T) {
		// WithCapacity preallocates without bounding Size.
		capHint := rapid.IntRange(0, 4).Draw(t, "capHint")
		s := New[int](WithCapacity(capHint))
		for i := range 12 {
			s.Add(i)
		}
		proptest.Equal(t, "WithCapacity does not evict", s.Size(), 12)

		// Last option wins between WithAccessOrder and WithInsertionOrder.
		sIns := New[int](WithAccessOrder(), WithInsertionOrder())
		sIns.Add(1)
		sIns.Add(2)
		sIns.Add(1)
		proptest.SliceEqual(t, "WithInsertionOrder overrides", proptest.CollectSeq(sIns.All()), []int{1, 2})

		sAcc := New[int](WithInsertionOrder(), WithAccessOrder())
		sAcc.Add(1)
		sAcc.Add(2)
		sAcc.Add(1)
		proptest.SliceEqual(t, "WithAccessOrder overrides", proptest.CollectSeq(sAcc.All()), []int{2, 1})

		// Last WithMaxElements wins.
		sBounded := New[int](WithMaxElements(2), WithMaxElements(4))
		for i := range 6 {
			sBounded.Add(i)
		}
		proptest.Equal(t, "last WithMaxElements wins", sBounded.Size(), 4)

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

func TestLinkedHashSet_Complexity(t *testing.T) {
	s := New[int](WithCapacity(1_000), WithAccessOrder())
	other := New[int](WithCapacity(1_000))
	for i := range 1_000 {
		s.Add(i)
		other.Add(i)
	}

	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Contains_AccessOrder", func() { sinkBool = s.Contains(500) })
	proptest.AssertZeroAllocs(t, "First_and_Last", func() { sink = s.First() + s.Last() })
	proptest.AssertZeroAllocs(t, "RetainAll_Set", func() { s.RetainAll(other) })
	proptest.AssertZeroAllocsIter(t, "All_EarlyBreak", func() {
		for v := range s.All() {
			sink = v
			break
		}
	})
	proptest.AssertZeroAllocsIter(t, "Backward_EarlyBreak", func() {
		for v := range s.Backward() {
			sink = v
			break
		}
	})
	_, _ = sink, sinkBool
}

func TestLinkedHashSet_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	var sinkBool bool
	proptest.AssertBigO(t, "Contains", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		s := New[int](WithCapacity(n))
		for i := range n {
			s.Add(i)
		}
		return func(iters int) {
			for i := range iters {
				sinkBool = s.Contains(i % n)
			}
		}
	})

	proptest.AssertBigO(t, "Add_RemoveElement", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		s := New[int](WithCapacity(n + 16))
		for i := range n {
			s.Add(i)
		}
		return func(iters int) {
			for i := range iters {
				k := i % n
				s.RemoveElement(k)
				s.Add(k)
			}
		}
	})

	proptest.AssertBigO(t, "All", proptest.BigON, proptest.StandardSizes, func(n int) func(int) {
		s := New[int](WithCapacity(n))
		for i := range n {
			s.Add(i)
		}
		return func(iters int) {
			for range iters {
				sum := 0
				for v := range s.All() {
					sum += v
				}
				sink = sum
			}
		}
	})
	_, _ = sink, sinkBool
}
