package ddsketch

import (
	"math"
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

type storeSnap struct {
	bins   []uint64
	offset int32
	count  uint64
}

type sketchSnap struct {
	alpha     float64
	maxBins   int
	zeroCount uint64
	pos       storeSnap
	neg       storeSnap
	minVal    float64
	maxVal    float64
}

func observeSketch(s *Sketch) sketchSnap {
	return sketchSnap{
		alpha:     s.effectiveAlpha(),
		maxBins:   s.effectiveMaxBins(),
		zeroCount: s.zeroCount,
		pos: storeSnap{
			bins:   slices.Clone(s.pos.bins),
			offset: s.pos.offset,
			count:  s.pos.count,
		},
		neg: storeSnap{
			bins:   slices.Clone(s.neg.bins),
			offset: s.neg.offset,
			count:  s.neg.count,
		},
		minVal: s.minVal,
		maxVal: s.maxVal,
	}
}

func equalSnap(a, b sketchSnap) bool {
	return math.Float64bits(a.alpha) == math.Float64bits(b.alpha) &&
		a.maxBins == b.maxBins &&
		a.zeroCount == b.zeroCount &&
		a.pos.offset == b.pos.offset &&
		a.pos.count == b.pos.count &&
		slices.Equal(a.pos.bins, b.pos.bins) &&
		a.neg.offset == b.neg.offset &&
		a.neg.count == b.neg.count &&
		slices.Equal(a.neg.bins, b.neg.bins) &&
		math.Float64bits(a.minVal) == math.Float64bits(b.minVal) &&
		math.Float64bits(a.maxVal) == math.Float64bits(b.maxVal)
}

func checkStoreInvariants(t *rapid.T, name string, st *collapsingStore, maxBins int) {
	t.Helper()
	if st.count == 0 {
		proptest.Equal(t, name+" empty len", len(st.bins), 0)
		proptest.Equal(t, name+" empty offset", st.offset, int32(0))
		return
	}
	proptest.True(t, name+" len in [1, maxBins]", len(st.bins) >= 1 && len(st.bins) <= maxBins)
	proptest.True(t, name+" bins[0] > 0", st.bins[0] > 0)
	proptest.True(t, name+" bins[last] > 0", st.bins[len(st.bins)-1] > 0)
	var sum uint64
	for _, c := range st.bins {
		sum = satAdd(sum, c)
	}
	proptest.Equal(t, name+" sum == count", sum, st.count)
}

func checkInvariants(t *rapid.T, s *Sketch) {
	t.Helper()
	maxBins := s.effectiveMaxBins()
	_, inv, _ := s.effectiveMapping()
	loIdx, hiIdx := bucketIndexBounds(inv)
	checkStoreInvariants(t, "pos", &s.pos, maxBins)
	checkStoreInvariants(t, "neg", &s.neg, maxBins)
	if s.pos.count > 0 {
		posMax := int64(s.pos.offset) + int64(len(s.pos.bins)) - 1
		proptest.True(t, "pos index in bounds", int64(s.pos.offset) >= int64(loIdx) && posMax <= int64(hiIdx))
	}
	if s.neg.count > 0 {
		negMax := int64(s.neg.offset) + int64(len(s.neg.bins)) - 1
		proptest.True(t, "neg index in bounds", int64(s.neg.offset) >= int64(loIdx) && negMax <= int64(hiIdx))
	}
	err := validateDecodedBounds(s.minVal, s.maxVal, math.Float64bits(s.minVal), math.Float64bits(s.maxVal), s.zeroCount, s.pos, s.neg, inv)
	proptest.True(t, "validateDecodedBounds ok", err == nil)
}

func drawValue(t *rapid.T, label string) float64 {
	kind := rapid.IntRange(0, 4).Draw(t, label+"_kind")
	switch kind {
	case 0:
		return 0
	case 1:
		exp := rapid.IntRange(-20, 20).Draw(t, label+"_pexp")
		mant := rapid.Float64Range(1, 2).Draw(t, label+"_pmant")
		return math.Ldexp(mant, exp)
	case 2:
		exp := rapid.IntRange(-20, 20).Draw(t, label+"_nexp")
		mant := rapid.Float64Range(1, 2).Draw(t, label+"_nmant")
		return -math.Ldexp(mant, exp)
	case 3:
		return rapid.Float64Range(0.001, 10000).Draw(t, label+"_pos")
	default:
		return rapid.Float64Range(-10000, -0.001).Draw(t, label+"_neg")
	}
}

func TestSketch_Properties(t *testing.T) {
	t.Parallel()

	w := proptest.NewWitness(t, "positive", "negative", "zero", "collapsed", "uncollapsed")
	proptest.Check(t, "Accuracy_Monotonicity_ExactBounds", func(t *rapid.T) {
		alpha := 0.02
		maxBins := 64
		s := New(WithRelativeAccuracy(alpha), WithMaxBins(maxBins))
		// Mix narrow and wide draws so both uncollapsed and collapsed regimes run.
		narrow := rapid.Bool().Draw(t, "narrow")
		n := rapid.IntRange(1, 150).Draw(t, "n")
		vals := make([]float64, n)
		for i := range n {
			var v float64
			if narrow {
				v = rapid.Float64Range(10, 100).Draw(t, "nv")
			} else {
				v = drawValue(t, "v")
			}
			vals[i] = v
			s.Add(v)
		}
		checkInvariants(t, s)
		if s.pos.count > 0 {
			w.Hit("positive")
		}
		if s.neg.count > 0 {
			w.Hit("negative")
		}
		if s.zeroCount > 0 {
			w.Hit("zero")
		}
		collapsed := len(s.pos.bins) == maxBins || len(s.neg.bins) == maxBins
		if collapsed {
			w.Hit("collapsed")
		} else {
			w.Hit("uncollapsed")
		}

		slices.Sort(vals)
		minV, ok := s.Min()
		proptest.True(t, "Min ok", ok)
		proptest.Equal(t, "Min exact", minV, vals[0])
		maxV, ok := s.Max()
		proptest.True(t, "Max ok", ok)
		proptest.Equal(t, "Max exact", maxV, vals[len(vals)-1])
		proptest.Equal(t, "Count exact", s.Count(), uint64(len(vals)))

		qs := []float64{0, 0.1, 0.25, 0.5, 0.75, 0.9, 0.95, 0.99, 1}
		prev := math.Inf(-1)
		for _, q := range qs {
			got, ok := s.Quantile(q)
			proptest.True(t, "Quantile ok", ok)
			proptest.True(t, "Quantile in [min, max]", got >= minV && got <= maxV)
			proptest.True(t, "Quantile monotonic", got >= prev)
			prev = got
			if !collapsed {
				rank := int(q * float64(len(vals)-1))
				want := vals[rank]
				if want == 0 {
					proptest.Equal(t, "exact zero quantile", got, 0.0)
				} else {
					tol := alpha*math.Abs(want) + 1e-12*math.Abs(want)
					proptest.True(t, "relative error <= alpha", math.Abs(got-want) <= tol)
				}
			}
		}
	})
	w.Verify()

	for _, tc := range []struct {
		name    string
		maxBins int
	}{
		{"bins8_collapsing", 8},
		{"bins128_wide", 128},
	} {
		gen := rapid.Custom(func(t *rapid.T) *Sketch {
			s := New(WithRelativeAccuracy(0.05), WithMaxBins(tc.maxBins))
			n := rapid.IntRange(0, 40).Draw(t, "n")
			for range n {
				s.Add(drawValue(t, "v"))
			}
			return s
		})
		combine := func(a, b *Sketch) *Sketch {
			out := a.Clone()
			out.Union(b)
			return out
		}
		proptest.CommutativeMonoid(t, tc.name, proptest.AlgebraSpec[*Sketch, sketchSnap]{
			Gen:           gen,
			Identity:      func() *Sketch { return New(WithRelativeAccuracy(0.05), WithMaxBins(tc.maxBins)) },
			Combine:       combine,
			Observe:       observeSketch,
			Equal:         equalSnap,
			CheckInternal: checkInvariants,
		})
	}

	// Stream concatenation homomorphism: sketch(xs ++ ys) == Union(sketch(xs), sketch(ys)).
	sliceGen := rapid.Custom(func(t *rapid.T) []float64 {
		n := rapid.IntRange(0, 30).Draw(t, "n")
		out := make([]float64, n)
		for i := range n {
			out[i] = drawValue(t, "v")
		}
		return out
	})
	buildFromSlice := func(xs []float64) *Sketch {
		s := New(WithRelativeAccuracy(0.05), WithMaxBins(8))
		for _, v := range xs {
			s.Add(v)
		}
		return s
	}
	sketchUnion := func(a, b *Sketch) *Sketch {
		out := a.Clone()
		out.Union(b)
		return out
	}
	proptest.MonoidHomomorphism(
		t,
		"DDSketch_StreamConcat",
		sliceGen,
		func() []float64 { return nil },
		func(a, b []float64) []float64 {
			out := make([]float64, 0, len(a)+len(b))
			out = append(out, a...)
			out = append(out, b...)
			return out
		},
		func() *Sketch { return New(WithRelativeAccuracy(0.05), WithMaxBins(8)) },
		sketchUnion,
		buildFromSlice,
		func(a, b *Sketch) bool { return equalSnap(observeSketch(a), observeSketch(b)) },
	)

	// Serialization round-trip homomorphism.
	serGen := rapid.Custom(func(t *rapid.T) *Sketch {
		s := New(WithRelativeAccuracy(0.05), WithMaxBins(16))
		n := rapid.IntRange(0, 30).Draw(t, "n")
		for range n {
			s.Add(drawValue(t, "v"))
		}
		return s
	})
	proptest.MonoidHomomorphism(
		t,
		"DDSketch_Serialization",
		serGen,
		func() *Sketch { return New(WithRelativeAccuracy(0.05), WithMaxBins(16)) },
		sketchUnion,
		func() *Sketch { return New(WithRelativeAccuracy(0.05), WithMaxBins(16)) },
		sketchUnion,
		func(s *Sketch) *Sketch {
			raw, err := s.MarshalBinary()
			if err != nil {
				panic(err)
			}
			var dec Sketch
			if err := dec.UnmarshalBinary(raw); err != nil {
				panic(err)
			}
			return &dec
		},
		func(a, b *Sketch) bool { return equalSnap(observeSketch(a), observeSketch(b)) },
	)
}

func TestSketch_Complexity(t *testing.T) {
	s := New()
	for i := 1; i <= 500; i++ {
		s.Add(float64(i))
		s.Add(-float64(i))
	}
	other := s.Clone()
	var sinkF float64
	var sinkU uint64
	var sinkI int
	var sinkB bool
	proptest.AssertZeroAllocs(t, "Add", func() { s.Add(123.4) })
	proptest.AssertZeroAllocs(t, "AddN", func() { s.AddN(-123.4, 2) })
	proptest.AssertZeroAllocs(t, "Quantile", func() { sinkF, sinkB = s.Quantile(0.99) })
	proptest.AssertZeroAllocs(t, "Min", func() { sinkF, sinkB = s.Min() })
	proptest.AssertZeroAllocs(t, "Max", func() { sinkF, sinkB = s.Max() })
	proptest.AssertZeroAllocs(t, "Count", func() { sinkU = s.Count() })
	proptest.AssertZeroAllocs(t, "RelativeAccuracy", func() { sinkF = s.RelativeAccuracy() })
	proptest.AssertZeroAllocs(t, "MaxBins", func() { sinkI = s.MaxBins() })
	proptest.AssertZeroAllocs(t, "Compatible", func() { sinkB = s.Compatible(other) })
	proptest.AssertZeroAllocs(t, "Clear", func() { other.Clear() })
	_, _, _, _ = sinkF, sinkU, sinkI, sinkB
}

func TestSketch_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	proptest.AssertBigO(t, "Add", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		s := New()
		for i := 1; i <= n; i++ {
			s.Add(float64(i))
		}
		return func(iters int) {
			for range iters {
				s.Add(42.5)
			}
		}
	})
}

