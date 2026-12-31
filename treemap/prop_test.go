package treemap

import (
	"cmp"
	"math"
	"slices"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/comparator"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func checkBTreeInvariants[K comparable, V comparable](t *rapid.T, m *TreeMap[K, V]) {
	t.Helper()
	proptest.True(t, "bulk flags quiescent", !m.inBulk && !m.selfIter)
	proptest.True(t, "degree >= 2", m.degree >= 2)
	if m.root == nil {
		proptest.Equal(t, "nil root size", m.size, 0)
		return
	}

	var zeroK K
	var zeroV V
	leafDepth := -1
	totalKeys := 0

	var walk func(n *node[K, V], depth int, hasLo bool, lo K, hasHi bool, hi K)
	walk = func(n *node[K, V], depth int, hasLo bool, lo K, hasHi bool, hi K) {
		proptest.True(t, "node non-nil", n != nil)
		proptest.Equal(t, "len(keys)==len(values)", len(n.keys), len(n.values))

		maxKeys := 2*m.degree - 1
		if n == m.root {
			proptest.True(t, "root keys <= 2t-1", len(n.keys) <= maxKeys)
			if !n.leaf {
				proptest.True(t, "internal root keys >= 1", len(n.keys) >= 1)
			}
		} else {
			minKeys := m.degree - 1
			proptest.True(t, "non-root key bounds", len(n.keys) >= minKeys && len(n.keys) <= maxKeys)
		}

		// Spare slice capacity must be zeroed for GC safety.
		fullK := n.keys[:cap(n.keys)]
		for i := len(n.keys); i < len(fullK); i++ {
			proptest.Equal(t, "spare key zeroed", fullK[i], zeroK)
		}
		fullV := n.values[:cap(n.values)]
		for i := len(n.values); i < len(fullV); i++ {
			proptest.Equal(t, "spare val zeroed", fullV[i], zeroV)
		}
		fullC := n.children[:cap(n.children)]
		for i := len(n.children); i < len(fullC); i++ {
			proptest.True(t, "spare child nil", fullC[i] == nil)
		}

		for i, k := range n.keys {
			if i > 0 {
				proptest.True(t, "node keys strictly sorted", m.comparator(n.keys[i-1], k) < 0)
			}
			if hasLo {
				proptest.True(t, "key > lo separator", m.comparator(lo, k) < 0)
			}
			if hasHi {
				proptest.True(t, "key < hi separator", m.comparator(k, hi) < 0)
			}
		}
		totalKeys += len(n.keys)

		if n.leaf {
			proptest.Equal(t, "leaf children len", len(n.children), 0)
			if leafDepth == -1 {
				leafDepth = depth
			} else {
				proptest.Equal(t, "uniform leaf depth", depth, leafDepth)
			}
			return
		}

		proptest.Equal(t, "internal children len", len(n.children), len(n.keys)+1)
		for i, child := range n.children {
			cHasLo, cLo := hasLo, lo
			cHasHi, cHi := hasHi, hi
			if i > 0 {
				cHasLo, cLo = true, n.keys[i-1]
			}
			if i < len(n.keys) {
				cHasHi, cHi = true, n.keys[i]
			}
			walk(child, depth+1, cHasLo, cLo, cHasHi, cHi)
		}
	}

	walk(m.root, 0, false, zeroK, false, zeroK)
	proptest.Equal(t, "total keys == size", totalKeys, m.size)
}

