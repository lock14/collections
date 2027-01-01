package linkedhashset

import (
	"math"
	"slices"
	"testing"
)

func TestLinkedHashSet_Constructors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		setup     func() *LinkedHashSet[int]
		wantPanic bool
	}{
		{name: "default", setup: func() *LinkedHashSet[int] { return New[int]() }},
		{name: "insertion_order", setup: func() *LinkedHashSet[int] { return New[int](WithInsertionOrder()) }},
		{name: "access_order", setup: func() *LinkedHashSet[int] { return New[int](WithAccessOrder()) }},
		{name: "with_capacity", setup: func() *LinkedHashSet[int] { return New[int](WithCapacity(8)) }},
		{name: "with_max_elements", setup: func() *LinkedHashSet[int] { return New[int](WithMaxElements(4)) }},
		{name: "new_lru", setup: func() *LinkedHashSet[int] { return NewLRU[int](4, WithCapacity(4)) }},
		{name: "nil_option_panics", setup: func() *LinkedHashSet[int] { return New[int](nil) }, wantPanic: true},
		{name: "negative_capacity_panics", setup: func() *LinkedHashSet[int] { return New[int](WithCapacity(-1)) }, wantPanic: true},
		{name: "zero_max_elements_panics", setup: func() *LinkedHashSet[int] { return New[int](WithMaxElements(0)) }, wantPanic: true},
		{name: "new_lru_zero_panics", setup: func() *LinkedHashSet[int] { return NewLRU[int](0) }, wantPanic: true},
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
			s := tc.setup()
			if s.Len() != 0 {
				t.Fatalf("Len() = %d, want 0", s.Len())
			}
		})
	}
}

