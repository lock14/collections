package treemap

import (
	"cmp"
	"fmt"
	"iter"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/lock14/collections/comparator"
)

type dummyPayload struct {
	id int
}

// assertBTreeInvariants deterministically verifies B-tree structural
// invariants and ensures spare capacity in keys, values, and children slices
// contains no stale or leaked references.
func assertBTreeInvariants[K comparable, V comparable](t *testing.T, m *TreeMap[K, V]) {
	t.Helper()
	if m.root == nil {
		if m.size != 0 {
			t.Fatalf("nil root with non-zero size %d", m.size)
		}
		return
	}

	var zeroK K
	var zeroV V
	leafDepth := -1

	var checkNode func(n *node[K, V], isRoot bool, depth int, hasLo bool, lo K, hasHi bool, hi K) int
	checkNode = func(n *node[K, V], isRoot bool, depth int, hasLo bool, lo K, hasHi bool, hi K) int {
		if len(n.keys) != len(n.values) {
			t.Fatalf("keys len %d != values len %d", len(n.keys), len(n.values))
		}
		if !isRoot && len(n.keys) < m.degree-1 {
			t.Fatalf("underfull non-root node: %d keys (degree %d)", len(n.keys), m.degree)
		}
		if len(n.keys) > 2*m.degree-1 {
			t.Fatalf("overfull node: %d keys (degree %d)", len(n.keys), m.degree)
		}

		// Verify spare capacity is zeroed (prevents GC memory leaks).
		fullKeys := n.keys[:cap(n.keys)]
		for idx := len(n.keys); idx < len(fullKeys); idx++ {
			if fullKeys[idx] != zeroK {
				t.Fatalf("stale key in spare capacity at index %d: %v", idx, fullKeys[idx])
			}
		}
		fullVals := n.values[:cap(n.values)]
		for idx := len(n.values); idx < len(fullVals); idx++ {
			if fullVals[idx] != zeroV {
				t.Fatalf("stale value in spare capacity at index %d: %v", idx, fullVals[idx])
			}
		}
		fullChildren := n.children[:cap(n.children)]
		for idx := len(n.children); idx < len(fullChildren); idx++ {
			if fullChildren[idx] != nil {
				t.Fatalf("stale child pointer in spare capacity at index %d", idx)
			}
		}

		for i, k := range n.keys {
			if i > 0 && m.comparator(n.keys[i-1], k) >= 0 {
				t.Fatalf("keys not strictly sorted: %v >= %v", n.keys[i-1], k)
			}
			if hasLo && m.comparator(k, lo) <= 0 {
				t.Fatalf("key %v <= lower bound %v", k, lo)
			}
			if hasHi && m.comparator(k, hi) >= 0 {
				t.Fatalf("key %v >= upper bound %v", k, hi)
			}
		}

		count := len(n.keys)
		if n.leaf {
			if len(n.children) != 0 {
				t.Fatalf("leaf node has %d children", len(n.children))
			}
			if leafDepth == -1 {
				leafDepth = depth
			} else if depth != leafDepth {
				t.Fatalf("inconsistent leaf depth: got %d, want %d", depth, leafDepth)
			}
			return count
		}

		if len(n.children) != len(n.keys)+1 {
			t.Fatalf("internal node has %d children for %d keys", len(n.children), len(n.keys))
		}
		for i, child := range n.children {
			if child == nil {
				t.Fatalf("nil active child at index %d", i)
			}
			cHasLo, cLo := hasLo, lo
			if i > 0 {
				cHasLo, cLo = true, n.keys[i-1]
			}
			cHasHi, cHi := hasHi, hi
			if i < len(n.keys) {
				cHasHi, cHi = true, n.keys[i]
			}
			count += checkNode(child, false, depth+1, cHasLo, cLo, cHasHi, cHi)
		}
		return count
	}

	counted := checkNode(m.root, true, 0, false, zeroK, false, zeroK)
	if counted != m.size {
		t.Fatalf("counted %d keys in B-tree, but m.size is %d", counted, m.size)
	}
}