func TestTreeMap_Properties(t *testing.T) {
	t.Parallel()

	t.Run("DefaultDegree", func(t *testing.T) {
		proptest.SortedMap(t, proptest.SortedMapSpec[int, int]{
			New:     func() collections.SortedMap[int, int] { return New[int, int]() },
			Key:     rapid.IntRange(-40, 40),
			Query:   rapid.IntRange(-50, 50),
			Value:   rapid.IntRange(-100, 100),
			Compare: cmp.Compare[int],
			CheckInternal: func(t *rapid.T, m collections.SortedMap[int, int]) {
				checkBTreeInvariants(t, m.(*TreeMap[int, int]))
			},
		})
	})

	t.Run("Degree2_MinimumBTree", func(t *testing.T) {
		proptest.SortedMap(t, proptest.SortedMapSpec[int, int]{
			New: func() collections.SortedMap[int, int] {
				return New[int, int](WithDegree(2))
			},
			Key:     rapid.IntRange(-40, 40),
			Query:   rapid.IntRange(-50, 50),
			Value:   rapid.IntRange(-100, 100),
			Compare: cmp.Compare[int],
			CheckInternal: func(t *rapid.T, m collections.SortedMap[int, int]) {
				checkBTreeInvariants(t, m.(*TreeMap[int, int]))
			},
		})
	})

	t.Run("ReverseComparator_Degree3", func(t *testing.T) {
		rev := comparator.Reverse(comparator.NaturalOrder[int]())
		proptest.SortedMap(t, proptest.SortedMapSpec[int, int]{
			New: func() collections.SortedMap[int, int] {
				return NewFunc[int, int](rev, WithDegree(3))
			},
			Key:     rapid.IntRange(-40, 40),
			Query:   rapid.IntRange(-50, 50),
			Value:   rapid.IntRange(-100, 100),
			Compare: rev,
			CheckInternal: func(t *rapid.T, m collections.SortedMap[int, int]) {
				checkBTreeInvariants(t, m.(*TreeMap[int, int]))
			},
		})
	})

	proptest.Check(t, "BTree/Pointer_keys_and_values_GC_zeroing_stateful", func(t *rapid.T) {
		deg := rapid.SampledFrom([]int{2, 3, 4}).Draw(t, "degree")
		cmpPtr := func(a, b *int) int { return cmp.Compare(*a, *b) }
		m := NewFunc[*int, *int](cmpPtr, WithDegree(deg))
		model := make(map[int]*int)
		keyGen := rapid.IntRange(-25, 25)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				checkBTreeInvariants(t, m)
				proptest.Equal(t, "Len", m.Len(), len(model))
			},
			"Set": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := rapid.Int().Draw(t, "v")
				m.Set(&k, &v)
				model[k] = &v
			},
			"Delete": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				m.Delete(&k)
				delete(model, k)
			},
			"PopFirst": func(t *rapid.T) {
				k, v, ok := m.PopFirst()
				proptest.Equal(t, "PopFirst ok", ok, len(model) > 0)
				if !ok {
					return
				}
				proptest.Equal(t, "PopFirst val", *v, *model[*k])
				delete(model, *k)
			},
			"PopLast": func(t *rapid.T) {
				k, v, ok := m.PopLast()
				proptest.Equal(t, "PopLast ok", ok, len(model) > 0)
				if !ok {
					return
				}
				proptest.Equal(t, "PopLast val", *v, *model[*k])
				delete(model, *k)
			},
			"Clear": func(_ *rapid.T) {
				m.Clear()
				clear(model)
			},
		})
	})

	proptest.Check(t, "BTree/TopDown_absent_Delete_rebalance_preserves_entries_and_keys", func(t *rapid.T) {
		type taggedKey struct {
			id  int
			tag int
		}
		byID := func(a, b taggedKey) int { return cmp.Compare(a.id, b.id) }
		deg := rapid.SampledFrom([]int{2, 3}).Draw(t, "degree")
		m := NewFunc[taggedKey, int](byID, WithDegree(deg))

		ks := rapid.SliceOfN(rapid.IntRange(-40, 40), 0, 45).Draw(t, "ks")
		for i, k := range ks {
			m.Set(taggedKey{id: k, tag: i}, k*10)
		}
		beforeK, beforeV := proptest.CollectSeq2(m.All())

		for range 15 {
			probe := rapid.IntRange(-60, 60).Draw(t, "probe")
			if !m.Has(taggedKey{id: probe}) {
				m.Delete(taggedKey{id: probe, tag: -1})
				checkBTreeInvariants(t, m)
				afterK, afterV := proptest.CollectSeq2(m.All())
				proptest.SliceEqual(t, "keys preserved after absent Delete", afterK, beforeK)
				proptest.SliceEqual(t, "vals preserved after absent Delete", afterV, beforeV)
			}
		}
	})

	proptest.Check(t, "NonComparable/Slice_keys_and_slice_values", func(t *rapid.T) {
		m := NewFunc[[]int, []int](slices.Compare[[]int], WithDegree(2))
		type kv struct {
			k []int
			v []int
		}
		var model []kv
		n := rapid.IntRange(0, 25).Draw(t, "n")
		for i := range n {
			k := rapid.SliceOfN(rapid.IntRange(0, 4), 0, 5).Draw(t, "k")
			v := []int{i, len(k)}
			m.Set(k, v)
			idx := slices.IndexFunc(model, func(e kv) bool { return slices.Compare(e.k, k) == 0 })
			if idx >= 0 {
				model[idx].v = v
			} else {
				model = append(model, kv{k: k, v: v})
			}
		}
		slices.SortFunc(model, func(a, b kv) int { return slices.Compare(a.k, b.k) })
		gotK, gotV := proptest.CollectSeq2(m.All())
		proptest.Equal(t, "Len", m.Len(), len(model))
		proptest.Equal(t, "len(gotK)", len(gotK), len(model))
		for i, want := range model {
			proptest.Equal(t, "slice key matches model", slices.Compare(gotK[i], want.k), 0)
			proptest.SliceEqual(t, "slice val matches model", gotV[i], want.v)
			lookedUp, ok := m.Get(want.k)
			proptest.True(t, "Get slice key ok", ok)
			proptest.SliceEqual(t, "Get slice val", lookedUp, want.v)
		}
	})

	proptest.Check(t, "Comparator/Equivalence_classes_across_Get_Proximity_Range_Delete", func(t *rapid.T) {
		type item struct {
			id  int
			tag string
		}
		byID := func(a, b item) int { return cmp.Compare(a.id, b.id) }
		m := NewFunc[item, int](byID, WithDegree(2))

		id := rapid.IntRange(-20, 20).Draw(t, "id")
		v1 := rapid.Int().Draw(t, "v1")
		v2 := rapid.Int().Draw(t, "v2")
		m.Set(item{id: id, tag: "first"}, v1)
		m.Set(item{id: id, tag: "second"}, v2)

		proptest.Equal(t, "Len", m.Len(), 1)
		proptest.True(t, "Has equivalent", m.Has(item{id: id, tag: "probe"}))
		gotV, ok := m.Get(item{id: id, tag: "probe"})
		proptest.True(t, "Get equivalent ok", ok)
		proptest.Equal(t, "Get updated val", gotV, v2)

		fk, fv, okF := m.Floor(item{id: id, tag: "probe"})
		proptest.True(t, "Floor ok", okF)
		proptest.Equal(t, "Floor retains original key tag", fk.tag, "first")
		proptest.Equal(t, "Floor val", fv, v2)

		bk, _ := proptest.CollectSeq2(m.Between(item{id: id, tag: "lo"}, item{id: id + 1, tag: "hi"}))
		proptest.Equal(t, "Between equivalent len", len(bk), 1)

		m.Delete(item{id: id, tag: "deleter"})
		proptest.Equal(t, "Delete deletes by comparator equivalence", m.Len(), 0)
	})

	proptest.Check(t, "Ordering/Float64_NaN_and_signed_zero_deterministic", func(t *rapid.T) {
		special := rapid.SampledFrom([]float64{
			math.NaN(), math.Inf(-1), -1.0, math.Copysign(0, -1), 0.0, 1.0, math.Inf(1),
		})
		xs := rapid.SliceOfN(rapid.OneOf(special, rapid.Float64Range(-10, 10)), 0, 25).Draw(t, "xs")
		m := New[float64, int](WithDegree(2))
		type kv struct {
			k float64
			v int
		}
		var model []kv
		for i, x := range xs {
			m.Set(x, i)
			idx := slices.IndexFunc(model, func(e kv) bool { return cmp.Compare(e.k, x) == 0 })
			if idx >= 0 {
				model[idx].v = i
			} else {
				model = append(model, kv{k: x, v: i})
			}
		}
		slices.SortFunc(model, func(a, b kv) int { return cmp.Compare(a.k, b.k) })
		gotK, gotV := proptest.CollectSeq2(m.All())
		proptest.Equal(t, "Len", m.Len(), len(model))
		proptest.Equal(t, "len(gotK)", len(gotK), len(model))
		for i, want := range model {
			proptest.Equal(t, "key matches model", cmp.Compare(gotK[i], want.k), 0)
			proptest.Equal(t, "val matches model", gotV[i], want.v)
		}
	})

	proptest.Check(t, "Options/Precedence_slice_isolation_and_panics", func(t *rapid.T) {
		badDeg := rapid.IntRange(-100, 1).Draw(t, "badDeg")
		proptest.Panics(t, "WithDegree(<2)", func() {
			New[int, int](WithDegree(badDeg))
		})
		proptest.Panics(t, "NewFunc nil comparator", func() {
			NewFunc[int, int](nil)
		})

		opts := make([]Option, 1, 4)
		opts[0] = WithDegree(4)
		opts[:2][1] = WithDegree(16)
		m := New[int, int](opts...)
		proptest.Equal(t, "degree applied", m.degree, 4)
		mSentinel := New[int, int](opts[:2][1])
		proptest.Equal(t, "caller opts backing array preserved", mSentinel.degree, 16)

		mDeg := New[int, int](WithDegree(badDeg), WithDegree(4))
		proptest.Equal(t, "last WithDegree wins", mDeg.degree, 4)
	})
}

