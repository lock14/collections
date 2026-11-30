package treeset

import (
	"cmp"
	"math"
	"slices"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/bitset"
	"github.com/lock14/collections/comparator"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func TestTreeSet_Properties(t *testing.T) {
	t.Parallel()

	t.Run("DefaultDegree", func(t *testing.T) {
		proptest.MutableNavigableSet(t, proptest.NavigableSetSpec[int]{
			New:     func() collections.MutableNavigableSet[int] { return NewOrdered[int]() },
			Elem:    rapid.IntRange(-40, 40),
			Query:   rapid.IntRange(-50, 50),
			Compare: cmp.Compare[int],
		})
	})

	t.Run("Degree2_MinimumBTree", func(t *testing.T) {
		proptest.MutableNavigableSet(t, proptest.NavigableSetSpec[int]{
			New:     func() collections.MutableNavigableSet[int] { return NewOrdered[int](WithDegree[int](2)) },
			Elem:    rapid.IntRange(-40, 40),
			Query:   rapid.IntRange(-50, 50),
			Compare: cmp.Compare[int],
		})
	})

	t.Run("ReverseComparator_Degree3", func(t *testing.T) {
		rev := comparator.Reverse(comparator.NaturalOrder[int]())
		proptest.MutableNavigableSet(t, proptest.NavigableSetSpec[int]{
			New: func() collections.MutableNavigableSet[int] {
				return New[int](WithComparator(rev), WithDegree[int](3))
			},
			Elem:    rapid.IntRange(-40, 40),
			Query:   rapid.IntRange(-50, 50),
			Compare: rev,
		})
	})

	proptest.Check(t, "EquivalenceClasses/Retains_original_representative_and_matches_by_comparator", func(t *rapid.T) {
		type item struct {
			key int
			tag string
		}
		byKey := func(a, b item) int { return cmp.Compare(a.key, b.key) }
		s := New[item](WithComparator(byKey), WithDegree[item](2))

		k := rapid.IntRange(-20, 20).Draw(t, "k")
		s.Add(item{key: k, tag: "first"})
		s.Add(item{key: k, tag: "second"})
		proptest.Equal(t, "Size", s.Size(), 1)
		proptest.Equal(t, "First retains original tag", s.First().tag, "first")
		proptest.True(t, "Contains matches equivalent", s.Contains(item{key: k, tag: "probe"}))

		fl, okF := s.Floor(item{key: k, tag: "probe"})
		proptest.True(t, "Floor ok", okF)
		proptest.Equal(t, "Floor tag", fl.tag, "first")
		cl, okC := s.Ceiling(item{key: k, tag: "probe"})
		proptest.True(t, "Ceiling ok", okC)
		proptest.Equal(t, "Ceiling tag", cl.tag, "first")

		s.RemoveElement(item{key: k, tag: "other"})
		proptest.True(t, "RemoveElement deletes by comparator equivalence", s.Empty())
	})

	proptest.Check(t, "NonComparable/Slice_elements_ordered_by_slices_Compare", func(t *rapid.T) {
		xss := rapid.SliceOfN(rapid.SliceOfN(rapid.IntRange(-5, 5), 0, 5), 0, 25).Draw(t, "xss")
		s := New[[]int](WithComparator(slices.Compare[[]int]), WithDegree[[]int](2))
		for _, xs := range xss {
			s.Add(xs)
		}
		got := proptest.CollectSeq(s.All())
		for i := 1; i < len(got); i++ {
			proptest.True(t, "strictly ascending slices", slices.Compare(got[i-1], got[i]) < 0)
		}
	})

	proptest.Check(t, "Ordering/Float64_NaN_and_signed_zero_deduplication", func(t *rapid.T) {
		special := rapid.SampledFrom([]float64{
			math.NaN(), math.Inf(-1), -1.0, math.Copysign(0, -1), 0.0, 1.0, math.Inf(1),
		})
		xs := rapid.SliceOfN(rapid.OneOf(special, rapid.Float64Range(-10, 10)), 0, 25).Draw(t, "xs")
		s := NewOrdered[float64](WithDegree[float64](2))
		s.AddAll(slices.Values(xs))

		got := proptest.CollectSeq(s.All())
		for i := 1; i < len(got); i++ {
			proptest.True(t, "strictly ascending under cmp.Compare", cmp.Compare(got[i-1], got[i]) < 0)
		}
	})

	proptest.Check(t, "BTree/Degree2_absent_RemoveElement_preserves_set", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-40, 40), 0, 40).Draw(t, "xs")
		s := NewOrdered[int](WithDegree[int](2))
		s.AddAll(slices.Values(xs))
		before := proptest.CollectSeq(s.All())

		// Removing absent elements triggers top-down proactive fill or merge
		// without altering logical set contents.
		for range 10 {
			probe := rapid.IntRange(-60, 60).Draw(t, "probe")
			if !s.Contains(probe) {
				s.RemoveElement(probe)
				proptest.SliceEqual(t, "unchanged after absent RemoveElement", proptest.CollectSeq(s.All()), before)
			}
		}
	})

	proptest.Check(t, "Isomorphism/Matches_BitSet_on_all_NavigableSet_operations", func(t *rapid.T) {
		ts := NewOrdered[int](WithDegree[int](2))
		bs := bitset.New()
		elemGen := rapid.IntRange(0, 200)
		queryGen := rapid.IntRange(-10, 220)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				proptest.Equal(t, "Size", ts.Size(), bs.Size())
				proptest.Equal(t, "Empty", ts.Empty(), bs.Empty())
				proptest.SliceEqual(t, "All", proptest.CollectSeq(ts.All()), proptest.CollectSeq(bs.All()))
				proptest.SliceEqual(t, "Backward", proptest.CollectSeq(ts.Backward()), proptest.CollectSeq(bs.Backward()))
				proptest.Equal(t, "String", ts.String(), bs.String())
				if !ts.Empty() {
					proptest.Equal(t, "First", ts.First(), bs.First())
					proptest.Equal(t, "Last", ts.Last(), bs.Last())
				}
			},
			"Add": func(t *rapid.T) {
				v := elemGen.Draw(t, "v")
				ts.Add(v)
				bs.Add(v)
			},
			"AddAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(elemGen, 0, 8).Draw(t, "xs")
				ts.AddAll(slices.Values(xs))
				bs.AddAll(slices.Values(xs))
			},
			"RemoveElement": func(t *rapid.T) {
				v := elemGen.Draw(t, "v")
				ts.RemoveElement(v)
				bs.RemoveElement(v)
			},
			"PollFirst": func(t *rapid.T) {
				if ts.Empty() {
					return
				}
				proptest.Equal(t, "PollFirst", ts.PollFirst(), bs.PollFirst())
			},
			"PollLast": func(t *rapid.T) {
				if ts.Empty() {
					return
				}
				proptest.Equal(t, "PollLast", ts.PollLast(), bs.PollLast())
			},
			"Proximity_and_Range": func(t *rapid.T) {
				q := queryGen.Draw(t, "q")
				tl, tokL := ts.Lower(q)
				bl, bokL := bs.Lower(q)
				proptest.Equal(t, "Lower ok", tokL, bokL)
				if tokL {
					proptest.Equal(t, "Lower val", tl, bl)
				}
				tf, tokF := ts.Floor(q)
				bf, bokF := bs.Floor(q)
				proptest.Equal(t, "Floor ok", tokF, bokF)
				if tokF {
					proptest.Equal(t, "Floor val", tf, bf)
				}
				tc, tokC := ts.Ceiling(q)
				bc, bokC := bs.Ceiling(q)
				proptest.Equal(t, "Ceiling ok", tokC, bokC)
				if tokC {
					proptest.Equal(t, "Ceiling val", tc, bc)
				}
				th, tokH := ts.Higher(q)
				bh, bokH := bs.Higher(q)
				proptest.Equal(t, "Higher ok", tokH, bokH)
				if tokH {
					proptest.Equal(t, "Higher val", th, bh)
				}

				a := queryGen.Draw(t, "a")
				b := queryGen.Draw(t, "b")
				proptest.SliceEqual(t, "From", proptest.CollectSeq(ts.From(a)), proptest.CollectSeq(bs.From(a)))
				proptest.SliceEqual(t, "To", proptest.CollectSeq(ts.To(a)), proptest.CollectSeq(bs.To(a)))
				proptest.SliceEqual(t, "Between", proptest.CollectSeq(ts.Between(a, b)), proptest.CollectSeq(bs.Between(a, b)))
			},
			"Clear": func(_ *rapid.T) {
				ts.Clear()
				bs.Clear()
			},
		})
	})

	proptest.Check(t, "Options/Precedence_slice_isolation_and_panics", func(t *rapid.T) {
		badDeg := rapid.IntRange(-100, 1).Draw(t, "badDeg")
		proptest.Panics(t, "NewOrdered WithDegree(<2)", func() {
			NewOrdered[int](WithDegree[int](badDeg))
		})
		proptest.Panics(t, "New without comparator", func() {
			New[int]()
		})
		proptest.Panics(t, "NewOrdered WithComparator(nil)", func() {
			NewOrdered[int](WithComparator[int](nil))
		})

		// Caller option slice with spare capacity is not mutated by NewOrdered,
		// and custom comparator overrides default natural order.
		rev := comparator.Reverse(comparator.NaturalOrder[int]())
		opts := make([]Option[int], 1, 4)
		opts[0] = WithComparator(rev)
		s := NewOrdered[int](opts...)
		proptest.Equal(t, "caller opts len unchanged", len(opts), 1)
		s.Add(1)
		s.Add(2)
		proptest.SliceEqual(t, "WithComparator overrides NewOrdered", proptest.CollectSeq(s.All()), []int{2, 1})
	})
}

