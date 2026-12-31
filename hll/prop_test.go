package hll

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func TestSketch_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "RoundTrip_and_Union_laws", func(t *rapid.T) {
		a := New(WithPrecision(10))
		b := New(WithPrecision(10))
		xs := rapid.SliceOfN(rapid.String(), 0, 25).Draw(t, "xs")
		ys := rapid.SliceOfN(rapid.String(), 0, 25).Draw(t, "ys")
		for _, x := range xs {
			a.AddString(x)
		}
		for _, y := range ys {
			b.Add([]byte(y))
		}
		raw, err := a.MarshalBinary()
		proptest.True(t, "MarshalBinary ok", err == nil)
		var decoded Sketch
		err = decoded.UnmarshalBinary(raw)
		proptest.True(t, "UnmarshalBinary ok", err == nil)
		proptest.True(t, "regs roundtrip", slices.Equal(decoded.regs, a.regs))

		ab := decoded.Clone()
		ab.Union(b)
		ba := b.Clone()
		ba.Union(a)
		proptest.True(t, "Union commutative", slices.Equal(ab.regs, ba.regs))

		aa := a.Clone()
		aa.Union(a)
		proptest.True(t, "Union idempotent", slices.Equal(aa.regs, a.regs))
	})

	wAcc := proptest.NewWitness(t, "linear_counting", "harmonic_mean")
	proptest.Check(t, "Accuracy_Sanity", func(t *rapid.T) {
		// Precision 12 (m=4096) with n in [100, 5000] covers linear counting.
		n := rapid.IntRange(100, 5000).Draw(t, "n")
		h := New(WithPrecision(12))
		for i := range n {
			h.AddString(fmt.Sprintf("item-%d", i))
		}
		if slices.Contains(h.regs, 0) {
			wAcc.Hit("linear_counting")
		}
		est := float64(h.Count())
		relErr := math.Abs(est-float64(n)) / float64(n)
		proptest.True(t, "linear counting relative error < 15%", relErr < 0.15)

		// Precision 10 (m=1024, 2.5*m=2560) with nLarge in [4000, 8000]
		// guarantees the harmonic-mean HLL estimator runs (stderr ~3.25%).
		nLarge := rapid.IntRange(4000, 8000).Draw(t, "nLarge")
		hl := New(WithPrecision(10))
		for i := range nLarge {
			hl.AddString(fmt.Sprintf("large-%d", i))
		}
		if !slices.Contains(hl.regs, 0) {
			wAcc.Hit("harmonic_mean")
		}
		estLarge := float64(hl.Count())
		relErrLarge := math.Abs(estLarge-float64(nLarge)) / float64(nLarge)
		proptest.True(t, "harmonic mean relative error < 20%", relErrLarge < 0.20)
	})
	wAcc.Verify()

	hllGen := rapid.Custom(func(t *rapid.T) *Sketch {
		h := New(WithPrecision(8))
		for _, x := range rapid.SliceOfN(rapid.String(), 0, 20).Draw(t, "xs") {
			h.AddString(x)
		}
		return h
	})
	hllUnion := func(a, b *Sketch) *Sketch {
		out := a.Clone()
		out.Union(b)
		return out
	}
	type hllSnap struct {
		p    uint8
		regs []uint8
	}
	hllEq := func(a, b *Sketch) bool {
		return a.Compatible(b) && slices.Equal(a.regs, b.regs)
	}
	proptest.JoinSemilattice(t, "HLL", proptest.AlgebraSpec[*Sketch, hllSnap]{
		Gen:      hllGen,
		Identity: func() *Sketch { return New(WithPrecision(8)) },
		Combine:  hllUnion,
		Observe: func(h *Sketch) hllSnap {
			return hllSnap{p: h.p, regs: slices.Clone(h.regs)}
		},
		Equal: func(a, b hllSnap) bool {
			return a.p == b.p && slices.Equal(a.regs, b.regs)
		},
	})
	proptest.MonoidHomomorphism(
		t,
		"HLL_Serialization",
		hllGen,
		func() *Sketch { return New(WithPrecision(8)) },
		hllUnion,
		func() *Sketch { return New(WithPrecision(8)) },
		hllUnion,
		func(h *Sketch) *Sketch {
			raw, err := h.MarshalBinary()
			if err != nil {
				panic(err)
			}
			var dec Sketch
			if err := dec.UnmarshalBinary(raw); err != nil {
				panic(err)
			}
			return &dec
		},
		hllEq,
	)
}

func TestSketch_Complexity(t *testing.T) {
	h := New(WithPrecision(14))
	key := []byte("session-token-12345")
	const keyStr = "session-token-12345"
	var sinkU uint64
	proptest.AssertZeroAllocs(t, "Add", func() { h.Add(key) })
	proptest.AssertZeroAllocs(t, "AddString", func() { h.AddString(keyStr) })
	proptest.AssertZeroAllocs(t, "AddHash", func() { h.AddHash(0x123456789abcdef0) })
	proptest.AssertZeroAllocs(t, "Count", func() { sinkU = h.Count() })
	_ = sinkU
}

func TestSketch_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	key := []byte("metric-key")
	proptest.AssertBigO(t, "Add", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		h := New(WithPrecision(14))
		for i := range n {
			h.AddString(fmt.Sprintf("k-%d", i))
		}
		return func(iters int) {
			for range iters {
				h.Add(key)
			}
		}
	})
}

func hllFuzzSeeds() [][]byte {
	pop := New(WithPrecision(8))
	pop.AddString("alpha")
	pop.AddString("beta")
	emptyRaw, err := New(WithPrecision(4)).MarshalBinary()
	if err != nil {
		panic(err)
	}
	popRaw, err := pop.MarshalBinary()
	if err != nil {
		panic(err)
	}
	return [][]byte{
		emptyRaw,
		popRaw,
		{},
		[]byte("HLL1\x01\x03"),
	}
}

func FuzzUnmarshalBinary(f *testing.F) {
	for _, s := range hllFuzzSeeds() {
		f.Add(s)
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
		_ = dec.Count()
		cl := dec.Clone()
		cl.Union(&dec)
		if !slices.Equal(cl.regs, dec.regs) {
			t.Fatal("self-Union not idempotent")
		}
	})
}

func TestFuzzUnmarshalBinary_SeedReachability(t *testing.T) {
	t.Parallel()
	sawValid, sawInvalid := false, false
	for _, data := range hllFuzzSeeds() {
		var dec Sketch
		if err := dec.UnmarshalBinary(data); err != nil {
			sawInvalid = true
			continue
		}
		if dec.Count() > 0 {
			sawValid = true
		}
	}
	if !sawValid || !sawInvalid {
		t.Fatalf("seed corpus missing branch: sawValid=%v sawInvalid=%v", sawValid, sawInvalid)
	}
}