func TestTreeMap_Complexity(t *testing.T) {
	const n = 100_000
	cmpDef, callsDef := proptest.CountingComparator(cmp.Compare[int])
	m := NewFunc[int, int](cmpDef)
	for i := range n {
		m.Set(i*2, i)
	}

	*callsDef = 0
	_, _ = m.Get(n - 2)
	proptest.AssertCallsInRange(t, "Get_DefaultDegree_100k", *callsDef, 1, 35)

	*callsDef = 0
	_, _, _ = m.Floor(n - 1)
	proptest.AssertCallsInRange(t, "Floor_DefaultDegree_100k", *callsDef, 1, 35)

	*callsDef = 0
	_, _, _ = m.Higher(n - 1)
	proptest.AssertCallsInRange(t, "Higher_DefaultDegree_100k", *callsDef, 1, 35)

	*callsDef = 0
	m.Set(n-1, 42)
	m.Delete(n - 1)
	proptest.AssertCallsInRange(t, "Set_and_Delete_DefaultDegree_100k", *callsDef, 1, 80)

	*callsDef = 0
	count := 0
	for range m.Between(50_000, 50_040) {
		count++
	}
	if count != 20 {
		t.Fatalf("Between count = %d, want 20", count)
	}
	proptest.AssertCallsInRange(t, "Between_k20_of_100k_DefaultDegree", *callsDef, 1, 80)

	cmpDeg2, callsDeg2 := proptest.CountingComparator(cmp.Compare[int])
	m2 := NewFunc[int, int](cmpDeg2, WithDegree(2))
	for i := range n {
		m2.Set(i*2, i)
	}
	*callsDeg2 = 0
	_, _ = m2.Get(n - 2)
	proptest.AssertCallsInRange(t, "Get_Degree2_100k", *callsDeg2, 1, 85)

	*callsDeg2 = 0
	for range m2.Between(50_000, 50_040) {
	}
	proptest.AssertCallsInRange(t, "Between_k20_of_100k_Degree2", *callsDeg2, 1, 180)

	*callsDef = 0
	var sink int
	var sinkOK bool
	proptest.AssertZeroAllocs(t, "Get", func() { sink, sinkOK = m.Get(1024) })
	if !sinkOK {
		t.Fatal("expected Get(1024) hit")
	}
	proptest.AssertZeroAllocs(t, "First_and_Last", func() {
		k1, _, _ := m.First()
		k2, _, _ := m.Last()
		sink = k1 + k2
	})
	*callsDef = 0
	proptest.AssertZeroAllocsIter(t, "All_EarlyBreak", func() int {
		cnt := 0
		for k := range m.Keys() {
			sink = k
			cnt++
			break
		}
		return cnt
	})
	proptest.AssertMaxCalls(t, "Keys_ZeroComparisons", *callsDef, 0)
	_, _ = sink, sinkOK
}

