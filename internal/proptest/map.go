package proptest

import (
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/lock14/collections"
	"pgregory.net/rapid"
)

type mapEntry[K, V any] struct {
	key K
	val V
}

// MapSpec configures the Map property suite.
type MapSpec[K, V comparable] struct {
	// New creates an empty map under test.
	New func() collections.Map[K, V]
	// Key generates keys for the map.
	Key *rapid.Generator[K]
	// Value generates values for the map.
	Value *rapid.Generator[V]
	// OrderedIter reports whether All, Keys, and Values iterate in a
	// deterministic order.
	OrderedIter bool
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, m collections.Map[K, V])
}

// SequencedMapSpec configures the SequencedMap property suite.
type SequencedMapSpec[K, V comparable] struct {
	// New creates an empty unbounded insertion-order sequenced map under test.
	New func() collections.SequencedMap[K, V]
	// Key generates keys for the map.
	Key *rapid.Generator[K]
	// Value generates values for the map.
	Value *rapid.Generator[V]
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, m collections.SequencedMap[K, V])
}

// SortedMapSpec configures the SortedMap property suite.
type SortedMapSpec[K, V comparable] struct {
	// New creates an empty sorted map under test.
	New func() collections.SortedMap[K, V]
	// Key generates keys for the map.
	Key *rapid.Generator[K]
	// Query optionally generates proximity and range query keys; defaults to
	// Key when nil.
	Query *rapid.Generator[K]
	// Value generates values for the map.
	Value *rapid.Generator[V]
	// Compare defines the map's strict total key ordering.
	Compare func(a, b K) int
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, m collections.SortedMap[K, V])
}

