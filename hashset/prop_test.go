package hashset

import (
	"maps"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func TestHashSet_Properties(t *testing.T) {
	t.Parallel()

	proptest.Set(t, proptest.SetSpec[*HashSet[int], int]{
		New:  func() *HashSet[int] { return New[int]() },
		Elem: rapid.IntRange(-40, 40),
	})

	proptest.Check(t, "HashSet/ZeroValue_safe", func(t *rapid.T) {
		var s HashSet[int]
		proptest.Equal(t, "zero Len", s.Len(), 0)
		proptest.Equal(t, "zero String", s.String(), "[]")
		x := rapid.IntRange(-10, 10).Draw(t, "x")
		s.Add(x)
		proptest.True(t, "Has(x)", s.Has(x))
		s.Delete(x)
		proptest.False(t, "Has(x) after Delete", s.Has(x))
	})

	hsGen := rapid.Custom(func(t *rapid.T) *HashSet[int] {
		s := New[int]()
		for _, x := range rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 20).Draw(t, "xs") {
			s.Add(x)
		}
		return s
	})
	proptest.DistributiveLattice(t, "HashSet", proptest.AlgebraSpec[*HashSet[int], map[int]struct{}]{
		Gen:      hsGen,
		Identity: func() *HashSet[int] { return New[int]() },
		Combine: func(a, b *HashSet[int]) *HashSet[int] {
			out := New[int]()
			out.AddAll(a.All())
			out.AddAll(b.All())
			return out
		},
		Observe: func(s *HashSet[int]) map[int]struct{} {
			return maps.Clone(s.m)
		},
		Equal: func(a, b map[int]struct{}) bool {
			return maps.Equal(a, b)
		},
	}, func(a, b *HashSet[int]) *HashSet[int] {
		out := New[int]()
		out.AddAll(a.All())
		out.Intersect(b)
		return out
	})
}

func TestHashSet_Complexity(t *testing.T) {
	s := New[int](WithCapacity(1000))
	other := New[int](WithCapacity(1000))
	for i := range 1000 {
		s.Add(i)
		other.Add(i)
	}
	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Has", func() { sinkBool = s.Has(500) })
	if !sinkBool {
		t.Fatal("expected Has(500) == true")
	}
	proptest.AssertZeroAllocs(t, "Len", func() { sink = s.Len() })
	proptest.AssertZeroAllocs(t, "Intersect_SameSize", func() { s.Intersect(other) })
	proptest.AssertZeroAllocs(t, "Equal_SameSize", func() { sinkBool = s.Equal(other) })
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
	_, _ = sink, sinkBool
}

func TestHashSet_EmpiricalComplexity(t *testing.T) {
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
