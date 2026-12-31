package countmin

import (
	"fmt"
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func TestSketch_Properties(t *testing.T) {
	t.Parallel()

	wCM := proptest.NewWitness(t, "exact_single_key", "multi_key")
	proptest.Check(t, "NoUndercount_Bound_and_RoundTrip", func(t *rapid.T) {
		s := NewWithParams(128, 4)
		model := make(map[string]uint64)
		var total uint64
		n := rapid.OneOf(rapid.Just(1), rapid.IntRange(0, 60)).Draw(t, "n")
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
			if len(model) == 1 {
				proptest.Equal(t, "exact single-key estimate", est, want)
			}
			proptest.Equal(t, "Estimate == EstimateString", s.Estimate([]byte(k)), est)
		}
		if len(model) == 1 {
			wCM.Hit("exact_single_key")
			// Ensure an absent key is strictly below total on a low-load sketch.
			proptest.True(t, "absent estimate < total", s.EstimateString("__absent__") < total)
		} else if len(model) > 1 {
			wCM.Hit("multi_key")
		}
		raw, err := s.MarshalBinary()
		proptest.True(t, "MarshalBinary ok", err == nil)
		var decoded Sketch
		err = decoded.UnmarshalBinary(raw)
		proptest.True(t, "UnmarshalBinary ok", err == nil)
		proptest.True(t, "table roundtrip", slices.Equal(decoded.table, s.table))
		proptest.Equal(t, "total roundtrip", decoded.Total(), s.Total())
	})
	wCM.Verify()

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
	type cmSnap struct {
		width int
		depth int
		total uint64
		table []uint64
	}
	cmEq := func(a, b *Sketch) bool {
		return a.Compatible(b) && a.Total() == b.Total() && slices.Equal(a.table, b.table)
	}
	proptest.CommutativeMonoid(t, "CountMin", proptest.AlgebraSpec[*Sketch, cmSnap]{
		Gen:      cmGen,
		Identity: func() *Sketch { return NewWithParams(64, 3) },
		Combine:  cmUnion,
		Observe: func(s *Sketch) cmSnap {
			return cmSnap{width: s.width, depth: s.depth, total: s.total, table: slices.Clone(s.table)}
		},
		Equal: func(a, b cmSnap) bool {
			return a.width == b.width && a.depth == b.depth && a.total == b.total && slices.Equal(a.table, b.table)
		},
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

	key := []byte("metric-name")
	var sinkU uint64
	proptest.AssertBigO(t, "Estimate", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		s := New(0.01, 0.01)
		for i := range n {
			s.AddString(fmt.Sprintf("k-%d", i), 1)
		}
		return func(iters int) {
			for range iters {
				sinkU = s.Estimate(key)
			}
		}
	})
	_ = sinkU
}

func countminFuzzSeeds() [][]byte {
	pop := NewWithParams(32, 3)
	pop.AddString("alpha", 5)
	pop.AddString("beta", 12)
	emptyRaw, err := NewWithParams(32, 3).MarshalBinary()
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
		[]byte("CMS1"),
	}
}

func FuzzUnmarshalBinary(f *testing.F) {
	for _, s := range countminFuzzSeeds() {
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

func TestFuzzUnmarshalBinary_SeedReachability(t *testing.T) {
	t.Parallel()
	sawValid, sawInvalid := false, false
	for _, data := range countminFuzzSeeds() {
		var dec Sketch
		if err := dec.UnmarshalBinary(data); err != nil {
			sawInvalid = true
			continue
		}
		if dec.Total() > 0 {
			sawValid = true
		}
	}
	if !sawValid || !sawInvalid {
		t.Fatalf("seed corpus missing branch: sawValid=%v sawInvalid=%v", sawValid, sawInvalid)
	}
}
