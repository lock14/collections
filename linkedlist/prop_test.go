package linkedlist

import (
	"slices"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/arraydeque"
	"github.com/lock14/collections/arraylist"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertLinkedListInvariants[T any](t *rapid.T, l *LinkedList[T]) {
	t.Helper()
	if l.list.next == nil && l.list.prev == nil {
		proptest.Equal(t, "uninitialized size", l.size, 0)
		return
	}
	sentinel := &l.list
	proptest.True(t, "sentinel links non-nil", sentinel.next != nil && sentinel.prev != nil)
	proptest.True(t, "sentinel.next.prev == sentinel", sentinel.next.prev == sentinel)
	proptest.True(t, "sentinel.prev.next == sentinel", sentinel.prev.next == sentinel)

	if l.size == 0 {
		proptest.True(t, "empty sentinel.next == sentinel", sentinel.next == sentinel)
		proptest.True(t, "empty sentinel.prev == sentinel", sentinel.prev == sentinel)
		return
	}

	fwd := 0
	for cur := sentinel.next; cur != sentinel; cur = cur.next {
		proptest.True(t, "cur.next non-nil", cur.next != nil)
		proptest.True(t, "cur.next.prev == cur", cur.next.prev == cur)
		proptest.True(t, "cur.prev.next == cur", cur.prev.next == cur)
		fwd++
		if fwd > l.size {
			t.Fatalf("forward traversal exceeded size %d (cycle detected)", l.size)
		}
	}
	proptest.Equal(t, "forward count == size", fwd, l.size)

	bwd := 0
	for cur := sentinel.prev; cur != sentinel; cur = cur.prev {
		bwd++
		if bwd > l.size {
			t.Fatalf("backward traversal exceeded size %d (cycle detected)", l.size)
		}
	}
	proptest.Equal(t, "backward count == size", bwd, l.size)
}

func TestLinkedList_Properties(t *testing.T) {
	t.Parallel()

	proptest.List(t, proptest.ListSpec[int]{
		New:  func() collections.List[int] { return New[int]() },
		Elem: rapid.IntRange(-50, 50),
		CheckInternal: func(t *rapid.T, l collections.List[int]) {
			assertLinkedListInvariants(t, l.(*LinkedList[int]))
		},
	})

	proptest.Deque(t, proptest.DequeSpec[int]{
		New:  func() collections.Deque[int] { return New[int]() },
		Elem: rapid.IntRange(-50, 50),
		CheckInternal: func(t *rapid.T, d collections.Deque[int]) {
			assertLinkedListInvariants(t, d.(*LinkedList[int]))
		},
	})

	proptest.Check(t, "Nodes/Unlinked_pointer_nodes_zeroed_for_GC", func(t *rapid.T) {
		l := New[*int]()
		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertLinkedListInvariants(t, l)
				proptest.True(t, "sentinel data nil", l.list.data == nil)
			},
			"PushFront": func(t *rapid.T) {
				v := rapid.Int().Draw(t, "v")
				l.PushFront(&v)
			},
			"PushBack": func(t *rapid.T) {
				v := rapid.Int().Draw(t, "v")
				l.PushBack(&v)
			},
			"PopFront_zeros_unlinked_node": func(t *rapid.T) {
				if l.Len() == 0 {
					return
				}
				victim := l.list.next
				_, _ = l.PopFront()
				proptest.True(t, "unlinked front prev nil", victim.prev == nil)
				proptest.True(t, "unlinked front next nil", victim.next == nil)
				proptest.True(t, "unlinked front data nil", victim.data == nil)
			},
			"PopBack_zeros_unlinked_node": func(t *rapid.T) {
				if l.Len() == 0 {
					return
				}
				victim := l.list.prev
				_, _ = l.PopBack()
				proptest.True(t, "unlinked back prev nil", victim.prev == nil)
				proptest.True(t, "unlinked back next nil", victim.next == nil)
				proptest.True(t, "unlinked back data nil", victim.data == nil)
			},
			"Insert": func(t *rapid.T) {
				idx := rapid.IntRange(0, l.Len()).Draw(t, "idx")
				v := rapid.Int().Draw(t, "v")
				l.Insert(idx, &v)
			},
			"RemoveAt_zeros_unlinked_node": func(t *rapid.T) {
				if l.Len() == 0 {
					return
				}
				idx := rapid.IntRange(0, l.Len()-1).Draw(t, "idx")
				victim := l.get(idx)
				_ = l.RemoveAt(idx)
				proptest.True(t, "unlinked RemoveAt prev nil", victim.prev == nil)
				proptest.True(t, "unlinked RemoveAt next nil", victim.next == nil)
				proptest.True(t, "unlinked RemoveAt data nil", victim.data == nil)
			},
			"Clear": func(_ *rapid.T) {
				l.Clear()
			},
		})
	})

	proptest.Check(t, "SelfAddAll/All_and_Backward_safe_self_concatenation", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 20).Draw(t, "xs")

		l1 := New[int]()
		l1.AddAll(slices.Values(xs))
		l1.AddAll(l1.All())
		assertLinkedListInvariants(t, l1)
		proptest.SliceEqual(t, "AddAll(All)", proptest.CollectSeq(l1.All()), append(slices.Clone(xs), xs...))

		l2 := New[int]()
		l2.AddAll(slices.Values(xs))
		l2.AddAll(l2.Backward())
		assertLinkedListInvariants(t, l2)
		rev := slices.Clone(xs)
		slices.Reverse(rev)
		proptest.SliceEqual(t, "AddAll(Backward)", proptest.CollectSeq(l2.All()), append(slices.Clone(xs), rev...))
	})

	proptest.Check(t, "Traversal/Bidirectional_Get_Set_midpoint_split", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-100, 100), 1, 50).Draw(t, "xs")
		l := New[int]()
		l.AddAll(slices.Values(xs))
		for i, want := range xs {
			proptest.Equal(t, "Get(i)", l.Get(i), want)
		}
		for i := range xs {
			nv := xs[i] + 1
			l.Set(i, nv)
			xs[i] = nv
		}
		assertLinkedListInvariants(t, l)
		proptest.SliceEqual(t, "All after Set across midpoint", proptest.CollectSeq(l.All()), xs)
	})

	proptest.Check(t, "ZeroValue/Untouched_reads_iterators_comma_ok_and_lazy_init", func(t *rapid.T) {
		var l LinkedList[int]
		assertLinkedListInvariants(t, &l)
		proptest.Equal(t, "untouched Len", l.Len(), 0)
		proptest.Equal(t, "untouched String", l.String(), "[]")
		proptest.SliceEqual(t, "untouched All", proptest.CollectSeq(l.All()), nil)
		proptest.SliceEqual(t, "untouched Backward", proptest.CollectSeq(l.Backward()), nil)
		proptest.Panics(t, "untouched Get(0)", func() { l.Get(0) })
		proptest.Panics(t, "untouched Set(0)", func() { l.Set(0, 1) })
		_, ok := l.PeekFront()
		proptest.False(t, "untouched PeekFront", ok)
		_, ok = l.PeekBack()
		proptest.False(t, "untouched PeekBack", ok)
		_, ok = l.PopFront()
		proptest.False(t, "untouched PopFront", ok)
		_, ok = l.PopBack()
		proptest.False(t, "untouched PopBack", ok)

		xs := rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 20).Draw(t, "xs")
		for i, x := range xs {
			if i%2 == 0 {
				l.PushFront(x)
			} else {
				l.PushBack(x)
			}
			assertLinkedListInvariants(t, &l)
		}
		proptest.Equal(t, "Len", l.Len(), len(xs))
	})

	proptest.Check(t, "Isomorphism/Matches_ArrayDeque_on_all_Deque_operations", func(t *rapid.T) {
		ll := New[int]()
		ad := arraydeque.New[int](arraydeque.WithCapacity(4))
		elemGen := rapid.IntRange(-40, 40)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				proptest.Equal(t, "Len", ll.Len(), ad.Len())
				proptest.SliceEqual(t, "All", proptest.CollectSeq(ll.All()), proptest.CollectSeq(ad.All()))
				proptest.SliceEqual(t, "Backward", proptest.CollectSeq(ll.Backward()), proptest.CollectSeq(ad.Backward()))
				proptest.Equal(t, "String", ll.String(), ad.String())
				if ll.Len() > 0 {
					lf, _ := ll.PeekFront()
					af, _ := ad.PeekFront()
					lb, _ := ll.PeekBack()
					ab, _ := ad.PeekBack()
					proptest.Equal(t, "PeekFront", lf, af)
					proptest.Equal(t, "PeekBack", lb, ab)
				}
			},
			"PushFront": func(t *rapid.T) {
				v := elemGen.Draw(t, "v")
				ll.PushFront(v)
				ad.PushFront(v)
			},
			"PushBack": func(t *rapid.T) {
				v := elemGen.Draw(t, "v")
				ll.PushBack(v)
				ad.PushBack(v)
			},
			"AddAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(elemGen, 0, 6).Draw(t, "xs")
				ll.AddAll(slices.Values(xs))
				ad.AddAll(slices.Values(xs))
			},
			"PopFront": func(t *rapid.T) {
				if ll.Len() == 0 {
					return
				}
				lv, lok := ll.PopFront()
				av, aok := ad.PopFront()
				proptest.Equal(t, "PopFront ok", lok, aok)
				proptest.Equal(t, "PopFront", lv, av)
			},
			"PopBack": func(t *rapid.T) {
				if ll.Len() == 0 {
					return
				}
				lv, lok := ll.PopBack()
				av, aok := ad.PopBack()
				proptest.Equal(t, "PopBack ok", lok, aok)
				proptest.Equal(t, "PopBack", lv, av)
			},
			"Clear": func(_ *rapid.T) {
				ll.Clear()
				ad.Clear()
			},
		})
	})

	proptest.Check(t, "Isomorphism/Matches_ArrayList_on_List_operations", func(t *rapid.T) {
		ll := New[int]()
		sw := arraylist.New[int]()
		elemGen := rapid.IntRange(-40, 40)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				proptest.Equal(t, "Len", ll.Len(), sw.Len())
				proptest.SliceEqual(t, "All", proptest.CollectSeq(ll.All()), proptest.CollectSeq(sw.All()))
				proptest.SliceEqual(t, "Backward", proptest.CollectSeq(ll.Backward()), proptest.CollectSeq(sw.Backward()))
				proptest.Equal(t, "String", ll.String(), sw.String())
				for i := range ll.Len() {
					proptest.Equal(t, "Get(i)", ll.Get(i), sw.Get(i))
				}
			},
			"PushBack": func(t *rapid.T) {
				v := elemGen.Draw(t, "v")
				ll.PushBack(v)
				sw.PushBack(v)
			},
			"Set": func(t *rapid.T) {
				if ll.Len() == 0 {
					return
				}
				idx := rapid.IntRange(0, ll.Len()-1).Draw(t, "idx")
				v := elemGen.Draw(t, "v")
				ll.Set(idx, v)
				sw.Set(idx, v)
			},
			"Insert": func(t *rapid.T) {
				idx := rapid.IntRange(0, ll.Len()).Draw(t, "idx")
				v := elemGen.Draw(t, "v")
				ll.Insert(idx, v)
				sw.Insert(idx, v)
			},
			"RemoveAt": func(t *rapid.T) {
				if ll.Len() == 0 {
					return
				}
				idx := rapid.IntRange(0, ll.Len()-1).Draw(t, "idx")
				proptest.Equal(t, "RemoveAt", ll.RemoveAt(idx), sw.RemoveAt(idx))
			},
			"Clear": func(_ *rapid.T) {
				ll.Clear()
				sw.Clear()
			},
		})
	})
}