func TestTreeMap_Constructors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		wantPanic bool
		check     func(*testing.T)
	}{
		{
			name:      "degree_less_than_2_panics",
			wantPanic: true,
			check: func(_ *testing.T) {
				New[int, int](WithDegree(1))
			},
		},
		{
			name:      "negative_degree_panics",
			wantPanic: true,
			check: func(_ *testing.T) {
				New[int, int](WithDegree(-2))
			},
		},
		{
			name:      "nil_comparator_panics",
			wantPanic: true,
			check: func(_ *testing.T) {
				NewFunc[int, int](nil)
			},
		},
		{
			name:      "nil_option_panics",
			wantPanic: true,
			check: func(_ *testing.T) {
				New[int, int](nil)
			},
		},
		{
			name:      "zero_value_set_panics",
			wantPanic: true,
			check: func(_ *testing.T) {
				var m TreeMap[int, int]
				m.Set(1, 10)
			},
		},
		{
			name:      "zero_value_non_empty_set_all_panics",
			wantPanic: true,
			check: func(_ *testing.T) {
				var m TreeMap[int, int]
				m.SetAll(func(yield func(int, int) bool) {
					yield(1, 10)
				})
			},
		},
		{
			name: "zero_value_reads_and_clear_safe",
			check: func(t *testing.T) {
				var m TreeMap[int, int]
				if m.Len() != 0 || m.Has(1) {
					t.Fatalf("expected empty zero-value TreeMap")
				}
				if v, ok := m.Get(1); ok || v != 0 {
					t.Fatalf("expected (0, false), got (%d, %v)", v, ok)
				}
				if _, _, ok := m.First(); ok {
					t.Fatalf("expected First ok=false")
				}
				if _, _, ok := m.Last(); ok {
					t.Fatalf("expected Last ok=false")
				}
				if _, _, ok := m.PopFirst(); ok {
					t.Fatalf("expected PopFirst ok=false")
				}
				if _, _, ok := m.PopLast(); ok {
					t.Fatalf("expected PopLast ok=false")
				}
				if _, _, ok := m.Lower(1); ok {
					t.Fatalf("expected Lower ok=false")
				}
				if _, _, ok := m.Floor(1); ok {
					t.Fatalf("expected Floor ok=false")
				}
				if _, _, ok := m.Ceiling(1); ok {
					t.Fatalf("expected Ceiling ok=false")
				}
				if _, _, ok := m.Higher(1); ok {
					t.Fatalf("expected Higher ok=false")
				}
				for range m.All() {
					t.Fatalf("expected empty All")
				}
				for range m.Backward() {
					t.Fatalf("expected empty Backward")
				}
				for range m.From(1) {
					t.Fatalf("expected empty From")
				}
				for range m.To(1) {
					t.Fatalf("expected empty To")
				}
				for range m.Between(1, 2) {
					t.Fatalf("expected empty Between")
				}
				m.SetAll(func(func(int, int) bool) {})
				m.Delete(1)
				m.Clear()
				if got := m.String(); got != "map[]" {
					t.Fatalf("String() = %q, want %q", got, "map[]")
				}
			},
		},
		{
			name: "recovered_panic_in_range_and_set_all_restores_flags",
			check: func(t *testing.T) {
				m := New[int, int]()
				m.Set(1, 10)
				m.Set(2, 20)
				var gotPanic any
				func() {
					defer func() { gotPanic = recover() }()
					for range m.All() {
						panic("boom")
					}
				}()
				if gotPanic != "boom" {
					t.Fatalf("All panic = %v, want boom", gotPanic)
				}
				if m.inBulk || m.selfIter {
					t.Fatalf("flags leaked after range panic: inBulk=%v selfIter=%v", m.inBulk, m.selfIter)
				}
				gotPanic = nil
				func() {
					defer func() { gotPanic = recover() }()
					m.SetAll(func(yield func(int, int) bool) {
						for k, v := range m.All() {
							if !m.inBulk || !m.selfIter {
								t.Errorf("expected inBulk && selfIter during self-iter SetAll")
							}
							if !yield(k, v) {
								return
							}
							panic("boom")
						}
					})
				}()
				if gotPanic != "boom" {
					t.Fatalf("SetAll panic = %v, want boom", gotPanic)
				}
				if m.inBulk || m.selfIter {
					t.Fatalf("flags leaked after SetAll panic: inBulk=%v selfIter=%v", m.inBulk, m.selfIter)
				}
				// Exercise inBulk check across To and Between.
				m.SetAll(func(yield func(int, int) bool) {
					for range m.To(2) {
						break
					}
					if !m.selfIter {
						t.Errorf("expected selfIter=true after To inside SetAll")
					}
					m.selfIter = false
					for range m.Between(1, 3) {
						break
					}
					if !m.selfIter {
						t.Errorf("expected selfIter=true after Between inside SetAll")
					}
					_ = yield(99, 990)
				})
				if m.inBulk || m.selfIter {
					t.Fatalf("flags leaked after SetAll: inBulk=%v selfIter=%v", m.inBulk, m.selfIter)
				}
				if v, ok := m.Get(99); !ok || v != 990 {
					t.Fatalf("Get(99) = (%d, %v), want (990, true)", v, ok)
				}
			},
		},
		{
			name: "custom_comparator_and_degree",
			check: func(t *testing.T) {
				m := NewFunc[int, string](
					comparator.Reverse(comparator.NaturalOrder[int]()),
					WithDegree(3),
				)
				m.Set(1, "a")
				m.Set(3, "c")
				m.Set(2, "b")
				if got := slices.Collect(m.Keys()); !slices.Equal(got, []int{3, 2, 1}) {
					t.Errorf("expected reverse order [3 2 1], got %v", got)
				}
			},
		},
		{
			name: "option_slice_non_aliasing",
			check: func(t *testing.T) {
				opts := make([]Option, 1, 4)
				opts[0] = WithDegree(4)
				sentinelCalled := false
				fullSlice := opts[:2]
				fullSlice[1] = func(*config) { sentinelCalled = true }

				m := New[int, int](opts...)
				if sentinelCalled {
					t.Fatalf("New overwrote or read spare capacity of caller slice")
				}
				if m.degree != 4 {
					t.Fatalf("degree = %d, want 4", m.degree)
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				r := recover()
				if tc.wantPanic && r == nil {
					t.Errorf("expected panic but got none")
				}
				if !tc.wantPanic && r != nil {
					t.Errorf("expected no panic but got: %v", r)
				}
			}()
			tc.check(t)
		})
	}
}

