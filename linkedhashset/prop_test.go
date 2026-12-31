package linkedhashset

import (
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertLinkedHashSetInvariants[T comparable](t *rapid.T, s *LinkedHashSet[T]) {
	t.Helper()
	proptest.True(t, "bulk flags quiescent", !s.inBulk && !s.selfIter)
	if s.head == 0 || s.tail == 0 {
		proptest.Equal(t, "empty head == 0", s.head, int32(0))
		proptest.Equal(t, "empty tail == 0", s.tail, int32(0))
		proptest.Equal(t, "empty len == 0", len(s.hashtable), 0)
	}
	seen := make([][pageSize]bool, len(s.pages))
	pageLive := make([]int, len(s.pages))
	live := 0
	var prev int32
	for cur := s.head; cur != 0; {
		raw := cur - 1
		pid := int(raw >> pageShift)
		slot := int(raw & pageMask)
		proptest.True(t, "live pid in range", pid >= 0 && pid < len(s.pages))
		p := s.pages[pid]
		proptest.True(t, "live page non-nil", p != nil)
		proptest.True(t, "live slot < used", slot < int(p.used))
		proptest.False(t, "no cycle in live list", seen[pid][slot])
		seen[pid][slot] = true
		pageLive[pid]++
		e := p.entries[slot]
		proptest.Equal(t, "prev back-link", e.prev, prev)
		proptest.Equal(t, "hashtable points to slot", s.hashtable[e.key], cur)
		prev = cur
		cur = e.next
		live++
	}
	proptest.Equal(t, "tail matches last live slot", prev, s.tail)
	proptest.Equal(t, "live count == len(hashtable)", live, len(s.hashtable))

	active := 0
	for pid, p := range s.pages {
		if p == nil {
			continue
		}
		active++
		proptest.Equal(t, "page live matches walk", int(p.live), pageLive[pid])
		pageFree := 0
		for cur := p.freeHead; cur != 0; {
			slot := int(cur - 1)
			proptest.True(t, "free slot < used", slot >= 0 && slot < int(p.used))
			proptest.False(t, "free slot disjoint and acyclic", seen[pid][slot])
			seen[pid][slot] = true
			cur = uint8(p.entries[slot].next)
			pageFree++
		}
		proptest.Equal(t, "page live + free == used", int(p.live)+pageFree, int(p.used))
	}
	proptest.Equal(t, "activePages matches non-nil pages", s.activePages, active)

	inFreeQueue := make([]bool, len(s.pages))
	for _, pid := range s.freePages {
		proptest.True(t, "freePages pid in range", pid >= 0 && int(pid) < len(s.pages))
		proptest.False(t, "freePages no duplicates", inFreeQueue[pid])
		inFreeQueue[pid] = true
		if p := s.pages[pid]; p != nil {
			proptest.True(t, "queued non-nil page marked inFree", p.inFree)
		}
	}
	for pid, p := range s.pages {
		if p == nil || p.used < pageSize || p.freeHead != 0 {
			proptest.True(t, "reusable page is in freePages", inFreeQueue[pid])
		} else {
			proptest.False(t, "full page not marked inFree", p.inFree)
		}
	}
}

func TestLinkedHashSet_Properties(t *testing.T) {
	t.Parallel()

	proptest.SequencedSet(t, proptest.SequencedSetSpec[*LinkedHashSet[int], int]{
		New:  func() *LinkedHashSet[int] { return New[int]() },
		Elem: rapid.IntRange(-40, 40),
		CheckInternal: func(t *rapid.T, s *LinkedHashSet[int]) {
			assertLinkedHashSetInvariants(t, s)
		},
	})

	proptest.Check(t, "LinkedHashSet/ZeroValue_safe", func(t *rapid.T) {
		var s LinkedHashSet[int]
		proptest.Equal(t, "zero Len", s.Len(), 0)
		proptest.Equal(t, "zero String", s.String(), "[]")
		x := rapid.IntRange(-10, 10).Draw(t, "x")
		s.Add(x)
		proptest.True(t, "Has(x)", s.Has(x))
		s.Delete(x)
		proptest.False(t, "Has(x) after Delete", s.Has(x))
	})

	wEv := proptest.NewWitness(t, "evicted", "no_evict")
	proptest.Check(t, "LinkedHashSet/AddEvict_LRU", func(t *rapid.T) {
		limit := rapid.IntRange(1, 8).Draw(t, "limit")
		s := NewLRU[int](limit, WithCapacity(limit))
		var order []int
		xs := rapid.SliceOfN(rapid.IntRange(0, 15), 1, 30).Draw(t, "xs")
		for _, x := range xs {
			idx := slices.Index(order, x)
			wantEvicted := false
			var wantEv int
			if idx >= 0 {
				order = append(slices.Delete(order, idx, idx+1), x)
			} else {
				if len(order) == limit {
					wantEvicted = true
					wantEv = order[0]
					order = order[1:]
				}
				order = append(order, x)
			}
			ev, evicted := s.AddEvict(x)
			assertLinkedHashSetInvariants(t, s)
			proptest.Equal(t, "evicted", evicted, wantEvicted)
			if wantEvicted {
				wEv.Hit("evicted")
				proptest.Equal(t, "evicted elem", ev, wantEv)
			} else {
				wEv.Hit("no_evict")
			}
			proptest.True(t, "Has(x) after AddEvict", s.Has(x))
			proptest.True(t, "Len <= limit", s.Len() <= limit)
			proptest.SliceEqual(t, "All matches LRU order", slices.Collect(s.All()), order)
		}
	})
	wEv.Verify()
}

func TestLinkedHashSet_Complexity(t *testing.T) {
	s := New[int](WithCapacity(1000), WithAccessOrder())
	other := New[int](WithCapacity(1000))
	for i := range 1000 {
		s.Add(i)
		other.Add(i)
	}
	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Has", func() { sinkBool = s.Has(500) })
	if !sinkBool {
		t.Fatal("expected Has(500) hit")
	}
	proptest.AssertZeroAllocs(t, "First_and_Last", func() {
		f, ok := s.First()
		sink = f
		sinkBool = ok
		l, ok := s.Last()
		sink = l
		sinkBool = ok
	})
	proptest.AssertZeroAllocs(t, "Intersect_Set", func() { s.Intersect(other) })
	proptest.AssertZeroAllocs(t, "Difference_Empty", func() { s.Difference(nil) })
	proptest.AssertZeroAllocs(t, "Equal_Set", func() { sinkBool = s.Equal(other) })
	proptest.AssertZeroAllocs(t, "DeleteFunc_NoMatch", func() { s.DeleteFunc(func(int) bool { return false }) })
	proptest.AssertZeroAllocs(t, "RetainFunc_AllMatch", func() { s.RetainFunc(func(int) bool { return true }) })
	proptest.AssertZeroAllocsIter(t, "All_EarlyBreak", func() int {
		n := 0
		for v := range s.All() {
			sink = v
			n++
			break
		}
		return n
	})
	proptest.AssertZeroAllocsIter(t, "Backward_EarlyBreak", func() int {
		n := 0
		for v := range s.Backward() {
			sink = v
			n++
			break
		}
		return n
	})
	_, _ = sink, sinkBool
}

func TestLinkedHashSet_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sinkBool bool
	proptest.AssertBigO(t, "Has", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		s := New[int](WithCapacity(n))
		for i := range n {
			s.Add(i)
		}
		return func(iters int) {
			for i := range iters {
				sinkBool = s.Has(i % n)
			}
		}
	})
	_ = sinkBool
}
