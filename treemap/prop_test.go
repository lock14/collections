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

		// Keys strictly ascending and within separator bounds.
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

	proptest.Check(t, "BTree/Degree2_pointer_values_GC_zeroing_stateful", func(t *rapid.T) {
		deg := rapid.SampledFrom([]int{2, 3, 4}).Draw(t, "degree")
		m := NewOrdered[int, *int](WithDegree[int](deg))
		model := make(map[int]*int)
		keyGen := rapid.IntRange(-30, 30)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				checkBTreeInvariants(t, m)
				proptest.Equal(t, "Size", m.Size(), len(model))
			},
			"Put": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := rapid.Int().Draw(t, "v")
				p := &v
				m.Put(k, p)
				model[k] = p
			},
			"Remove": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				m.Remove(k)
				delete(model, k)
			},
			"PollFirst": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				k, v := m.PollFirst()
				proptest.Equal(t, "PollFirst val", v, model[k])
				delete(model, k)
			},
			"PollLast": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				k, v := m.PollLast()
				proptest.Equal(t, "PollLast val", v, model[k])
				delete(model, k)
			},
			"Clear": func(_ *rapid.T) {
				m.Clear()
				clear(model)
			},
		})
	})

	proptest.Check(t, "Comparator/Equivalent_key_overwrite_retains_stored_key", func(t *rapid.T) {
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
		fk, fv := m.First()
		proptest.Equal(t, "retained original key", fk.tag, "first")
		proptest.Equal(t, "updated value", fv, v2)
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

	proptest.Check(t, "Options/Invalid_degree_nil_comparator_and_slice_isolation", func(t *rapid.T) {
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

		// NewOrdered must not mutate a caller's slice with spare capacity.
		opts := make([]Option[int], 1, 4)
		opts[0] = WithDegree[int](3)
		_ = NewOrdered[int, int](opts...)
		proptest.Equal(t, "caller opts len unchanged", len(opts), 1)
	})
}
