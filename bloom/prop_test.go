package bloom

import (
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func TestFilter_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "NoFalseNegatives_and_monotonic_SetBits", func(t *rapid.T) {
		f := New[int](100, 0.01)
		seen := make(map[int]struct{})
		prevBits := 0

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				cur := f.SetBits()
				proptest.True(t, "SetBits monotonic", cur >= prevBits)
				prevBits = cur
				for x := range seen {
					proptest.True(t, "Has(inserted)", f.Has(x))
				}
			},
			"Add": func(t *rapid.T) {
				x := rapid.IntRange(-500, 500).Draw(t, "x")
				f.Add(x)
				seen[x] = struct{}{}
			},
			"Clear": func(t *rapid.T) {
				f.Clear()
				clear(seen)
				prevBits = 0
				proptest.Equal(t, "SetBits after Clear", f.SetBits(), 0)
			},
		})
	})

	proptest.Check(t, "Union_commutative_and_preserves_membership", func(t *rapid.T) {
		base := New[string](128, 0.01)
		a := base.Clone()
		b := base.Clone()
		xs := rapid.SliceOfN(rapid.String(), 0, 20).Draw(t, "xs")
		ys := rapid.SliceOfN(rapid.String(), 0, 20).Draw(t, "ys")
		for _, x := range xs {
			a.Add(x)
		}
		for _, y := range ys {
			b.Add(y)
		}

		ab := a.Clone()
		ab.Union(b)
		ba := b.Clone()
		ba.Union(a)

		proptest.Equal(t, "Union SetBits commutative", ab.SetBits(), ba.SetBits())
		for _, x := range xs {
			proptest.True(t, "ab Has x", ab.Has(x))
		}
		for _, y := range ys {
			proptest.True(t, "ab Has y", ab.Has(y))
		}
	})

	t.Run("EmpiricalFPR_within_budget", func(t *testing.T) {
		t.Parallel()
		const n = 2000
		f := New[int](n, 0.01)
		for i := range n {
			f.Add(i)
		}
		for i := range n {
			if !f.Has(i) {
				t.Fatalf("false negative for %d", i)
			}
		}
		fps := 0
		const probes = 5000
		for i := n; i < n+probes; i++ {
			if f.Has(i) {
				fps++
			}
		}
		fpr := float64(fps) / float64(probes)
		if fpr >= 0.05 {
			t.Fatalf("empirical FPR %.4f exceeds 0.05 sanity ceiling", fpr)
		}
	})
}

func TestFilter_Complexity(t *testing.T) {
	fi := New[int](1000, 0.01)
	fs := New[string](1000, 0.01)
	for i := range 500 {
		fi.Add(i)
		fs.Add("present")
	}

	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Add_int", func() { fi.Add(42) })
	proptest.AssertZeroAllocs(t, "Has_int_hit", func() { sinkBool = fi.Has(42) })
	proptest.AssertZeroAllocs(t, "Has_int_miss", func() { sinkBool = fi.Has(99999) })
	proptest.AssertZeroAllocs(t, "Add_string", func() { fs.Add("hello") })
	proptest.AssertZeroAllocs(t, "Has_string_hit", func() { sinkBool = fs.Has("present") })
	proptest.AssertZeroAllocs(t, "Has_string_miss", func() { sinkBool = fs.Has("absent") })
	proptest.AssertZeroAllocs(t, "Clear", func() { fi.Clear() })
	_ = sinkBool
}

func TestFilter_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sinkBool bool
	proptest.AssertBigO(t, "Has_FixedFPR", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		f := New[int](n, 0.01)
		for i := range n {
			f.Add(i)
		}
		return func(iters int) {
			for i := range iters {
				sinkBool = f.Has(i % n)
			}
		}
	})
	_ = sinkBool
}
