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
		proptest.SortedSet(t, proptest.SortedSetSpec[int]{
			New:     func() collections.SortedSet[int] { return New[int]() },
			Elem:    rapid.IntRange(-40, 40),
			Query:   rapid.IntRange(-50, 50),
			Compare: cmp.Compare[int],
		})
	})

	t.Run("Degree2_MinimumBTree", func(t *testing.T) {
		proptest.SortedSet(t, proptest.SortedSetSpec[int]{
			New:     func() collections.SortedSet[int] { return New[int](WithDegree(2)) },
			Elem:    rapid.IntRange(-40, 40),
			Query:   rapid.IntRange(-50, 50),
			Compare: cmp.Compare[int],
		})
	})

	t.Run("ReverseComparator_Degree3", func(t *testing.T) {
		rev := comparator.Reverse(comparator.NaturalOrder[int]())
		proptest.SortedSet(t, proptest.SortedSetSpec[int]{
			New: func() collections.SortedSet[int] {
				return NewFunc[int](rev, WithDegree(3))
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
		s := NewFunc[item](byKey, WithDegree(2))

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
		s := NewFunc[[]int](slices.Compare[[]int], WithDegree(2))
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
		s := New[float64](WithDegree(2))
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

	proptest.Check(t, "BTree/Degree2_absent_Delete_preserves_set", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-40, 40), 0, 40).Draw(t, "xs")
		s := New[int](WithDegree(2))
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
		ts := New[int](WithDegree(2))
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

	proptest.Check(t, "Options/Precedence_slice_isolation_and_panics", func(t *rapid.T) {
		badDeg := rapid.IntRange(-100, 1).Draw(t, "badDeg")
		proptest.Panics(t, "New WithDegree(<2)", func() {
			New[int](WithDegree(badDeg))
		})
		proptest.Panics(t, "NewFunc nil comparator", func() {
			NewFunc[int](nil)
		})

		opts := make([]Option, 1, 4)
		opts[0] = WithDegree(4)
		opts[:2][1] = WithDegree(16)
		s := New[int](opts...)
		proptest.Equal(t, "degree applied", s.degree, 4)
		sSentinel := New[int](opts[:2][1])
		proptest.Equal(t, "caller opts backing array preserved", sSentinel.degree, 16)

		sDeg := New[int](WithDegree(badDeg), WithDegree(4))
		proptest.Equal(t, "last WithDegree wins", sDeg.degree, 4)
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
		out.RetainAll(b)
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