// Map verifies the collections.Map contract against Go's built-in map.
func Map[K, V comparable](t *testing.T, spec MapSpec[K, V]) {
	t.Helper()

	Check(t, "Map/Empty_invariants_and_Clear_idempotence", func(t *rapid.T) {
		m := spec.New()
		k := spec.Key.Draw(t, "k")
		Equal(t, "Len", m.Len(), 0)
		False(t, "Has", m.Has(k))
		gotV, ok := m.Get(k)
		var zeroV V
		False(t, "Get ok", ok)
		Equal(t, "Get zero", gotV, zeroV)
		ks, vs := CollectSeq2(m.All())
		SliceEqual(t, "All keys", ks, nil)
		SliceEqual(t, "All values", vs, nil)
		SliceEqual(t, "Keys", CollectSeq(m.Keys()), nil)
		SliceEqual(t, "Values", CollectSeq(m.Values()), nil)
		if str, ok := m.(fmt.Stringer); ok {
			Equal(t, "String", str.String(), "map[]")
		}
		m.SetAll(maps.All(map[K]V(nil)))
		Equal(t, "Len after empty SetAll", m.Len(), 0)
		m.Clear()
		m.Clear()
		Equal(t, "Len after double Clear", m.Len(), 0)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, m)
		}
	})

	Check(t, "Map/Zero_value_entry_idempotence_and_Set_Delete_cancellation", func(t *rapid.T) {
		m := spec.New()
		k := spec.Key.Draw(t, "k")
		other := spec.Key.Draw(t, "other")
		v1 := spec.Value.Draw(t, "v1")
		v2 := spec.Value.Draw(t, "v2")
		var zeroV V

		m.Set(k, zeroV)
		True(t, "Has(zeroV)", m.Has(k))
		gotZ, okZ := m.Get(k)
		True(t, "Get(zeroV) ok", okZ)
		Equal(t, "Get(zeroV) val", gotZ, zeroV)

		m.Set(k, v1)
		m.Set(k, v1)
		Equal(t, "Len after idempotent Set", m.Len(), 1)
		m.Set(k, v2)
		Equal(t, "Len after overwrite", m.Len(), 1)
		got, ok := m.Get(k)
		True(t, "Get ok after overwrite", ok)
		Equal(t, "Get v2", got, v2)

		if other != k {
			m.Set(other, v1)
			m.Delete(other)
			Equal(t, "Len after Set+Delete(other)", m.Len(), 1)
			False(t, "Has(other) after Delete", m.Has(other))
			gotK, okK := m.Get(k)
			True(t, "k still present", okK)
			Equal(t, "k value preserved", gotK, v2)
		}

		m.Delete(k)
		m.Delete(k)
		Equal(t, "Len after repeated Delete", m.Len(), 0)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, m)
		}
	})

	Check(t, "Map/Iterators_repeatability_reentrancy_and_strict_stop", func(t *rapid.T) {
		m := spec.New()
		n := rapid.IntRange(0, 20).Draw(t, "n")
		model := make(map[K]V, n)
		for range n {
			k := spec.Key.Draw(t, "k")
			v := spec.Value.Draw(t, "v")
			m.Set(k, v)
			model[k] = v
		}
		assertMapMatchesModel(t, m, model)

		AssertSeq2Contract(t, "All", m.All(), spec.OrderedIter)
		AssertSeqContract(t, "Keys", m.Keys(), spec.OrderedIter)
		AssertSeqContract(t, "Values", m.Values(), spec.OrderedIter)

		limit := rapid.IntRange(0, len(model)+1).Draw(t, "limit")
		wantLen := min(limit, len(model))
		pk, pv := CollectSeq2Prefix(m.All(), limit)
		Equal(t, "All prefix keys len", len(pk), wantLen)
		Equal(t, "All prefix vals len", len(pv), wantLen)
		for i := range pk {
			wantV, ok := model[pk[i]]
			True(t, "All prefix key in model", ok)
			Equal(t, "All prefix val matches", pv[i], wantV)
		}
		Equal(t, "Keys prefix len", len(CollectSeqPrefix(m.Keys(), limit)), wantLen)
		Equal(t, "Values prefix len", len(CollectSeqPrefix(m.Values(), limit)), wantLen)

		m.SetAll(m.All())
		assertMapMatchesModel(t, m, model)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, m)
		}
	})

	wMap := NewWitness(t, "set_overwrite", "delete_existing", "get_hit", "get_miss")
	Check(t, "Map/Stateful_model_and_String_format", func(t *rapid.T) {
		m := spec.New()
		model := make(map[K]V)

		drawExistingKey := func(t *rapid.T) (K, bool) {
			if len(model) == 0 {
				var zero K
				return zero, false
			}
			keys := slices.Collect(maps.Keys(model))
			return rapid.SampledFrom(keys).Draw(t, "existingK"), true
		}

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertMapMatchesModel(t, m, model)
				if spec.CheckInternal != nil {
					spec.CheckInternal(t, m)
				}
			},
			"Set": func(t *rapid.T) {
				var k K
				if len(model) > 0 && rapid.IntRange(0, 9).Draw(t, "reuse") < 4 {
					k, _ = drawExistingKey(t)
				} else {
					k = spec.Key.Draw(t, "k")
				}
				v := spec.Value.Draw(t, "v")
				if _, existed := model[k]; existed {
					wMap.Hit("set_overwrite")
				}
				m.Set(k, v)
				model[k] = v
			},
			"SetAll": func(t *rapid.T) {
				batchLen := rapid.IntRange(0, 6).Draw(t, "batchLen")
				entries := make([]mapEntry[K, V], batchLen)
				for i := range batchLen {
					k := spec.Key.Draw(t, "k")
					v := spec.Value.Draw(t, "v")
					entries[i] = mapEntry[K, V]{key: k, val: v}
					model[k] = v
				}
				m.SetAll(func(yield func(K, V) bool) {
					for _, e := range entries {
						if !yield(e.key, e.val) {
							return
						}
					}
				})
			},
			"Get": func(t *rapid.T) {
				var k K
				if len(model) > 0 && rapid.IntRange(0, 9).Draw(t, "reuse") < 4 {
					k, _ = drawExistingKey(t)
				} else {
					k = spec.Key.Draw(t, "k")
				}
				got, ok := m.Get(k)
				want, wantOK := model[k]
				if wantOK {
					wMap.Hit("get_hit")
				} else {
					wMap.Hit("get_miss")
				}
				Equal(t, "Get ok", ok, wantOK)
				Equal(t, "Get val", got, want)
				Equal(t, "Has", m.Has(k), wantOK)
			},
			"Delete": func(t *rapid.T) {
				var k K
				if len(model) > 0 && rapid.IntRange(0, 9).Draw(t, "reuse") < 4 {
					k, _ = drawExistingKey(t)
				} else {
					k = spec.Key.Draw(t, "k")
				}
				if _, existed := model[k]; existed {
					wMap.Hit("delete_existing")
				}
				m.Delete(k)
				delete(model, k)
			},
			"Clear": func(_ *rapid.T) {
				m.Clear()
				clear(model)
			},
		})
	})
	wMap.Verify()
}

