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

func assertLinkedHashMapInvariants[K comparable, V comparable](t *rapid.T, m *LinkedHashMap[K, V]) {
	t.Helper()
	proptest.True(t, "bulk flags quiescent", !m.inBulk && !m.selfIter)
	proptest.True(t, "arena sentinel exists", len(m.entries) >= 1)
	proptest.True(t, "len(hashtable) <= maxElements", len(m.hashtable) <= m.maxElements)
	sentinel := m.entries[0]
	proptest.Equal(t, "sentinel.next.prev == 0", m.entries[sentinel.next].prev, 0)
	proptest.Equal(t, "sentinel.prev.next == 0", m.entries[sentinel.prev].next, 0)

	if len(m.hashtable) == 0 {
		proptest.Equal(t, "empty sentinel.next == 0", sentinel.next, 0)
		proptest.Equal(t, "empty sentinel.prev == 0", sentinel.prev, 0)
	}

	seen := make(map[K]int, len(m.hashtable))
	fwd := 0
	for cur := sentinel.next; cur != 0; cur = m.entries[cur].next {
		e := m.entries[cur]
		proptest.Equal(t, "cur.next.prev == cur", m.entries[e.next].prev, cur)
		proptest.Equal(t, "cur.prev.next == cur", m.entries[e.prev].next, cur)
		mapped, ok := m.hashtable[e.key]
		proptest.True(t, "ring slot in hashtable", ok && mapped == cur)
		_, dup := seen[e.key]
		proptest.False(t, "ring key unique", dup)
		seen[e.key] = cur
		fwd++
		if fwd > len(m.hashtable) {
			t.Fatalf("forward ring walk exceeded size %d", len(m.hashtable))
		}
	}
	proptest.Equal(t, "forward walk == len(hashtable)", fwd, len(m.hashtable))

	bwd := 0
	for cur := sentinel.prev; cur != 0; cur = m.entries[cur].prev {
		bwd++
		if bwd > len(m.hashtable) {
			t.Fatalf("backward ring walk exceeded size %d", len(m.hashtable))
		}
	}
	proptest.Equal(t, "backward walk == len(hashtable)", bwd, len(m.hashtable))

	// Free list holds every inactive slot with zeroed key/value for GC safety.
	var zeroK K
	var zeroV V
	wantFree := len(m.entries) - 1 - len(m.hashtable)
	freed := 0
	for cur := m.freeHead; cur != 0; cur = m.entries[cur].next {
		e := m.entries[cur]
		proptest.Equal(t, "freed slot prev == -1", e.prev, -1)
		proptest.Equal(t, "freed slot key zeroed", e.key, zeroK)
		proptest.Equal(t, "freed slot val zeroed", e.value, zeroV)
		freed++
		if freed > wantFree {
			t.Fatalf("free list exceeded expected count %d", wantFree)
		}
	}
	proptest.Equal(t, "free list count matches arena", freed, wantFree)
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

	proptest.Check(t, "OrderAndEviction/Four_mode_stateful_model_and_GC_node_unlinking", func(t *rapid.T) {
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
			limit = rapid.IntRange(1, 6).Draw(t, "maxElements")
			opts = append(opts, WithMaxElements(limit))
		}

		m := New[int, *int](opts...)
		var order []kvEntry
		keyGen := rapid.IntRange(0, 10)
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
				gotK, gotPtrs := proptest.CollectSeq2(m.All())
				proptest.SliceEqual(t, "All keys", gotK, wantK)
				for i, p := range gotPtrs {
					proptest.Equal(t, "All val", *p, wantV[i])
				}
			},
			"Put_and_verify_evicted_unlink": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := valGen.Draw(t, "v")
				evicted := false
				evictedKey := 0
				if bounded && len(order) == limit && findIdx(k) < 0 {
					evicted = true
					evictedKey = m.entries[m.entries[0].next].key
				}
				m.Put(k, &v)
				if evicted {
					proptest.False(t, "evicted key absent", m.ContainsKey(evictedKey))
					proptest.True(t, "bounded arena size", len(m.entries) <= limit+1)
				}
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
				evicted := false
				evictedKey := 0
				if bounded && len(order) == limit && findIdx(k) < 0 {
					evicted = true
					evictedKey = m.entries[m.entries[0].prev].key
				}
				m.PutFirst(k, &v)
				if evicted {
					proptest.False(t, "PutFirst evicted key absent", m.ContainsKey(evictedKey))
					proptest.True(t, "bounded arena size", len(m.entries) <= limit+1)
				}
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
				m.PutLast(k, &v)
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
					proptest.Equal(t, "Get val", *gotV, order[idx].v)
					if accessOrder {
						e := order[idx]
						order = append(slices.Delete(order, idx, idx+1), e)
					}
				}
			},
			"ReadOnly_never_reorders": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				proptest.Equal(t, "ContainsKey", m.ContainsKey(k), findIdx(k) >= 0)
				_, _ = m.Get(999)
				if len(order) > 0 {
					_, _ = m.First()
					_, _ = m.Last()
				}
				_, _ = proptest.CollectSeq2(m.All())
				_ = proptest.CollectSeq(m.Keys())
				_ = proptest.CollectSeq(m.Values())
				_, _ = proptest.CollectSeq2(m.Backward())
				_ = proptest.CollectSeq(m.BackwardKeys())
				_ = proptest.CollectSeq(m.BackwardValues())
				_ = m.String()
			},
			"PollFirst": func(t *rapid.T) {
				if len(order) == 0 {
					proptest.Panics(t, "PollFirst on empty", func() { m.PollFirst() })
					return
				}
				victim := m.entries[0].next
				want := order[0]
				order = order[1:]
				gotK, gotV := m.PollFirst()
				proptest.Equal(t, "PollFirst key", gotK, want.k)
				proptest.Equal(t, "PollFirst val", *gotV, want.v)
				proptest.Equal(t, "PollFirst freed", m.entries[victim].prev, -1)
				proptest.True(t, "PollFirst val zeroed", m.entries[victim].value == nil)
			},
			"PollLast": func(t *rapid.T) {
				if len(order) == 0 {
					proptest.Panics(t, "PollLast on empty", func() { m.PollLast() })
					return
				}
				victim := m.entries[0].prev
				want := order[len(order)-1]
				order = order[:len(order)-1]
				gotK, gotV := m.PollLast()
				proptest.Equal(t, "PollLast key", gotK, want.k)
				proptest.Equal(t, "PollLast val", *gotV, want.v)
				proptest.Equal(t, "PollLast freed", m.entries[victim].prev, -1)
				proptest.True(t, "PollLast val zeroed", m.entries[victim].value == nil)
			},
			"Remove": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				victim, existed := m.hashtable[k]
				m.Remove(k)
				if existed {
					proptest.Equal(t, "Remove freed", m.entries[victim].prev, -1)
					proptest.True(t, "Remove val zeroed", m.entries[victim].value == nil)
				}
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

	proptest.Check(t, "Iteration/Remove_current_key_across_all_6_iterators_safe", func(t *rapid.T) {
		keys := rapid.SliceOfNDistinct(rapid.IntRange(-50, 50), 0, 18, rapid.ID[int]).Draw(t, "keys")
		rev := slices.Clone(keys)
		slices.Reverse(rev)

		fill := func() *LinkedHashMap[int, int] {
			m := New[int, int]()
			for _, k := range keys {
				m.Put(k, k)
			}
			return m
		}

		// 1. All()
		m1 := fill()
		var got1 []int
		for k := range m1.All() {
			got1 = append(got1, k)
			m1.Remove(k)
		}
		proptest.SliceEqual(t, "All delete-during-iter", got1, keys)
		assertLinkedHashMapInvariants(t, m1)

		// 2. Keys()
		m2 := fill()
		var got2 []int
		for k := range m2.Keys() {
			got2 = append(got2, k)
			m2.Remove(k)
		}
		proptest.SliceEqual(t, "Keys delete-during-iter", got2, keys)
		assertLinkedHashMapInvariants(t, m2)

		// 3. Values()
		m3 := fill()
		var got3 []int
		for v := range m3.Values() {
			got3 = append(got3, v)
			m3.Remove(v)
		}
		proptest.SliceEqual(t, "Values delete-during-iter", got3, keys)
		assertLinkedHashMapInvariants(t, m3)

		// 4. Backward()
		m4 := fill()
		var got4 []int
		for k := range m4.Backward() {
			got4 = append(got4, k)
			m4.Remove(k)
		}
		proptest.SliceEqual(t, "Backward delete-during-iter", got4, rev)
		assertLinkedHashMapInvariants(t, m4)

		// 5. BackwardKeys()
		m5 := fill()
		var got5 []int
		for k := range m5.BackwardKeys() {
			got5 = append(got5, k)
			m5.Remove(k)
		}
		proptest.SliceEqual(t, "BackwardKeys delete-during-iter", got5, rev)
		assertLinkedHashMapInvariants(t, m5)

		// 6. BackwardValues()
		m6 := fill()
		var got6 []int
		for v := range m6.BackwardValues() {
			got6 = append(got6, v)
			m6.Remove(v)
		}
		proptest.SliceEqual(t, "BackwardValues delete-during-iter", got6, rev)
		assertLinkedHashMapInvariants(t, m6)
	})

	proptest.Check(t, "ZeroValue_and_Options/Safe_reads_iterators_and_precedence", func(t *rapid.T) {
		var z LinkedHashMap[int, int]
		k := rapid.IntRange(-20, 20).Draw(t, "k")
		proptest.Equal(t, "untouched Size", z.Size(), 0)
		proptest.True(t, "untouched Empty", z.Empty())
		proptest.False(t, "untouched ContainsKey", z.ContainsKey(k))
		_, ok := z.Get(k)
		proptest.False(t, "untouched Get", ok)
		z.Remove(k)
		proptest.Equal(t, "untouched String", z.String(), "map[]")
		ak, _ := proptest.CollectSeq2(z.All())
		bk, _ := proptest.CollectSeq2(z.Backward())
		proptest.SliceEqual(t, "untouched All", ak, nil)
		proptest.SliceEqual(t, "untouched Backward", bk, nil)
		proptest.SliceEqual(t, "untouched Keys", proptest.CollectSeq(z.Keys()), nil)
		proptest.SliceEqual(t, "untouched Values", proptest.CollectSeq(z.Values()), nil)
		proptest.SliceEqual(t, "untouched BackwardKeys", proptest.CollectSeq(z.BackwardKeys()), nil)
		proptest.SliceEqual(t, "untouched BackwardValues", proptest.CollectSeq(z.BackwardValues()), nil)

		// WithCapacity does not cap Size.
		capOnly := New[int, int](WithCapacity(2))
		for i := range 10 {
			capOnly.Put(i, i)
		}
		proptest.Equal(t, "WithCapacity does not evict", capOnly.Size(), 10)

		// Option override precedence.
		mIns := New[int, int](WithAccessOrder(), WithInsertionOrder())
		mIns.Put(1, 10)
		mIns.Put(2, 20)
		_, _ = mIns.Get(1)
		proptest.SliceEqual(t, "WithInsertionOrder overrides", proptest.CollectSeq(mIns.Keys()), []int{1, 2})

		mAcc := New[int, int](WithInsertionOrder(), WithAccessOrder())
		mAcc.Put(1, 10)
		mAcc.Put(2, 20)
		_, _ = mAcc.Get(1)
		proptest.SliceEqual(t, "WithAccessOrder overrides", proptest.CollectSeq(mAcc.Keys()), []int{2, 1})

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

func TestLinkedHashMap_Complexity(t *testing.T) {
	m := New[int, int](WithCapacity(1_000), WithAccessOrder())
	for i := range 1_000 {
		m.Put(i, i)
	}

	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Get_AccessOrder", func() { sink, sinkBool = m.Get(500) })
	proptest.AssertZeroAllocs(t, "ContainsKey", func() { sinkBool = m.ContainsKey(500) })
	proptest.AssertZeroAllocs(t, "First_and_Last", func() {
		k1, _ := m.First()
		k2, _ := m.Last()
		sink = k1 + k2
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
	proptest.AssertBigO(t, "Get_AccessOrder", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		m := New[int, int](WithCapacity(n), WithAccessOrder())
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

	proptest.AssertBigO(t, "Put_BoundedEviction", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		m := New[int, int](WithCapacity(n), WithMaxElements(n), WithAccessOrder())
		for i := range n {
			m.Put(i, i)
		}
		nextKey := n
		return func(iters int) {
			for range iters {
				m.Put(nextKey, nextKey)
				nextKey++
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
