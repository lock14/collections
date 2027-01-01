package hll

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func (h *Sketch) materializeRegs() []uint8 {
	m := 1 << uint(h.effectivePrecision())
	if h.regs != nil {
		return slices.Clone(h.regs)
	}
	regs := make([]uint8, m)
	for _, e := range h.sparse {
		if e != 0 {
			regs[e>>6] = uint8(e & 0x3f)
		}
	}
	return regs
}

func checkInvariants(t *rapid.T, h *Sketch) {
	p := h.effectivePrecision()
	m := uint32(1 << uint(p))
	maxRank := 64 - p + 1
	if h.regs != nil {
		proptest.True(t, "dense has no sparse slice", h.sparse == nil)
		proptest.Equal(t, "dense has zero sparseCount", h.sparseCount, 0)
		proptest.Equal(t, "dense len == m", len(h.regs), int(m))
		for _, r := range h.regs {
			proptest.True(t, "dense rank in bounds", r <= maxRank)
		}
		return
	}
	if len(h.sparse) == 0 {
		proptest.Equal(t, "empty sparse has zero count", h.sparseCount, 0)
		return
	}
	proptest.True(t, "sparse load <= 50%", h.sparseCount*2 <= len(h.sparse))
	proptest.True(t, "sparseCount <= maxSparseCount", h.sparseCount <= maxSparseCount(p))
	seen := 0
	for _, e := range h.sparse {
		if e == 0 {
			continue
		}
		seen++
		idx := e >> 6
		rank := uint8(e & 0x3f)
		proptest.True(t, "sparse idx < m", idx < m)
		proptest.True(t, "sparse rank valid", rank >= 1 && rank <= maxRank)
	}
	proptest.Equal(t, "sparseCount matches occupied slots", seen, h.sparseCount)
}

