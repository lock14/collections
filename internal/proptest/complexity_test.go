package proptest

import (
	"cmp"
	"math"
	"testing"
)

var allocEscapeSink []int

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
	if *calls != 2 {
		t.Fatalf("CountingComparator calls = %d, want 2", *calls)
	}
	AssertMaxCalls(t, "two calls", *calls, 2)
	AssertCallsInRange(t, "two calls in range", *calls, 1, 2)

	var sink int
	AssertZeroAllocs(t, "zero alloc arithmetic", func() {
		sink++
	})
	AssertZeroAllocsIter(t, "yields one zero alloc", func() int {
		sink++
		return 1
	})
	AssertMaxAllocs(t, "one alloc slice", 1, func() {
		allocEscapeSink = make([]int, 16)
		sink = allocEscapeSink[0]
	})
	_ = sink

	// Negative tests proving complexity/alloc assertions fail when exceeded or vacuous.
	mustFail(t, "AssertMaxCalls_rejects_excess", func(ft *testing.T) {
		AssertMaxCalls(ft, "too many", 3, 2)
	})
	mustFail(t, "AssertCallsInRange_rejects_below_min", func(ft *testing.T) {
		AssertCallsInRange(ft, "too few", 0, 1, 5)
	})
	mustFail(t, "AssertCallsInRange_rejects_above_max", func(ft *testing.T) {
		AssertCallsInRange(ft, "too many", 6, 1, 5)
	})
	mustFail(t, "AssertZeroAllocs_rejects_alloc", func(ft *testing.T) {
		AssertZeroAllocs(ft, "allocates", func() {
			allocEscapeSink = make([]int, 8)
		})
	})
	mustFail(t, "AssertZeroAllocsIter_rejects_zero_yield", func(ft *testing.T) {
		AssertZeroAllocsIter(ft, "empty iter", func() int { return 0 })
	})
	mustFail(t, "AssertZeroAllocsIter_rejects_alloc", func(ft *testing.T) {
		AssertZeroAllocsIter(ft, "alloc iter", func() int {
			allocEscapeSink = make([]int, 8)
			return 1
		})
	})
	mustFail(t, "AssertMaxAllocs_rejects_zero_alloc", func(ft *testing.T) {
		AssertMaxAllocs(ft, "zero allocs", 2, func() {
			sink++
		})
	})
	mustFail(t, "AssertMaxAllocs_rejects_excess", func(ft *testing.T) {
		AssertMaxAllocs(ft, "two allocs", 1, func() {
			allocEscapeSink = make([]int, 8)
			allocEscapeSink = make([]int, 16)
		})
	})
	mustFail(t, "verifyComplexitySamples_rejects_quadratic_as_O1", func(ft *testing.T) {
		verifyComplexitySamples(ft, "bad O(1)", BigO1, []ScaleSample{
			{N: 256, NsPerOp: 10},
			{N: 1024, NsPerOp: 160},
			{N: 4096, NsPerOp: 2560},
		})
	})
	mustFail(t, "AssertBigO_rejects_linear_as_O1", func(ft *testing.T) {
		var acc int
		AssertBigO(ft, "linear", BigO1, []int{16, 64, 256, 1024}, func(n int) func(int) {
			return func(iters int) {
				for range iters {
					for j := range n * 400 {
						acc += j
					}
				}
			}
		})
		_ = acc
	})
	mustFail(t, "AssertBigOBatch_rejects_linear_as_O1", func(ft *testing.T) {
		var acc int
		AssertBigOBatch(ft, "linear batch", BigO1, []int{16, 64, 256, 1024}, 5, func(n, batch int) func() {
			return func() {
				for range batch {
					for j := range n * 400 {
						acc += j
					}
				}
			}
		})
		_ = acc
	})

	t.Run("SkipUnlessEmpirical skips when unset", func(t *testing.T) {
		t.Setenv("RUN_EMPIRICAL_COMPLEXITY", "")
		SkipUnlessEmpirical(t)
		t.Fatal("expected SkipUnlessEmpirical to skip test")
	})

	for _, val := range []string{"1", "true", "TRUE"} {
		t.Run("SkipUnlessEmpirical_allows_"+val, func(t *testing.T) {
			t.Setenv("RUN_EMPIRICAL_COMPLEXITY", val)
			SkipUnlessEmpirical(t)
			if t.Skipped() {
				t.Fatalf("SkipUnlessEmpirical unexpectedly skipped for %q", val)
			}
		})
	}
}
