package proptest

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// ComplexityClass represents an asymptotic Big-O growth class ordered from
// constant to quadratic time.
type ComplexityClass int

const (
	// BigO1 represents constant O(1) or amortized O(1) complexity.
	BigO1 ComplexityClass = iota
	// BigOLogN represents logarithmic O(log N) complexity.
	BigOLogN
	// BigON represents linear O(N) complexity.
	BigON
	// BigONLogN represents linearithmic O(N log N) complexity.
	BigONLogN
	// BigON2 represents quadratic O(N^2) complexity.
	BigON2
)

// String returns the standard mathematical Big-O notation for c.
func (c ComplexityClass) String() string {
	switch c {
	case BigO1:
		return "O(1)"
	case BigOLogN:
		return "O(log N)"
	case BigON:
		return "O(N)"
	case BigONLogN:
		return "O(N log N)"
	case BigON2:
		return "O(N^2)"
	default:
		return fmt.Sprintf("ComplexityClass(%d)", int(c))
	}
}

func basisValue(c ComplexityClass, n float64) float64 {
	switch c {
	case BigO1:
		return 1.0
	case BigOLogN:
		return math.Log2(max(n, 2.0))
	case BigON:
		return n
	case BigONLogN:
		return n * math.Log2(max(n, 2.0))
	case BigON2:
		return n * n
	default:
		return n
	}
}

// ScaleSample records a single empirical per-operation latency measurement (in
// nanoseconds) at input scale N.
type ScaleSample struct {
	// N is the collection input size for this measurement.
	N int
	// NsPerOp is the measured latency per operation in nanoseconds.
	NsPerOp float64
}

// FitResult summarizes relative-least-squares Big-O curve fitting across a
// sequence of ScaleSample points.
type FitResult struct {
	// BestClass is the lowest-complexity class within the tie-break margin.
	BestClass ComplexityClass
	// BestNRMS is the relative root-mean-square residual of BestClass.
	BestNRMS float64
	// NRMS maps each candidate ComplexityClass to its relative RMS residual.
	NRMS map[ComplexityClass]float64
}

// FitBigO fits {O(1), O(log N), O(N), O(N log N), O(N^2)} to samples using
// scale-invariant relative least squares so every input size N contributes
// equally rather than letting the largest N dominate the squared residual.
func FitBigO(samples []ScaleSample) FitResult {
	classes := []ComplexityClass{BigO1, BigOLogN, BigON, BigONLogN, BigON2}
	res := FitResult{
		BestClass: BigON2,
		BestNRMS:  math.Inf(1),
		NRMS:      make(map[ComplexityClass]float64, len(classes)),
	}
	if len(samples) == 0 {
		return res
	}

	for _, c := range classes {
		// Minimize (1/K) * sum((coef * f(N_i)/T_i - 1)^2) via closed-form WLS:
		// coef = sum(r_i) / sum(r_i^2) where r_i = f(N_i) / max(T_i, 0.1).
		var sumR, sumRR float64
		for _, s := range samples {
			tVal := max(s.NsPerOp, 0.1)
			r := basisValue(c, float64(s.N)) / tVal
			sumR += r
			sumRR += r * r
		}
		coef := sumR / sumRR
		var relSqErr float64
		for _, s := range samples {
			tVal := max(s.NsPerOp, 0.1)
			relDiff := coef*(basisValue(c, float64(s.N))/tVal) - 1.0
			relSqErr += relDiff * relDiff
		}
		relRMS := math.Sqrt(relSqErr / float64(len(samples)))
		res.NRMS[c] = relRMS
		if relRMS+0.03 < res.BestNRMS {
			res.BestNRMS = relRMS
			res.BestClass = c
		}
	}
	return res
}

// CountingComparator wraps cmpFn and increments the returned counter on every
// comparison call without heap allocations during comparisons.
func CountingComparator[T any](cmpFn func(T, T) int) (func(T, T) int, *int64) {
	var calls int64
	wrapped := func(a, b T) int {
		calls++
		return cmpFn(a, b)
	}
	return wrapped, &calls
}

// AssertZeroAllocs verifies that fn performs zero heap allocations per call.
func AssertZeroAllocs(t *testing.T, name string, fn func()) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		t.Helper()
		allocs := testing.AllocsPerRun(20, fn)
		if allocs != 0 {
			t.Fatalf("%s: got %.2f allocs/op, want 0", name, allocs)
		}
	})
}

