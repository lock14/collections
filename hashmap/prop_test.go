package hashmap

import (
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func TestHashMap_Properties(t *testing.T) {
	t.Parallel()

	proptest.Map(t, proptest.MapSpec[int, int]{
		New:   func() collections.Map[int, int] { return New[int, int]() },
		Key:   rapid.IntRange(-40, 40),
		Value: rapid.IntRange(-100, 100),
		CheckInternal: func(t *rapid.T, m collections.Map[int, int]) {
			hm := m.(*HashMap[int, int])
			proptest.True(t, "bulk flags quiescent", !hm.inBulk && !hm.selfIter)
		},
	})

	proptest.Check(t, "HashMap/ZeroValue_and_Wrap_aliasing", func(t *rapid.T) {
		var z HashMap[int, int]
		proptest.Equal(t, "zero Len", z.Len(), 0)
		proptest.Equal(t, "zero String", z.String(), "map[]")
		k := rapid.IntRange(-20, 20).Draw(t, "k")
		v := rapid.IntRange(-20, 20).Draw(t, "v")
		z.Set(k, v)
		got, ok := z.Get(k)
		proptest.True(t, "Get ok", ok)
		proptest.Equal(t, "Get val", got, v)

		raw := map[int]int{}
		w := Wrap(raw)
		w.Set(k, v)
		proptest.Equal(t, "Wrap aliases raw", raw[k], v)
		w.Clear()
		proptest.Equal(t, "Clear replaces backing map", raw[k], v)
		proptest.Equal(t, "Clear empties wrapper", w.Len(), 0)
	})
}

func TestHashMap_Complexity(t *testing.T) {
	m := New[int, int](WithCapacity(1000))
	for i := range 1000 {
		m.Set(i, i)
	}
	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Get", func() { sink, sinkBool = m.Get(500) })
	proptest.AssertZeroAllocs(t, "Has", func() { sinkBool = m.Has(500) })
	proptest.AssertZeroAllocs(t, "Len", func() { sink = m.Len() })
	proptest.AssertZeroAllocsIter(t, "All_EarlyBreak", func() {
		for k, v := range m.All() {
			sink = k + v
			break
		}
	})
	_, _ = sink, sinkBool
}

func TestHashMap_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	var sinkBool bool
	proptest.AssertBigO(t, "Get", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		m := New[int, int](WithCapacity(n))
		for i := range n {
			m.Set(i, i)
		}
		return func(iters int) {
			for i := range iters {
				sink, sinkBool = m.Get(i % n)
			}
		}
	})
	_, _ = sink, sinkBool
}
