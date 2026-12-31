package hashring

import (
	"fmt"
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func TestRing_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "InsertionOrderIndependence_and_GetN_Distinct", func(t *rapid.T) {
		names := rapid.SliceOfN(rapid.StringMatching(`[a-z]{1,8}`), 1, 8).Draw(t, "names")
		r1 := New(WithReplicas(16))
		r2 := New(WithReplicas(16))
		for _, n := range names {
			r1.Add(n)
		}
		rev := slices.Clone(names)
		slices.Reverse(rev)
		for _, n := range rev {
			r2.Add(n)
		}
		proptest.Equal(t, "Len equal", r1.Len(), r2.Len())
		key := rapid.String().Draw(t, "key")
		g1, ok1 := r1.Get(key)
		g2, ok2 := r2.Get(key)
		proptest.True(t, "Get ok", ok1 && ok2)
		proptest.Equal(t, "Get order independent", g1, g2)

		ns1 := r1.GetN(key, r1.Len())
		ns2 := r2.GetN(key, r2.Len())
		proptest.SliceEqual(t, "GetN order independent", ns1, ns2)
		seen := make(map[string]bool, len(ns1))
		for _, n := range ns1 {
			proptest.False(t, "GetN distinct", seen[n])
			seen[n] = true
		}
	})

	proptest.Check(t, "MinimalDisruption_OnAddNode", func(t *rapid.T) {
		baseNodes := rapid.IntRange(3, 8).Draw(t, "baseNodes")
		replicas := rapid.IntRange(32, 128).Draw(t, "replicas")
		prefix := rapid.StringMatching(`[a-z]{1,4}`).Draw(t, "prefix")
		r := New(WithReplicas(replicas))
		for i := range baseNodes {
			r.Add(fmt.Sprintf("%s-n%d", prefix, i))
		}
		const keys = 500
		before := make([]string, keys)
		for i := range keys {
			node, ok := r.Get(fmt.Sprintf("%s-k-%d", prefix, i))
			proptest.True(t, "before Get ok", ok)
			before[i] = node
		}
		newNode := fmt.Sprintf("%s-new", prefix)
		r.Add(newNode)
		moved := 0
		for i := range keys {
			after, ok := r.Get(fmt.Sprintf("%s-k-%d", prefix, i))
			proptest.True(t, "after Get ok", ok)
			if after != before[i] {
				proptest.Equal(t, "moved key must move to newNode", after, newNode)
				moved++
			}
		}
		// Consistent hashing moves only keys assigned to newNode.
		proptest.True(t, "some keys moved to new node", moved > 0 && moved < keys)
	})
}

func TestRing_Complexity(t *testing.T) {
	r := New(WithReplicas(64))
	for i := range 32 {
		r.Add(fmt.Sprintf("node-%d", i))
	}
	key := "request-key-12345"
	keyBytes := []byte(key)
	var sinkS string
	var sinkB bool
	var sinkI int
	proptest.AssertZeroAllocs(t, "Get", func() { sinkS, sinkB = r.Get(key) })
	proptest.AssertZeroAllocs(t, "GetBytes", func() { sinkS, sinkB = r.GetBytes(keyBytes) })
	proptest.AssertZeroAllocs(t, "Has", func() { sinkB = r.Has("node-0") })
	proptest.AssertZeroAllocs(t, "Weight", func() { sinkI, sinkB = r.Weight("node-0") })
	proptest.AssertZeroAllocs(t, "Len", func() { sinkI = r.Len() })
	_, _, _ = sinkS, sinkB, sinkI
}

func TestRing_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sinkS string
	var sinkB bool
	proptest.AssertBigO(t, "Get", proptest.BigOLogN, []int{16, 64, 256, 1024}, func(n int) func(int) {
		r := New(WithReplicas(32))
		for i := range n {
			r.Add(fmt.Sprintf("node-%d", i))
		}
		return func(iters int) {
			for i := range iters {
				sinkS, sinkB = r.Get(fmt.Sprintf("k-%d", i%n))
			}
		}
	})
	_, _ = sinkS, sinkB
}
