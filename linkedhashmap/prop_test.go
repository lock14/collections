package linkedhashmap

import (
	"slices"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertLinkedHashMapInvariants[K comparable, V any](t *rapid.T, m *LinkedHashMap[K, V]) {
	t.Helper()
	proptest.True(t, "bulk flags quiescent", !m.inBulk && !m.selfIter)
	if m.list == nil {
		proptest.Equal(t, "nil list has 0 len", len(m.hashtable), 0)
		return
	}
	proptest.True(t, "sentinel links non-nil", m.list.next != nil && m.list.prev != nil)
	count := 0
	for cur := m.list.next; cur != m.list; cur = cur.next {
		proptest.True(t, "hashtable points to node", m.hashtable[cur.key] == cur)
		proptest.True(t, "prev back-link", cur.next.prev == cur)
		count++
		if count > len(m.hashtable) {
			t.Fatal("cycle detected in doubly linked list")
		}
	}
	proptest.Equal(t, "list count == len(hashtable)", count, len(m.hashtable))
}

func TestLinkedHashMap_Properties(t *testing.T) {
	t.Parallel()

	proptest.SequencedMap(t, proptest.SequencedMapSpec[int, int]{
		New:   func() collections.SequencedMap[int, int] { return New[int, int]() },
		Key:   rapid.IntRange(-40, 40),
		Value: rapid.IntRange(-100, 100),
		CheckInternal: func(t *rapid.T, m collections.SequencedMap[int, int]) {
			assertLinkedHashMapInvariants(t, m.(*LinkedHashMap[int, int]))
		},
	})

	wModes := proptest.NewWitness(t, "access_order", "insertion_order", "bounded", "unbounded", "reused_node")
	proptest.Check(t, "OrderAndEviction/Four_mode_stateful_model_and_node_reuse", func(t *rapid.T) {
		access := rapid.Bool().Draw(t, "accessOrder")
		bounded := rapid.Bool().Draw(t, "bounded")
		if access {
			wModes.Hit("access_order")
		} else {
			wModes.Hit("insertion_order")
		}
		if bounded {
			wModes.Hit("bounded")
		} else {
			wModes.Hit("unbounded")
		}
		var opts []Option
		if access {
			opts = append(opts, WithAccessOrder())
		} else {
			opts = append(opts, WithInsertionOrder())
		}
		limit := 0
		if bounded {
			limit = rapid.IntRange(1, 8).Draw(t, "maxElements")
			opts = append(opts, WithMaxElements(limit))
		}
		m := New[int, int](opts...)
		type kv struct {
			k int
			v int
		}
		var order []kv
		findIdx := func(k int) int {
			return slices.IndexFunc(order, func(e kv) bool { return e.k == k })
		}
		keyGen := rapid.IntRange(0, 12)
		valGen := rapid.IntRange(-50, 50)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertLinkedHashMapInvariants(t, m)
				proptest.Equal(t, "Len", m.Len(), len(order))
				gotK, gotV := proptest.CollectSeq2(m.All())
				wantK := make([]int, len(order))
				wantV := make([]int, len(order))
				for i, e := range order {
					wantK[i] = e.k
					wantV[i] = e.v
				}
				proptest.SliceEqual(t, "All keys", gotK, wantK)
				proptest.SliceEqual(t, "All vals", gotV, wantV)
			},
			"Set": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := valGen.Draw(t, "v")
				var evictedNode *node[int, int]
				if bounded && len(order) == limit && findIdx(k) < 0 {
					evictedNode = m.list.next
				}
				m.Set(k, v)
				if evictedNode != nil {
					wModes.Hit("reused_node")
					proptest.True(t, "evicted node reused", evictedNode.key == k && m.hashtable[k] == evictedNode)
				}
				if idx := findIdx(k); idx >= 0 {
					if access {
						order = append(slices.Delete(order, idx, idx+1), kv{k: k, v: v})
					} else {
						order[idx].v = v
					}
				} else {
					order = append(order, kv{k: k, v: v})
					if bounded && len(order) > limit {
						order = order[1:]
					}
				}
			},
			"SetFirst": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := valGen.Draw(t, "v")
				var evictedNode *node[int, int]
				if bounded && len(order) == limit && findIdx(k) < 0 {
					evictedNode = m.list.prev
				}
				m.SetFirst(k, v)
				if evictedNode != nil {
					proptest.True(t, "SetFirst evicted node reused", evictedNode.key == k && m.hashtable[k] == evictedNode)
				}
				if idx := findIdx(k); idx >= 0 {
					order = slices.Delete(order, idx, idx+1)
				}
				order = append([]kv{{k: k, v: v}}, order...)
				if bounded && len(order) > limit {
					order = order[:len(order)-1]
				}
			},
			"Get": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				got, ok := m.Get(k)
				idx := findIdx(k)
				proptest.Equal(t, "Get ok", ok, idx >= 0)
				if idx >= 0 {
					proptest.Equal(t, "Get val", got, order[idx].v)
					if access {
						e := order[idx]
						order = append(slices.Delete(order, idx, idx+1), e)
					}
				}
			},
			"Delete": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				m.Delete(k)
				if idx := findIdx(k); idx >= 0 {
					order = slices.Delete(order, idx, idx+1)
				}
			},
			"Clear": func(_ *rapid.T) {
				m.Clear()
				order = nil
			},
		})
	})
	wModes.Verify()

	proptest.Check(t, "ZeroValue/Safe_and_usable", func(t *rapid.T) {
		var m LinkedHashMap[int, int]
		proptest.Equal(t, "zero Len", m.Len(), 0)
		proptest.Equal(t, "zero String", m.String(), "map[]")
		k := rapid.IntRange(-10, 10).Draw(t, "k")
		v := rapid.IntRange(-10, 10).Draw(t, "v")
		m.Set(k, v)
		assertLinkedHashMapInvariants(t, &m)
		got, ok := m.Get(k)
		proptest.True(t, "Get ok", ok)
		proptest.Equal(t, "Get val", got, v)
	})

	wEv := proptest.NewWitness(t, "evicted", "no_evict")
	proptest.Check(t, "Peek_and_SetEvict_LRU", func(t *rapid.T) {
		limit := rapid.IntRange(1, 8).Draw(t, "limit")
		m := NewLRU[int, int](limit, WithCapacity(limit))
		type kv struct {
			k int
			v int
		}
		var order []kv
		keys := rapid.SliceOfN(rapid.IntRange(0, 15), 1, 30).Draw(t, "keys")
		for i, k := range keys {
			idx := slices.IndexFunc(order, func(e kv) bool { return e.k == k })
			wantEvicted := false
			var wantEK, wantEV int
			if idx >= 0 {
				order = append(slices.Delete(order, idx, idx+1), kv{k: k, v: i})
			} else {
				if len(order) == limit {
					wantEvicted = true
					wantEK = order[0].k
					wantEV = order[0].v
					order = order[1:]
				}
				order = append(order, kv{k: k, v: i})
			}
			ek, ev, evicted := m.SetEvict(k, i)
			assertLinkedHashMapInvariants(t, m)
			proptest.Equal(t, "evicted", evicted, wantEvicted)
			if wantEvicted {
				wEv.Hit("evicted")
				proptest.Equal(t, "evicted key", ek, wantEK)
				proptest.Equal(t, "evicted val", ev, wantEV)
			} else {
				wEv.Hit("no_evict")
			}
			gotK, gotV := proptest.CollectSeq2(m.All())
			wantK := make([]int, len(order))
			wantV := make([]int, len(order))
			for j, e := range order {
				wantK[j] = e.k
				wantV[j] = e.v
			}
			proptest.SliceEqual(t, "All keys", gotK, wantK)
			proptest.SliceEqual(t, "All vals", gotV, wantV)
			// Peek on LRU front entry must not promote it.
			front := order[0]
			got, ok := m.Peek(front.k)
			proptest.True(t, "Peek front ok", ok)
			proptest.Equal(t, "Peek front val", got, front.v)
			fkAfter, fvAfter, okAfter := m.First()
			proptest.True(t, "First ok after Peek", okAfter)
			proptest.Equal(t, "Peek keeps front key", fkAfter, front.k)
			proptest.Equal(t, "Peek keeps front val", fvAfter, front.v)
		}
	})
	wEv.Verify()
}

