package comparator

import (
	"cmp"
	"math"
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func sign(n int) int {
	if n < 0 {
		return -1
	}
	if n > 0 {
		return 1
	}
	return 0
}

func assertOrderAxioms[T any](t *rapid.T, cmpFn Comparator[T], a, b, c T) {
	t.Helper()
	// Reflexivity
	proptest.Equal(t, "c(a, a) == 0", cmpFn(a, a), 0)
	// Antisymmetry
	proptest.Equal(t, "sign(c(a,b)) == -sign(c(b,a))", sign(cmpFn(a, b)), -sign(cmpFn(b, a)))
	// Transitivity
	ab := cmpFn(a, b)
	bc := cmpFn(b, c)
	ac := cmpFn(a, c)
	if ab <= 0 && bc <= 0 {
		proptest.True(t, "transitivity (<=)", ac <= 0)
	}
	if ab < 0 && bc < 0 {
		proptest.True(t, "transitivity (<)", ac < 0)
	}
	if ab == 0 && bc == 0 {
		proptest.Equal(t, "equivalence transitivity", ac, 0)
	}
	// Strict weak ordering substitution under equivalence:
	// if c(a,b) == 0, a and b compare identically against any third element c.
	if ab == 0 {
		proptest.Equal(t, "equivalence right substitution", sign(ac), sign(bc))
		proptest.Equal(t, "equivalence left substitution", sign(cmpFn(c, a)), sign(cmpFn(c, b)))
	}
}

func assertReverseLaws[T any](t *rapid.T, cmpFn Comparator[T], a, b, c T) {
	t.Helper()
	rev := Reverse(cmpFn)
	doubleRev := Reverse(rev)

	proptest.Equal(t, "Reverse sign inversion", sign(rev(a, b)), -sign(cmpFn(a, b)))
	proptest.Equal(t, "Reverse involution", sign(doubleRev(a, b)), sign(cmpFn(a, b)))
	assertOrderAxioms(t, rev, a, b, c)
}

func TestComparator_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "NaturalOrder/Int_total_order_and_Reverse", func(t *rapid.T) {
		a := rapid.Int().Draw(t, "a")
		b := rapid.Int().Draw(t, "b")
		c := rapid.Int().Draw(t, "c")
		nat := NaturalOrder[int]()
		proptest.Equal(t, "matches cmp.Compare", nat(a, b), cmp.Compare(a, b))
		assertOrderAxioms(t, nat, a, b, c)
		assertReverseLaws(t, nat, a, b, c)
	})

	proptest.Check(t, "NaturalOrder/Uint64_boundary_values_no_wraparound", func(t *rapid.T) {
		uGen := rapid.OneOf(
			rapid.SampledFrom([]uint64{0, 1, 2, math.MaxUint64 - 1, math.MaxUint64}),
			rapid.Uint64(),
		)
		a := uGen.Draw(t, "a")
		b := uGen.Draw(t, "b")
		c := uGen.Draw(t, "c")
		nat := NaturalOrder[uint64]()
		proptest.Equal(t, "matches cmp.Compare", nat(a, b), cmp.Compare(a, b))
		assertOrderAxioms(t, nat, a, b, c)
		assertReverseLaws(t, nat, a, b, c)
	})

	proptest.Check(t, "NaturalOrder/String_total_order_and_Reverse", func(t *rapid.T) {
		a := rapid.String().Draw(t, "a")
		b := rapid.String().Draw(t, "b")
		c := rapid.String().Draw(t, "c")
		nat := NaturalOrder[string]()
		proptest.Equal(t, "matches cmp.Compare", nat(a, b), cmp.Compare(a, b))
		assertOrderAxioms(t, nat, a, b, c)
		assertReverseLaws(t, nat, a, b, c)
	})

	proptest.Check(t, "NaturalOrder/Float64_including_NaN_and_signed_zero", func(t *rapid.T) {
		special := rapid.SampledFrom([]float64{
			math.NaN(),
			math.Inf(-1),
			-1.0,
			math.Copysign(0, -1),
			0.0,
			1.0,
			math.Inf(1),
		})
		floatGen := rapid.OneOf(special, rapid.Float64())
		a := floatGen.Draw(t, "a")
		b := floatGen.Draw(t, "b")
		c := floatGen.Draw(t, "c")
		nat := NaturalOrder[float64]()
		proptest.Equal(t, "matches cmp.Compare", nat(a, b), cmp.Compare(a, b))
		assertOrderAxioms(t, nat, a, b, c)
		assertReverseLaws(t, nat, a, b, c)
	})

	proptest.Check(t, "StrictWeakOrder/Projection_equivalence_classes_and_Reverse", func(t *rapid.T) {
		type record struct {
			priority int
			label    string
		}
		recGen := rapid.Custom(func(t *rapid.T) record {
			return record{
				priority: rapid.IntRange(-5, 5).Draw(t, "priority"),
				label:    rapid.StringN(0, 4, 4).Draw(t, "label"),
			}
		})
		byPriority := Comparator[record](func(a, b record) int {
			return cmp.Compare(a.priority, b.priority)
		})
		a := recGen.Draw(t, "a")
		b := recGen.Draw(t, "b")
		c := recGen.Draw(t, "c")
		assertOrderAxioms(t, byPriority, a, b, c)
		assertReverseLaws(t, byPriority, a, b, c)
	})

	proptest.Check(t, "SortAgreement/Reverse_sort_reverses_distinct_elements", func(t *rapid.T) {
		xs := rapid.SliceOfNDistinct(rapid.IntRange(-100, 100), 0, 30, rapid.ID[int]).Draw(t, "xs")
		nat := NaturalOrder[int]()
		rev := Reverse(nat)

		asc := slices.Clone(xs)
		slices.SortFunc(asc, nat)
		desc := slices.Clone(xs)
		slices.SortFunc(desc, rev)

		slices.Reverse(asc)
		proptest.SliceEqual(t, "SortFunc(Reverse) == Reverse(SortFunc)", desc, asc)
	})

	proptest.Check(t, "Reverse/No_signed_overflow_on_MinInt_return", func(t *rapid.T) {
		a := rapid.IntRange(-50, 50).Draw(t, "a")
		b := rapid.IntRange(-50, 50).Draw(t, "b")
		c := rapid.IntRange(-50, 50).Draw(t, "c")

		extreme := func(x, y int) int {
			if x < y {
				return math.MinInt
			}
			if x > y {
				return math.MaxInt
			}
			return 0
		}
		assertOrderAxioms(t, extreme, a, b, c)
		assertReverseLaws(t, extreme, a, b, c)
	})
}

func TestComparator_Complexity(t *testing.T) {
	nat := NaturalOrder[int]()
	counted, calls := proptest.CountingComparator(nat)
	rev := Reverse(counted)

	*calls = 0
	if got := rev(10, 20); got <= 0 {
		t.Fatalf("rev(10, 20) = %d, want > 0", got)
	}
	proptest.AssertCallsInRange(t, "Reverse_SingleUnderlyingCall", *calls, 1, 1)

	var sink int
	proptest.AssertZeroAllocs(t, "NaturalOrder", func() { sink = nat(1, 2) })
	proptest.AssertZeroAllocs(t, "Reverse", func() { sink = rev(1, 2) })
	_ = sink
}

func TestComparator_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	nat := NaturalOrder[int]()
	rev := Reverse(nat)
	var sink int
	proptest.AssertBigO(t, "NaturalOrder_and_Reverse", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		return func(iters int) {
			for i := range iters {
				sink = nat(i, n) + rev(i, n)
			}
		}
	})
	_ = sink
}
