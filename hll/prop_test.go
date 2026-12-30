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
		decoded, err := FromBytes(a.ToBytes())
		proptest.True(t, "FromBytes ok", err == nil)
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

	proptest.Check(t, "Accuracy_Sanity", func(t *rapid.T) {
		n := rapid.IntRange(100, 5000).Draw(t, "n")
		h := New(WithPrecision(12))
		for i := range n {
			h.AddString(fmt.Sprintf("item-%d", i))
		}
		est := float64(h.Count())
		relErr := math.Abs(est-float64(n)) / float64(n)
		proptest.True(t, "relative error < 15%", relErr < 0.15)
	})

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
	hllEq := func(a, b *Sketch) bool {
		return a.Compatible(b) && slices.Equal(a.regs, b.regs)
	}
	proptest.JoinSemilattice(t, "HLL", proptest.AlgebraSpec[*Sketch]{
		Gen:      hllGen,
		Identity: func() *Sketch { return New(WithPrecision(8)) },
		Combine:  hllUnion,
		Equal:    hllEq,
		Clone:    (*Sketch).Clone,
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
			dec, err := FromBytes(h.ToBytes())
			if err != nil {
				panic(err)
			}
			return dec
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

	h := New(WithPrecision(14))
	key := []byte("metric-key")
	proptest.AssertBigO(t, "Add", proptest.BigO1, proptest.StandardSizes, func(_ int) func(int) {
		return func(iters int) {
			for range iters {
				h.Add(key)
			}
		}
	})
}

func FuzzFromBytes(f *testing.F) {
	pop := New(WithPrecision(8))
	pop.AddString("alpha")
	pop.AddString("beta")
	f.Add(New(WithPrecision(4)).ToBytes())
	f.Add(pop.ToBytes())
	f.Add([]byte{})
	f.Add([]byte("HLL1\x01\x03"))
	f.Fuzz(func(t *testing.T, data []byte) {
		dec, err := FromBytes(data)
		if err != nil {
			return
		}
		if !slices.Equal(dec.ToBytes(), data) {
			t.Fatal("ToBytes roundtrip mismatch")
		}
		if !dec.Compatible(dec) {
			t.Fatal("decoded sketch not self-compatible")
		}
		_ = dec.Count()
		cl := dec.Clone()
		cl.Union(dec)
		if !slices.Equal(cl.regs, dec.regs) {
			t.Fatal("self-Union not idempotent")
		}
	})
}
