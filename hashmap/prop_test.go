package hashmap

import (
	"maps"
	"slices"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func TestHashMap_Properties(t *testing.T) {
	t.Parallel()

	proptest.MutableMap(t, proptest.MapSpec[int, int]{
		New:   func() collections.MutableMap[int, int] { return New[int, int]() },
		Key:   rapid.IntRange(-40, 40),
		Value: rapid.IntRange(-100, 100),
		CheckInternal: func(t *rapid.T, m collections.MutableMap[int, int]) {
			hm := m.(*HashMap[int, int])
			proptest.True(t, "bulk flags quiescent", !hm.inBulk && !hm.selfIter)
		},
	})

	proptest.Check(t, "Wrap/Bidirectional_live_aliasing_and_Clear_detachment", func(t *rapid.T) {
		raw := rapid.MapOfN(rapid.IntRange(-20, 20), rapid.IntRange(-100, 100), 0, 20).Draw(t, "raw")
		m := Wrap(raw)
		proptest.Equal(t, "Size", m.Size(), len(raw))

		// Mutations on m propagate to raw.
		k1 := rapid.IntRange(-20, 20).Draw(t, "k1")
		v1 := rapid.IntRange(-100, 100).Draw(t, "v1")
		m.Put(k1, v1)
		proptest.Equal(t, "Put visible in raw", raw[k1], v1)

		// Mutations on raw propagate to m.
		k2 := rapid.IntRange(-20, 20).Draw(t, "k2")
		v2 := rapid.IntRange(-100, 100).Draw(t, "v2")
		raw[k2] = v2
		got2, ok2 := m.Get(k2)
		proptest.True(t, "raw insert visible in m.Get", ok2)
		proptest.Equal(t, "raw insert val", got2, v2)
		proptest.Equal(t, "raw insert Size", m.Size(), len(raw))

		delete(raw, k2)
		proptest.False(t, "raw delete visible in m.ContainsKey", m.ContainsKey(k2))

		// Clear allocates a fresh map and detaches from raw.
		rawSnapshot := maps.Clone(raw)
		m.Clear()
		proptest.True(t, "Empty after Clear", m.Empty())
		m.Put(k1, v1+1)
		proptest.True(t, "raw unchanged after Clear+Put", maps.Equal(raw, rawSnapshot))

		nilWrapped := Wrap[int, int](nil)
		proptest.True(t, "Wrap(nil) empty", nilWrapped.Empty())
		nilWrapped.Put(k1, v1)
		got, ok := nilWrapped.Get(k1)
		proptest.True(t, "Wrap(nil) Get ok", ok)
		proptest.Equal(t, "Wrap(nil) Get val", got, v1)
	})

	proptest.Check(t, "NonComparableValues/Slice_values_roundtrip", func(t *rapid.T) {
		m := New[int, []int]()
		k := rapid.IntRange(-20, 20).Draw(t, "k")
		vs := rapid.SliceOfN(rapid.IntRange(-10, 10), 0, 8).Draw(t, "vs")
		m.Put(k, vs)
		got, ok := m.Get(k)
		proptest.True(t, "Get ok", ok)
		proptest.SliceEqual(t, "Get slice val", got, vs)
	})

	proptest.Check(t, "ZeroValue_and_Options/Safe_reads_Clear_writable_and_precedence", func(t *rapid.T) {
		var z HashMap[int, int]
		k := rapid.IntRange(-20, 20).Draw(t, "k")
		proptest.Equal(t, "untouched Size", z.Size(), 0)
		proptest.True(t, "untouched Empty", z.Empty())
		proptest.False(t, "untouched ContainsKey", z.ContainsKey(k))
		got, ok := z.Get(k)
		proptest.False(t, "untouched Get ok", ok)
		proptest.Equal(t, "untouched Get zero", got, 0)
		z.Remove(k)
		ks, vs := proptest.CollectSeq2(z.All())
		proptest.SliceEqual(t, "untouched All keys", ks, nil)
		proptest.SliceEqual(t, "untouched All vals", vs, nil)
		proptest.SliceEqual(t, "untouched Keys", proptest.CollectSeq(z.Keys()), nil)
		proptest.SliceEqual(t, "untouched Values", proptest.CollectSeq(z.Values()), nil)
		proptest.Equal(t, "untouched String", z.String(), "map[]")

		// Clear allocates internal map so subsequent Put succeeds.
		z.Clear()
		z.Put(k, 42)
		gotAfter, okAfter := z.Get(k)
		proptest.True(t, "writable after Clear", okAfter && gotAfter == 42)

		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")
		pos := rapid.IntRange(0, 32).Draw(t, "pos")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New[int, int](WithCapacity(neg))
		})
		m := New[int, int](WithCapacity(neg), WithCapacity(pos))
		m.Put(1, slices.Max([]int{1, 2}))
		proptest.Equal(t, "last option wins", m.Size(), 1)
	})
}

func TestHashMap_Complexity(t *testing.T) {
	m := New[int, int](WithCapacity(1_000))
	for i := range 1_000 {
		m.Put(i, i)
	}

	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Get", func() { sink, sinkBool = m.Get(500) })
	proptest.AssertZeroAllocs(t, "ContainsKey", func() { sinkBool = m.ContainsKey(500) })
	proptest.AssertZeroAllocs(t, "Size_and_Empty", func() { sink = m.Size(); sinkBool = m.Empty() })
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
	proptest.AssertBigO(t, "Get", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		m := New[int, int](WithCapacity(n))
		for i := range n {
			m.Put(i, i)
		}
		return func(iters int) {
			for i := range iters {
				v, _ := m.Get(i % n)
				sink = v
			}
		}
	})

	proptest.AssertBigO(t, "Put_Remove", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		m := New[int, int](WithCapacity(n + 16))
		for i := range n {
			m.Put(i, i)
		}
		return func(iters int) {
			for i := range iters {
				k := i % n
				m.Remove(k)
				m.Put(k, i)
			}
		}
	})

	proptest.AssertBigOBatch(t, "Clear", proptest.BigO1, proptest.GraphSizes, 16, func(n, batch int) func() {
		mapsSlice := make([]*HashMap[int, int], batch)
		for b := range mapsSlice {
			hm := New[int, int](WithCapacity(n))
			for i := range n {
				hm.Put(i, i)
			}
			mapsSlice[b] = hm
		}
		return func() {
			for _, hm := range mapsSlice {
				hm.Clear()
			}
		}
	})

	proptest.AssertBigO(t, "All", proptest.BigON, proptest.StandardSizes, func(n int) func(int) {
		m := New[int, int](WithCapacity(n))
		for i := range n {
			m.Put(i, i)
		}
		return func(iters int) {
			for range iters {
				sum := 0
				for k, v := range m.All() {
					sum += k + v
				}
				sink = sum
			}
		}
	})
	_ = sink
}