// SequencedMap verifies the collections.SequencedMap contract
// (insertion-order, unbounded) in addition to Map.
func SequencedMap[K, V comparable](t *testing.T, spec SequencedMapSpec[K, V]) {
	t.Helper()

	Map(t, MapSpec[K, V]{
		New:         func() collections.Map[K, V] { return spec.New() },
		Key:         spec.Key,
		Value:       spec.Value,
		OrderedIter: true,
		CheckInternal: func(t *rapid.T, m collections.Map[K, V]) {
			if spec.CheckInternal != nil {
				spec.CheckInternal(t, m.(collections.SequencedMap[K, V]))
			}
		},
	})

	Check(t, "SequencedMap/Empty_singleton_and_repositioning_laws", func(t *rapid.T) {
		m := spec.New()
		_, _, ok := m.First()
		False(t, "First empty", ok)
		_, _, ok = m.Last()
		False(t, "Last empty", ok)
		_, _, ok = m.PopFirst()
		False(t, "PopFirst empty", ok)
		_, _, ok = m.PopLast()
		False(t, "PopLast empty", ok)

		k1 := spec.Key.Draw(t, "k1")
		v1 := spec.Value.Draw(t, "v1")
		m.Set(k1, v1)
		fk, fv, fok := m.First()
		lk, lv, lok := m.Last()
		True(t, "singleton First ok", fok)
		True(t, "singleton Last ok", lok)
		Equal(t, "singleton First==Last key", fk, lk)
		Equal(t, "singleton First==Last val", fv, lv)

		ks := rapid.SliceOfNDistinct(spec.Key, 2, 12, rapid.ID[K]).Draw(t, "ks")
		m.Clear()
		for _, k := range ks {
			m.Set(k, v1)
		}
		mid := ks[len(ks)/2]
		v2 := spec.Value.Draw(t, "v2")
		m.Set(mid, v2)
		SliceEqual(t, "Set(existing) keeps key order", CollectSeq(m.Keys()), ks)
		gotMid, _ := m.Get(mid)
		Equal(t, "Set(existing) updates value", gotMid, v2)

		m.SetFirst(mid, v1)
		Equal(t, "SetFirst(existing) Len", m.Len(), len(ks))
		fk, _, _ = m.First()
		Equal(t, "SetFirst(existing) moves to First", fk, mid)

		m.SetLast(mid, v2)
		Equal(t, "SetLast(existing) Len", m.Len(), len(ks))
		lk, _, _ = m.Last()
		Equal(t, "SetLast(existing) moves to Last", lk, mid)

		AssertSeq2Contract(t, "Backward", m.Backward(), true)
		AssertSeqContract(t, "BackwardKeys", m.BackwardKeys(), true)
		AssertSeqContract(t, "BackwardValues", m.BackwardValues(), true)

		beforeKeys := CollectSeq(m.Keys())
		m.SetAll(m.Backward())
		SliceEqual(t, "SetAll(Backward) keeps insertion order", CollectSeq(m.Keys()), beforeKeys)

		// Mid-iteration Clear must terminate cleanly on all 6 iterators.
		assertSeq2MidClear := func(label string, seqFn func() iter.Seq2[K, V]) {
			m.Clear()
			for _, k := range ks {
				m.Set(k, v1)
			}
			seen := 0
			for range seqFn() {
				seen++
				m.Clear()
			}
			Equal(t, label+" mid-iter Clear Len", m.Len(), 0)
			True(t, label+" mid-iter Clear terminates", seen >= 1 && seen <= len(ks))
		}
		assertSeqMidClear := func(label string, seqFn func() iter.Seq[K]) {
			m.Clear()
			for _, k := range ks {
				m.Set(k, v1)
			}
			seen := 0
			for range seqFn() {
				seen++
				m.Clear()
			}
			Equal(t, label+" mid-iter Clear Len", m.Len(), 0)
			True(t, label+" mid-iter Clear terminates", seen >= 1 && seen <= len(ks))
		}
		assertSeqValMidClear := func(label string, seqFn func() iter.Seq[V]) {
			m.Clear()
			for _, k := range ks {
				m.Set(k, v1)
			}
			seen := 0
			for range seqFn() {
				seen++
				m.Clear()
			}
			Equal(t, label+" mid-iter Clear Len", m.Len(), 0)
			True(t, label+" mid-iter Clear terminates", seen >= 1 && seen <= len(ks))
		}
		assertSeq2MidClear("All", m.All)
		assertSeqMidClear("Keys", m.Keys)
		assertSeqValMidClear("Values", m.Values)
		assertSeq2MidClear("Backward", m.Backward)
		assertSeqMidClear("BackwardKeys", m.BackwardKeys)
		assertSeqValMidClear("BackwardValues", m.BackwardValues)
	})

	Check(t, "SequencedMap/Stateful_encounter_order_model", func(t *rapid.T) {
		m := spec.New()
		var order []mapEntry[K, V]

		findIdx := func(k K) int {
			return slices.IndexFunc(order, func(e mapEntry[K, V]) bool { return e.key == k })
		}

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertOrderedMap(t, m, order)
				if spec.CheckInternal != nil {
					spec.CheckInternal(t, m)
				}
			},
			"Set": func(t *rapid.T) {
				k := spec.Key.Draw(t, "k")
				v := spec.Value.Draw(t, "v")
				m.Set(k, v)
				if idx := findIdx(k); idx >= 0 {
					order[idx].val = v
				} else {
					order = append(order, mapEntry[K, V]{key: k, val: v})
				}
			},
			"SetAll": func(t *rapid.T) {
				batchLen := rapid.IntRange(0, 6).Draw(t, "batchLen")
				entries := make([]mapEntry[K, V], batchLen)
				for i := range batchLen {
					k := spec.Key.Draw(t, "k")
					v := spec.Value.Draw(t, "v")
					entries[i] = mapEntry[K, V]{key: k, val: v}
					if idx := findIdx(k); idx >= 0 {
						order[idx].val = v
					} else {
						order = append(order, mapEntry[K, V]{key: k, val: v})
					}
				}
				m.SetAll(func(yield func(K, V) bool) {
					for _, e := range entries {
						if !yield(e.key, e.val) {
							return
						}
					}
				})
			},
			"SetFirst": func(t *rapid.T) {
				k := spec.Key.Draw(t, "k")
				v := spec.Value.Draw(t, "v")
				m.SetFirst(k, v)
				if idx := findIdx(k); idx >= 0 {
					order = slices.Delete(order, idx, idx+1)
				}
				order = append([]mapEntry[K, V]{{key: k, val: v}}, order...)
			},
			"SetLast": func(t *rapid.T) {
				k := spec.Key.Draw(t, "k")
				v := spec.Value.Draw(t, "v")
				m.SetLast(k, v)
				if idx := findIdx(k); idx >= 0 {
					order = slices.Delete(order, idx, idx+1)
				}
				order = append(order, mapEntry[K, V]{key: k, val: v})
			},
			"PopFirst": func(t *rapid.T) {
				if len(order) == 0 {
					_, _, ok := m.PopFirst()
					False(t, "PopFirst on empty", ok)
					return
				}
				want := order[0]
				order = order[1:]
				gotK, gotV, ok := m.PopFirst()
				True(t, "PopFirst ok", ok)
				Equal(t, "PopFirst key", gotK, want.key)
				Equal(t, "PopFirst val", gotV, want.val)
			},
			"PopLast": func(t *rapid.T) {
				if len(order) == 0 {
					_, _, ok := m.PopLast()
					False(t, "PopLast on empty", ok)
					return
				}
				want := order[len(order)-1]
				order = order[:len(order)-1]
				gotK, gotV, ok := m.PopLast()
				True(t, "PopLast ok", ok)
				Equal(t, "PopLast key", gotK, want.key)
				Equal(t, "PopLast val", gotV, want.val)
			},
			"Delete": func(t *rapid.T) {
				k := spec.Key.Draw(t, "k")
				m.Delete(k)
				if idx := findIdx(k); idx >= 0 {
					order = slices.Delete(order, idx, idx+1)
				}
			},
			"Clear": func(_ *rapid.T) {
				m.Clear()
				order = nil
			},
			"EarlyBreak": func(t *rapid.T) {
				limit := rapid.IntRange(0, len(order)+1).Draw(t, "limit")
				wantK, wantV := splitEntries(order)
				revK, revV := slices.Clone(wantK), slices.Clone(wantV)
				slices.Reverse(revK)
				slices.Reverse(revV)
				AssertSeq2EarlyBreak(t, "All", m.All(), wantK, wantV, limit)
				AssertSeqEarlyBreak(t, "Keys", m.Keys(), wantK, limit)
				AssertSeqEarlyBreak(t, "Values", m.Values(), wantV, limit)
				AssertSeq2EarlyBreak(t, "Backward", m.Backward(), revK, revV, limit)
				AssertSeqEarlyBreak(t, "BackwardKeys", m.BackwardKeys(), revK, limit)
				AssertSeqEarlyBreak(t, "BackwardValues", m.BackwardValues(), revV, limit)
			},
		})
	})
}

