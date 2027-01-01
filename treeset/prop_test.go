package treeset

import (
	"cmp"
	"math"
	"slices"
	"testing"

	"github.com/lock14/collections/bitset"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func TestTreeSet_Properties(t *testing.T) {
	t.Parallel()

	t.Run("DefaultDegree", func(t *testing.T) {
		proptest.SortedSet(t, proptest.SortedSetSpec[*TreeSet[int], int]{
			New:     func() *TreeSet[int] { return New[int]() },
			Elem:    rapid.IntRange(-40, 40),
			Query:   rapid.IntRange(-50, 50),
			Compare: cmp.Compare[int],
		})
	})

	t.Run("WideRange_MultiLeaf", func(t *testing.T) {
		proptest.SortedSet(t, proptest.SortedSetSpec[*TreeSet[int], int]{
			New:     func() *TreeSet[int] { return New[int]() },
			Elem:    rapid.IntRange(-300, 300),
			Query:   rapid.IntRange(-320, 320),
			Compare: cmp.Compare[int],
		})
	})

	t.Run("ReverseComparator", func(t *testing.T) {
		rev := func(a, b int) int { return cmp.Compare(b, a) }
		proptest.SortedSet(t, proptest.SortedSetSpec[*TreeSet[int], int]{
			New: func() *TreeSet[int] {
				return NewFunc[int](rev)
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
		s := NewFunc[item](byKey)

		k := rapid.IntRange(-20, 20).Draw(t, "k")
		s.Add(item{key: k, tag: "first"})
		s.Add(item{key: k, tag: "second"})
		proptest.Equal(t, "Len", s.Len(), 1)
		first, ok := s.First()
		proptest.True(t, "First ok", ok)
		proptest.Equal(t, "First retains original tag", first.tag, "first")
		proptest.True(t, "Has matches equivalent", s.Has(item{key: k, tag: "probe"}))

		fl, okF := s.Floor(item{key: k, tag: "probe"})
		proptest.True(t, "Floor ok", okF)
		proptest.Equal(t, "Floor tag", fl.tag, "first")
		cl, okC := s.Ceiling(item{key: k, tag: "probe"})
		proptest.True(t, "Ceiling ok", okC)
		proptest.Equal(t, "Ceiling tag", cl.tag, "first")

		s.Delete(item{key: k, tag: "other"})
		proptest.Equal(t, "Delete deletes by comparator equivalence", s.Len(), 0)
	})

	proptest.Check(t, "NonComparable/Slice_elements_ordered_by_slices_Compare", func(t *rapid.T) {
		xss := rapid.SliceOfN(rapid.SliceOfN(rapid.IntRange(-5, 5), 0, 5), 0, 25).Draw(t, "xss")
		s := NewFunc[[]int](slices.Compare[[]int])
		var want [][]int
		for _, xs := range xss {
			s.Add(xs)
			if !slices.ContainsFunc(want, func(w []int) bool { return slices.Compare(w, xs) == 0 }) {
				want = append(want, xs)
			}
		}
		slices.SortFunc(want, slices.Compare[[]int])
		got := proptest.CollectSeq(s.All())
		proptest.Equal(t, "Len", s.Len(), len(want))
		proptest.Equal(t, "len(All)", len(got), len(want))
		for i, w := range want {
			proptest.Equal(t, "slice elem matches model", slices.Compare(got[i], w), 0)
		}
	})

	proptest.Check(t, "Ordering/Float64_NaN_and_signed_zero_deduplication", func(t *rapid.T) {
		special := rapid.SampledFrom([]float64{
			math.NaN(), math.Inf(-1), -1.0, math.Copysign(0, -1), 0.0, 1.0, math.Inf(1),
		})
		xs := rapid.SliceOfN(rapid.OneOf(special, rapid.Float64Range(-10, 10)), 0, 25).Draw(t, "xs")
		s := New[float64]()
		s.AddAll(slices.Values(xs))

		var want []float64
		for _, x := range xs {
			if !slices.ContainsFunc(want, func(w float64) bool { return cmp.Compare(w, x) == 0 }) {
				want = append(want, x)
			}
		}
		slices.SortFunc(want, cmp.Compare[float64])
		got := proptest.CollectSeq(s.All())
		proptest.Equal(t, "Len", s.Len(), len(want))
		proptest.Equal(t, "len(All)", len(got), len(want))
		for i, w := range want {
			proptest.Equal(t, "float elem matches model", cmp.Compare(got[i], w), 0)
		}
	})

	proptest.Check(t, "BTree/Absent_Delete_preserves_set", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-40, 40), 0, 40).Draw(t, "xs")
		s := New[int]()
		s.AddAll(slices.Values(xs))
		before := proptest.CollectSeq(s.All())

		for range 10 {
			probe := rapid.IntRange(-60, 60).Draw(t, "probe")
			if !s.Has(probe) {
				s.Delete(probe)
				proptest.SliceEqual(t, "unchanged after absent Delete", proptest.CollectSeq(s.All()), before)
			}
		}
	})

	proptest.Check(t, "Isomorphism/Matches_BitSet_on_all_SortedSet_operations", func(t *rapid.T) {
		ts := New[int]()
		bs := bitset.New()
		elemGen := rapid.IntRange(0, 200)
		queryGen := rapid.IntRange(-10, 220)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				proptest.Equal(t, "Len", ts.Len(), bs.Len())
				proptest.SliceEqual(t, "All", proptest.CollectSeq(ts.All()), proptest.CollectSeq(bs.All()))
				proptest.SliceEqual(t, "Backward", proptest.CollectSeq(ts.Backward()), proptest.CollectSeq(bs.Backward()))
				proptest.Equal(t, "String", ts.String(), bs.String())
				tf, tokF := ts.First()
				bf, bokF := bs.First()
				proptest.Equal(t, "First ok", tokF, bokF)
				if tokF {
					proptest.Equal(t, "First", tf, bf)
				}
				tl, tokL := ts.Last()
				bl, bokL := bs.Last()
				proptest.Equal(t, "Last ok", tokL, bokL)
				if tokL {
					proptest.Equal(t, "Last", tl, bl)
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
			"Delete": func(t *rapid.T) {
				v := elemGen.Draw(t, "v")
				ts.Delete(v)
				bs.Delete(v)
			},
			"PopFirst": func(t *rapid.T) {
				tv, tok := ts.PopFirst()
				bv, bok := bs.PopFirst()
				proptest.Equal(t, "PopFirst ok", tok, bok)
				if tok {
					proptest.Equal(t, "PopFirst", tv, bv)
				}
			},
			"PopLast": func(t *rapid.T) {
				tv, tok := ts.PopLast()
				bv, bok := bs.PopLast()
				proptest.Equal(t, "PopLast ok", tok, bok)
				if tok {
					proptest.Equal(t, "PopLast", tv, bv)
				}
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

	tsGen := rapid.Custom(func(t *rapid.T) *TreeSet[int] {
		s := New[int]()
		for _, x := range rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 20).Draw(t, "xs") {
			s.Add(x)
		}
		return s
	})
	proptest.DistributiveLattice(t, "TreeSet", proptest.AlgebraSpec[*TreeSet[int], []int]{
		Gen:      tsGen,
		Identity: func() *TreeSet[int] { return New[int]() },
		Combine: func(a, b *TreeSet[int]) *TreeSet[int] {
			out := New[int]()
			out.AddAll(a.All())
			out.AddAll(b.All())
			return out
		},
		Observe: func(s *TreeSet[int]) []int {
			return slices.Collect(s.All())
		},
		Equal: slices.Equal[[]int],
	}, func(a, b *TreeSet[int]) *TreeSet[int] {
		out := New[int]()
		out.AddAll(a.All())
		out.Intersect(b)
		return out
	})
}

func TestTreeSet_Complexity(t *testing.T) {
	const n = 100_000
	cmpFn, calls := proptest.CountingComparator(cmp.Compare[int])
	s := NewFunc[int](cmpFn)
	for i := range n {
		s.Add(i * 2)
	}

	*calls = 0
	_ = s.Has(n - 2)
	proptest.AssertCallsInRange(t, "Has_100k", *calls, 1, 35)

	*calls = 0
	for range s.Between(40_000, 40_040) {
	}
	proptest.AssertCallsInRange(t, "Between_k20_of_100k", *calls, 1, 80)

	cmp1, calls1 := proptest.CountingComparator(cmp.Compare[int])
	cmp2, calls2 := proptest.CountingComparator(cmp.Compare[int])
	s1 := NewFunc[int](cmp1)
	s2 := NewFunc[int](cmp2)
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

	// Self-intersection takes the O(1) fast path without invoking the comparator.
	*calls = 0
	s.Intersect(s)
	proptest.AssertMaxCalls(t, "Intersect_Self_ZeroComparisons", *calls, 0)
	if s.Len() != n {
		t.Fatalf("expected Len() == %d after self Intersect, got %d", n, s.Len())
	}

	// Asymmetric Difference scales as O(min(n, m) log max(n, m)).
	smallCmp, smallCalls := proptest.CountingComparator(cmp.Compare[int])
	small := NewFunc[int](smallCmp)
	small.AddAll(slices.Values([]int{0, 1, 2, 3, 4}))
	*smallCalls = 0
	*calls = 0
	small.Difference(s)
	if got := slices.Collect(small.All()); !slices.Equal(got, []int{1, 3}) {
		t.Fatalf("small.Difference(s) = %v, want [1 3]", got)
	}
	if s.Len() != n {
		t.Fatalf("expected s unmodified after small.Difference(s), got len %d", s.Len())
	}
	proptest.AssertCallsInRange(t, "Difference_SmallMinusLarge", *smallCalls+*calls, 1, 400)

	bigCmp, bigCalls := proptest.CountingComparator(cmp.Compare[int])
	big := NewFunc[int](bigCmp)
	for i := range 2_000 {
		big.Add(i)
	}
	tinyCmp, tinyCalls := proptest.CountingComparator(cmp.Compare[int])
	tiny := NewFunc[int](tinyCmp)
	tiny.AddAll(slices.Values([]int{0, 1, 2, 3, 4}))
	*bigCalls = 0
	*tinyCalls = 0
	big.Difference(tiny)
	if big.Len() != 1995 || big.Has(0) || !big.Has(5) {
		t.Fatalf("unexpected big.Difference(tiny) state: len=%d", big.Len())
	}
	proptest.AssertMaxCalls(t, "Difference_LargeMinusSmall_OtherCalls", *tinyCalls, 0)
	proptest.AssertCallsInRange(t, "Difference_LargeMinusSmall_SelfCalls", *bigCalls, 1, 300)

	// Equal-size overlapping Difference takes the direct-delete branch without
	// probing other.
	eqACmp, eqACalls := proptest.CountingComparator(cmp.Compare[int])
	eqA := NewFunc[int](eqACmp)
	eqBCmp, eqBCalls := proptest.CountingComparator(cmp.Compare[int])
	eqB := NewFunc[int](eqBCmp)
	for i := range 20 {
		eqA.Add(i)
		eqB.Add(i)
	}
	*eqACalls = 0
	*eqBCalls = 0
	eqA.Difference(eqB)
	if eqA.Len() != 0 {
		t.Fatalf("expected eqA empty after equal-size Difference, got len %d", eqA.Len())
	}
	proptest.AssertMaxCalls(t, "Difference_EqualSize_OtherCalls", *eqBCalls, 0)
	proptest.AssertCallsInRange(t, "Difference_EqualSize_SelfCalls", *eqACalls, 1, 250)

	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Has", func() { sinkBool = s.Has(1024) })
	if !sinkBool {
		t.Fatal("expected Has(1024) hit")
	}
	proptest.AssertZeroAllocs(t, "First_and_Last", func() {
		f, _ := s.First()
		l, _ := s.Last()
		sink = f + l
	})
	proptest.AssertZeroAllocsIter(t, "All_EarlyBreak", func() int {
		cnt := 0
		for v := range s.All() {
			sink = v
			cnt++
			break
		}
		return cnt
	})
	_, _ = sink, sinkBool
}

func TestTreeSet_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sinkBool bool
	var sink int
	proptest.AssertBigO(t, "Has", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		s := New[int]()
		for i := range n {
			s.Add(i * 2)
		}
		return func(iters int) {
			for i := range iters {
				sinkBool = s.Has((i % n) * 2)
			}
		}
	})

	proptest.AssertBigO(t, "Between_Window20", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		s := New[int]()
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
