package proptest

import (
	"cmp"
	"math"
	"testing"
)

func TestComplexityClassString(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		c    ComplexityClass
		want string
	}{
		{name: "O(1)", c: BigO1, want: "O(1)"},
		{name: "O(log N)", c: BigOLogN, want: "O(log N)"},
		{name: "O(N)", c: BigON, want: "O(N)"},
		{name: "O(N log N)", c: BigONLogN, want: "O(N log N)"},
		{name: "O(N^2)", c: BigON2, want: "O(N^2)"},
		{name: "unknown", c: ComplexityClass(99), want: "ComplexityClass(99)"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.c.String(); got != tc.want {
				t.Errorf("String() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFitBigO(t *testing.T) {
	t.Parallel()
	sizes := []int{256, 1024, 4096, 16384, 65536}
	makeSamples := func(fn func(n float64) float64) []ScaleSample {
		out := make([]ScaleSample, len(sizes))
		for i, n := range sizes {
			out[i] = ScaleSample{N: n, NsPerOp: fn(float64(n))}
		}
		return out
	}

	cases := []struct {
		name    string
		samples []ScaleSample
		want    ComplexityClass
	}{
		{
			name:    "empty samples",
			samples: nil,
			want:    BigON2,
		},
		{
			name:    "constant",
			samples: makeSamples(func(float64) float64 { return 5.0 }),
			want:    BigO1,
		},
		{
			name:    "logarithmic",
			samples: makeSamples(func(n float64) float64 { return 10.0 * math.Log2(n) }),
			want:    BigOLogN,
		},
		{
			name:    "linear",
			samples: makeSamples(func(n float64) float64 { return 2.0 * n }),
			want:    BigON,
		},
		{
			name:    "linearithmic",
			samples: makeSamples(func(n float64) float64 { return 0.5 * n * math.Log2(n) }),
			want:    BigONLogN,
		},
		{
			name:    "quadratic",
			samples: makeSamples(func(n float64) float64 { return 0.01 * n * n }),
			want:    BigON2,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fit := FitBigO(tc.samples)
			if fit.BestClass != tc.want {
				t.Errorf("FitBigO() BestClass = %s, want %s (nrms=%v)", fit.BestClass, tc.want, fit.NRMS)
			}
		})
	}
}

func TestCountingComparatorAndAssertions(t *testing.T) {
	wrapped, calls := CountingComparator(cmp.Compare[int])
	if wrapped(1, 2) >= 0 || wrapped(2, 2) != 0 {
		t.Fatal("unexpected comparator result")
	}
	AssertMaxCalls(t, "two calls", *calls, 2)

	var sink int
	AssertZeroAllocs(t, "zero alloc arithmetic", func() {
		sink++
	})
	AssertMaxAllocs(t, "bounded alloc slice", 1, func() {
		b := make([]int, 4)
		sink = b[0]
	})
	_ = sink

	t.Run("SkipUnlessEmpirical skips when unset", func(t *testing.T) {
		t.Setenv("RUN_EMPIRICAL_COMPLEXITY", "")
		SkipUnlessEmpirical(t)
		t.Fatal("expected SkipUnlessEmpirical to skip test")
	})
}