// SortedMap verifies the collections.SortedMap contract (sorted keys,
// proximity lookups, range-proximity duality, Higher and Lower stepping,
// 9-iterator contracts, and stateful equivalence) in addition to Map.
func SortedMap[K, V comparable](t *testing.T, spec SortedMapSpec[K, V]) {
	t.Helper()

	queryGen := spec.Query
	if queryGen == nil {
		queryGen = spec.Key
	}

	Map(t, MapSpec[K, V]{
		New:         func() collections.Map[K, V] { return spec.New() },
		Key:         spec.Key,
		Value:       spec.Value,
		OrderedIter: true,
		CheckInternal: func(t *rapid.T, m collections.Map[K, V]) {
			if spec.CheckInternal != nil {
				spec.CheckInternal(t, m.(collections.SortedMap[K, V]))
			}
		},
	})

	Check(t, "SortedMap/Empty_bounds_and_queries", func(t *rapid.T) {
		m := spec.New()
		q := queryGen.Draw(t, "q")
		_, _, ok := m.First()
		False(t, "First empty", ok)
		_, _, ok = m.Last()
		False(t, "Last empty", ok)
		_, _, ok = m.PopFirst()
		False(t, "PopFirst empty", ok)
		_, _, ok = m.PopLast()
		False(t, "PopLast empty", ok)
		_, _, ok = m.Lower(q)
		False(t, "Lower empty", ok)
		_, _, ok = m.Floor(q)
		False(t, "Floor empty", ok)
		_, _, ok = m.Ceiling(q)
		False(t, "Ceiling empty", ok)
		_, _, ok = m.Higher(q)
		False(t, "Higher empty", ok)
		fk, _ := CollectSeq2(m.From(q))
		SliceEqual(t, "From empty", fk, nil)
		tk, _ := CollectSeq2(m.To(q))
		SliceEqual(t, "To empty", tk, nil)
		bk, _ := CollectSeq2(m.Between(q, q))
		SliceEqual(t, "Between empty", bk, nil)
	})

	wProx := NewWitness(t, "nonempty", "member_hit", "absent_miss")
	Check(t, "SortedMap/Proximity_duality_and_Higher_Lower_stepping", func(t *rapid.T) {
		m := spec.New()
		n := rapid.IntRange(0, 25).Draw(t, "n")
		model := make(map[K]V, n)
		for range n {
			k := spec.Key.Draw(t, "k")
			v := spec.Value.Draw(t, "v")
			m.Set(k, v)
			model[k] = v
		}
		sorted := sortedEntries(model, spec.Compare)

		q := queryGen.Draw(t, "q")
		if _, inModel := model[q]; !inModel {
			wProx.Hit("absent_miss")
		}
		assertSortedMapProximity(t, m, sorted, q, spec.Compare)
		if len(sorted) > 0 {
			wProx.Hit("nonempty")
			member := sorted[len(sorted)/2].key
			wProx.Hit("member_hit")
			assertSortedMapProximity(t, m, sorted, member, spec.Compare)
		}

		fromK, fromV := CollectSeq2(m.From(q))
		ck, cv, okC := m.Ceiling(q)
		Equal(t, "Ceiling ok == len(From)>0", okC, len(fromK) > 0)
		if okC {
			Equal(t, "Ceiling key == From[0]", ck, fromK[0])
			Equal(t, "Ceiling val == From[0]", cv, fromV[0])
		}
		toK, toV := CollectSeq2(m.To(q))
		lk, lv, okL := m.Lower(q)
		Equal(t, "Lower ok == len(To)>0", okL, len(toK) > 0)
		if okL {
			Equal(t, "Lower key == To[last]", lk, toK[len(toK)-1])
			Equal(t, "Lower val == To[last]", lv, toV[len(toV)-1])
		}

		if len(sorted) == 0 {
			return
		}
		firstK, _, _ := m.First()
		lastK, _, _ := m.Last()
		_, _, hasBeforeFirst := m.Lower(firstK)
		False(t, "Lower(First) absent", hasBeforeFirst)
		_, _, hasAfterLast := m.Higher(lastK)
		False(t, "Higher(Last) absent", hasAfterLast)

		wantK, wantV := splitEntries(sorted)
		var stepFK []K
		var stepFV []V
		for curK, curV, ok := firstK, sorted[0].val, true; ok; curK, curV, ok = m.Higher(curK) {
			stepFK = append(stepFK, curK)
			stepFV = append(stepFV, curV)
		}
		SliceEqual(t, "Higher stepping keys", stepFK, wantK)
		SliceEqual(t, "Higher stepping vals", stepFV, wantV)

		var stepBK []K
		var stepBV []V
		for curK, curV, ok := lastK, sorted[len(sorted)-1].val, true; ok; curK, curV, ok = m.Lower(curK) {
			stepBK = append(stepBK, curK)
			stepBV = append(stepBV, curV)
		}
		revK, revV := slices.Clone(wantK), slices.Clone(wantV)
		slices.Reverse(revK)
		slices.Reverse(revV)
		SliceEqual(t, "Lower stepping keys", stepBK, revK)
		SliceEqual(t, "Lower stepping vals", stepBV, revV)
	})
	wProx.Verify()

	Check(t, "SortedMap/Range_partition_degenerate_Between_and_9_iterators", func(t *rapid.T) {
		m := spec.New()
		n := rapid.IntRange(0, 25).Draw(t, "n")
		model := make(map[K]V, n)
		for range n {
			k := spec.Key.Draw(t, "k")
			v := spec.Value.Draw(t, "v")
			m.Set(k, v)
			model[k] = v
		}
		sorted := sortedEntries(model, spec.Compare)

		if len(sorted) > 0 {
			member := sorted[len(sorted)/2].key
			mk, _ := CollectSeq2(m.Between(member, member))
			SliceEqual(t, "Between(member, member) empty", mk, nil)
		}

		a := queryGen.Draw(t, "a")
		b := queryGen.Draw(t, "b")
		fromK, fromV := CollectSeq2(m.From(a))
		toK, toV := CollectSeq2(m.To(a))
		betK, betV := CollectSeq2(m.Between(a, b))

		wantFromK, wantFromV := splitEntries(filterSeq(sorted, func(e mapEntry[K, V]) bool {
			return spec.Compare(e.key, a) >= 0
		}))
		wantToK, wantToV := splitEntries(filterSeq(sorted, func(e mapEntry[K, V]) bool {
			return spec.Compare(e.key, a) < 0
		}))
		wantBetK, wantBetV := splitEntries(filterSeq(sorted, func(e mapEntry[K, V]) bool {
			return spec.Compare(e.key, a) >= 0 && spec.Compare(e.key, b) < 0
		}))

		SliceEqual(t, "From keys", fromK, wantFromK)
		SliceEqual(t, "From vals", fromV, wantFromV)
		SliceEqual(t, "To keys", toK, wantToK)
		SliceEqual(t, "To vals", toV, wantToV)
		SliceEqual(t, "Between keys", betK, wantBetK)
		SliceEqual(t, "Between vals", betV, wantBetV)

		allK, allV := splitEntries(sorted)
		SliceEqual(t, "To(a) ++ From(a) keys", append(slices.Clone(toK), fromK...), allK)
		SliceEqual(t, "To(a) ++ From(a) vals", append(slices.Clone(toV), fromV...), allV)
		if spec.Compare(a, b) <= 0 {
			fromBK, fromBV := CollectSeq2(m.From(b))
			SliceEqual(t, "partition keys", append(append(slices.Clone(toK), betK...), fromBK...), allK)
			SliceEqual(t, "partition vals", append(append(slices.Clone(toV), betV...), fromBV...), allV)
		} else {
			Equal(t, "Between empty when a > b", len(betK), 0)
		}

		revK, revV := slices.Clone(allK), slices.Clone(allV)
		slices.Reverse(revK)
		slices.Reverse(revV)
		AssertSeq2Contract(t, "Backward", m.Backward(), true)
		AssertSeqContract(t, "BackwardKeys", m.BackwardKeys(), true)
		AssertSeqContract(t, "BackwardValues", m.BackwardValues(), true)
		AssertSeq2Contract(t, "From", m.From(a), true)
		AssertSeq2Contract(t, "To", m.To(a), true)
		AssertSeq2Contract(t, "Between", m.Between(a, b), true)

		limit := rapid.IntRange(0, len(sorted)+1).Draw(t, "limit")
		AssertSeq2EarlyBreak(t, "Backward early break", m.Backward(), revK, revV, limit)
		AssertSeqEarlyBreak(t, "BackwardKeys early break", m.BackwardKeys(), revK, limit)
		AssertSeqEarlyBreak(t, "BackwardValues early break", m.BackwardValues(), revV, limit)
		AssertSeq2EarlyBreak(t, "From early break", m.From(a), wantFromK, wantFromV, limit)
		AssertSeq2EarlyBreak(t, "To early break", m.To(a), wantToK, wantToV, limit)
		AssertSeq2EarlyBreak(t, "Between early break", m.Between(a, b), wantBetK, wantBetV, limit)

		m.SetAll(m.From(a))
		assertOrderedMap(t, m, sorted)
		m.SetAll(m.To(a))
		assertOrderedMap(t, m, sorted)
		m.SetAll(m.Between(a, b))
		assertOrderedMap(t, m, sorted)
	})

	Check(t, "SortedMap/Stateful_sorted_model", func(t *rapid.T) {
		m := spec.New()
		model := make(map[K]V)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				sorted := sortedEntries(model, spec.Compare)
				assertOrderedMap(t, m, sorted)
				if spec.CheckInternal != nil {
					spec.CheckInternal(t, m)
				}
			},
			"Set": func(t *rapid.T) {
				k := spec.Key.Draw(t, "k")
				v := spec.Value.Draw(t, "v")
				m.Set(k, v)
				model[k] = v
			},
			"SetAll": func(t *rapid.T) {
				batchLen := rapid.IntRange(0, 6).Draw(t, "batchLen")
				entries := make([]mapEntry[K, V], batchLen)
				for i := range batchLen {
					k := spec.Key.Draw(t, "k")
					v := spec.Value.Draw(t, "v")
					entries[i] = mapEntry[K, V]{key: k, val: v}
					model[k] = v
				}
				m.SetAll(func(yield func(K, V) bool) {
					for _, e := range entries {
						if !yield(e.key, e.val) {
							return
						}
					}
				})
			},
			"Delete": func(t *rapid.T) {
				k := spec.Key.Draw(t, "k")
				m.Delete(k)
				delete(model, k)
			},
			"PopFirst": func(t *rapid.T) {
				sorted := sortedEntries(model, spec.Compare)
				if len(sorted) == 0 {
					_, _, ok := m.PopFirst()
					False(t, "PopFirst on empty", ok)
					return
				}
				want := sorted[0]
				delete(model, want.key)
				gotK, gotV, ok := m.PopFirst()
				True(t, "PopFirst ok", ok)
				Equal(t, "PopFirst key", gotK, want.key)
				Equal(t, "PopFirst val", gotV, want.val)
			},
			"PopLast": func(t *rapid.T) {
				sorted := sortedEntries(model, spec.Compare)
				if len(sorted) == 0 {
					_, _, ok := m.PopLast()
					False(t, "PopLast on empty", ok)
					return
				}
				want := sorted[len(sorted)-1]
				delete(model, want.key)
				gotK, gotV, ok := m.PopLast()
				True(t, "PopLast ok", ok)
				Equal(t, "PopLast key", gotK, want.key)
				Equal(t, "PopLast val", gotV, want.val)
			},
			"Proximity": func(t *rapid.T) {
				q := queryGen.Draw(t, "q")
				assertSortedMapProximity(t, m, sortedEntries(model, spec.Compare), q, spec.Compare)
			},
			"Range": func(t *rapid.T) {
				a := queryGen.Draw(t, "a")
				b := queryGen.Draw(t, "b")
				sorted := sortedEntries(model, spec.Compare)
				wantK, wantV := splitEntries(filterSeq(sorted, func(e mapEntry[K, V]) bool {
					return spec.Compare(e.key, a) >= 0 && spec.Compare(e.key, b) < 0
				}))
				gotK, gotV := CollectSeq2(m.Between(a, b))
				SliceEqual(t, "Between keys", gotK, wantK)
				SliceEqual(t, "Between vals", gotV, wantV)
				m.SetAll(m.Backward())
				assertOrderedMap(t, m, sorted)
			},
			"Clear": func(_ *rapid.T) {
				m.Clear()
				clear(model)
			},
		})
	})
}

