package linkedlist

import (
	"iter"
	"slices"
	"testing"

	"github.com/lock14/collections"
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

	proptest.MutableList(t, proptest.ListSpec[int]{
		New:            func() collections.MutableList[int] { return New[int]() },
		Elem:           rapid.IntRange(-50, 50),
		RemoveFromBack: false,
		CheckInternal: func(t *rapid.T, l collections.MutableList[int]) {
			assertLinkedListInvariants(t, l.(*LinkedList[int]))
		},
	})

	proptest.MutableDeque(t, proptest.DequeSpec[int]{
		New:      func() collections.MutableDeque[int] { return New[int]() },
		Elem:     rapid.IntRange(-50, 50),
		Backward: func(d collections.MutableDeque[int]) iter.Seq[int] { return d.(*LinkedList[int]).Backward() },
		CheckInternal: func(t *rapid.T, d collections.MutableDeque[int]) {
			assertLinkedListInvariants(t, d.(*LinkedList[int]))
		},
	})

	proptest.MutableStack(t, proptest.StackSpec[int]{
		New:  func() collections.MutableStack[int] { return New[int]() },
		Elem: rapid.IntRange(-50, 50),
		CheckInternal: func(t *rapid.T, s collections.MutableStack[int]) {
			assertLinkedListInvariants(t, s.(*LinkedList[int]))
		},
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

	proptest.Check(t, "ZeroValue/Matches_New_behavior", func(t *rapid.T) {
		var l LinkedList[int]
		assertLinkedListInvariants(t, &l)
		xs := rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 25).Draw(t, "xs")
		for i, x := range xs {
			if i%2 == 0 {
				l.AddFront(x)
			} else {
				l.AddBack(x)
			}
			assertLinkedListInvariants(t, &l)
		}
		proptest.Equal(t, "Size", l.Size(), len(xs))
	})
}
