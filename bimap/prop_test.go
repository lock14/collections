package bimap

import (
	"maps"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertBiMapInvariants[K, V comparable](t *rapid.T, m *BiMap[K, V]) {
	t.Helper()
	proptest.True(t, "bulk flags quiescent", !m.inBulk && !m.selfIter)
	proptest.Equal(t, "len(fwd) == len(inv)", len(m.fwd), len(m.inv))
	for k, v := range m.fwd {
		rk, ok := m.inv[v]
		proptest.True(t, "value in inv", ok)
		proptest.Equal(t, "bijection holds", rk, k)
	}
}

func TestBiMap_Properties(t *testing.T) {
	t.Parallel()

	// BiMap enforces a 1-to-1 bijection, so duplicate values across distinct
	// keys displace the previous pair rather than matching proptest.Map's
	// many-to-one value model.
	proptest.Check(t, "BiMap/Iterators_repeatability_reentrancy_and_strict_stop", func(t *rapid.T) {
		m := New[int, int]()
		n := rapid.IntRange(0, 20).Draw(t, "n")
		want := make(map[int]int, n)
		wantVals := make([]int, 0, n)
		for i := range n {
			v := i*3 + 1
			m.Set(i, v)
			want[i] = v
			wantVals = append(wantVals, v)
		}
		assertBiMapInvariants(t, m)
		proptest.Equal(t, "Len", m.Len(), n)

		proptest.AssertSeq2Contract(t, "All", m.All(), false)
		proptest.AssertSeqContract(t, "Keys", m.Keys(), false)
		proptest.AssertSeqContract(t, "Values", m.Values(), false)

		gotAll := maps.Collect(m.All())
		proptest.True(t, "All matches expected map", maps.Equal(gotAll, want))

		wantKeys := make([]int, 0, n)
		for i := range n {
			wantKeys = append(wantKeys, i)
		}
		proptest.True(t, "Keys match expected", proptest.SameMultiset(proptest.CollectSeq(m.Keys()), wantKeys))
		proptest.True(t, "Values match expected", proptest.SameMultiset(proptest.CollectSeq(m.Values()), wantVals))
	})

	proptest.Check(t, "BiMap/Atomic_bijection_model", func(t *rapid.T) {
		m := New[int, int]()
		model := make(map[int]int)
		invModel := make(map[int]int)
		keyGen := rapid.IntRange(0, 20)
		valGen := rapid.IntRange(0, 20)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertBiMapInvariants(t, m)
				proptest.Equal(t, "Len matches", m.Len(), len(model))
			},
			"Set": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := valGen.Draw(t, "v")
				m.Set(k, v)
				if oldV, ok := model[k]; ok {
					delete(invModel, oldV)
				}
				if oldK, ok := invModel[v]; ok {
					delete(model, oldK)
				}
				model[k] = v
				invModel[v] = k
			},
			"Delete": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				m.Delete(k)
				if v, ok := model[k]; ok {
					delete(model, k)
					delete(invModel, v)
				}
			},
			"DeleteValue": func(t *rapid.T) {
				v := valGen.Draw(t, "v")
				m.DeleteValue(v)
				if k, ok := invModel[v]; ok {
					delete(invModel, v)
					delete(model, k)
				}
			},
			"Get_GetKey": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				gotV, ok := m.Get(k)
				wantV, wOk := model[k]
				proptest.Equal(t, "Get ok", ok, wOk)
				proptest.Equal(t, "Get val", gotV, wantV)
				proptest.Equal(t, "Has matches", m.Has(k), wOk)

				v := valGen.Draw(t, "v")
				gotK, kOk := m.GetKey(v)
				wantK, wkOk := invModel[v]
				proptest.Equal(t, "GetKey ok", kOk, wkOk)
				proptest.Equal(t, "GetKey val", gotK, wantK)
				proptest.Equal(t, "HasValue matches", m.HasValue(v), wkOk)
			},
			"Clone": func(t *rapid.T) {
				cl := m.Clone()
				assertBiMapInvariants(t, cl)
				proptest.Equal(t, "Clone Len", cl.Len(), m.Len())
				for k, v := range model {
					gotV, ok := cl.Get(k)
					proptest.True(t, "Clone Get ok", ok)
					proptest.Equal(t, "Clone Get val", gotV, v)
				}
			},
			"SetAll_Self": func(t *rapid.T) {
				m.SetAll(m.All())
				assertBiMapInvariants(t, m)
				proptest.Equal(t, "Len unchanged after self SetAll", m.Len(), len(model))
			},
			"Clear": func(_ *rapid.T) {
				m.Clear()
				clear(model)
				clear(invModel)
			},
		})
	})

	proptest.Check(t, "BiMap/MidIterationPanic_resets_bulk_flags", func(t *rapid.T) {
		n := rapid.IntRange(1, 10).Draw(t, "n")
		m := New[int, int]()
		for i := range n {
			m.Set(i, i*10+1)
		}
		proptest.Panics(t, "panic during SetAll", func() {
			m.SetAll(func(yield func(int, int) bool) {
				for k, v := range m.All() {
					if !yield(k, v) {
						return
					}
					panic("boom")
				}
			})
		})
		assertBiMapInvariants(t, m)
	})

	proptest.Check(t, "BiMap/ZeroValue_usable", func(t *rapid.T) {
		var m BiMap[int, int]
		proptest.Equal(t, "zero Len", m.Len(), 0)
		proptest.Equal(t, "zero String", m.String(), "map[]")
		k := rapid.IntRange(-20, 20).Draw(t, "k")
		v := rapid.IntRange(-20, 20).Draw(t, "v")
		m.Set(k, v)
		assertBiMapInvariants(t, &m)
		gotV, ok := m.Get(k)
		proptest.True(t, "Get ok", ok)
		proptest.Equal(t, "Get val", gotV, v)
		gotK, ok := m.GetKey(v)
		proptest.True(t, "GetKey ok", ok)
		proptest.Equal(t, "GetKey val", gotK, k)
	})
}