// AssertZeroAllocsIter verifies zero heap allocations on range-over-func
// iterators and witnesses that fn yielded at least one element.
func AssertZeroAllocsIter(t *testing.T, name string, fn func() int) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		t.Helper()
		if yielded := fn(); yielded <= 0 {
			t.Fatalf("%s: iterator yielded %d elements, want > 0", name, yielded)
		}
		allocs := testing.AllocsPerRun(20, func() {
			_ = fn()
		})
		if allocs != 0 {
			t.Fatalf("%s: got %.2f allocs/op, want 0", name, allocs)
		}
	})
}

// AssertMaxAllocs verifies that fn performs at least one and at most maxAllocs
// heap allocations per invocation (such as O(log N) slice resizes across N
// appends). Passing maxAllocs == 0 behaves like a zero-alloc check.
func AssertMaxAllocs(t *testing.T, name string, maxAllocs float64, fn func()) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		t.Helper()
		allocs := testing.AllocsPerRun(3, fn)
		t.Logf("%s: %.1f allocs (ceiling %.1f)", name, allocs, maxAllocs)
		if maxAllocs > 0 && allocs == 0 {
			t.Fatalf("%s: got 0 allocs, want in (0, %.1f]; use AssertZeroAllocs or prevent stack-escape elimination", name, maxAllocs)
		}
		if allocs > maxAllocs {
			t.Fatalf("%s: got %.1f allocs, want <= %.1f", name, allocs, maxAllocs)
		}
	})
}

// AssertMaxCalls verifies that a deterministic work counter (such as comparator
// calls or visited nodes) does not exceed maxCalls.
func AssertMaxCalls(t *testing.T, name string, got, maxCalls int64) {
	t.Helper()
	t.Logf("%s: %d ops (ceiling %d)", name, got, maxCalls)
	if got > maxCalls {
		t.Fatalf("%s: got %d ops, want <= %d", name, got, maxCalls)
	}
}

// AssertCallsInRange verifies that a deterministic work counter falls within
// [minCalls, maxCalls], witnessing that the operation actually performed work.
func AssertCallsInRange(t *testing.T, name string, got, minCalls, maxCalls int64) {
	t.Helper()
	t.Logf("%s: %d ops (range [%d, %d])", name, got, minCalls, maxCalls)
	if got < minCalls || got > maxCalls {
		t.Fatalf("%s: got %d ops, want in [%d, %d]", name, got, minCalls, maxCalls)
	}
}

// SkipUnlessEmpirical skips t unless RUN_EMPIRICAL_COMPLEXITY is set to "1" or
// "true", keeping default go test runs fast and deterministic.
func SkipUnlessEmpirical(t *testing.T) {
	t.Helper()
	v := os.Getenv("RUN_EMPIRICAL_COMPLEXITY")
	if v != "1" && !strings.EqualFold(v, "true") {
		t.Skip("skipping empirical Big-O check; set RUN_EMPIRICAL_COMPLEXITY=1 to run")
	}
}

var (
	// StandardSizes spans 256x scale for O(1), O(log N), and O(N) fits.
	StandardSizes = []int{256, 1024, 4096, 16384, 65536}
	// GraphSizes spans a 128x scale factor for graph multi-scale checks.
	GraphSizes = []int{256, 1024, 4096, 16384, 32768}
)

func measureRepeatableNs(run func(iters int)) float64 {
	const targetWindow = 6 * time.Millisecond
	const trials = 3

	// Warm up caches and branch predictors.
	run(2)

	// Calibrate iteration count to targetWindow (capped for large O(N) ops).
	iters := 1
	for iters < 1_000_000 {
		start := time.Now()
		run(iters)
		elapsed := time.Since(start)
		if elapsed >= targetWindow {
			break
		}
		if elapsed <= 0 {
			iters *= 16
			continue
		}
		scale := int(float64(targetWindow) / float64(elapsed))
		iters *= max(2, min(scale+1, 16))
	}

	readings := make([]float64, trials)
	for i := range trials {
		runtime.GC()
		start := time.Now()
		run(iters)
		readings[i] = float64(time.Since(start).Nanoseconds()) / float64(iters)
	}
	slices.Sort(readings)
	// Minimum of unperturbed CPU trials filters positive OS scheduling spikes.
	return readings[0]
}

// AssertBigO measures a repeatable operation across geometric input sizes, fits
// asymptotic curves via FitBigO, and verifies that empirical scaling satisfies
// the target complexity class want.
func AssertBigO(
	t *testing.T,
	name string,
	want ComplexityClass,
	sizes []int,
	prepare func(n int) func(iters int),
) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		t.Helper()
		samples := make([]ScaleSample, len(sizes))
		for i, n := range sizes {
			fn := prepare(n)
			samples[i] = ScaleSample{N: n, NsPerOp: measureRepeatableNs(fn)}
		}
		verifyComplexitySamples(t, name, want, samples)
	})
}