func TestTreeSet_Complexity(t *testing.T) {
	const n = 100_000
	cmpFn, calls := proptest.CountingComparator(cmp.Compare[int])
	s := New[int](WithComparator[int](cmpFn))
	for i := range n {
		s.Add(i * 2)
	}

	*calls = 0
	_ = s.Contains(n - 2)
	proptest.AssertMaxCalls(t, "Contains_100k", *calls, 35)

	*calls = 0
	for range s.Between(40_000, 40_040) {
	}
	proptest.AssertMaxCalls(t, "Between_k20_of_100k", *calls, 80)

	// Verify AddAll performs a single B-tree pass per item (matching loop Add)
	// rather than double-searching via Contains and Add.
	cmp1, calls1 := proptest.CountingComparator(cmp.Compare[int])
	cmp2, calls2 := proptest.CountingComparator(cmp.Compare[int])
	s1 := New[int](WithComparator[int](cmp1))
	s2 := New[int](WithComparator[int](cmp2))
	batch := make([]int, 1_000)
	for i := range batch {
		batch[i] = i * 3
	}
	s1.AddAll(slices.Values(batch))
	for _, v := range batch {
		s2.Add(v)
	}
	if *calls1 != *calls2 {
		t.Fatalf("AddAll comparisons (%d) != loop Add comparisons (%d)", *calls1, *calls2)
	}

	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Contains", func() { sinkBool = s.Contains(1024) })
	proptest.AssertZeroAllocs(t, "First_and_Last", func() { sink = s.First() + s.Last() })
	proptest.AssertZeroAllocsIter(t, "All_EarlyBreak", func() {
		for v := range s.All() {
			sink = v
			break
		}
	})
	_, _ = sink, sinkBool
}

func TestTreeSet_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sinkBool bool
	var sink int
	proptest.AssertBigO(t, "Contains", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		s := NewOrdered[int]()
		for i := range n {
			s.Add(i * 2)
		}
		return func(iters int) {
			for i := range iters {
				sinkBool = s.Contains((i % n) * 2)
			}
		}
	})

	proptest.AssertBigO(t, "Between_Window20", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		s := NewOrdered[int]()
		for i := range n {
			s.Add(i)
		}
		mid := n / 2
		return func(iters int) {
			for range iters {
				sum := 0
				for v := range s.Between(mid, mid+20) {
					sum += v
				}
				sink = sum
			}
		}
	})
	_, _ = sink, sinkBool
}