func TestTreeMap_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	proptest.AssertBigO(t, "Get", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		m := New[int, int]()
		for i := range n {
			m.Set(i*2, i)
		}
		return func(iters int) {
			for i := range iters {
				v, _ := m.Get((i % n) * 2)
				sink = v
			}
		}
	})

	proptest.AssertBigO(t, "Set_Delete", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		m := New[int, int]()
		for i := range n {
			m.Set(i*2, i)
		}
		return func(iters int) {
			for i := range iters {
				k := (i%n)*2 + 1
				m.Set(k, i)
				m.Delete(k)
			}
		}
	})

	proptest.AssertBigO(t, "Between_Window20", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		m := New[int, int]()
		for i := range n {
			m.Set(i, i)
		}
		mid := n / 2
		return func(iters int) {
			for range iters {
				sum := 0
				for k := range m.Between(mid, mid+20) {
					sum += k
				}
				sink = sum
			}
		}
	})

	proptest.AssertBigOBatch(t, "Clear", proptest.BigO1, proptest.GraphSizes, 16, func(n, batch int) func() {
		maps := make([]*TreeMap[int, int], batch)
		for b := range maps {
			tm := New[int, int]()
			for i := range n {
				tm.Set(i, i)
			}
			maps[b] = tm
		}
		return func() {
			for _, tm := range maps {
				tm.Clear()
			}
		}
	})
	_ = sink
}