func ddsketchFuzzSeeds() [][]byte {
	emptyRaw, err := New(WithRelativeAccuracy(0.01), WithMaxBins(8)).MarshalBinary()
	if err != nil {
		panic(err)
	}
	pos := New(WithRelativeAccuracy(0.05), WithMaxBins(8))
	pos.Add(1.5)
	pos.Add(42.0)
	posRaw, err := pos.MarshalBinary()
	if err != nil {
		panic(err)
	}
	neg := New(WithRelativeAccuracy(0.05), WithMaxBins(8))
	neg.Add(-100.0)
	neg.Add(-0.5)
	neg.Add(0)
	negRaw, err := neg.MarshalBinary()
	if err != nil {
		panic(err)
	}
	col := New(WithRelativeAccuracy(0.1), WithMaxBins(4))
	for _, v := range []float64{1, 10, 100, 1e6, 1e12, -1, -1e6, 0} {
		col.Add(v)
	}
	colRaw, err := col.MarshalBinary()
	if err != nil {
		panic(err)
	}
	return [][]byte{
		emptyRaw,
		posRaw,
		negRaw,
		colRaw,
		{},
		[]byte("DDS1\x01\x00\x00\x00"),
	}
}

func FuzzUnmarshalBinary(f *testing.F) {
	for _, seed := range ddsketchFuzzSeeds() {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		var dec Sketch
		if err := dec.UnmarshalBinary(data); err != nil {
			return
		}
		round, err := dec.MarshalBinary()
		if err != nil || !slices.Equal(round, data) {
			t.Fatalf("MarshalBinary roundtrip mismatch: err=%v", err)
		}
		if !dec.Compatible(&dec) {
			t.Fatal("decoded sketch not self-compatible")
		}
		if dec.Count() > 0 {
			minV, okMin := dec.Min()
			maxV, okMax := dec.Max()
			p0, ok0 := dec.Quantile(0)
			p50, okQ := dec.Quantile(0.5)
			p1, ok1 := dec.Quantile(1)
			if !okMin || !okMax || !ok0 || !okQ || !ok1 || p0 != minV || p1 != maxV || minV > p50 || p50 > maxV {
				t.Fatalf("invalid decoded quantiles: min=%v p0=%v p50=%v p1=%v max=%v", minV, p0, p50, p1, maxV)
			}
		}
		cl := dec.Clone()
		cl.Union(&dec)
		if !dec.Compatible(cl) {
			t.Fatal("self-Union broke compatibility")
		}
		if got, want := cl.Count(), satAdd(dec.Count(), dec.Count()); got != want {
			t.Fatalf("self-Union Count = %d, want %d", got, want)
		}
		if dec.Count() > 0 {
			minD, _ := dec.Min()
			maxD, _ := dec.Max()
			minC, _ := cl.Min()
			maxC, _ := cl.Max()
			if minC != minD || maxC != maxD {
				t.Fatalf("self-Union changed min/max: (%v,%v) != (%v,%v)", minC, maxC, minD, maxD)
			}
		}
	})
}

func TestFuzzUnmarshalBinary_SeedReachability(t *testing.T) {
	t.Parallel()
	sawEmpty, sawPos, sawNeg, sawCollapsed, sawInvalid := false, false, false, false, false
	for _, data := range ddsketchFuzzSeeds() {
		var dec Sketch
		if err := dec.UnmarshalBinary(data); err != nil {
			sawInvalid = true
			continue
		}
		if dec.Count() == 0 {
			sawEmpty = true
			continue
		}
		if dec.pos.count > 0 {
			sawPos = true
		}
		if dec.neg.count > 0 {
			sawNeg = true
		}
		if len(dec.pos.bins) == dec.MaxBins() || len(dec.neg.bins) == dec.MaxBins() {
			sawCollapsed = true
		}
	}
	if !sawEmpty || !sawPos || !sawNeg || !sawCollapsed || !sawInvalid {
		t.Fatalf("seed corpus missing branch: empty=%v pos=%v neg=%v collapsed=%v invalid=%v",
			sawEmpty, sawPos, sawNeg, sawCollapsed, sawInvalid)
	}
}
