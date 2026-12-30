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

	proptest.Check(t, "OrderAndEviction/Four_mode_stateful_model_and_node_reuse", func(t *rapid.T) {
		access := rapid.Bool().Draw(t, "accessOrder")
		bounded := rapid.Bool().Draw(t, "bounded")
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

	proptest.Check(t, "Peek_and_SetEvict_LRU", func(t *rapid.T) {
		limit := rapid.IntRange(1, 8).Draw(t, "limit")
		m := NewLRU[int, int](limit, WithCapacity(limit))
		keys := rapid.SliceOfN(rapid.IntRange(0, 15), 1, 30).Draw(t, "keys")
		for i, k := range keys {
			existed := m.Has(k)
			wasFull := m.Len() == limit
			firstK, firstV, hasFirst := m.First()
			ek, ev, evicted := m.SetEvict(k, i)
			assertLinkedHashMapInvariants(t, m)
			if wasFull && !existed {
				proptest.True(t, "evicted expected", evicted && hasFirst)
				proptest.Equal(t, "evicted key", ek, firstK)
				proptest.Equal(t, "evicted val", ev, firstV)
			} else {
				proptest.False(t, "no eviction expected", evicted)
			}
			// Peek must not change First().
			fBefore, _, _ := m.First()
			got, ok := m.Peek(k)
			proptest.True(t, "Peek ok", ok)
			proptest.Equal(t, "Peek val", got, i)
			fAfter, _, _ := m.First()
			proptest.Equal(t, "Peek keeps order", fAfter, fBefore)
		}
	})
}

func TestLinkedHashMap_Complexity(t *testing.T) {
	m := New[int, int](WithCapacity(1000), WithAccessOrder())
	for i := range 1000 {
		m.Set(i, i)
	}
	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Get_AccessOrder", func() { sink, sinkBool = m.Get(500) })
	proptest.AssertZeroAllocs(t, "Peek", func() { sink, sinkBool = m.Peek(500) })
	proptest.AssertZeroAllocs(t, "Has", func() { sinkBool = m.Has(500) })
	proptest.AssertZeroAllocs(t, "First_and_Last", func() {
		k, v, ok := m.First()
		sink = k + v
		sinkBool = ok
		k, v, ok = m.Last()
		sink = k + v
		sinkBool = ok
	})
	proptest.AssertZeroAllocsIter(t, "All_EarlyBreak", func() {
		for k, v := range m.All() {
			sink = k + v
			break
		}
	})
	proptest.AssertZeroAllocsIter(t, "Backward_EarlyBreak", func() {
		for k, v := range m.Backward() {
			sink = k + v
			break
		}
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
