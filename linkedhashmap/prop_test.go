package linkedhashmap

import (
	"slices"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

type kvEntry struct {
	k, v int
}

func assertLinkedHashMapInvariants[K comparable, V any](t *rapid.T, m *LinkedHashMap[K, V]) {
	t.Helper()
	proptest.True(t, "sentinel non-nil", m.list != nil)
	proptest.True(t, "len(hashtable) <= maxElements", len(m.hashtable) <= m.maxElements)
	proptest.True(t, "sentinel.next.prev == sentinel", m.list.next.prev == m.list)
	proptest.True(t, "sentinel.prev.next == sentinel", m.list.prev.next == m.list)

	if len(m.hashtable) == 0 {
		proptest.True(t, "empty sentinel.next == sentinel", m.list.next == m.list)
		proptest.True(t, "empty sentinel.prev == sentinel", m.list.prev == m.list)
		return
	}

	seen := make(map[K]*node[K, V], len(m.hashtable))
	fwd := 0
	for cur := m.list.next; cur != m.list; cur = cur.next {
		proptest.True(t, "cur.next.prev == cur", cur.next.prev == cur)
		proptest.True(t, "cur.prev.next == cur", cur.prev.next == cur)
		mapped, ok := m.hashtable[cur.key]
		proptest.True(t, "ring node in hashtable", ok && mapped == cur)
		_, dup := seen[cur.key]
		proptest.False(t, "ring key unique", dup)
		seen[cur.key] = cur
		fwd++
		if fwd > len(m.hashtable) {
			t.Fatalf("forward ring walk exceeded size %d", len(m.hashtable))
		}
	}
	proptest.Equal(t, "forward walk == len(hashtable)", fwd, len(m.hashtable))

	bwd := 0
	for cur := m.list.prev; cur != m.list; cur = cur.prev {
		bwd++
		if bwd > len(m.hashtable) {
			t.Fatalf("backward ring walk exceeded size %d", len(m.hashtable))
		}
	}
	proptest.Equal(t, "backward walk == len(hashtable)", bwd, len(m.hashtable))
}

func TestLinkedHashMap_Properties(t *testing.T) {
	t.Parallel()

	proptest.MutableSequencedMap(t, proptest.SequencedMapSpec[int, int]{
		New:   func() collections.MutableSequencedMap[int, int] { return New[int, int]() },
		Key:   rapid.IntRange(-30, 30),
		Value: rapid.IntRange(-100, 100),
		CheckInternal: func(t *rapid.T, m collections.MutableSequencedMap[int, int]) {
			assertLinkedHashMapInvariants(t, m.(*LinkedHashMap[int, int]))
		},
	})

	proptest.Check(t, "OrderAndEviction/Four_mode_stateful_model", func(t *rapid.T) {
		accessOrder := rapid.Bool().Draw(t, "accessOrder")
		bounded := rapid.Bool().Draw(t, "bounded")
		limit := 0
		var opts []Option
		if accessOrder {
			opts = append(opts, WithAccessOrder())
		} else {
			opts = append(opts, WithInsertionOrder())
		}
		if bounded {
			limit = rapid.IntRange(1, 8).Draw(t, "maxElements")
			opts = append(opts, WithMaxElements(limit))
		}

		m := New[int, int](opts...)
		var order []kvEntry
		keyGen := rapid.IntRange(0, 12)
		valGen := rapid.IntRange(-100, 100)

		findIdx := func(k int) int {
			return slices.IndexFunc(order, func(e kvEntry) bool { return e.k == k })
		}

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertLinkedHashMapInvariants(t, m)
				proptest.Equal(t, "Size", m.Size(), len(order))
				if bounded {
					proptest.True(t, "Size <= maxElements", m.Size() <= limit)
				}
				wantK := make([]int, len(order))
				wantV := make([]int, len(order))
				for i, e := range order {
					wantK[i], wantV[i] = e.k, e.v
				}
				gotK, gotV := proptest.CollectSeq2(m.All())
				proptest.SliceEqual(t, "All keys", gotK, wantK)
				proptest.SliceEqual(t, "All vals", gotV, wantV)
				if len(order) > 0 {
					fk, fv := m.First()
					proptest.Equal(t, "First key", fk, order[0].k)
					proptest.Equal(t, "First val", fv, order[0].v)
					lk, lv := m.Last()
					proptest.Equal(t, "Last key", lk, order[len(order)-1].k)
					proptest.Equal(t, "Last val", lv, order[len(order)-1].v)
				}
			},
			"Put": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := valGen.Draw(t, "v")
				m.Put(k, v)
				if idx := findIdx(k); idx >= 0 {
					if accessOrder {
						order = append(slices.Delete(order, idx, idx+1), kvEntry{k: k, v: v})
					} else {
						order[idx].v = v
					}
				} else {
					order = append(order, kvEntry{k: k, v: v})
					if bounded && len(order) > limit {
						order = order[1:]
					}
				}
			},
			"PutFirst": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := valGen.Draw(t, "v")
				m.PutFirst(k, v)
				if idx := findIdx(k); idx >= 0 {
					order = slices.Delete(order, idx, idx+1)
				}
				order = append([]kvEntry{{k: k, v: v}}, order...)
				if bounded && len(order) > limit {
					order = order[:len(order)-1]
				}
			},
			"PutLast": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := valGen.Draw(t, "v")
				m.PutLast(k, v)
				if idx := findIdx(k); idx >= 0 {
					order = slices.Delete(order, idx, idx+1)
				}
				order = append(order, kvEntry{k: k, v: v})
				if bounded && len(order) > limit {
					order = order[1:]
				}
			},
			"Get": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				gotV, ok := m.Get(k)
				idx := findIdx(k)
				proptest.Equal(t, "Get ok", ok, idx >= 0)
				if idx >= 0 {
					proptest.Equal(t, "Get val", gotV, order[idx].v)
					if accessOrder {
						e := order[idx]
						order = append(slices.Delete(order, idx, idx+1), e)
					}
				}
			},
			"ContainsKey_never_reorders": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				proptest.Equal(t, "ContainsKey", m.ContainsKey(k), findIdx(k) >= 0)
			},
			"PollFirst": func(t *rapid.T) {
				if len(order) == 0 {
					proptest.Panics(t, "PollFirst on empty", func() { m.PollFirst() })
					return
				}
				want := order[0]
				order = order[1:]
				gotK, gotV := m.PollFirst()
				proptest.Equal(t, "PollFirst key", gotK, want.k)
				proptest.Equal(t, "PollFirst val", gotV, want.v)
			},
			"PollLast": func(t *rapid.T) {
				if len(order) == 0 {
					proptest.Panics(t, "PollLast on empty", func() { m.PollLast() })
					return
				}
				want := order[len(order)-1]
				order = order[:len(order)-1]
				gotK, gotV := m.PollLast()
				proptest.Equal(t, "PollLast key", gotK, want.k)
				proptest.Equal(t, "PollLast val", gotV, want.v)
			},
			"Remove": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				m.Remove(k)
				if idx := findIdx(k); idx >= 0 {
					order = slices.Delete(order, idx, idx+1)
				}
			},
			"Clear_preserves_options": func(_ *rapid.T) {
				m.Clear()
				order = nil
			},
		})
	})

	proptest.Check(t, "Iteration/Remove_current_key_during_iteration_safe", func(t *rapid.T) {
		m := New[int, int]()
		keys := rapid.SliceOfNDistinct(rapid.IntRange(-50, 50), 0, 25, rapid.ID[int]).Draw(t, "keys")
		for _, k := range keys {
			m.Put(k, k*2)
		}

		// Delete even keys during forward All() iteration.
		var visited []int
		for k := range m.All() {
			visited = append(visited, k)
			if k%2 == 0 {
				m.Remove(k)
			}
		}
		proptest.SliceEqual(t, "forward visited all keys", visited, keys)
		assertLinkedHashMapInvariants(t, m)

		// Delete remaining keys during BackwardKeys() iteration.
		var remain []int
		for _, k := range keys {
			if k%2 != 0 {
				remain = append(remain, k)
			}
		}
		slices.Reverse(remain)
		var visitedBack []int
		for k := range m.BackwardKeys() {
			visitedBack = append(visitedBack, k)
			m.Remove(k)
		}
		proptest.SliceEqual(t, "backward visited remaining keys", visitedBack, remain)
		proptest.True(t, "empty after removing all", m.Empty())
		assertLinkedHashMapInvariants(t, m)
	})

	proptest.Check(t, "Options/Invalid_capacity_and_maxElements_panic", func(t *rapid.T) {
		negCap := rapid.IntRange(-1000, -1).Draw(t, "negCap")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New[int, int](WithCapacity(negCap))
		})
		badMax := rapid.IntRange(-1000, 0).Draw(t, "badMax")
		proptest.Panics(t, "WithMaxElements(<=0)", func() {
			New[int, int](WithMaxElements(badMax))
		})
	})
}