func assertSortedMapProximity[K, V comparable](
	t *rapid.T,
	m collections.SortedMap[K, V],
	sorted []mapEntry[K, V],
	q K,
	cmpFn func(K, K) int,
) {
	t.Helper()
	var (
		wantLower, wantFloor, wantCeil, wantHigher     mapEntry[K, V]
		hasLower, hasFloor, hasCeil, hasHigher, member bool
	)
	for _, e := range sorted {
		c := cmpFn(e.key, q)
		if c < 0 {
			wantLower, hasLower = e, true
			wantFloor, hasFloor = e, true
		} else if c == 0 {
			member = true
			wantFloor, hasFloor = e, true
			if !hasCeil {
				wantCeil, hasCeil = e, true
			}
		} else {
			if !hasCeil {
				wantCeil, hasCeil = e, true
			}
			if !hasHigher {
				wantHigher, hasHigher = e, true
			}
		}
	}

	gotLK, gotLV, okL := m.Lower(q)
	Equal(t, "Lower ok", okL, hasLower)
	if hasLower {
		Equal(t, "Lower key", gotLK, wantLower.key)
		Equal(t, "Lower val", gotLV, wantLower.val)
	}

	gotFK, gotFV, okF := m.Floor(q)
	Equal(t, "Floor ok", okF, hasFloor)
	if hasFloor {
		Equal(t, "Floor key", gotFK, wantFloor.key)
		Equal(t, "Floor val", gotFV, wantFloor.val)
	}

	gotCK, gotCV, okC := m.Ceiling(q)
	Equal(t, "Ceiling ok", okC, hasCeil)
	if hasCeil {
		Equal(t, "Ceiling key", gotCK, wantCeil.key)
		Equal(t, "Ceiling val", gotCV, wantCeil.val)
	}

	gotHK, gotHV, okH := m.Higher(q)
	Equal(t, "Higher ok", okH, hasHigher)
	if hasHigher {
		Equal(t, "Higher key", gotHK, wantHigher.key)
		Equal(t, "Higher val", gotHV, wantHigher.val)
	}

	if member {
		True(t, "member Floor==Ceiling", okF && okC && gotFK == gotCK && gotFV == gotCV)
	} else {
		Equal(t, "absent Lower==Floor ok", okL, okF)
		Equal(t, "absent Ceiling==Higher ok", okC, okH)
	}
}

