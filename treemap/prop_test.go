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
		proptest.MutableNavigableMap(t, proptest.NavigableMapSpec[int, int]{
			New:     func() collections.MutableNavigableMap[int, int] { return NewOrdered[int, int]() },
			Key:     rapid.IntRange(-40, 40),
			Query:   rapid.IntRange(-50, 50),
			Value:   rapid.IntRange(-100, 100),
			Compare: cmp.Compare[int],
			CheckInternal: func(t *rapid.T, m collections.MutableNavigableMap[int, int]) {
				checkBTreeInvariants(t, m.(*TreeMap[int, int]))
			},
		})
	})

	t.Run("Degree2_MinimumBTree", func(t *testing.T) {
		proptest.MutableNavigableMap(t, proptest.NavigableMapSpec[int, int]{
			New: func() collections.MutableNavigableMap[int, int] {
				return NewOrdered[int, int](WithDegree[int](2))
			},
			Key:     rapid.IntRange(-40, 40),
			Query:   rapid.IntRange(-50, 50),
			Value:   rapid.IntRange(-100, 100),
			Compare: cmp.Compare[int],
			CheckInternal: func(t *rapid.T, m collections.MutableNavigableMap[int, int]) {
				checkBTreeInvariants(t, m.(*TreeMap[int, int]))
			},
		})
	})

	t.Run("ReverseComparator_Degree3", func(t *testing.T) {
		rev := comparator.Reverse(comparator.NaturalOrder[int]())
		proptest.MutableNavigableMap(t, proptest.NavigableMapSpec[int, int]{
			New: func() collections.MutableNavigableMap[int, int] {
				return New[int, int](WithComparator(rev), WithDegree[int](3))
			},
			Key:     rapid.IntRange(-40, 40),
			Query:   rapid.IntRange(-50, 50),
			Value:   rapid.IntRange(-100, 100),
			Compare: rev,
			CheckInternal: func(t *rapid.T, m collections.MutableNavigableMap[int, int]) {
				checkBTreeInvariants(t, m.(*TreeMap[int, int]))
			},
		})
	})

	proptest.Check(t, "BTree/Pointer_keys_and_values_GC_zeroing_stateful", func(t *rapid.T) {
		deg := rapid.SampledFrom([]int{2, 3, 4}).Draw(t, "degree")
		cmpPtr := func(a, b *int) int { return cmp.Compare(*a, *b) }
		m := New[*int, *int](WithComparator(cmpPtr), WithDegree[*int](deg))
		model := make(map[int]*int)
		keyGen := rapid.IntRange(-25, 25)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				checkBTreeInvariants(t, m)
				proptest.Equal(t, "Size", m.Size(), len(model))
			},
			"Put": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := rapid.Int().Draw(t, "v")
				m.Put(&k, &v)
				model[k] = &v
			},
			"Remove": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				m.Remove(&k)
				delete(model, k)
			},
			"PollFirst": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				k, v := m.PollFirst()
				proptest.Equal(t, "PollFirst val", *v, *model[*k])
				delete(model, *k)
			},
			"PollLast": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				k, v := m.PollLast()
				proptest.Equal(t, "PollLast val", *v, *model[*k])
				delete(model, *k)
			},
			"Clear": func(_ *rapid.T) {
				m.Clear()
				clear(model)
			},
		})
	})

	proptest.Check(t, "BTree/TopDown_absent_Remove_rebalance_preserves_entries_and_keys", func(t *rapid.T) {
		type taggedKey struct {
			id  int
			tag int
		}
		byID := func(a, b taggedKey) int { return cmp.Compare(a.id, b.id) }
		deg := rapid.SampledFrom([]int{2, 3}).Draw(t, "degree")
		m := New[taggedKey, int](WithComparator(byID), WithDegree[taggedKey](deg))

		ks := rapid.SliceOfN(rapid.IntRange(-40, 40), 0, 45).Draw(t, "ks")
		for i, k := range ks {
			m.Put(taggedKey{id: k, tag: i}, k*10)
		}
		beforeK, beforeV := proptest.CollectSeq2(m.All())

		// Deleting absent keys may proactively borrow or merge internal nodes
		// on descent; logical entries, stored key tags, and invariants must
		// hold.
		for range 15 {
			probe := rapid.IntRange(-60, 60).Draw(t, "probe")
			if !m.ContainsKey(taggedKey{id: probe}) {
				m.Remove(taggedKey{id: probe, tag: -1})
				checkBTreeInvariants(t, m)
				afterK, afterV := proptest.CollectSeq2(m.All())
				proptest.SliceEqual(t, "keys preserved after absent Remove", afterK, beforeK)
				proptest.SliceEqual(t, "vals preserved after absent Remove", afterV, beforeV)
			}
		}
	})

	proptest.Check(t, "NonComparable/Slice_keys_and_slice_values", func(t *rapid.T) {
		m := New[[]int, []int](WithComparator(slices.Compare[[]int]), WithDegree[[]int](2))
		n := rapid.IntRange(0, 25).Draw(t, "n")
		for i := range n {
			k := rapid.SliceOfN(rapid.IntRange(0, 4), 0, 5).Draw(t, "k")
			m.Put(k, []int{i, len(k)})
		}
		gotK, gotV := proptest.CollectSeq2(m.All())
		proptest.Equal(t, "len(gotK)==Size", len(gotK), m.Size())
		for i := range gotK {
			if i > 0 {
				proptest.True(t, "slice keys strictly sorted", slices.Compare(gotK[i-1], gotK[i]) < 0)
			}
			lookedUp, ok := m.Get(gotK[i])
			proptest.True(t, "Get slice key ok", ok)
			proptest.SliceEqual(t, "Get slice val", lookedUp, gotV[i])
		}
	})

	proptest.Check(t, "Comparator/Equivalence_classes_across_Get_Proximity_Range_Remove", func(t *rapid.T) {
		type item struct {
			id  int
			tag string
		}
		byID := func(a, b item) int { return cmp.Compare(a.id, b.id) }
		m := New[item, int](WithComparator(byID), WithDegree[item](2))

		id := rapid.IntRange(-20, 20).Draw(t, "id")
		v1 := rapid.Int().Draw(t, "v1")
		v2 := rapid.Int().Draw(t, "v2")
		m.Put(item{id: id, tag: "first"}, v1)
		m.Put(item{id: id, tag: "second"}, v2)

		proptest.Equal(t, "Size", m.Size(), 1)
		proptest.True(t, "ContainsKey equivalent", m.ContainsKey(item{id: id, tag: "probe"}))
		gotV, ok := m.Get(item{id: id, tag: "probe"})
		proptest.True(t, "Get equivalent ok", ok)
		proptest.Equal(t, "Get updated val", gotV, v2)

		fk, fv, okF := m.Floor(item{id: id, tag: "probe"})
		proptest.True(t, "Floor ok", okF)
		proptest.Equal(t, "Floor retains original key tag", fk.tag, "first")
		proptest.Equal(t, "Floor val", fv, v2)

		bk, _ := proptest.CollectSeq2(m.Between(item{id: id, tag: "lo"}, item{id: id + 1, tag: "hi"}))
		proptest.Equal(t, "Between equivalent len", len(bk), 1)

		m.Remove(item{id: id, tag: "deleter"})
		proptest.True(t, "Remove deletes by comparator equivalence", m.Empty())
	})

	proptest.Check(t, "Ordering/Float64_NaN_and_signed_zero_deterministic", func(t *rapid.T) {
		special := rapid.SampledFrom([]float64{
			math.NaN(), math.Inf(-1), -1.0, math.Copysign(0, -1), 0.0, 1.0, math.Inf(1),
		})
		xs := rapid.SliceOfN(rapid.OneOf(special, rapid.Float64Range(-10, 10)), 0, 25).Draw(t, "xs")
		m := NewOrdered[float64, int](WithDegree[float64](2))
		for i, x := range xs {
			m.Put(x, i)
		}
		keys := proptest.CollectSeq(m.Keys())
		proptest.True(t, "keys sorted by cmp.Compare", slices.IsSortedFunc(keys, cmp.Compare[float64]))
		for i := 1; i < len(keys); i++ {
			proptest.True(t, "keys strictly increasing", cmp.Compare(keys[i-1], keys[i]) < 0)
		}
	})

	proptest.Check(t, "Options/Precedence_slice_isolation_and_panics", func(t *rapid.T) {
		badDeg := rapid.IntRange(-100, 1).Draw(t, "badDeg")
		proptest.Panics(t, "WithDegree(<2)", func() {
			NewOrdered[int, int](WithDegree[int](badDeg))
		})
		proptest.Panics(t, "New without comparator", func() {
			New[int, int]()
		})
		proptest.Panics(t, "NewOrdered WithComparator(nil)", func() {
			NewOrdered[int, int](WithComparator[int](nil))
		})

		rev := comparator.Reverse(comparator.NaturalOrder[int]())
		opts := make([]Option[int], 1, 4)
		opts[0] = WithComparator(rev)
		m := NewOrdered[int, int](opts...)
		proptest.Equal(t, "caller opts len unchanged", len(opts), 1)
		m.Put(1, 10)
		m.Put(2, 20)
		proptest.SliceEqual(t, "WithComparator overrides NewOrdered", proptest.CollectSeq(m.Keys()), []int{2, 1})

		mDeg := NewOrdered[int, int](WithDegree[int](badDeg), WithDegree[int](4))
		proptest.Equal(t, "last WithDegree wins", mDeg.degree, 4)
	})
}