// AssertBigOBatch measures destructive or one-shot operations (such as Clear or
// RemoveVertex) by preparing batches outside the timed window.
func AssertBigOBatch(
	t *testing.T,
	name string,
	want ComplexityClass,
	sizes []int,
	batch int,
	prepareBatch func(n, batch int) func(),
) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		t.Helper()
		const trials = 3
		samples := make([]ScaleSample, len(sizes))
		for i, n := range sizes {
			readings := make([]float64, trials)
			for tr := range trials {
				runBatch := prepareBatch(n, batch)
				runtime.GC()
				start := time.Now()
				runBatch()
				readings[tr] = float64(time.Since(start).Nanoseconds()) / float64(batch)
			}
			slices.Sort(readings)
			samples[i] = ScaleSample{N: n, NsPerOp: readings[0]}
		}
		verifyComplexitySamples(t, name, want, samples)
	})
}

func verifyComplexitySamples(
	t *testing.T,
	name string,
	want ComplexityClass,
	samples []ScaleSample,
) {
	t.Helper()
	if len(samples) == 0 {
		t.Fatalf("%s: no complexity samples provided", name)
	}
	fit := FitBigO(samples)
	first := samples[0]
	second := samples[min(1, len(samples)-1)]
	last := samples[len(samples)-1]

	var pts strings.Builder
	for i, s := range samples {
		if i > 0 {
			pts.WriteByte(' ')
		}
		fmt.Fprintf(&pts, "%d:%.1fns", s.N, s.NsPerOp)
	}

	baseNs := max(first.NsPerOp, 1.0)
	endRatio := last.NsPerOp / baseNs
	t.Logf(
		"[BigO] %s: want<=%s fit=%s(nrms=%.2f) ratio(%d/%d)=%.2fx [%s]",
		name, want, fit.BestClass, fit.BestNRMS, last.N, first.N, endRatio, pts.String(),
	)

	switch want {
	case BigO1:
		// Cache transitions from L1 to L3 or DRAM across a 128x to 256x
		// working set can raise hash-table latency 3x to 6x (often fitting
		// O(log N)), whereas an accidental O(N) scan grows 128x to 256x.
		maxRatio := 14.0
		if fit.BestClass >= BigON || endRatio > maxRatio {
			t.Fatalf(
				"%s exceeded O(1): fit=%s, ratio(%d/%d)=%.2fx (limit %.1fx) [%s]",
				name, fit.BestClass, last.N, first.N, endRatio, maxRatio, pts.String(),
			)
		}
	case BigOLogN:
		logScale := basisValue(BigOLogN, float64(last.N)) / basisValue(BigOLogN, float64(first.N))
		maxRatio := max(12.0, 5.0*logScale)
		if fit.BestClass >= BigON || endRatio > maxRatio {
			t.Fatalf(
				"%s exceeded O(log N): fit=%s, ratio(%d/%d)=%.2fx (limit %.1fx) [%s]",
				name, fit.BestClass, last.N, first.N, endRatio, maxRatio, pts.String(),
			)
		}
	case BigON:
		// Compare per-element cost from second scale (N>=1024) to largest
		// scale: O(N) stays near 1x, whereas O(N^2) jumps 32x-64x.
		perElemBase := max(second.NsPerOp/float64(second.N), 0.05)
		perElemLast := last.NsPerOp / float64(last.N)
		perElemRatio := perElemLast / perElemBase
		if fit.BestClass == BigON2 || perElemRatio > 6.0 {
			t.Fatalf(
				"%s exceeded O(N): fit=%s, per-elem ratio(%d/%d)=%.2fx [%s]",
				name, fit.BestClass, last.N, second.N, perElemRatio, pts.String(),
			)
		}
	case BigONLogN:
		baseNorm := max(second.NsPerOp/basisValue(BigONLogN, float64(second.N)), 0.02)
		lastNorm := last.NsPerOp / basisValue(BigONLogN, float64(last.N))
		normRatio := lastNorm / baseNorm
		if fit.BestClass == BigON2 || normRatio > 5.0 {
			t.Fatalf(
				"%s exceeded O(N log N): fit=%s, normalized ratio=%.2fx [%s]",
				name, fit.BestClass, normRatio, pts.String(),
			)
		}
	case BigON2:
		baseNorm := max(second.NsPerOp/basisValue(BigON2, float64(second.N)), 0.02)
		lastNorm := last.NsPerOp / basisValue(BigON2, float64(last.N))
		normRatio := lastNorm / baseNorm
		if normRatio > 5.0 {
			t.Fatalf(
				"%s exceeded O(N^2): fit=%s, normalized ratio=%.2fx [%s]",
				name, fit.BestClass, normRatio, pts.String(),
			)
		}
	}
}