func TestLinkedHashMap_Complexity(t *testing.T) {
	m := New[int, int](WithCapacity(1000), WithAccessOrder())
	for i := range 1000 {
		m.Set(i, i)
	}
	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Get_AccessOrder", func() { sink, sinkBool = m.Get(500) })
	if !sinkBool {
		t.Fatal("expected Get(500) hit")
	}
	proptest.AssertZeroAllocs(t, "Peek", func() { sink, sinkBool = m.Peek(500) })
	if !sinkBool {
		t.Fatal("expected Peek(500) hit")
	}
	proptest.AssertZeroAllocs(t, "Has", func() { sinkBool = m.Has(500) })
	if !sinkBool {
		t.Fatal("expected Has(500) hit")
	}
	proptest.AssertZeroAllocs(t, "First_and_Last", func() {
		k, v, ok := m.First()
		sink = k + v
		sinkBool = ok
		k, v, ok = m.Last()
		sink = k + v
		sinkBool = ok
	})
	proptest.AssertZeroAllocsIter(t, "All_EarlyBreak", func() int {
		n := 0
		for k, v := range m.All() {
			sink = k + v
			n++
			break
		}
		return n
	})
	proptest.AssertZeroAllocsIter(t, "Backward_EarlyBreak", func() int {
		n := 0
		for k, v := range m.Backward() {
			sink = k + v
			n++
			break
		}
		return n
	})
	_, _ = sink, sinkBool
}

func TestLinkedHashMap_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	var sinkBool bool
	proptest.AssertBigO(t, "Get_AccessOrder", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		m := New[int, int](WithCapacity(n), WithAccessOrder())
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