func TestBiMap_Complexity(t *testing.T) {
	const n = 2048
	m := New[int, int](WithCapacity(n))
	for i := range n {
		m.Set(i, i+10000)
	}

	var sinkInt int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Get", func() { sinkInt, sinkBool = m.Get(n / 2) })
	proptest.AssertZeroAllocs(t, "GetKey", func() { sinkInt, sinkBool = m.GetKey(n/2 + 10000) })
	proptest.AssertZeroAllocs(t, "Has", func() { sinkBool = m.Has(n / 2) })
	proptest.AssertZeroAllocs(t, "HasValue", func() { sinkBool = m.HasValue(n/2 + 10000) })
	proptest.AssertZeroAllocs(t, "Len", func() { sinkInt = m.Len() })

	proptest.AssertZeroAllocsIter(t, "All_FullScan", func() int {
		sum, n := 0, 0
		for k, v := range m.All() {
			sum += k + v
			n++
		}
		sinkInt = sum
		return n
	})
	proptest.AssertZeroAllocsIter(t, "Keys_FullScan", func() int {
		sum, n := 0, 0
		for k := range m.Keys() {
			sum += k
			n++
		}
		sinkInt = sum
		return n
	})
	proptest.AssertZeroAllocsIter(t, "Values_FullScan", func() int {
		sum, n := 0, 0
		for v := range m.Values() {
			sum += v
			n++
		}
		sinkInt = sum
		return n
	})
	_, _ = sinkInt, sinkBool
}

func TestBiMap_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sinkInt int
	var sinkBool bool
	proptest.AssertBigO(t, "Get", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		m := New[int, int](WithCapacity(n))
		for i := range n {
			m.Set(i, i*3+1)
		}
		return func(iters int) {
			for i := range iters {
				sinkInt, sinkBool = m.Get(i % n)
			}
		}
	})

	proptest.AssertBigO(t, "GetKey", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		m := New[int, int](WithCapacity(n))
		for i := range n {
			m.Set(i, i*3+1)
		}
		return func(iters int) {
			for i := range iters {
				sinkInt, sinkBool = m.GetKey((i%n)*3 + 1)
			}
		}
	})

	proptest.AssertBigO(t, "Set_Delete", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		m := New[int, int](WithCapacity(n * 2))
		for i := range n {
			m.Set(i, i+n*2)
		}
		return func(iters int) {
			for i := range iters {
				k := n + (i % n)
				m.Set(k, k+n*2)
				m.Delete(k)
			}
		}
	})
	_, _ = sinkInt, sinkBool
}
