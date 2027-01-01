package linkedhashmap

import (
	"maps"
	"math"
	"slices"
	"testing"
)

func TestLinkedHashMap_Constructors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		setup     func() *LinkedHashMap[string, int]
		wantPanic bool
	}{
		{name: "default", setup: func() *LinkedHashMap[string, int] { return New[string, int]() }},
		{name: "insertion_order", setup: func() *LinkedHashMap[string, int] { return New[string, int](WithInsertionOrder()) }},
		{name: "access_order", setup: func() *LinkedHashMap[string, int] { return New[string, int](WithAccessOrder()) }},
		{name: "with_capacity", setup: func() *LinkedHashMap[string, int] { return New[string, int](WithCapacity(16)) }},
		{name: "with_max_elements", setup: func() *LinkedHashMap[string, int] { return New[string, int](WithMaxElements(8)) }},
		{name: "new_lru", setup: func() *LinkedHashMap[string, int] { return NewLRU[string, int](8, WithCapacity(8)) }},
		{name: "nil_option_panics", setup: func() *LinkedHashMap[string, int] { return New[string, int](nil) }, wantPanic: true},
		{name: "negative_capacity_panics", setup: func() *LinkedHashMap[string, int] { return New[string, int](WithCapacity(-1)) }, wantPanic: true},
		{name: "zero_max_elements_panics", setup: func() *LinkedHashMap[string, int] { return New[string, int](WithMaxElements(0)) }, wantPanic: true},
		{name: "new_lru_zero_panics", setup: func() *LinkedHashMap[string, int] { return NewLRU[string, int](0) }, wantPanic: true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.wantPanic {
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("expected panic")
					}
				}()
				_ = tc.setup()
				return
			}
			m := tc.setup()
			if m.Len() != 0 {
				t.Fatalf("Len() = %d, want 0", m.Len())
			}
		})
	}
}

