package countmin

import (
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func TestSketch_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "NoUndercount_Bound_and_RoundTrip", func(t *rapid.T) {
		s := NewWithParams(128, 4)
		model := make(map[string]uint64)
		var total uint64
		n := rapid.IntRange(0, 60).Draw(t, "n")
		for range n {
			k := rapid.StringMatching(`[a-z]{1,4}`).Draw(t, "k")
			c := uint64(rapid.IntRange(1, 20).Draw(t, "c"))
			s.AddString(k, c)
			model[k] += c
			total += c
		}
		proptest.Equal(t, "Total", s.Total(), total)
		for k, want := range model {
			est := s.EstimateString(k)
			proptest.True(t, "no undercount", est >= want)
			proptest.True(t, "bounded by total", est <= total)
			proptest.Equal(t, "Estimate == EstimateString", s.Estimate([]byte(k)), est)
		}
		decoded, err := FromBytes(s.ToBytes())
		proptest.True(t, "FromBytes ok", err == nil)
		proptest.True(t, "table roundtrip", slices.Equal(decoded.table, s.table))
		proptest.Equal(t, "total roundtrip", decoded.Total(), s.Total())
	})

	cmGen := rapid.Custom(func(t *rapid.T) *Sketch {
		s := NewWithParams(64, 3)
		n := rapid.IntRange(0, 20).Draw(t, "n")
		for range n {
			k := rapid.StringMatching(`[a-z]{1,4}`).Draw(t, "k")
			c := uint64(rapid.IntRange(1, 20).Draw(t, "c"))
			s.AddString(k, c)
		}
		return s
	})
	cmUnion := func(a, b *Sketch) *Sketch {
		out := a.Clone()
		out.Union(b)
		return out
	}
	cmEq := func(a, b *Sketch) bool {
		return a.Compatible(b) && a.Total() == b.Total() && slices.Equal(a.table, b.table)
	}
	proptest.CommutativeMonoid(t, "CountMin", proptest.AlgebraSpec[*Sketch]{
		Gen:      cmGen,
		Identity: func() *Sketch { return NewWithParams(64, 3) },
		Combine:  cmUnion,
		Equal:    cmEq,
		Clone:    (*Sketch).Clone,
	})
	proptest.MonoidHomomorphism(
		t,
		"CountMin_Serialization",
		cmGen,
		func() *Sketch { return NewWithParams(64, 3) },
		cmUnion,
		func() *Sketch { return NewWithParams(64, 3) },
		cmUnion,
		func(s *Sketch) *Sketch {
			dec, err := FromBytes(s.ToBytes())
			if err != nil {
				panic(err)
			}
			return dec
		},
		cmEq,
	)
}

func TestSketch_Complexity(t *testing.T) {
	s := New(0.01, 0.01)
	key := []byte("metric-name")
	const keyStr = "metric-name"
	var sinkU uint64
	proptest.AssertZeroAllocs(t, "Add", func() { s.Add(key, 1) })
	proptest.AssertZeroAllocs(t, "AddString", func() { s.AddString(keyStr, 1) })
	proptest.AssertZeroAllocs(t, "Estimate", func() { sinkU = s.Estimate(key) })
	proptest.AssertZeroAllocs(t, "EstimateString", func() { sinkU = s.EstimateString(keyStr) })
	_ = sinkU
}

func TestSketch_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	s := New(0.01, 0.01)
	key := []byte("metric-name")
	var sinkU uint64
	proptest.AssertBigO(t, "Estimate", proptest.BigO1, proptest.StandardSizes, func(_ int) func(int) {
		return func(iters int) {
			for range iters {
				sinkU = s.Estimate(key)
			}
		}
	})
	_ = sinkU
}

func FuzzFromBytes(f *testing.F) {
	pop := NewWithParams(32, 3)
	pop.AddString("alpha", 5)
	pop.AddString("beta", 12)
	f.Add(NewWithParams(32, 3).ToBytes())
	f.Add(pop.ToBytes())
	f.Add([]byte{})
	f.Add([]byte("CMS1"))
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
		if est := dec.Estimate([]byte("probe")); est > dec.Total() {
			t.Fatalf("Estimate=%d exceeds Total=%d", est, dec.Total())
		}
		for _, v := range dec.table {
			if v > dec.Total() {
				t.Fatalf("cell=%d exceeds Total=%d", v, dec.Total())
			}
		}
	})
}