func assertMapMatchesModel[K, V comparable](t *rapid.T, m collections.Map[K, V], model map[K]V) {
	t.Helper()
	Equal(t, "Len", m.Len(), len(model))

	gotMap := make(map[K]V, len(model))
	for k, v := range m.All() {
		_, dup := gotMap[k]
		False(t, "All key unique", dup)
		gotMap[k] = v
	}
	True(t, "All matches model", maps.Equal(gotMap, model))

	gotKeys := make(map[K]struct{}, len(model))
	for k := range m.Keys() {
		_, dup := gotKeys[k]
		False(t, "Keys unique", dup)
		gotKeys[k] = struct{}{}
	}
	Equal(t, "len(Keys)", len(gotKeys), len(model))
	for k, wantV := range model {
		_, inKeys := gotKeys[k]
		True(t, "key present in Keys()", inKeys)
		True(t, "Has", m.Has(k))
		gotV, ok := m.Get(k)
		True(t, "Get ok", ok)
		Equal(t, "Get val", gotV, wantV)
	}

	gotValFreq := make(map[V]int, len(model))
	for v := range m.Values() {
		gotValFreq[v]++
	}
	wantValFreq := make(map[V]int, len(model))
	for _, v := range model {
		wantValFreq[v]++
	}
	True(t, "Values multiset matches model", maps.Equal(gotValFreq, wantValFreq))

	if str, ok := m.(fmt.Stringer); ok {
		AssertUnorderedMapString(t, "Map", str.String(), model)
	}
}