func TestLinkedHashMap_Operations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T)
	}{
		{
			name: "zero_value_safe_reads_and_writes",
			check: func(t *testing.T) {
				var m LinkedHashMap[string, int]
				if m.Len() != 0 || m.String() != "map[]" {
					t.Fatalf("unexpected zero state: len=%d str=%q", m.Len(), m.String())
				}
				if _, ok := m.Get("a"); ok || m.Has("a") {
					t.Fatal("expected absent")
				}
				if _, ok := m.Peek("a"); ok {
					t.Fatal("expected Peek false")
				}
				if _, _, ok := m.First(); ok {
					t.Fatal("expected First false")
				}
				if _, _, ok := m.Last(); ok {
					t.Fatal("expected Last false")
				}
				if _, _, ok := m.PopFirst(); ok {
					t.Fatal("expected PopFirst false")
				}
				if _, _, ok := m.PopLast(); ok {
					t.Fatal("expected PopLast false")
				}
				if slices.Collect(m.Keys()) != nil || slices.Collect(m.Values()) != nil {
					t.Fatal("expected empty iterators")
				}
				if slices.Collect(m.BackwardKeys()) != nil || slices.Collect(m.BackwardValues()) != nil {
					t.Fatal("expected empty backward iterators")
				}
				for range m.All() {
					t.Fatal("unexpected element in zero All")
				}
				for range m.Backward() {
					t.Fatal("unexpected element in zero Backward")
				}
				m.Delete("a")
				m.Set("a", 1)
				if v, ok := m.Get("a"); !ok || v != 1 {
					t.Fatalf("Get(a) = (%d, %v)", v, ok)
				}
			},
		},
		{
			name: "lru_eviction_reuses_nodes_and_iter_breaks",
			check: func(t *testing.T) {
				m := NewLRU[string, int](2, WithCapacity(2))
				m.Set("a", 1)
				m.Set("b", 2)
				// Touch "a" via Get -> order becomes [b, a].
				if v, ok := m.Get("a"); !ok || v != 1 {
					t.Fatalf("Get(a) = (%d, %v)", v, ok)
				}
				// Insert "c" -> evicts "b".
				m.Set("c", 3)
				if m.Has("b") || !m.Has("a") || !m.Has("c") {
					t.Fatalf("unexpected LRU state: %s", m.String())
				}
				// Update existing in access order.
				m.Set("a", 10)
				if k, v, ok := m.Last(); !ok || k != "a" || v != 10 {
					t.Fatalf("Last() = (%q, %d, %v)", k, v, ok)
				}
				// SetFirst evicts back entry ("a").
				m.SetFirst("d", 4)
				if m.Has("a") || !m.Has("d") || !m.Has("c") {
					t.Fatalf("unexpected state after SetFirst evict: %s", m.String())
				}
				// SetFirst/SetLast existing relocation.
				m.SetFirst("c", 30)
				m.SetLast("c", 31)
				m.SetLast("e", 5)
				// Self SetAll and early break on all 6 iterators.
				m.SetAll(m.All())
				m.SetAll(maps.All(map[string]int{"c": 32}))
				m.SetAll(func(yield func(string, int) bool) {
					for range m.Keys() {
						break
					}
					for range m.Values() {
						break
					}
					for range m.BackwardKeys() {
						break
					}
					for range m.BackwardValues() {
						break
					}
					_ = yield("c", 32)
				})
				var zeroClear LinkedHashMap[string, int]
				zeroClear.Clear()
				c := 0
				for range m.All() {
					c++
					break
				}
				for range m.Keys() {
					c++
					break
				}
				for range m.Values() {
					c++
					break
				}
				for range m.Backward() {
					c++
					break
				}
				for range m.BackwardKeys() {
					c++
					break
				}
				for range m.BackwardValues() {
					c++
					break
				}
				if c != 6 {
					t.Fatalf("early break count = %d, want 6", c)
				}
				m.Delete("c")
				if _, _, ok := m.PopFirst(); !ok {
					t.Fatal("PopFirst failed")
				}
				m.Set("z", 99)
				if m.Len() != 1 {
					t.Fatalf("expected non-empty before Clear, got len=%d", m.Len())
				}
				m.Clear()
				if m.Len() != 0 || m.String() != "map[]" {
					t.Fatalf("Clear failed: len=%d", m.Len())
				}
			},
		},
		{
			name: "peek_and_set_evict",
			check: func(t *testing.T) {
				m := NewLRU[string, int](2, WithCapacity(2))
				if _, _, evicted := m.SetEvict("a", 1); evicted {
					t.Fatal("unexpected eviction on first insert")
				}
				if _, _, evicted := m.SetEvict("b", 2); evicted {
					t.Fatal("unexpected eviction on second insert")
				}
				// Peek must not promote "a".
				if v, ok := m.Peek("a"); !ok || v != 1 {
					t.Fatalf("Peek(a) = (%d, %v), want (1, true)", v, ok)
				}
				if fk, fv, ok := m.First(); !ok || fk != "a" || fv != 1 {
					t.Fatalf("Peek promoted a: First() = (%q, %d, %v), want (a, 1, true)", fk, fv, ok)
				}
				if _, ok := m.Peek("missing"); ok {
					t.Fatal("expected Peek(missing) false")
				}
				// Updating existing key must not evict.
				if _, _, evicted := m.SetEvict("a", 10); evicted {
					t.Fatal("unexpected eviction updating existing key")
				}
				// Inserting new key evicts "b" (oldest after "a" update).
				ek, ev, evicted := m.SetEvict("c", 3)
				if !evicted || ek != "b" || ev != 2 {
					t.Fatalf("SetEvict(c) = (%q, %d, %v), want (b, 2, true)", ek, ev, evicted)
				}
				if v, ok := m.Peek("a"); !ok || v != 10 {
					t.Fatalf("Peek(a) = (%d, %v), want (10, true)", v, ok)
				}
			},
		},
		{
			name: "clear_mid_iteration_terminates",
			check: func(t *testing.T) {
				populate := func() *LinkedHashMap[int, int] {
					m := New[int, int]()
					m.Set(1, 10)
					m.Set(2, 20)
					m.Set(3, 30)
					return m
				}
				m := populate()
				seen := 0
				for range m.All() {
					seen++
					m.Clear()
				}
				if seen != 3 {
					t.Fatalf("All after Clear seen=%d, want 3", seen)
				}
				m = populate()
				seen = 0
				for range m.Keys() {
					seen++
					m.Clear()
				}
				if seen != 3 {
					t.Fatalf("Keys after Clear seen=%d, want 3", seen)
				}
				m = populate()
				seen = 0
				for range m.Values() {
					seen++
					m.Clear()
				}
				if seen != 3 {
					t.Fatalf("Values after Clear seen=%d, want 3", seen)
				}
				m = populate()
				seen = 0
				for range m.Backward() {
					seen++
					m.Clear()
				}
				if seen != 3 {
					t.Fatalf("Backward after Clear seen=%d, want 3", seen)
				}
				m = populate()
				seen = 0
				for range m.BackwardKeys() {
					seen++
					m.Clear()
				}
				if seen != 3 {
					t.Fatalf("BackwardKeys after Clear seen=%d, want 3", seen)
				}
				m = populate()
				seen = 0
				for range m.BackwardValues() {
					seen++
					m.Clear()
				}
				if seen != 3 {
					t.Fatalf("BackwardValues after Clear seen=%d, want 3", seen)
				}
			},
		},
		{
			name: "new_lru_precedence",
			check: func(t *testing.T) {
				m := NewLRU[string, int](2, WithMaxElements(10), WithInsertionOrder())
				m.Set("a", 1)
				m.Set("b", 2)
				// Access-order must still promote "a" on Get.
				if v, ok := m.Get("a"); !ok || v != 1 {
					t.Fatalf("Get(a) = (%d, %v)", v, ok)
				}
				// MaxElements=2 must still evict "b".
				m.Set("c", 3)
				if m.Len() != 2 || m.Has("b") || !m.Has("a") || !m.Has("c") {
					t.Fatalf("NewLRU options were overridden: %s", m.String())
				}
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("expected panic for NewLRU(0, WithMaxElements(5))")
					}
				}()
				_ = NewLRU[string, int](0, WithMaxElements(5))
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.check(t)
		})
	}
}

