package bloom

import (
	"fmt"
	"math"
	"slices"
	"testing"
)

func assertPanicsWithValue(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected panic %q, got none", want)
		}
		if r != want {
			t.Fatalf("expected panic %q, got %v", want, r)
		}
	}()
	fn()
}

func TestConstructors(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		wantPanic string
		run       func(*testing.T)
	}{
		{
			name:      "new_zero_items",
			wantPanic: "bloom: expectedItems must be positive",
			run:       func(_ *testing.T) { New[int](0, 0.01) },
		},
		{
			name:      "new_negative_items",
			wantPanic: "bloom: expectedItems must be positive",
			run:       func(_ *testing.T) { New[int](-5, 0.01) },
		},
		{
			name:      "new_zero_fpr",
			wantPanic: "bloom: falsePositiveRate must be in (0, 1)",
			run:       func(_ *testing.T) { New[int](100, 0) },
		},
		{
			name:      "new_one_fpr",
			wantPanic: "bloom: falsePositiveRate must be in (0, 1)",
			run:       func(_ *testing.T) { New[int](100, 1) },
		},
		{
			name:      "new_nan_fpr",
			wantPanic: "bloom: falsePositiveRate must be in (0, 1)",
			run:       func(_ *testing.T) { New[int](100, math.NaN()) },
		},
		{
			name:      "new_overflow_bit_count",
			wantPanic: "bloom: required bit count overflows int",
			run:       func(_ *testing.T) { New[int](math.MaxInt, 0.0001) },
		},
		{
			name:      "new_with_params_zero_bits",
			wantPanic: "bloom: numBits must be positive",
			run:       func(_ *testing.T) { NewWithParams[int](0, 3) },
		},
		{
			name:      "new_with_params_overflow_bits",
			wantPanic: "bloom: bit count overflows int",
			run:       func(_ *testing.T) { NewWithParams[int](math.MaxInt, 3) },
		},
		{
			name:      "new_with_params_zero_hashes",
			wantPanic: "bloom: numHashes must be positive",
			run:       func(_ *testing.T) { NewWithParams[int](64, 0) },
		},
		{
			name: "new_clamps_hash_count_to_at_least_one",
			run: func(t *testing.T) {
				f := New[int](10, 0.9)
				if f.HashCount() != 1 || f.BitLen() <= 0 {
					t.Fatalf("got bits=%d hashes=%d, want hashes=1 and bits>0", f.BitLen(), f.HashCount())
				}
			},
		},
		{
			name: "new_standard_params",
			run: func(t *testing.T) {
				f := New[string](1000, 0.01)
				if f.BitLen() < 9000 || f.HashCount() != 7 {
					t.Fatalf("unexpected params: bits=%d hashes=%d", f.BitLen(), f.HashCount())
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.wantPanic != "" {
				assertPanicsWithValue(t, tc.wantPanic, func() { tc.run(t) })
				return
			}
			tc.run(t)
		})
	}
}

func TestFilter_ZeroValue(t *testing.T) {
	t.Parallel()

	var f Filter[string]
	if f.Has("a") {
		t.Fatalf("expected Has false on zero value")
	}
	if f.BitLen() != 0 || f.HashCount() != 0 || f.SetBits() != 0 || f.EstimatedCount() != 0 {
		t.Fatalf("expected zero metrics on zero-value Filter")
	}
	if f.EstimatedFalsePositiveRate() != 0 {
		t.Fatalf("expected 0 FPR on zero-value Filter")
	}
	if got := f.String(); got != "bloom[bits=0 hashes=0]" {
		t.Fatalf("String() = %q, want bloom[bits=0 hashes=0]", got)
	}
	f.Clear()
	f.AddAll(slices.Values([]string(nil)))
	c := f.Clone()
	if !f.Compatible(c) {
		t.Fatalf("expected zero-value clone to be compatible")
	}
	assertPanicsWithValue(t, "bloom: filter is uninitialized; construct with New or NewWithParams", func() {
		f.Add("x")
	})
	assertPanicsWithValue(t, "bloom: filter is uninitialized; construct with New or NewWithParams", func() {
		f.AddAll(slices.Values([]string{"x"}))
	})
}