func TestSketch_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "RoundTrip_and_Union_laws", func(t *rapid.T) {
		a := New(WithPrecision(10))
		b := New(WithPrecision(10))
		xs := rapid.SliceOfN(rapid.String(), 0, 80).Draw(t, "xs")
		ys := rapid.SliceOfN(rapid.String(), 0, 80).Draw(t, "ys")
		for _, x := range xs {
			a.AddString(x)
		}
		for _, y := range ys {
			b.Add([]byte(y))
		}
		checkInvariants(t, a)
		checkInvariants(t, b)

		raw, err := a.MarshalBinary()
		proptest.True(t, "MarshalBinary ok", err == nil)
		var decoded Sketch
		err = decoded.UnmarshalBinary(raw)
		proptest.True(t, "UnmarshalBinary ok", err == nil)
		checkInvariants(t, &decoded)
		proptest.True(t, "regs roundtrip", slices.Equal(decoded.materializeRegs(), a.materializeRegs()))

		ab := decoded.Clone()
		ab.Union(b)
		ba := b.Clone()
		ba.Union(a)
		checkInvariants(t, ab)
		checkInvariants(t, ba)
		proptest.True(t, "Union commutative", slices.Equal(ab.materializeRegs(), ba.materializeRegs()))

		aa := a.Clone()
		aa.Union(a)
		proptest.True(t, "Union idempotent", slices.Equal(aa.materializeRegs(), a.materializeRegs()))
	})

	wAcc := proptest.NewWitness(t, "sparse", "dense")
	proptest.Check(t, "Accuracy_Sanity", func(t *rapid.T) {
		// Precision 12 (maxSparseCount = 256) with n in [10, 200] stays sparse.
		n := rapid.IntRange(10, 200).Draw(t, "n")
		h := New(WithPrecision(12))
		for i := range n {
			h.AddString(fmt.Sprintf("item-%d", i))
		}
		proptest.True(t, "sparse mode active", h.regs == nil)
		wAcc.Hit("sparse")
		est := float64(h.Count())
		relErr := math.Abs(est-float64(n)) / float64(n)
		proptest.True(t, "sparse relative error < 15%", relErr < 0.15)

		// Precision 10 (maxSparseCount = 64) with nLarge in [500, 5000] promotes to dense.
		nLarge := rapid.IntRange(500, 5000).Draw(t, "nLarge")
		hl := New(WithPrecision(10))
		for i := range nLarge {
			hl.AddString(fmt.Sprintf("large-%d", i))
		}
		proptest.True(t, "dense mode active", hl.regs != nil)
		wAcc.Hit("dense")
		estLarge := float64(hl.Count())
		relErrLarge := math.Abs(estLarge-float64(nLarge)) / float64(nLarge)
		proptest.True(t, "dense relative error < 20%", relErrLarge < 0.20)
	})
	wAcc.Verify()

	hllGen := rapid.Custom(func(t *rapid.T) *Sketch {
		h := New(WithPrecision(8))
		for _, x := range rapid.SliceOfN(rapid.String(), 0, 30).Draw(t, "xs") {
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
		return a.Compatible(b) && slices.Equal(a.materializeRegs(), b.materializeRegs())
	}
	proptest.JoinSemilattice(t, "HLL", proptest.AlgebraSpec[*Sketch, hllSnap]{
		Gen:      hllGen,
		Identity: func() *Sketch { return New(WithPrecision(8)) },
		Combine:  hllUnion,
		Observe: func(h *Sketch) hllSnap {
			return hllSnap{p: h.effectivePrecision(), regs: h.materializeRegs()}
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
	h.Add(key)
	var sinkU uint64
	proptest.AssertZeroAllocs(t, "Add_sparse", func() { h.Add(key) })
	proptest.AssertZeroAllocs(t, "AddString_sparse", func() { h.AddString(keyStr) })
	proptest.AssertZeroAllocs(t, "Count_sparse", func() { sinkU = h.Count() })

	hd := New(WithPrecision(14))
	for i := range 2000 {
		hd.AddHash(uint64(i) * 0x9e3779b97f4a7c15)
	}
	proptest.AssertZeroAllocs(t, "Add_dense", func() { hd.Add(key) })
	proptest.AssertZeroAllocs(t, "AddString_dense", func() { hd.AddString(keyStr) })
	proptest.AssertZeroAllocs(t, "AddHash_dense", func() { hd.AddHash(0x123456789abcdef0) })
	proptest.AssertZeroAllocs(t, "Count_dense", func() { sinkU = hd.Count() })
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
	emptyRaw, err := New(WithPrecision(4)).MarshalBinary()
	if err != nil {
		panic(err)
	}
	sp := New(WithPrecision(8))
	sp.AddString("alpha")
	sp.AddString("beta")
	spRaw, err := sp.MarshalBinary()
	if err != nil {
		panic(err)
	}
	dn := New(WithPrecision(8))
	for i := range 50 {
		dn.AddString(fmt.Sprintf("k-%d", i))
	}
	dnRaw, err := dn.MarshalBinary()
	if err != nil {
		panic(err)
	}
	return [][]byte{
		emptyRaw,
		spRaw,
		dnRaw,
		{},
		[]byte("HLL1\x02\x03\x00\x00"),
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
		if !slices.Equal(cl.materializeRegs(), dec.materializeRegs()) {
			t.Fatal("self-Union not idempotent")
		}
	})
}

func TestFuzzUnmarshalBinary_SeedReachability(t *testing.T) {
	t.Parallel()
	sawSparse, sawDense, sawInvalid := false, false, false
	for _, data := range hllFuzzSeeds() {
		var dec Sketch
		if err := dec.UnmarshalBinary(data); err != nil {
			sawInvalid = true
			continue
		}
		if dec.regs != nil {
			sawDense = true
		} else if dec.Count() > 0 {
			sawSparse = true
		}
	}
	if !sawSparse || !sawDense || !sawInvalid {
		t.Fatalf("seed corpus missing branch: sawSparse=%v sawDense=%v sawInvalid=%v", sawSparse, sawDense, sawInvalid)
	}
}