func TestLinkedHashMap_ArenaCompactAndFreeList(t *testing.T) {
	t.Parallel()
	m := New[int, int]()
	m.Clear()
	if m.hashtable != nil || m.pages != nil {
		t.Fatal("expected nil storage after empty Clear")
	}

	// Fragmented compaction: keep 1 entry per page across 8 pages (8 live / 512 cap).
	const total = 8 * pageSize
	for i := range total {
		m.Set(i, i*10)
	}
	for i := range total {
		if i%pageSize != 0 {
			m.Delete(i)
		}
	}
	if m.Len() != 8 {
		t.Fatalf("Len() = %d, want 8", m.Len())
	}
	if m.activePages > 2 {
		t.Fatalf("expected compacted activePages <= 2, got %d", m.activePages)
	}
	for i := 0; i < total; i += pageSize {
		if v, ok := m.Get(i); !ok || v != i*10 {
			t.Fatalf("Get(%d) = (%d, %v), want (%d, true)", i, v, ok, i*10)
		}
	}

	// FIFO spike-and-drain compacts pages and resets peakMapLen well before
	// draining all the way to 0.
	m.Clear()
	for i := range 600 {
		m.Set(i, i)
	}
	for range 576 {
		m.PopFirst()
	}
	if m.Len() != 24 || m.activePages != 1 || len(m.pages) > 2 {
		t.Fatalf("after FIFO drain: len=%d activePages=%d pages=%d", m.Len(), m.activePages, len(m.pages))
	}
	if m.peakMapLen > 128 {
		t.Fatalf("expected FIFO drain compaction to reset peakMapLen <= 128, got %d", m.peakMapLen)
	}

	// Draining a large map straight to 0 resets storage via maybeShrink.
	for m.Len() > 0 {
		m.PopFirst()
	}
	big := New[int, int](WithCapacity(256))
	for i := range 256 {
		big.Set(i, i)
	}
	for big.Len() > 0 {
		big.PopLast()
	}
	if big.hashtable != nil || big.pages != nil || big.head != 0 || big.tail != 0 {
		t.Fatalf("expected nil state after draining: len=%d activePages=%d", big.Len(), big.activePages)
	}

	// Free-list reuse without allocating another page.
	m.Set(1, 10)
	m.Set(2, 20)
	m.Delete(1)
	prevActive := m.activePages
	m.SetLast(3, 30)
	if m.activePages != prevActive {
		t.Fatalf("expected slot reuse: activePages=%d prev=%d", m.activePages, prevActive)
	}
	m.SetLast(2, 200)
	if k, v, ok := m.Last(); !ok || k != 2 || v != 200 {
		t.Fatalf("Last() = (%d, %d, %v), want (2, 200, true)", k, v, ok)
	}
}

