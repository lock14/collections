package bimap

import (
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

	proptest.Check(t, "BiMap/Atomic_bijection_model", func(t *rapid.T) {
		m := New[int, int]()
		model := make(map[int]int)
		invModel := make(map[int]int)

		steps := rapid.IntRange(0, 120).Draw(t, "steps")
		for range steps {
			op := rapid.IntRange(0, 4).Draw(t, "op")
			switch op {
			case 0, 1: // Set
				k := rapid.IntRange(0, 20).Draw(t, "k")
				v := rapid.IntRange(0, 20).Draw(t, "v")
				m.Set(k, v)
				if oldV, ok := model[k]; ok {
					delete(invModel, oldV)
				}
				if oldK, ok := invModel[v]; ok {
					delete(model, oldK)
				}
				model[k] = v
				invModel[v] = k
			case 2: // Delete
				k := rapid.IntRange(0, 20).Draw(t, "k")
				m.Delete(k)
				if v, ok := model[k]; ok {
					delete(model, k)
					delete(invModel, v)
				}
			case 3: // DeleteValue
				v := rapid.IntRange(0, 20).Draw(t, "v")
				m.DeleteValue(v)
				if k, ok := invModel[v]; ok {
					delete(invModel, v)
					delete(model, k)
				}
			case 4: // Lookup & rare Clear
				if rapid.IntRange(0, 12).Draw(t, "clearChance") == 0 {
					m.Clear()
					clear(model)
					clear(invModel)
				} else {
					k := rapid.IntRange(0, 20).Draw(t, "k")
					gotV, ok := m.Get(k)
					wantV, wOk := model[k]
					proptest.Equal(t, "Get ok", ok, wOk)
					proptest.Equal(t, "Get val", gotV, wantV)
					v := rapid.IntRange(0, 20).Draw(t, "v")
					gotK, kOk := m.GetKey(v)
					wantK, wkOk := invModel[v]
					proptest.Equal(t, "GetKey ok", kOk, wkOk)
					proptest.Equal(t, "GetKey val", gotK, wantK)
				}
			}
			proptest.Equal(t, "Len matches", m.Len(), len(model))
			assertBiMapInvariants(t, m)
		}
	})
}

func TestBiMap_Complexity(t *testing.T) {
	const n = 2048
	m := New[int, int](WithCapacity(n))
	for i := range n {
		m.Set(i, i+10000)
	}

	if allocs := testing.AllocsPerRun(200, func() {
		_, _ = m.Get(n / 2)
	}); allocs != 0 {
		t.Fatalf("Get allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		_, _ = m.GetKey(n/2 + 10000)
	}); allocs != 0 {
		t.Fatalf("GetKey allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		_ = m.Has(n / 2)
	}); allocs != 0 {
		t.Fatalf("Has allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		_ = m.HasValue(n/2 + 10000)
	}); allocs != 0 {
		t.Fatalf("HasValue allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		for range m.All() {
			break
		}
	}); allocs != 0 {
		t.Fatalf("All early break allocated %.2f allocs/op, want 0", allocs)
	}
}

func TestBiMap_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	proptest.AssertBigO(t, "BiMap.GetKey", proptest.BigO1, []int{1024, 4096, 16384, 65536}, func(n int) func(iters int) {
		m := New[int, int](WithCapacity(n))
		for i := range n {
			m.Set(i, i*3+1)
		}
		return func(iters int) {
			for i := range iters {
				_, _ = m.GetKey((i%n)*3 + 1)
			}
		}
	})
}