func TestTreeMap_OperationsAndSinglePassBTree(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T)
	}{
		{
			name: "basic_set_get_has_and_clear",
			check: func(t *testing.T) {
				m := New[int, string](WithDegree(2))
				if v, ok := m.Get(10); ok || v != "" {
					t.Errorf("expected ('', false) on empty map, got (%q, %v)", v, ok)
				}
				for _, kv := range []struct {
					k int
					v string
				}{
					{10, "ten"}, {20, "twenty"}, {5, "five"}, {6, "six"},
					{12, "twelve"}, {30, "thirty"}, {7, "seven"}, {17, "seventeen"},
				} {
					m.Set(kv.k, kv.v)
				}
				assertBTreeInvariants(t, m)
				if m.Len() != 8 {
					t.Errorf("expected len 8, got %d", m.Len())
				}
				if val, ok := m.Get(12); !ok || val != "twelve" {
					t.Errorf("expected (twelve, true), got (%q, %v)", val, ok)
				}
				if m.Has(100) || !m.Has(30) {
					t.Errorf("Has mismatch")
				}
				m.Clear()
				if m.Len() != 0 {
					t.Errorf("expected empty map after Clear")
				}
				assertBTreeInvariants(t, m)
			},
		},
		{
			name: "overwrite_in_full_root_full_child_median_internal_and_leaf",
			check: func(t *testing.T) {
				m := New[int, int](WithDegree(2))
				m.Set(10, 1)
				m.Set(20, 2)
				m.Set(30, 3)
				m.Set(20, 200)
				if m.Len() != 3 || !m.root.leaf {
					t.Fatalf("expected len 3 unsplit root, got len=%d leaf=%v", m.Len(), m.root.leaf)
				}
				if v, _ := m.Get(20); v != 200 {
					t.Errorf("expected 200, got %d", v)
				}

				m.Set(40, 4)
				m.Set(50, 5)
				if len(m.root.children[1].keys) != 3 {
					t.Fatalf("expected full right child of 3 keys")
				}
				m.Set(40, 400)
				if m.Len() != 5 {
					t.Fatalf("expected len 5 after overwriting full child median, got %d", m.Len())
				}
				if v, _ := m.Get(40); v != 400 {
					t.Errorf("expected 400, got %d", v)
				}

				for i := 1; i <= 40; i++ {
					m.Set(i*5, i)
				}
				prevLen := m.Len()
				for i := 1; i <= 40; i++ {
					m.Set(i*5, i*100)
				}
				if m.Len() != prevLen {
					t.Errorf("len changed during overwrites: got %d, want %d", m.Len(), prevLen)
				}
				assertBTreeInvariants(t, m)
			},
		},
		{
			name: "nil_root_with_configured_comparator_initializes_on_set",
			check: func(t *testing.T) {
				m := TreeMap[int, int]{degree: 2, comparator: cmp.Compare[int]}
				m.Set(5, 50)
				if v, ok := m.Get(5); !ok || v != 50 || m.Len() != 1 {
					t.Errorf("Get(5) = (%d, %v), Len() = %d; want (50, true), 1", v, ok, m.Len())
				}
			},
		},
		{
			name: "delete_predecessor_successor_merge_and_absent_keys",
			check: func(t *testing.T) {
				m := New[int, int](WithDegree(2))
				m.Delete(42)

				for _, k := range []int{10, 20, 30, 40, 50, 35} {
					m.Set(k, k)
				}
				m.Delete(20)
				if m.Has(20) || m.Len() != 5 {
					t.Fatalf("expected 20 deleted and len 5, got len=%d", m.Len())
				}
				assertBTreeInvariants(t, m)

				m2 := New[int, *dummyPayload](WithDegree(2))
				const total = 150
				for i := 1; i <= total; i++ {
					m2.Set(i*2, &dummyPayload{id: i})
				}
				assertBTreeInvariants(t, m2)

				for i := 0; i <= total+1; i++ {
					m2.Delete(i*2 + 1)
				}
				if m2.Len() != total {
					t.Fatalf("deleting absent keys changed len: got %d, want %d", m2.Len(), total)
				}
				assertBTreeInvariants(t, m2)

				for m2.Len() > 0 {
					rootKey := m2.root.keys[len(m2.root.keys)/2]
					m2.Delete(rootKey)
					assertBTreeInvariants(t, m2)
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

func TestTreeMap_RandomizedStress(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewPCG(42, 1024))
	m := New[int, *dummyPayload](WithDegree(2))

	const n = 1000
	keys := make([]int, n)
	for i := range keys {
		keys[i] = i
	}
	rng.Shuffle(len(keys), func(i, j int) {
		keys[i], keys[j] = keys[j], keys[i]
	})

	for _, k := range keys {
		m.Set(k, &dummyPayload{id: k * 10})
	}
	if m.Len() != n {
		t.Fatalf("expected len %d, got %d", n, m.Len())
	}
	assertBTreeInvariants(t, m)

	rng.Shuffle(len(keys), func(i, j int) {
		keys[i], keys[j] = keys[j], keys[i]
	})

	for idx, k := range keys {
		m.Delete(k)
		if idx%50 == 0 || m.Len() == 0 {
			assertBTreeInvariants(t, m)
		}
	}
	if m.Len() != 0 {
		t.Fatalf("expected empty map after deleting all %d keys", n)
	}
}

func TestTreeMap_SortedAndNavigable(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T)
	}{
		{
			name: "empty_first_last_pop_return_false",
			check: func(t *testing.T) {
				m := New[int, int]()
				if _, _, ok := m.First(); ok {
					t.Errorf("First() ok = true on empty")
				}
				if _, _, ok := m.Last(); ok {
					t.Errorf("Last() ok = true on empty")
				}
				if _, _, ok := m.PopFirst(); ok {
					t.Errorf("PopFirst() ok = true on empty")
				}
				if _, _, ok := m.PopLast(); ok {
					t.Errorf("PopLast() ok = true on empty")
				}
			},
		},
		{
			name: "multi_level_first_last_pop_first_pop_last",
			check: func(t *testing.T) {
				m := New[int, int](WithDegree(2))
				for i := 1; i <= 25; i++ {
					m.Set(i*10, i*100)
				}
				if k, v, ok := m.First(); !ok || k != 10 || v != 100 {
					t.Errorf("First() = (%d, %d, %v), want (10, 100, true)", k, v, ok)
				}
				if k, v, ok := m.Last(); !ok || k != 250 || v != 2500 {
					t.Errorf("Last() = (%d, %d, %v), want (250, 2500, true)", k, v, ok)
				}
				if k, v, ok := m.PopFirst(); !ok || k != 10 || v != 100 || m.Has(10) {
					t.Errorf("PopFirst() = (%d, %d, %v)", k, v, ok)
				}
				if k, v, ok := m.PopLast(); !ok || k != 250 || v != 2500 || m.Has(250) {
					t.Errorf("PopLast() = (%d, %d, %v)", k, v, ok)
				}
			},
		},
		{
			name: "multi_level_lower_floor_ceiling_higher",
			check: func(t *testing.T) {
				empty := New[int, int]()
				if _, _, ok := empty.Lower(10); ok {
					t.Errorf("expected Lower false on empty")
				}
				if _, _, ok := empty.Floor(10); ok {
					t.Errorf("expected Floor false on empty")
				}
				if _, _, ok := empty.Ceiling(10); ok {
					t.Errorf("expected Ceiling false on empty")
				}
				if _, _, ok := empty.Higher(10); ok {
					t.Errorf("expected Higher false on empty")
				}

				m := New[int, int](WithDegree(2))
				for i := 1; i <= 30; i++ {
					m.Set(i*10, i*100)
				}

				if _, _, ok := m.Lower(10); ok {
					t.Errorf("Lower(10) should be false")
				}
				if _, _, ok := m.Floor(5); ok {
					t.Errorf("Floor(5) should be false")
				}
				if _, _, ok := m.Ceiling(305); ok {
					t.Errorf("Ceiling(305) should be false")
				}
				if _, _, ok := m.Higher(300); ok {
					t.Errorf("Higher(300) should be false")
				}

				for i := 1; i <= 30; i++ {
					key := i * 10
					if k, v, ok := m.Floor(key); !ok || k != key || v != i*100 {
						t.Fatalf("Floor(%d) = (%d, %d, %v)", key, k, v, ok)
					}
					if k, v, ok := m.Ceiling(key); !ok || k != key || v != i*100 {
						t.Fatalf("Ceiling(%d) = (%d, %d, %v)", key, k, v, ok)
					}
					if i > 1 {
						if k, _, ok := m.Lower(key); !ok || k != (i-1)*10 {
							t.Fatalf("Lower(%d) = (%d, %v)", key, k, ok)
						}
						if k, _, ok := m.Floor(key - 5); !ok || k != (i-1)*10 {
							t.Fatalf("Floor(%d) = (%d, %v)", key-5, k, ok)
						}
					}
					if i < 30 {
						if k, _, ok := m.Higher(key); !ok || k != (i+1)*10 {
							t.Fatalf("Higher(%d) = (%d, %v)", key, k, ok)
						}
						if k, _, ok := m.Ceiling(key + 5); !ok || k != (i+1)*10 {
							t.Fatalf("Ceiling(%d) = (%d, %v)", key+5, k, ok)
						}
					}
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

func TestTreeMap_IteratorsAndRangeQueries(t *testing.T) {
	t.Parallel()
	const n = 25
	wantKeys := make([]int, 0, n)
	for i := 1; i <= n; i++ {
		wantKeys = append(wantKeys, i*10)
	}
	wantRevKeys := slices.Clone(wantKeys)
	slices.Reverse(wantRevKeys)

	buildFixture := func() *TreeMap[int, string] {
		m := New[int, string](WithDegree(2))
		for _, k := range wantKeys {
			m.Set(k, fmt.Sprintf("v%d", k))
		}
		return m
	}

	collectSeq2Keys := func(seq iter.Seq2[int, string]) []int {
		var out []int
		for k := range seq {
			out = append(out, k)
		}
		return out
	}

	cases := []struct {
		name  string
		check func(*testing.T, *TreeMap[int, string])
	}{
		{
			name: "forward_and_backward_full_and_every_early_exit_position",
			check: func(t *testing.T, m *TreeMap[int, string]) {
				if got := slices.Collect(m.Keys()); !slices.Equal(got, wantKeys) {
					t.Fatalf("Keys() = %v, want %v", got, wantKeys)
				}
				if got := slices.Collect(m.BackwardKeys()); !slices.Equal(got, wantRevKeys) {
					t.Fatalf("BackwardKeys() = %v, want %v", got, wantRevKeys)
				}
				if len(slices.Collect(m.Values())) != n || len(slices.Collect(m.BackwardValues())) != n {
					t.Fatalf("unexpected Values/BackwardValues length")
				}

				for stop := 1; stop <= n; stop++ {
					var fGot []int
					for k := range m.All() {
						fGot = append(fGot, k)
						if len(fGot) == stop {
							break
						}
					}
					if !slices.Equal(fGot, wantKeys[:stop]) {
						t.Fatalf("All() stop=%d: got %v, want %v", stop, fGot, wantKeys[:stop])
					}

					var bGot []int
					for k := range m.Backward() {
						bGot = append(bGot, k)
						if len(bGot) == stop {
							break
						}
					}
					if !slices.Equal(bGot, wantRevKeys[:stop]) {
						t.Fatalf("Backward() stop=%d: got %v, want %v", stop, bGot, wantRevKeys[:stop])
					}
				}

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
			},
		},
		{
			name: "from_to_between_exhaustive_bounds_and_early_breaks",
			check: func(t *testing.T, m *TreeMap[int, string]) {
				empty := New[int, string](WithDegree(2))
				if collectSeq2Keys(empty.From(10)) != nil {
					t.Errorf("expected empty From on empty map")
				}

				if collectSeq2Keys(m.Between(100, 100)) != nil {
					t.Errorf("expected empty Between(100, 100)")
				}
				if collectSeq2Keys(m.Between(200, 50)) != nil {
					t.Errorf("expected empty Between(200, 50)")
				}

				probes := []int{0, 5, 10, 15, 40, 45, 80, 120, 125, 160, 200, 250, 260}
				for _, lo := range probes {
					var expFrom []int
					var expTo []int
					for _, k := range wantKeys {
						if k >= lo {
							expFrom = append(expFrom, k)
						}
						if k < lo {
							expTo = append(expTo, k)
						}
					}
					if got := collectSeq2Keys(m.From(lo)); !slices.Equal(got, expFrom) {
						t.Fatalf("From(%d) = %v, want %v", lo, got, expFrom)
					}
					if got := collectSeq2Keys(m.To(lo)); !slices.Equal(got, expTo) {
						t.Fatalf("To(%d) = %v, want %v", lo, got, expTo)
					}

					for _, hi := range probes {
						var expBetween []int
						for _, k := range wantKeys {
							if k >= lo && k < hi {
								expBetween = append(expBetween, k)
							}
						}
						got := collectSeq2Keys(m.Between(lo, hi))
						if !slices.Equal(got, expBetween) {
							t.Fatalf("Between(%d, %d) = %v, want %v", lo, hi, got, expBetween)
						}
					}
				}

				expectedSub := wantKeys[2:22]
				for stop := 1; stop <= len(expectedSub); stop++ {
					var got []int
					for k := range m.Between(30, 225) {
						got = append(got, k)
						if len(got) == stop {
							break
						}
					}
					if !slices.Equal(got, expectedSub[:stop]) {
						t.Fatalf("Between early break stop=%d: got %v, want %v", stop, got, expectedSub[:stop])
					}
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.check(t, buildFixture())
		})
	}
}

func TestTreeMap_String(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		entries [][2]int
		want    string
	}{
		{
			name:    "empty",
			entries: nil,
			want:    "map[]",
		},
		{
			name:    "single",
			entries: [][2]int{{1, 10}},
			want:    "map[1:10]",
		},
		{
			name:    "multiple_sorted_order",
			entries: [][2]int{{3, 30}, {1, 10}, {2, 20}},
			want:    "map[1:10 2:20 3:30]",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := New[int, int]()
			for _, entry := range tc.entries {
				m.Set(entry[0], entry[1])
			}
			if got := m.String(); got != tc.want {
				t.Errorf("String() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTreeMap_SetAll(t *testing.T) {
	t.Parallel()
	src := New[int, string]()
	src.Set(2, "b")
	src.Set(1, "a")
	src.Set(3, "c")

	dst := New[int, string]()
	dst.Set(2, "old")
	dst.SetAll(src.All())
	dst.SetAll(dst.From(2))
	if got := dst.String(); got != "map[1:a 2:b 3:c]" {
		t.Fatalf("String() after SetAll = %q, want %q", got, "map[1:a 2:b 3:c]")
	}
}
