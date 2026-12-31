package linkedhashset

import (
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func TestLinkedHashSet_Properties(t *testing.T) {
	t.Parallel()

	proptest.SequencedSet(t, proptest.SequencedSetSpec[*LinkedHashSet[int], int]{
		New:  func() *LinkedHashSet[int] { return New[int]() },
		Elem: rapid.IntRange(-40, 40),
		CheckInternal: func(t *rapid.T, s *LinkedHashSet[int]) {
			proptest.True(t, "bulk flags quiescent", !s.inBulk && !s.selfIter)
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