func TestTreeMap_Complexity(t *testing.T) {
	const n = 100_000
	cmpDef, callsDef := proptest.CountingComparator(cmp.Compare[int])
	m := New[int, int](WithComparator[int](cmpDef))
	for i := range n {
		m.Put(i*2, i)
	}

	// Default degree t=32 has height <= 4 and <= 7 binary-search comparisons
	// per node.
	*callsDef = 0
	_, _ = m.Get(n - 2)
	proptest.AssertMaxCalls(t, "Get_DefaultDegree_100k", *callsDef, 35)

	*callsDef = 0
	_, _, _ = m.Floor(n - 1)
	proptest.AssertMaxCalls(t, "Floor_DefaultDegree_100k", *callsDef, 35)

	*callsDef = 0
	_, _, _ = m.Higher(n - 1)
	proptest.AssertMaxCalls(t, "Higher_DefaultDegree_100k", *callsDef, 35)

	*callsDef = 0
	m.Put(n-1, 42)
	m.Remove(n - 1)
	proptest.AssertMaxCalls(t, "Put_and_Remove_DefaultDegree_100k", *callsDef, 80)

	// Between(k=20 out of 100,000) must seek in O(k + log N), never O(N).
	*callsDef = 0
	count := 0
	for range m.Between(50_000, 50_040) {
		count++
	}
	if count != 20 {
		t.Fatalf("Between count = %d, want 20", count)
	}
	proptest.AssertMaxCalls(t, "Between_k20_of_100k_DefaultDegree", *callsDef, 80)

	// Minimum degree t=2 (height <= 16): verify O(k + log N) at max depth.
	cmpDeg2, callsDeg2 := proptest.CountingComparator(cmp.Compare[int])
	m2 := New[int, int](WithComparator[int](cmpDeg2), WithDegree[int](2))
	for i := range n {
		m2.Put(i*2, i)
	}
	*callsDeg2 = 0
	_, _ = m2.Get(n - 2)
	proptest.AssertMaxCalls(t, "Get_Degree2_100k", *callsDeg2, 85)

	*callsDeg2 = 0
	for range m2.Between(50_000, 50_040) {
	}
	proptest.AssertMaxCalls(t, "Between_k20_of_100k_Degree2", *callsDeg2, 180)

	// First, Last, and All require 0 comparator calls and 0 heap allocations.
	*callsDef = 0
	var sink int
	var sinkOK bool
	proptest.AssertZeroAllocs(t, "Get", func() { sink, sinkOK = m.Get(1024) })
	proptest.AssertZeroAllocs(t, "First_and_Last", func() {
		k1, _ := m.First()
		k2, _ := m.Last()
		sink = k1 + k2
	})
	*callsDef = 0
	proptest.AssertZeroAllocsIter(t, "All_EarlyBreak", func() {
		for k := range m.Keys() {
			sink = k
			break
		}
	})
	proptest.AssertMaxCalls(t, "Keys_ZeroComparisons", *callsDef, 0)
	_, _ = sink, sinkOK
}

func TestTreeMap_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	proptest.AssertBigO(t, "Get", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		m := NewOrdered[int, int]()
		for i := range n {
			m.Put(i*2, i)
		}
		return func(iters int) {
			for i := range iters {
				v, _ := m.Get((i % n) * 2)
				sink = v
			}
		}
	})

	proptest.AssertBigO(t, "Put_Remove", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		m := NewOrdered[int, int]()
		for i := range n {
			m.Put(i*2, i)
		}
		return func(iters int) {
			for i := range iters {
				k := (i%n)*2 + 1
				m.Put(k, i)
				m.Remove(k)
			}
		}
	})

	proptest.AssertBigO(t, "Between_Window20", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		m := NewOrdered[int, int]()
		for i := range n {
			m.Put(i, i)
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
			tm := NewOrdered[int, int]()
			for i := range n {
				tm.Put(i, i)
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
