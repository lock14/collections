package comparator

import (
	"cmp"
	"math"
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

	proptest.Check(t, "Reverse/No_signed_overflow_on_MinInt_return", func(t *rapid.T) {
		a := rapid.IntRange(-50, 50).Draw(t, "a")
		b := rapid.IntRange(-50, 50).Draw(t, "b")
		c := rapid.IntRange(-50, 50).Draw(t, "c")

		// Custom comparator returning math.MinInt / math.MaxInt would overflow
		// if Reverse negated the return value instead of swapping operands.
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