func TestLinkedHashMap_MultiPageIteratorsAndNilPageReuse(t *testing.T) {
	t.Parallel()
	const count = 130
	m := New[int, int]()
	for i := range count {
		m.Set(i, i*2)
	}

	idx := 0
	for k, v := range m.All() {
		if k != idx || v != idx*2 {
			t.Fatalf("All[%d] = (%d, %d)", idx, k, v)
		}
		idx++
	}
	if idx != count {
		t.Fatalf("All count = %d, want %d", idx, count)
	}

	idx = 0
	for k := range m.Keys() {
		if k != idx {
			t.Fatalf("Keys[%d] = %d", idx, k)
		}
		idx++
	}
	if idx != count {
		t.Fatalf("Keys count = %d, want %d", idx, count)
	}

	idx = 0
	for v := range m.Values() {
		if v != idx*2 {
			t.Fatalf("Values[%d] = %d", idx, v)
		}
		idx++
	}
	if idx != count {
		t.Fatalf("Values count = %d, want %d", idx, count)
	}

	idx = count - 1
	for k, v := range m.Backward() {
		if k != idx || v != idx*2 {
			t.Fatalf("Backward[%d] = (%d, %d)", idx, k, v)
		}
		idx--
	}
	if idx != -1 {
		t.Fatalf("Backward stopped at %d", idx)
	}

	idx = count - 1
	for k := range m.BackwardKeys() {
		if k != idx {
			t.Fatalf("BackwardKeys[%d] = %d", idx, k)
		}
		idx--
	}
	if idx != -1 {
		t.Fatalf("BackwardKeys stopped at %d", idx)
	}

	idx = count - 1
	for v := range m.BackwardValues() {
		if v != idx*2 {
			t.Fatalf("BackwardValues[%d] = %d", idx, v)
		}
		idx--
	}
	if idx != -1 {
		t.Fatalf("BackwardValues stopped at %d", idx)
	}

	// Nil page slot reuse: fill 3 pages (192), drain middle page (64..127),
	// then insert 70 new entries so allocSlot hits the p == nil branch.
	m2 := New[int, int]()
	for i := range 3 * pageSize {
		m2.Set(i, i)
	}
	// Free one slot on page 0 and page 2 so len(freePages) > 1 when page 1 empties.
	m2.Delete(0)
	m2.Delete(2 * pageSize)
	for i := pageSize; i < 2*pageSize; i++ {
		m2.Delete(i)
	}
	if m2.pages[1] != nil {
		t.Fatalf("expected middle page 1 to be released")
	}
	for i := range 65 {
		m2.Set(1000+i, i)
	}
	if m2.pages[1] == nil || m2.activePages != 3 || m2.Len() != 2*pageSize-2+65 {
		t.Fatalf("expected page 1 reused: nil=%v active=%d len=%d", m2.pages[1] == nil, m2.activePages, m2.Len())
	}
}

