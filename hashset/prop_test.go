package hashset

import (
	"slices"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func TestHashSet_Properties(t *testing.T) {
	t.Parallel()

	proptest.MutableSet(t, proptest.SetSpec[int]{
		New:  func() collections.MutableSet[int] { return New[int]() },
		Elem: rapid.IntRange(-40, 40),
	})

	proptest.Check(t, "ZeroValue/Safe_reads_bulk_noops_and_Clear_enables_writes", func(t *rapid.T) {
		var z HashSet[int]
		x := rapid.IntRange(-20, 20).Draw(t, "x")
		other := New[int]()
		other.Add(x)

		proptest.Equal(t, "untouched Size", z.Size(), 0)
		proptest.True(t, "untouched Empty", z.Empty())
		proptest.False(t, "untouched Contains", z.Contains(x))
		proptest.True(t, "untouched ContainsAll(empty)", z.ContainsAll(New[int]()))
		proptest.False(t, "untouched ContainsAll(nonEmpty)", z.ContainsAll(other))
		proptest.SliceEqual(t, "untouched All", proptest.CollectSeq(z.All()), nil)
		proptest.Equal(t, "untouched String", z.String(), "[]")
		proptest.Panics(t, "untouched Remove", func() { z.Remove() })

		// Targeted and bulk removals are silent no-ops on zero value.
		z.RemoveElement(x)
		z.RemoveAll(other)
		z.RetainAll(other)
		proptest.True(t, "still empty after bulk no-ops", z.Empty())

		// Clear allocates the internal map and enables subsequent writes.
		z.Clear()
		z.Add(x)
		proptest.True(t, "writable after Clear", z.Contains(x))
	})

	proptest.Check(t, "Options/Capacity_precedence_and_negative_panic", func(t *rapid.T) {
		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")
		pos := rapid.IntRange(0, 64).Draw(t, "pos")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New[int](WithCapacity(neg))
		})
		proptest.Panics(t, "last option negative panics", func() {
			New[int](WithCapacity(pos), WithCapacity(neg))
		})
		s := New[int](WithCapacity(neg), WithCapacity(pos))
		xs := rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 20).Draw(t, "xs")
		s.AddAll(slices.Values(xs))
		s.AddAll(s.All())
		proptest.Equal(t, "self AddAll idempotent", s.Size(), len(s.m))
	})
}

func TestHashSet_Complexity(t *testing.T) {
	s := New[int](WithCapacity(1_000))
	other := New[int](WithCapacity(1_000))
	for i := range 1_000 {
		s.Add(i)
		other.Add(i)
	}

	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Contains", func() { sinkBool = s.Contains(500) })
	proptest.AssertZeroAllocs(t, "Size_and_Empty", func() { sink = s.Size(); sinkBool = s.Empty() })
	proptest.AssertZeroAllocs(t, "RetainAll_SameSize", func() { s.RetainAll(other) })
	proptest.AssertZeroAllocsIter(t, "All_EarlyBreak", func() {
		for v := range s.All() {
			sink = v
			break
		}
	})
	_, _ = sink, sinkBool
}

func TestHashSet_EmpiricalComplexity(t *testing.T) {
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
				k := n + (i % 16)
				s.Add(k)
				s.RemoveElement(k)
			}
		}
	})

	// RetainAll with fixed *HashSet (m=8) runs in O(min(n, m)) = O(1) in n.
	proptest.AssertBigOBatch(t, "RetainAll_SmallHashSet_m8", proptest.BigO1, proptest.GraphSizes, 16, func(n, batch int) func() {
		small := New[int](WithCapacity(8))
		for i := range 8 {
			small.Add(i)
		}
		sets := make([]*HashSet[int], batch)
		for b := range sets {
			hs := New[int](WithCapacity(n))
			for i := range n {
				hs.Add(i)
			}
			sets[b] = hs
		}
		return func() {
			for _, hs := range sets {
				hs.RetainAll(small)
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