type orderedMapView[K, V any] interface {
	collections.Map[K, V]
	First() (K, V, bool)
	Last() (K, V, bool)
	Backward() iter.Seq2[K, V]
	BackwardKeys() iter.Seq[K]
	BackwardValues() iter.Seq[V]
}

func assertOrderedMap[K, V comparable](t *rapid.T, m orderedMapView[K, V], order []mapEntry[K, V]) {
	t.Helper()
	Equal(t, "Len", m.Len(), len(order))

	wantK, wantV := splitEntries(order)
	revK, revV := slices.Clone(wantK), slices.Clone(wantV)
	slices.Reverse(revK)
	slices.Reverse(revV)

	gotK, gotV := CollectSeq2(m.All())
	SliceEqual(t, "All keys", gotK, wantK)
	SliceEqual(t, "All vals", gotV, wantV)
	SliceEqual(t, "Keys", CollectSeq(m.Keys()), wantK)
	SliceEqual(t, "Values", CollectSeq(m.Values()), wantV)

	gotBK, gotBV := CollectSeq2(m.Backward())
	SliceEqual(t, "Backward keys", gotBK, revK)
	SliceEqual(t, "Backward vals", gotBV, revV)
	SliceEqual(t, "BackwardKeys", CollectSeq(m.BackwardKeys()), revK)
	SliceEqual(t, "BackwardValues", CollectSeq(m.BackwardValues()), revV)

	if len(order) > 0 {
		fk, fv, fok := m.First()
		True(t, "First ok", fok)
		Equal(t, "First key", fk, order[0].key)
		Equal(t, "First val", fv, order[0].val)
		lk, lv, lok := m.Last()
		True(t, "Last ok", lok)
		Equal(t, "Last key", lk, order[len(order)-1].key)
		Equal(t, "Last val", lv, order[len(order)-1].val)
	}
	if str, ok := m.(fmt.Stringer); ok {
		Equal(t, "String", str.String(), formatOrderedMap(order))
	}
}

func sortedEntries[K, V comparable](model map[K]V, cmpFn func(K, K) int) []mapEntry[K, V] {
	out := make([]mapEntry[K, V], 0, len(model))
	for k, v := range model {
		out = append(out, mapEntry[K, V]{key: k, val: v})
	}
	slices.SortFunc(out, func(a, b mapEntry[K, V]) int { return cmpFn(a.key, b.key) })
	return out
}

func splitEntries[K, V any](entries []mapEntry[K, V]) ([]K, []V) {
	ks := make([]K, len(entries))
	vs := make([]V, len(entries))
	for i, e := range entries {
		ks[i] = e.key
		vs[i] = e.val
	}
	return ks, vs
}

func formatOrderedMap[K, V any](entries []mapEntry[K, V]) string {
	var sb strings.Builder
	sb.WriteString("map[")
	for i, e := range entries {
		if i > 0 {
			sb.WriteByte(' ')
		}
		fmt.Fprintf(&sb, "%v:%v", e.key, e.val)
	}
	sb.WriteByte(']')
	return sb.String()
}