func TestLinkedHashMap_MaybeShrinkBoundaries(t *testing.T) {
	t.Parallel()

	// Empty 1-page drain keeps storage.
	single := New[int, int]()
	single.Set(1, 1)
	single.Delete(1)
	if len(single.pages) != 1 || single.hashtable == nil {
		t.Fatalf("1-page drain cleared prematurely: pages=%d htNil=%v", len(single.pages), single.hashtable == nil)
	}

	// Empty 2-page drain clears storage.
	two := New[int, int]()
	for i := range pageSize + 1 {
		two.Set(i, i)
	}
	for i := range pageSize + 1 {
		two.Delete(i)
	}
	if len(two.pages) != 0 || two.hashtable != nil {
		t.Fatalf("2-page drain did not clear: pages=%d htNil=%v", len(two.pages), two.hashtable == nil)
	}

	// activePages == 3 with 3 live must not compact.
	three := New[int, int]()
	for i := range 3 * pageSize {
		three.Set(i, i)
	}
	for i := range 3 * pageSize {
		if i%pageSize != 0 {
			three.Delete(i)
		}
	}
	if three.activePages != 3 {
		t.Fatalf("activePages == 3 compacted prematurely: got %d", three.activePages)
	}

	// activePages == 4: 65 live does not compact; 64 live compacts to 1 full page (freePages == 0).
	four := New[int, int]()
	for i := range 4 * pageSize {
		four.Set(i, i)
	}
	for i := 62; i < 4*pageSize; i++ {
		if i != pageSize && i != 2*pageSize && i != 3*pageSize {
			four.Delete(i)
		}
	}
	if four.Len() != 65 || four.activePages != 4 {
		t.Fatalf("65 live across 4 pages compacted prematurely: len=%d active=%d", four.Len(), four.activePages)
	}
	four.Delete(0)
	if four.Len() != 64 || four.activePages != 1 || len(four.freePages) != 0 {
		t.Fatalf("64 live compact failed: len=%d active=%d free=%d", four.Len(), four.activePages, len(four.freePages))
	}

	// Partial compact across 5 pages (320 cap): draining to 80 live compacts to
	// 2 pages (64 + 16), putting page 1 on freePages.
	partial := New[int, int]()
	for i := range 5 * pageSize {
		partial.Set(i, i)
	}
	for i := 76; i < 5*pageSize; i++ {
		if i != pageSize && i != 2*pageSize && i != 3*pageSize && i != 4*pageSize {
			partial.Delete(i)
		}
	}
	if partial.Len() != 79 || partial.activePages != 2 || len(partial.freePages) != 1 || partial.freePages[0] != 1 {
		t.Fatalf("partial compact failed: len=%d active=%d free=%v", partial.Len(), partial.activePages, partial.freePages)
	}
	if partial.pages[0].used != 64 || partial.pages[0].live != 64 || partial.pages[1].used != 16 || partial.pages[1].live != 15 {
		t.Fatalf("partial compact page counts mismatch: p0=%d/%d p1=%d/%d",
			partial.pages[0].used, partial.pages[0].live, partial.pages[1].used, partial.pages[1].live)
	}
	// Verify reverse links survived compaction.
	backCount := 0
	for range partial.Backward() {
		backCount++
	}
	if backCount != 79 {
		t.Fatalf("Backward after compact saw %d, want 79", backCount)
	}

	// Map-only shrink boundaries: peakMapLen == 511 drained to 63 does not shrink.
	p511 := New[int, int]()
	for i := range 511 {
		p511.Set(i, i)
	}
	for range 511 - 63 {
		p511.PopFirst()
	}
	// peakMapLen == 511 drained to 63 compacts via activePages*4 <= len(pages).
	if p511.Len() != 63 || len(p511.pages) > 2 {
		t.Fatalf("peakMapLen=511 did not compact pages: len=%d pages=%d", p511.Len(), len(p511.pages))
	}

	// peakMapLen == 512 drained to 65 does not shrink; drained to 64 shrinks (peakMapLen == 64).
	p512 := New[int, int]()
	for i := range 512 {
		p512.Set(i, i)
	}
	for range 512 - 65 {
		p512.PopFirst()
	}
	if p512.Len() != 65 || p512.peakMapLen != 512 {
		t.Fatalf("peakMapLen=512 shrunk at 65: len=%d peak=%d", p512.Len(), p512.peakMapLen)
	}
	// Map-only shrink path: keep activePages == 3 across 8 pages (so neither
	// arena compaction nor page-slice compaction triggers) while draining
	// peakMapLen=512 down to 64 live entries.
	ms := New[int, int]()
	for i := range 512 {
		ms.Set(i, i)
	}
	// Keep 62 entries on page 0, 1 on page 1, 1 on page 2 => 64 live, 3 activePages.
	for i := 62; i < 512; i++ {
		if i != pageSize && i != 2*pageSize {
			ms.Delete(i)
		}
	}
	if ms.Len() != 64 || ms.activePages != 3 || ms.peakMapLen != 64 {
		t.Fatalf("expected map-only shrink: len=%d active=%d peak=%d", ms.Len(), ms.activePages, ms.peakMapLen)
	}
	if v, ok := ms.Get(pageSize); !ok || v != pageSize {
		t.Fatalf("Get(%d) after map-only shrink = (%d, %v)", pageSize, v, ok)
	}

	// Exact page-slice compaction boundaries:
	// len(pages)==3 with activePages==1 does not compact;
	// len(pages)==4 with activePages==2 does not compact;
	// len(pages)==4 with activePages==1 compacts.
	p3 := New[int, int]()
	for i := range 2*pageSize + 1 {
		p3.Set(i, i)
	}
	for range 2 * pageSize {
		p3.PopFirst()
	}
	if len(p3.pages) != 3 || p3.activePages != 1 {
		t.Fatalf("expected no page-slice compact at 1/3, got active=%d pages=%d", p3.activePages, len(p3.pages))
	}
	p4 := New[int, int]()
	for i := range 3*pageSize + 1 {
		p4.Set(i, i)
	}
	for range 2 * pageSize {
		p4.PopFirst()
	}
	if len(p4.pages) != 4 || p4.activePages != 2 {
		t.Fatalf("expected no page-slice compact at 2/4, got active=%d pages=%d", p4.activePages, len(p4.pages))
	}
	for range pageSize {
		p4.PopFirst()
	}
	if len(p4.pages) != 1 || p4.activePages != 1 {
		t.Fatalf("expected page-slice compact at 1/4, got active=%d pages=%d", p4.activePages, len(p4.pages))
	}
}

