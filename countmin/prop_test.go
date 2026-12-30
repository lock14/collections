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