func TestLinkedList_Complexity(t *testing.T) {
	const n = 10_000
	l := New[int]()
	for i := range n {
		l.PushBack(i)
	}

	var sink int
	var sinkOK bool
	proptest.AssertZeroAllocs(t, "PeekFront", func() { sink, sinkOK = l.PeekFront() })
	proptest.AssertZeroAllocs(t, "PeekBack", func() { sink, sinkOK = l.PeekBack() })
	proptest.AssertZeroAllocs(t, "Get_Ends", func() { sink = l.Get(0) + l.Get(n-1) })
	proptest.AssertZeroAllocs(t, "Set_Front", func() { l.Set(0, 7) })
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
	proptest.AssertMaxAllocs(t, "PushBack_SingleNodeAlloc", 1, func() {
		l.PushBack(1)
		sink, sinkOK = l.PopBack()
	})
	proptest.AssertMaxAllocs(t, "Insert_RemoveAt_Middle_SingleNodeAlloc", 1, func() {
		l.Insert(5, 42)
		sink = l.RemoveAt(5)
	})
	_, _ = sink, sinkOK
}

func TestLinkedList_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	var sinkOK bool
	proptest.AssertBigO(t, "PushBack_PopFront", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		l := New[int]()
		for i := range n {
			l.PushBack(i)
		}
		return func(iters int) {
			for i := range iters {
				l.PushBack(i)
				sink, sinkOK = l.PopFront()
			}
		}
	})

	proptest.AssertBigO(t, "PeekFront", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		l := New[int]()
		for i := range n {
			l.PushBack(i)
		}
		return func(iters int) {
			for range iters {
				sink, sinkOK = l.PeekFront()
			}
		}
	})

	proptest.AssertBigO(t, "Get_Midpoint", proptest.BigON, proptest.StandardSizes, func(n int) func(int) {
		l := New[int]()
		for i := range n {
			l.PushBack(i)
		}
		return func(iters int) {
			for range iters {
				sink = l.Get(n / 2)
			}
		}
	})
	_, _ = sink, sinkOK
}