func TestLinkedHashMap_NaNPanicsAndFIFODrain(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		fn   func()
	}{
		{name: "Set_NaN", fn: func() { New[float64, int]().Set(math.NaN(), 1) }},
		{name: "SetEvict_NaN", fn: func() { NewLRU[float64, int](2).SetEvict(math.NaN(), 1) }},
		{name: "SetFirst_NaN", fn: func() { New[float64, int]().SetFirst(math.NaN(), 1) }},
		{name: "SetLast_NaN", fn: func() { New[float64, int]().SetLast(math.NaN(), 1) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				if r := recover(); r == nil {
					t.Fatalf("expected panic for %s", tc.name)
				}
			}()
			tc.fn()
		})
	}

	// FIFO spike-and-drain shrinks len(pages) and len(freePages).
	m := New[int, int]()
	const peak = 16 * pageSize
	for i := range peak {
		m.Set(i, i)
	}
	for range peak - 5 {
		m.PopFirst()
	}
	if m.Len() != 5 {
		t.Fatalf("Len() = %d, want 5", m.Len())
	}
	if len(m.pages) > 4 {
		t.Fatalf("len(pages) = %d after FIFO drain, want <= 4", len(m.pages))
	}
	if len(m.freePages) > 4 {
		t.Fatalf("len(freePages) = %d after FIFO drain, want <= 4", len(m.freePages))
	}
}
