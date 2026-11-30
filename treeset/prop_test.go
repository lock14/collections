package treeset

import (
	"cmp"
	"testing"

	"github.com/lock14/collections"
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

	proptest.Check(t, "Options/Invalid_degree_and_nil_comparator_panic", func(t *rapid.T) {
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
	})
}