func TestFilter_OperationsAndCloneUnion(t *testing.T) {
	t.Parallel()

	type item struct {
		id  int
		tag string
	}

	f := New[item](200, 0.01)
	if f.SetBits() != 0 || f.EstimatedCount() != 0 || f.EstimatedFalsePositiveRate() != 0 {
		t.Fatalf("expected empty filter stats")
	}

	batch := make([]item, 100)
	for i := range batch {
		batch[i] = item{id: i, tag: fmt.Sprintf("t%d", i)}
	}
	f.AddAll(slices.Values(batch))

	for _, it := range batch {
		if !f.Has(it) {
			t.Fatalf("false negative for %+v", it)
		}
	}
	if f.SetBits() == 0 || f.EstimatedCount() == 0 || f.EstimatedFalsePositiveRate() <= 0 {
		t.Fatalf("expected non-zero stats after inserts")
	}

	// Clone and Union.
	a := New[string](100, 0.01)
	b := a.Clone()
	a.Add("alpha")
	b.Add("beta")
	if !a.Compatible(b) || a.Compatible(nil) {
		t.Fatalf("unexpected Compatible result")
	}
	if a.Compatible(New[string](100, 0.01)) {
		t.Fatalf("expected distinct seeds to be incompatible")
	}
	a.Union(b)
	if !a.Has("alpha") || !a.Has("beta") {
		t.Fatalf("expected Union to contain both items")
	}
	if b.Has("alpha") {
		t.Fatalf("expected source filter b to stay isolated")
	}

	assertPanicsWithValue(t, "bloom: cannot union incompatible filters; derive compatible filters with Clone", func() {
		a.Union(New[string](100, 0.01))
	})

	// Clear resets bits and stats.
	a.Clear()
	if a.SetBits() != 0 || a.Has("alpha") || a.Has("beta") {
		t.Fatalf("expected cleared filter")
	}

	// Saturated filter returns BitLen as EstimatedCount.
	sat := NewWithParams[int](4, 2)
	for i := range 20 {
		sat.Add(i)
	}
	if sat.SetBits() != 4 || sat.EstimatedCount() != 4 {
		t.Fatalf("saturated stats: set=%d est=%d, want 4, 4", sat.SetBits(), sat.EstimatedCount())
	}
	if got := sat.String(); got != "bloom[bits=4 hashes=2]" {
		t.Fatalf("String() = %q, want bloom[bits=4 hashes=2]", got)
	}
}

func TestEstimateCount_MonotonicAndOverflowSafe(t *testing.T) {
	t.Parallel()

	// Monotonicity across every fill count for numHashes=1, numBits=100.
	prev := 0
	for set := 0; set <= 100; set++ {
		got := estimateCount(100, 1, set)
		if got < prev || got > 100 {
			t.Fatalf("estimateCount(100, 1, %d) = %d (prev=%d), want monotonic in [0, 100]", set, got, prev)
		}
		prev = got
	}
	// Near-saturation on large filters must clamp instead of overflowing int32/int64.
	if got := estimateCount(1<<27, 1, (1<<27)-1); got != 1<<27 {
		t.Fatalf("estimateCount(1<<27, 1, full-1) = %d, want %d", got, 1<<27)
	}
	if got := estimateCount(1<<30, 7, (1<<30)-1); got != 1<<30 {
		t.Fatalf("estimateCount(1<<30, 7, full-1) = %d, want %d", got, 1<<30)
	}

	// NaN is rejected on Add and returns false on Has.
	f := New[float64](16, 0.01)
	if f.Has(math.NaN()) {
		t.Fatal("Has(NaN) should be false")
	}
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on Filter.Add(NaN)")
		}
	}()
	f.Add(math.NaN())
}

func TestFilter_CompatibilityAndZeroClone(t *testing.T) {
	t.Parallel()

	var zero Filter[string]
	if cl := zero.Clone(); cl.BitLen() != 0 || cl.HashCount() != 0 {
		t.Fatalf("Clone of zero value should remain zero, got bits=%d hashes=%d", cl.BitLen(), cl.HashCount())
	}

	a := NewWithParams[string](128, 3)
	cases := []struct {
		name  string
		other *Filter[string]
	}{
		{name: "nil filter", other: nil},
		{name: "different bit len", other: NewWithParams[string](256, 3)},
		{name: "different hash count", other: NewWithParams[string](128, 4)},
		{name: "different seed", other: NewWithParams[string](128, 3)},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if a.Compatible(tc.other) {
				t.Fatalf("expected Compatible == false for %s", tc.name)
			}
		})
	}
}

func TestProbeDistribution_NoClustering(t *testing.T) {
	t.Parallel()
	const (
		numBits   = 10000
		numHashes = 10
		h1        = 0x123456789abcdef0
	)
	cases := []struct {
		name string
		h2   uint64
	}{
		{name: "zero", h2: 0},
		{name: "one", h2: 1},
		{name: "half_ring", h2: 1 << 63},
		{name: "third_ring", h2: math.MaxUint64 / 3},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := NewWithParams[int](numBits, numHashes)
			addProbeHashes(f.words, f.numBits, f.numHashes, h1, tc.h2)
			if got := f.SetBits(); got < 9 {
				t.Fatalf("SetBits() = %d for h2=%#x, want >= 9", got, tc.h2)
			}
			if !hasProbeHashes(f.words, f.numBits, f.numHashes, h1, tc.h2) {
				t.Fatalf("hasProbeHashes returned false for inserted probe h2=%#x", tc.h2)
			}
		})
	}
}
