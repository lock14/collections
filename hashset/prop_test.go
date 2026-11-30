package hashset

import (
	"slices"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func setFromSlice(xs []int) *HashSet[int] {
	s := New[int](WithCapacity(len(xs)))
	s.AddAll(slices.Values(xs))
	return s
}

func sameSet(a, b *HashSet[int]) bool {
	return a.Size() == b.Size() && a.ContainsAll(b)
}

func TestHashSet_Properties(t *testing.T) {
	t.Parallel()

	proptest.MutableSet(t, proptest.SetSpec[int]{
		New:  func() collections.MutableSet[int] { return New[int]() },
		Elem: rapid.IntRange(-40, 40),
	})

	proptest.Check(t, "Algebra/Union_and_intersection_commutativity_and_difference", func(t *rapid.T) {
		elemGen := rapid.IntRange(-20, 20)
		xs := rapid.SliceOfN(elemGen, 0, 20).Draw(t, "xs")
		ys := rapid.SliceOfN(elemGen, 0, 20).Draw(t, "ys")

		// Commutativity of union: A ∪ B == B ∪ A
		uAB := setFromSlice(xs)
		uAB.AddAll(setFromSlice(ys).All())
		uBA := setFromSlice(ys)
		uBA.AddAll(setFromSlice(xs).All())
		proptest.True(t, "A ∪ B == B ∪ A", sameSet(uAB, uBA))

		// Commutativity of intersection: A ∩ B == B ∩ A
		iAB := setFromSlice(xs)
		iAB.RetainAll(setFromSlice(ys))
		iBA := setFromSlice(ys)
		iBA.RetainAll(setFromSlice(xs))
		proptest.True(t, "A ∩ B == B ∩ A", sameSet(iAB, iBA))

		// Disjointness of difference: (A \ B) ∩ B == ∅
		diff := setFromSlice(xs)
		diff.RemoveAll(setFromSlice(ys))
		diff.RetainAll(setFromSlice(ys))
		proptest.True(t, "(A \\ B) ∩ B == ∅", diff.Empty())

		// Partition identity: (A \ B) ∪ (A ∩ B) == A
		part := setFromSlice(xs)
		part.RemoveAll(setFromSlice(ys))
		part.AddAll(iAB.All())
		proptest.True(t, "(A \\ B) ∪ (A ∩ B) == A", sameSet(part, setFromSlice(xs)))
	})

	proptest.Check(t, "Options/Negative_capacity_panics", func(t *rapid.T) {
		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New[int](WithCapacity(neg))
		})
	})
}