func TestLinkedHashSet_Operations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T)
	}{
		{
			name: "zero_value_and_empty_comma_ok",
			check: func(t *testing.T) {
				var s LinkedHashSet[int]
				if s.Len() != 0 || s.String() != "[]" || s.Has(1) {
					t.Fatalf("unexpected zero state")
				}
				if _, ok := s.First(); ok {
					t.Fatal("expected First false")
				}
				if _, ok := s.Last(); ok {
					t.Fatal("expected Last false")
				}
				if _, ok := s.PopFirst(); ok {
					t.Fatal("expected PopFirst false")
				}
				if _, ok := s.PopLast(); ok {
					t.Fatal("expected PopLast false")
				}
				s.Delete(1)
				s.DeleteAll(s.All())
				s.Intersect(&s)
				s.Union(nil)
				s.Difference(nil)
				if !s.Equal(nil) {
					t.Fatal("expected zero Equal(nil)")
				}
				s.Add(1)
				s.AddFirst(0)
				s.AddLast(2)
				if got := s.String(); got != "[0 1 2]" {
					t.Fatalf("String() = %q, want [0 1 2]", got)
				}
			},
		},
		{
			name: "bulk_self_iter_and_early_break",
			check: func(t *testing.T) {
				s := New[int]()
				s.AddAll(slices.Values([]int{1, 2, 3}))
				s.AddAll(s.All())
				if !s.HasAll(s.All()) || s.Len() != 3 {
					t.Fatalf("unexpected state: %s", s.String())
				}
				other := New[int]()
				other.Add(2)
				other.Add(4)
				if s.HasAll(other.All()) {
					t.Fatal("expected HasAll false")
				}
				s.Intersect(other)
				if s.Len() != 1 || !s.Has(2) {
					t.Fatalf("Intersect failed: %s", s.String())
				}
				s.Union(other)
				if s.Len() != 2 || !s.Equal(other) {
					t.Fatalf("Union/Equal failed: %s", s.String())
				}
				s.Difference(other)
				if s.Len() != 0 {
					t.Fatalf("Difference failed: %s", s.String())
				}
				s.AddAll(slices.Values([]int{5, 6, 7, 8}))
				s.DeleteFunc(func(v int) bool { return v%2 == 0 })
				if s.Len() != 2 || !s.Has(5) || !s.Has(7) {
					t.Fatalf("DeleteFunc failed: %s", s.String())
				}
				s.RetainFunc(func(v int) bool { return v == 7 })
				if s.Len() != 1 || !s.Has(7) {
					t.Fatalf("RetainFunc failed: %s", s.String())
				}
				s.AddAll(slices.Values([]int{5, 6}))
				c := 0
				for range s.All() {
					c++
					break
				}
				for range s.Backward() {
					c++
					break
				}
				if c != 2 {
					t.Fatalf("early break count = %d, want 2", c)
				}
				s.Intersect(s)
				s.DeleteAll(s.All())
				if s.Len() != 0 || s.String() != "[]" {
					t.Fatalf("DeleteAll(self) failed")
				}
			},
		},
		{
			name: "add_evict",
			check: func(t *testing.T) {
				s := NewLRU[string](2, WithCapacity(2))
				if _, evicted := s.AddEvict("a"); evicted {
					t.Fatal("unexpected eviction on first insert")
				}
				if _, evicted := s.AddEvict("b"); evicted {
					t.Fatal("unexpected eviction on second insert")
				}
				if _, evicted := s.AddEvict("a"); evicted {
					t.Fatal("unexpected eviction on re-insert")
				}
				ev, evicted := s.AddEvict("c")
				if !evicted || ev != "b" {
					t.Fatalf("AddEvict(c) = (%q, %v), want (b, true)", ev, evicted)
				}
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

func TestLinkedHashSet_MidIterationClear(t *testing.T) {
	t.Parallel()

	s := New[string]()
	s.Add("a")
	s.Add("b")
	s.Add("c")
	seen := 0
	for range s.All() {
		seen++
		s.Clear()
	}
	if seen != 3 || s.Len() != 0 {
		t.Fatalf("All mid-iter Clear: seen=%d len=%d", seen, s.Len())
	}

	s.Add("a")
	s.Add("b")
	s.Add("c")
	seen = 0
	for range s.Backward() {
		seen++
		s.Clear()
	}
	if seen != 3 || s.Len() != 0 {
		t.Fatalf("Backward mid-iter Clear: seen=%d len=%d", seen, s.Len())
	}
}

func TestLinkedHashSet_ArenaCompactAndLRUPrecedence(t *testing.T) {
	t.Parallel()
	s := New[int]()
	s.Clear()
	if s.hashtable != nil || s.pages != nil {
		t.Fatal("expected nil storage after empty Clear")
	}

	// Fragmented compaction across 8 pages.
	const total = 8 * pageSize
	for i := range total {
		s.Add(i)
	}
	for i := range total {
		if i%pageSize != 0 {
			s.Delete(i)
		}
	}
	if s.Len() != 8 || s.activePages > 2 {
		t.Fatalf("expected compaction: len=%d activePages=%d", s.Len(), s.activePages)
	}
	for i := 0; i < total; i += pageSize {
		if !s.Has(i) {
			t.Fatalf("missing %d after compaction", i)
		}
	}

	// FIFO spike-and-drain compacts pages and resets peakMapLen well before
	// draining all the way to 0.
	s.Clear()
	for i := range 600 {
		s.Add(i)
	}
	for range 576 {
		s.PopFirst()
	}
	if s.Len() != 24 || s.activePages != 1 || len(s.pages) > 2 || s.peakMapLen > 128 {
		t.Fatalf("expected FIFO drain shrink: len=%d active=%d pages=%d peak=%d", s.Len(), s.activePages, len(s.pages), s.peakMapLen)
	}

	// DeleteFunc triggering compaction mid-iteration must visit all live elements.
	s.Clear()
	for i := range total {
		s.Add(i)
	}
	s.DeleteFunc(func(v int) bool { return v%pageSize != 0 })
	if s.Len() != 8 {
		t.Fatalf("DeleteFunc after compaction: len=%d, want 8", s.Len())
	}

	// Intersect triggering compaction mid-iteration.
	s.Clear()
	keep := New[int]()
	for i := range total {
		s.Add(i)
		if i%pageSize == 0 {
			keep.Add(i)
		}
	}
	s.Intersect(keep)
	if s.Len() != 8 {
		t.Fatalf("Intersect after compaction: len=%d, want 8", s.Len())
	}

	// Draining a large set resets storage.
	big := New[int](WithCapacity(256))
	for i := range 256 {
		big.Add(i)
	}
	for big.Len() > 0 {
		big.PopLast()
	}
	if big.hashtable != nil || big.pages != nil || big.head != 0 || big.tail != 0 {
		t.Fatal("expected nil arena after draining large set")
	}

	// NewLRU option precedence.
	lru := NewLRU[string](2, WithMaxElements(10), WithInsertionOrder())
	lru.Add("a")
	lru.Add("b")
	lru.Add("a") // promotes "a" under access order
	lru.Add("c") // evicts "b" under maxElements=2
	if lru.Len() != 2 || lru.Has("b") || !lru.Has("a") || !lru.Has("c") {
		t.Fatalf("NewLRU options were overridden: %s", lru.String())
	}
	lru.AddLast("a")
	if last, ok := lru.Last(); !ok || last != "a" {
		t.Fatalf("Last() = (%q, %v), want (a, true)", last, ok)
	}
	lru.AddLast("d")
	if lru.Len() != 2 || lru.Has("c") || !lru.Has("d") {
		t.Fatalf("AddLast evict failed: %s", lru.String())
	}
}

func TestLinkedHashSet_MultiPageIteratorsAndNilPageReuse(t *testing.T) {
	t.Parallel()
	const count = 130
	s := New[int]()
	for i := range count {
		s.Add(i)
	}

	idx := 0
	for v := range s.All() {
		if v != idx {
			t.Fatalf("All[%d] = %d", idx, v)
		}
		idx++
	}
	if idx != count {
		t.Fatalf("All count = %d, want %d", idx, count)
	}

	idx = count - 1
	for v := range s.Backward() {
		if v != idx {
			t.Fatalf("Backward[%d] = %d", idx, v)
		}
		idx--
	}
	if idx != -1 {
		t.Fatalf("Backward stopped at %d", idx)
	}

	// Nil page slot reuse.
	s2 := New[int]()
	for i := range 3 * pageSize {
		s2.Add(i)
	}
	s2.Delete(0)
	s2.Delete(2 * pageSize)
	for i := pageSize; i < 2*pageSize; i++ {
		s2.Delete(i)
	}
	if s2.pages[1] != nil {
		t.Fatalf("expected middle page 1 to be released")
	}
	for i := range 70 {
		s2.Add(1000 + i)
	}
	if s2.pages[1] == nil || s2.Len() != 2*pageSize-2+70 {
		t.Fatalf("expected page 1 reused: nil=%v len=%d", s2.pages[1] == nil, s2.Len())
	}
}

func TestLinkedHashSet_MaybeShrinkBoundaries(t *testing.T) {
	t.Parallel()

	// Empty 1-page drain keeps storage.
	single := New[int]()
	single.Add(1)
	single.Delete(1)
	if len(single.pages) != 1 || single.hashtable == nil {
		t.Fatalf("1-page drain cleared prematurely: pages=%d htNil=%v", len(single.pages), single.hashtable == nil)
	}

	// Empty 2-page drain clears storage.
	two := New[int]()
	for i := range pageSize + 1 {
		two.Add(i)
	}
	for i := range pageSize + 1 {
		two.Delete(i)
	}
	if len(two.pages) != 0 || two.hashtable != nil {
		t.Fatalf("2-page drain did not clear: pages=%d htNil=%v", len(two.pages), two.hashtable == nil)
	}

	// activePages == 3 with 3 live must not compact.
	three := New[int]()
	for i := range 3 * pageSize {
		three.Add(i)
	}
	for i := range 3 * pageSize {
		if i%pageSize != 0 {
			three.Delete(i)
		}
	}
	if three.activePages != 3 {
		t.Fatalf("activePages == 3 compacted prematurely: got %d", three.activePages)
	}

	// activePages == 4: 65 live does not compact; 64 live compacts to 1 full page.
	four := New[int]()
	for i := range 4 * pageSize {
		four.Add(i)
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

	// Partial compact (63 live) leaves 1 free page.
	partial := New[int]()
	for i := range 4 * pageSize {
		partial.Add(i)
	}
	for i := 60; i < 4*pageSize; i++ {
		if i != pageSize && i != 2*pageSize && i != 3*pageSize {
			partial.Delete(i)
		}
	}
	if partial.Len() != 63 || partial.activePages != 1 || len(partial.freePages) != 1 {
		t.Fatalf("partial compact failed: len=%d active=%d free=%d", partial.Len(), partial.activePages, len(partial.freePages))
	}

	// Map-only shrink boundaries.
	p511 := New[int]()
	for i := range 511 {
		p511.Add(i)
	}
	for range 511 - 63 {
		p511.PopFirst()
	}
	// peakMapLen == 511 drained to 63 compacts via activePages*4 <= len(pages).
	if p511.Len() != 63 || len(p511.pages) > 2 {
		t.Fatalf("peakMapLen=511 did not compact pages: len=%d pages=%d", p511.Len(), len(p511.pages))
	}

	p512 := New[int]()
	for i := range 512 {
		p512.Add(i)
	}
	for range 512 - 65 {
		p512.PopFirst()
	}
	if p512.Len() != 65 || p512.peakMapLen != 512 {
		t.Fatalf("peakMapLen=512 shrunk at 65: len=%d peak=%d", p512.Len(), p512.peakMapLen)
	}
	p512.PopFirst()
	if p512.Len() != 64 || p512.peakMapLen != 64 {
		t.Fatalf("peakMapLen=512 did not shrink at 64: len=%d peak=%d", p512.Len(), p512.peakMapLen)
	}

	// Exact page-slice compaction boundaries: 1/3 and 2/4 do not compact; 1/4 compacts.
	p3 := New[int]()
	for i := range 2*pageSize + 1 {
		p3.Add(i)
	}
	for range 2 * pageSize {
		p3.PopFirst()
	}
	if len(p3.pages) != 3 || p3.activePages != 1 {
		t.Fatalf("expected no page-slice compact at 1/3, got active=%d pages=%d", p3.activePages, len(p3.pages))
	}
	p4 := New[int]()
	for i := range 3*pageSize + 1 {
		p4.Add(i)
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

func TestLinkedHashSet_NaNPanicsAndFIFODrain(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		fn   func()
	}{
		{name: "Add_NaN", fn: func() { New[float64]().Add(math.NaN()) }},
		{name: "AddEvict_NaN", fn: func() { NewLRU[float64](2).AddEvict(math.NaN()) }},
		{name: "AddFirst_NaN", fn: func() { New[float64]().AddFirst(math.NaN()) }},
		{name: "AddLast_NaN", fn: func() { New[float64]().AddLast(math.NaN()) }},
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
	s := New[int]()
	const peak = 16 * pageSize
	for i := range peak {
		s.Add(i)
	}
	for range peak - 5 {
		s.PopFirst()
	}
	if s.Len() != 5 {
		t.Fatalf("Len() = %d, want 5", s.Len())
	}
	if len(s.pages) > 4 {
		t.Fatalf("len(pages) = %d after FIFO drain, want <= 4", len(s.pages))
	}
	if len(s.freePages) > 4 {
		t.Fatalf("len(freePages) = %d after FIFO drain, want <= 4", len(s.freePages))
	}
}
