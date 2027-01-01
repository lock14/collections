package trie

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestSliceMap_BasicAndRemove(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T, *SliceMap[byte, int])
	}{
		{
			name: "empty_state_and_missing_lookups",
			check: func(t *testing.T, m *SliceMap[byte, int]) {
				if m.Len() != 0 {
					t.Errorf("expected empty map, got size %d", m.Len())
				}
				if v, ok := m.Get([]byte("a")); ok || v != 0 {
					t.Errorf("Get('a') = (%d, %v)", v, ok)
				}
				if m.Has([]byte("a")) {
					t.Errorf("ContainsKey('a') should be false")
				}
				m.Delete(nil)
				m.Delete([]byte("missing"))
				if m.Len() != 0 {
					t.Errorf("expected map to remain empty")
				}
			},
		},
		{
			name: "put_overwrite_empty_key_and_remove_pruning",
			check: func(t *testing.T, m *SliceMap[byte, int]) {
				m.Set([]byte{}, 99)
				m.Set([]byte("a"), 1)
				m.Set([]byte("ab"), 2)
				m.Set([]byte("abc"), 3)
				m.Set([]byte("ab"), 20)

				if m.Len() != 4 {
					t.Fatalf("expected size 4, got %d", m.Len())
				}
				if v, ok := m.Get(nil); !ok || v != 99 {
					t.Errorf("Get(nil) = (%d, %v)", v, ok)
				}
				if v, ok := m.Get([]byte("ab")); !ok || v != 20 {
					t.Errorf("Get('ab') = (%d, %v)", v, ok)
				}

				m.Delete([]byte("abcd"))
				m.Delete([]byte("ax"))
				if m.Len() != 4 {
					t.Errorf("expected size 4, got %d", m.Len())
				}

				m.Delete([]byte("ab"))
				m.Delete([]byte("ab"))
				if m.Has([]byte("ab")) || !m.Has([]byte("abc")) || m.Len() != 3 {
					t.Errorf("unexpected state after removing 'ab'")
				}

				m.Delete([]byte("abc"))
				if m.Has([]byte("abc")) || !m.Has([]byte("a")) || m.HasPrefix([]byte("ab")) {
					t.Errorf("expected 'ab' branch pruned after removing 'abc'")
				}

				m.Delete([]byte{})
				if m.Has([]byte{}) || m.Len() != 1 {
					t.Errorf("expected size 1 after removing empty slice, got %d", m.Len())
				}

				m.Clear()
				if m.Len() != 0 {
					t.Errorf("expected empty after Clear")
				}
			},
		},
		{
			name: "string_representation",
			check: func(t *testing.T, m *SliceMap[byte, int]) {
				sm := m
				if got := sm.String(); got != "map[]" {
					t.Errorf("expected map[], got %s", got)
				}
				m.Set([]byte{1}, 10)
				if got := sm.String(); got != "map[[1]:10]" {
					t.Errorf("expected map[[1]:10], got %s", got)
				}
				m.Set([]byte{2}, 20)
				got := sm.String()
				if got != "map[[1]:10 [2]:20]" && got != "map[[2]:20 [1]:10]" {
					t.Errorf("unexpected multi-entry String(): %s", got)
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.check(t, NewSliceMap[byte, int]())
		})
	}
}

func TestSliceMap_PrefixOperationsIteratorsAndAliasing(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T, *SliceMap[byte, int])
	}{
		{
			name: "has_prefix_longest_shortest_and_prefixes_of",
			check: func(t *testing.T, m *SliceMap[byte, int]) {
				if m.HasPrefix(nil) || m.HasPrefix([]byte("a")) {
					t.Errorf("expected HasPrefix false on empty map")
				}
				if _, _, ok := m.LongestPrefixOf([]byte("abc")); ok {
					t.Errorf("expected LongestPrefixOf false on empty map")
				}
				if _, _, ok := m.ShortestPrefixOf([]byte("abc")); ok {
					t.Errorf("expected ShortestPrefixOf false on empty map")
				}

				m.Set([]byte("app"), 1)
				m.Set([]byte("apple"), 2)
				m.Set([]byte("ape"), 3)
				m.Set([]byte("bat"), 4)

				if !m.HasPrefix(nil) || !m.HasPrefix([]byte("ap")) || m.HasPrefix([]byte("applex")) || m.HasPrefix([]byte("z")) {
					t.Errorf("HasPrefix checks failed")
				}

				lk, lv, ok := m.LongestPrefixOf([]byte("apple pie"))
				if !ok || string(lk) != "apple" || lv != 2 {
					t.Errorf("LongestPrefixOf = (%q, %d, %v)", lk, lv, ok)
				}
				// Mutating returned slice must not corrupt trie.
				lk[0] = 'X'
				if !m.Has([]byte("apple")) {
					t.Errorf("LongestPrefixOf returned aliased slice")
				}

				sk, sv, ok := m.ShortestPrefixOf([]byte("apple pie"))
				if !ok || string(sk) != "app" || sv != 1 {
					t.Errorf("ShortestPrefixOf = (%q, %d, %v)", sk, sv, ok)
				}
				sk[0] = 'X'
				if !m.Has([]byte("app")) {
					t.Errorf("ShortestPrefixOf returned aliased slice")
				}

				if _, _, ok := m.ShortestPrefixOf([]byte("ap")); ok {
					t.Errorf("expected false on non-valued prefix")
				}
				m2 := NewSliceMap[byte, int]()
				m2.Set([]byte("x"), 1)
				if _, _, ok := m2.ShortestPrefixOf([]byte("y")); ok {
					t.Errorf("expected false")
				}

				m.Set([]byte{}, 0)
				if rk, rv, rok := m.ShortestPrefixOf([]byte("anything")); !rok || len(rk) != 0 || rv != 0 {
					t.Errorf("ShortestPrefixOf root = (%v, %d, %v)", rk, rv, rok)
				}
				if rk, rv, rok := m.LongestPrefixOf([]byte("unrelated")); !rok || len(rk) != 0 || rv != 0 {
					t.Errorf("LongestPrefixOf root = (%v, %d, %v)", rk, rv, rok)
				}
			},
		},
		{
			name: "remove_prefix_all_branches",
			check: func(t *testing.T, m *SliceMap[byte, int]) {
				m.DeletePrefix([]byte("x"))
				m.DeletePrefix([]byte("xyz"))

				m.Set([]byte("a"), 1)
				m.DeletePrefix([]byte("ab"))
				m.DeletePrefix([]byte("abc"))
				if m.Len() != 1 {
					t.Errorf("expected size 1, got %d", m.Len())
				}

				m.Set([]byte("ac"), 2)
				m.DeletePrefix([]byte("ab"))
				m.DeletePrefix([]byte("bx"))
				if m.Len() != 2 {
					t.Errorf("expected size 2, got %d", m.Len())
				}

				m.Set([]byte("p/q/r1"), 10)
				m.Set([]byte("p/q/r2"), 20)
				m.DeletePrefix([]byte("p/q"))
				if m.HasPrefix([]byte("p")) || m.Len() != 2 {
					t.Errorf("expected 'p' branch pruned")
				}

				m.DeletePrefix(nil)
				if m.Len() != 0 {
					t.Errorf("expected empty after RemovePrefix(nil)")
				}
			},
		},
		{
			name: "iterators_early_exits_and_caller_slice_mutation_safety",
			check: func(t *testing.T, m *SliceMap[byte, int]) {
				if slices.Collect(m.Keys()) != nil || slices.Collect(m.Values()) != nil {
					t.Errorf("expected empty iterators on empty map")
				}
				if slices.Collect(m.KeysWithPrefix([]byte("a"))) != nil || slices.Collect(m.ValuesWithPrefix([]byte("a"))) != nil {
					t.Errorf("expected empty prefix iterators on empty map")
				}

				keyBuf := []byte("app")
				m.Set(keyBuf, 1)
				keyBuf[0] = 'Z' // Mutate caller slice after Put.
				if !m.Has([]byte("app")) {
					t.Fatalf("Put aliased caller slice")
				}
				m.Set([]byte{}, 0)
				m.Set([]byte("apple"), 2)
				m.Set([]byte("bat"), 3)

				// Mutate prefix slice before and during prefix iteration.
				prefix := []byte("app")
				entriesSeq := m.EntriesWithPrefix(prefix)
				valsSeq := m.ValuesWithPrefix(prefix)
				prefix[0] = 'X'

				var gotEntries []string
				for k := range entriesSeq {
					gotEntries = append(gotEntries, string(k))
					k[0] = 'Y' // Mutate yielded key slice during iteration.
				}
				slices.Sort(gotEntries)
				if !slices.Equal(gotEntries, []string{"app", "apple"}) {
					t.Errorf("EntriesWithPrefix after caller mutation = %v", gotEntries)
				}
				gotVals := slices.Collect(valsSeq)
				slices.Sort(gotVals)
				if !slices.Equal(gotVals, []int{1, 2}) {
					t.Errorf("ValuesWithPrefix after caller mutation = %v", gotVals)
				}

				// Mutate query slice before and during PrefixesOf.
				query := []byte("apple pie")
				prefSeq := m.PrefixesOf(query)
				query[0] = 'Q'
				var gotPref []string
				for k := range prefSeq {
					gotPref = append(gotPref, string(k))
					if len(k) > 0 {
						k[0] = 'W'
					}
				}
				if !slices.Equal(gotPref, []string{"", "app", "apple"}) {
					t.Errorf("PrefixesOf after caller mutation = %v", gotPref)
				}

				// Exercise early exits at stop=1 and stop=2.
				for _, stop := range []int{1, 2} {
					c := 0
					for range m.All() {
						c++
						if c == stop {
							break
						}
					}
					if c != stop {
						t.Errorf("All stop=%d got %d", stop, c)
					}

					c = 0
					for range m.Values() {
						c++
						if c == stop {
							break
						}
					}
					if c != stop {
						t.Errorf("Values stop=%d got %d", stop, c)
					}

					c = 0
					for range m.PrefixesOf([]byte("apple_xyz")) {
						c++
						if c == stop {
							break
						}
					}
					if c != stop {
						t.Errorf("PrefixesOf stop=%d got %d", stop, c)
					}
				}

				// Exhaust PrefixesOf past leaf to cover the nil-children
				// break.
				var allPref []string
				for k := range m.PrefixesOf([]byte("apple_xyz")) {
					allPref = append(allPref, string(k))
				}
				if len(allPref) != 3 {
					t.Errorf("expected 3 prefixes, got %v", allPref)
				}
				for range m.PrefixesOf([]byte("zzz")) {
				}

				c := 0
				for range m.Keys() {
					c++
					break
				}
				if c != 1 {
					t.Errorf("Keys early exit failed")
				}
				c = 0
				for range m.KeysWithPrefix([]byte("app")) {
					c++
					break
				}
				if c != 1 {
					t.Errorf("KeysWithPrefix early exit failed")
				}
				c = 0
				for range m.ValuesWithPrefix([]byte("app")) {
					c++
					break
				}
				if c != 1 {
					t.Errorf("ValuesWithPrefix early exit failed")
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.check(t, NewSliceMap[byte, int]())
		})
	}
}

func TestSliceSet_Operations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T, *SliceSet[byte])
	}{
		{
			name: "add_delete_has_and_clear",
			check: func(t *testing.T, s *SliceSet[byte]) {
				if s.Len() != 0 {
					t.Errorf("expected empty set")
				}
				s.Add([]byte("hello"))
				s.Add([]byte("world"))
				if s.Len() != 2 || !s.Has([]byte("hello")) || s.Has([]byte("missing")) {
					t.Errorf("unexpected set state")
				}
				s.Delete([]byte("world"))
				if s.Has([]byte("world")) || s.Len() != 1 {
					t.Errorf("Delete failed")
				}
				s.Delete([]byte("hello"))
				if s.Len() != 0 {
					t.Errorf("expected empty set after Delete")
				}
				s.Delete(nil)
			},
		},
		{
			name: "bulk_operations_and_self_aliasing",
			check: func(t *testing.T, s *SliceSet[byte]) {
				other := NewSliceSet[byte]()
				other.Add([]byte("a"))
				s.DeleteAll(other.All())
				s.Intersect(other)
				s.Union(nil)
				s.Difference(nil)
				if !s.Equal(nil) {
					t.Errorf("expected empty Equal(nil)")
				}
				if s.Len() != 0 {
					t.Errorf("expected empty set")
				}

				s.AddAll(slices.Values([][]byte{[]byte("a"), []byte("b"), []byte("c")}))
				if !s.HasAll(s.All()) || !s.HasAll(other.All()) {
					t.Errorf("HasAll failed")
				}
				other.Add([]byte("z"))
				if s.HasAll(other.All()) {
					t.Errorf("HasAll non-subset should be false")
				}

				s.Intersect(s)
				if s.Len() != 3 {
					t.Errorf("Intersect(self) changed size to %d", s.Len())
				}

				keep := NewSliceSet[byte]()
				keep.AddAll(slices.Values([][]byte{[]byte("b"), []byte("c"), []byte("x")}))
				s.Intersect(keep)
				if s.Len() != 2 || !s.Has([]byte("b")) || !s.Has([]byte("c")) {
					t.Errorf("Intersect failed")
				}

				s.Union(keep)
				if !s.Equal(keep) {
					t.Errorf("Union/Equal failed")
				}
				s.Difference(keep)
				if s.Len() != 0 {
					t.Errorf("Difference failed")
				}

				s.AddAll(slices.Values([][]byte{[]byte("a"), []byte("b"), []byte("c")}))
				s.DeleteFunc(func(v []byte) bool { return string(v) == "b" })
				if s.Len() != 2 || s.Has([]byte("b")) {
					t.Errorf("DeleteFunc failed")
				}
				s.RetainFunc(func(v []byte) bool { return string(v) == "c" })
				if s.Len() != 1 || !s.Has([]byte("c")) {
					t.Errorf("RetainFunc failed")
				}

				s.DeleteAll(s.All())
				if s.Len() != 0 {
					t.Errorf("DeleteAll(self) should empty set")
				}
			},
		},
		{
			name: "prefix_operations_iterators_and_string",
			check: func(t *testing.T, s *SliceSet[byte]) {
				ss := s
				if got := ss.String(); got != "[]" {
					t.Errorf("expected [], got %s", got)
				}
				s.Add([]byte{120})
				if got := ss.String(); got != "[[120]]" {
					t.Errorf("expected [[120]], got %s", got)
				}
				s.Add([]byte{121})
				gotStr := ss.String()
				if !strings.HasPrefix(gotStr, "[") || !strings.Contains(gotStr, "[120]") || !strings.Contains(gotStr, "[121]") {
					t.Errorf("unexpected multi-element String(): %s", gotStr)
				}
				s.Clear()

				s.AddAll(slices.Values([][]byte{[]byte("app"), []byte("apple"), []byte("bat")}))
				if !s.HasPrefix([]byte("ap")) || s.HasPrefix([]byte("z")) {
					t.Errorf("HasPrefix failed")
				}
				if lk, ok := s.LongestPrefixOf([]byte("apple pie")); !ok || string(lk) != "apple" {
					t.Errorf("LongestPrefixOf = (%q, %v)", lk, ok)
				}
				if sk, ok := s.ShortestPrefixOf([]byte("apple pie")); !ok || string(sk) != "app" {
					t.Errorf("ShortestPrefixOf = (%q, %v)", sk, ok)
				}
				if len(slices.Collect(s.ElementsWithPrefix([]byte("ap")))) != 2 {
					t.Errorf("ElementsWithPrefix failed")
				}
				if len(slices.Collect(s.PrefixesOf([]byte("apple pie")))) != 2 {
					t.Errorf("PrefixesOf failed")
				}

				c1 := 0
				for range s.All() {
					c1++
					break
				}
				c2 := 0
				for range s.PrefixesOf([]byte("apple pie")) {
					c2++
					break
				}
				if c1 != 1 || c2 != 1 {
					t.Errorf("early break failed: %d, %d", c1, c2)
				}

				s.DeletePrefix([]byte("ap"))
				if s.Len() != 1 || !s.Has([]byte("bat")) {
					t.Errorf("RemovePrefix failed")
				}

				m1 := NewSliceMap[byte, int]()
				m1.Set([]byte("a"), 1)
				m1.Set([]byte("ab"), 2)
				m2 := NewSliceMap[byte, int]()
				m2.SetAll(m1.All())
				m2.SetAll(m2.EntriesWithPrefix([]byte("a")))
				m2.SetAll(m2.PrefixesOf([]byte("ab")))
				if m2.Len() != 2 || m2.String() == "map[]" {
					t.Errorf("unexpected m2 after PutAll: size=%d str=%q", m2.Len(), m2.String())
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.check(t, NewSliceSet[byte]())
		})
	}
}

func TestSliceTrie_InterfaceCompliance(t *testing.T) {
	t.Parallel()
	m := NewSliceMap[byte, int]()
	m.Set([]byte("app"), 1)
	m.Set([]byte("bat"), 3)

	if m.Len() != 2 || !m.Has([]byte("app")) || !m.Has([]byte("bat")) {
		t.Fatalf("unexpected map state: %s", m.String())
	}

	s := NewSliceSet[byte]()
	s.Add([]byte("go"))
	if s.Len() != 1 || !s.Has([]byte("go")) {
		t.Fatalf("unexpected set state: %s", s.String())
	}
}

func TestSliceTrie_ZeroValue(t *testing.T) {
	t.Parallel()
	var m SliceMap[byte, int]
	if m.Len() != 0 {
		t.Fatalf("Len() = %d, want 0", m.Len())
	}
	if v, ok := m.Get([]byte("a")); ok || v != 0 {
		t.Fatalf("Get(a) = (%d, %v), want (0, false)", v, ok)
	}
	if m.Has([]byte("a")) || m.HasPrefix([]byte("a")) {
		t.Fatalf("expected Has and HasPrefix false on zero-value SliceMap")
	}
	m.Delete([]byte("a"))
	m.DeletePrefix([]byte("a"))
	if _, _, ok := m.LongestPrefixOf([]byte("abc")); ok {
		t.Fatalf("expected LongestPrefixOf false")
	}
	if _, _, ok := m.ShortestPrefixOf([]byte("abc")); ok {
		t.Fatalf("expected ShortestPrefixOf false")
	}
	for range m.All() {
		t.Fatalf("expected empty All")
	}
	for range m.Keys() {
		t.Fatalf("expected empty Keys")
	}
	for range m.Values() {
		t.Fatalf("expected empty Values")
	}
	for range m.KeysWithPrefix([]byte("a")) {
		t.Fatalf("expected empty KeysWithPrefix")
	}
	for range m.ValuesWithPrefix([]byte("a")) {
		t.Fatalf("expected empty ValuesWithPrefix")
	}
	for range m.EntriesWithPrefix([]byte("a")) {
		t.Fatalf("expected empty EntriesWithPrefix")
	}
	for range m.PrefixesOf([]byte("abc")) {
		t.Fatalf("expected empty PrefixesOf")
	}
	if got := m.String(); got != "map[]" {
		t.Fatalf("String() = %q, want map[]", got)
	}
	m.Clear()
	var m2 SliceMap[byte, int]
	m2.Set([]byte("ab"), 1)
	prefixesAfterReset := m2.PrefixesOf([]byte("abc"))
	m2 = SliceMap[byte, int]{}
	for range prefixesAfterReset {
		t.Fatalf("expected empty PrefixesOf after reset")
	}

	// Prefix iterators created on an empty SliceMap evaluate lazily at range
	// time rather than snapshotting emptiness at construction time.
	var lazy SliceMap[byte, int]
	entriesIt := lazy.EntriesWithPrefix([]byte("ap"))
	keysIt := lazy.KeysWithPrefix([]byte("ap"))
	valsIt := lazy.ValuesWithPrefix([]byte("ap"))
	prefIt := lazy.PrefixesOf([]byte("apple"))
	lazy.Set([]byte("app"), 7)
	if len(slices.Collect(keysIt)) != 1 || len(slices.Collect(valsIt)) != 1 {
		t.Fatalf("expected lazy prefix iterators to observe post-create Set")
	}
	entriesCount, prefCount := 0, 0
	for range entriesIt {
		entriesCount++
	}
	for range prefIt {
		prefCount++
	}
	if entriesCount != 1 || prefCount != 1 {
		t.Fatalf("lazy entries=%d prefixes=%d, want 1, 1", entriesCount, prefCount)
	}
	m.Set([]byte("a"), 1)
	if v, ok := m.Get([]byte("a")); !ok || v != 1 {
		t.Fatalf("Get(a) after Set = (%d, %v), want (1, true)", v, ok)
	}

	var s SliceSet[byte]
	if s.Len() != 0 || s.Has([]byte("a")) || s.HasPrefix([]byte("a")) {
		t.Fatalf("expected empty zero-value SliceSet")
	}
	s.Delete([]byte("a"))
	s.DeletePrefix([]byte("a"))
	if _, ok := s.LongestPrefixOf([]byte("abc")); ok {
		t.Fatalf("expected LongestPrefixOf false")
	}
	if _, ok := s.ShortestPrefixOf([]byte("abc")); ok {
		t.Fatalf("expected ShortestPrefixOf false")
	}
	for range s.ElementsWithPrefix([]byte("a")) {
		t.Fatalf("expected empty ElementsWithPrefix")
	}
	for range s.PrefixesOf([]byte("abc")) {
		t.Fatalf("expected empty PrefixesOf")
	}
	if got := s.String(); got != "[]" {
		t.Fatalf("String() = %q, want []", got)
	}
	s.Add([]byte("a"))
	if !s.Has([]byte("a")) || s.Len() != 1 {
		t.Fatalf("expected SliceSet to contain 'a' after Add")
	}
}

func TestSliceTrie_DeepKeyAndPanicSafety(t *testing.T) {
	t.Parallel()
	deepKey := make([]byte, 100_000)
	m := NewSliceMap[byte, int]()
	m.Set(deepKey, 42)
	if v, ok := m.Get(deepKey); !ok || v != 42 {
		t.Fatalf("Get(deepKey) = (%d, %v), want (42, true)", v, ok)
	}
	count := 0
	for range m.Values() {
		count++
	}
	if count != 1 {
		t.Fatalf("Values() count = %d, want 1", count)
	}
	count = 0
	for k := range m.Keys() {
		if len(k) != len(deepKey) {
			t.Fatalf("Keys() len = %d, want %d", len(k), len(deepKey))
		}
		count++
	}
	if count != 1 {
		t.Fatalf("Keys() count = %d, want 1", count)
	}
	m.Delete(deepKey)
	if m.Len() != 0 {
		t.Fatalf("expected empty map after Remove(deepKey), got size %d", m.Len())
	}
	m.Set(deepKey, 99)
	m.DeletePrefix(deepKey[:50_000])
	if m.Len() != 0 {
		t.Fatalf("expected empty map after RemovePrefix(deepKey[:50k]), got size %d", m.Len())
	}

	// Cover RemovePrefix keeping a valued ancestor and inBulk checks in
	// Values/ValuesWithPrefix.
	m.Set(deepKey, 99)
	m.Set(deepKey[:100], 100)
	m.DeletePrefix(deepKey[:200])
	if !m.Has(deepKey[:100]) {
		t.Fatal("expected valued ancestor retained after RemovePrefix")
	}
	m.SetAll(func(yield func([]byte, int) bool) {
		for range m.Values() {
			break
		}
		for range m.ValuesWithPrefix(deepKey[:80]) {
			break
		}
		_ = yield([]byte("x"), 1)
	})
	if m.inBulk || m.selfIter {
		t.Fatalf("flags leaked after SliceMap PutAll: inBulk=%v selfIter=%v", m.inBulk, m.selfIter)
	}
	if v, ok := m.Get([]byte("x")); !ok || v != 1 {
		t.Fatalf("Get(x) after self-iter SetAll = (%d, %v), want (1, true)", v, ok)
	}

	// Exercise SliceMap radix promotion to edgeMap (>8 children), iteration,
	// Remove, RemovePrefix, and re-compression on both edges and edgeMap.
	em := NewSliceMap[int, int]()
	for i := 0; i < 12; i++ {
		em.Set([]int{1, 2, i, 9}, i)
	}
	em.Set([]int{99}, 99)
	if em.Len() != 13 {
		t.Fatalf("expected size 13, got %d", em.Len())
	}
	// Iterate over edgeMap node in All() before shrinking.
	seenEM := 0
	for range em.All() {
		seenEM++
	}
	if seenEM != 13 {
		t.Fatalf("expected 13 entries from All(), got %d", seenEM)
	}
	// Remove a single leaf under edgeMap (exercises deleteChild on edgeMap).
	em.Delete([]int{1, 2, 0, 9})
	// RemovePrefix under edgeMap and mid-edge mismatch.
	em.DeletePrefix([]int{1, 2, 1, 8})
	em.DeletePrefix([]int{1, 2, 1})
	// Remove remaining until compression triggers on edgeMap node.
	for i := 2; i < 11; i++ {
		em.Delete([]int{1, 2, i, 9})
	}
	// Only [1, 2, 11, 9] remains under the former edgeMap node -> compressed.
	if em.Len() != 2 || !em.Has([]int{1, 2, 11, 9}) {
		t.Fatalf("expected compressed edgeMap branch, size=%d", em.Len())
	}
	// Exercise countSliceValues on an edgeMap node via RemovePrefix.
	emCount := NewSliceMap[int, int]()
	for i := 0; i < 10; i++ {
		emCount.Set([]int{7, 8, i}, i)
	}
	emCount.DeletePrefix([]int{7, 8})
	if emCount.Len() != 0 {
		t.Fatalf("expected empty after RemovePrefix on edgeMap, size=%d", emCount.Len())
	}
	// RemovePrefix compression on a non-root node with inline edges.
	sm2 := NewSliceMap[int, int]()
	sm2.Set([]int{1, 2, 3, 4}, 1)
	sm2.Set([]int{1, 2, 5, 6}, 2)
	sm2.Set([]int{9}, 3)
	sm2.DeletePrefix([]int{1, 2, 3, 9}) // mid-edge mismatch
	sm2.DeletePrefix([]int{1, 2, 3})
	if sm2.Len() != 2 || !sm2.Has([]int{1, 2, 5, 6}) {
		t.Fatalf("expected inline edge compression, size=%d", sm2.Len())
	}

	// Verify soleChild/RemovePrefix when edgeMap has exactly 1 child left.
	sm3 := NewSliceMap[int, int]()
	sm3.Set([]int{1, 2}, 0)
	for i := 0; i < 10; i++ {
		sm3.Set([]int{1, 2, i}, i)
	}
	for i := 0; i < 9; i++ {
		sm3.Delete([]int{1, 2, i})
	}
	// Node [1, 2] has edgeMap with 1 child (9) and hasValue=true.
	sm3.Delete([]int{1, 2})
	if sm3.Len() != 1 || !sm3.Has([]int{1, 2, 9}) {
		t.Fatalf("expected edgeMap soleChild compression, size=%d", sm3.Len())
	}

	// Exercise SliceMap Values() across recursive edgeMap/edges and deep
	// iterative fallback (depth >= sliceRecurseLimit).
	deep := NewSliceMap[int, int]()
	chain := make([]int, 70)
	for i := range chain {
		chain[i] = i
		deep.Set(chain[:i+1], i)
	}
	branchBase := slices.Clone(chain[:68])
	for i := 0; i < 10; i++ {
		deep.Set(append(slices.Clone(branchBase), 100+i), 100+i)
	}
	gotDeep := 0
	for range deep.Values() {
		gotDeep++
	}
	if gotDeep != 80 {
		t.Fatalf("deep Values() count = %d, want 80", gotDeep)
	}
	gotBreak := 0
	for range deep.Values() {
		gotBreak++
		if gotBreak == 66 {
			break
		}
	}
	if gotBreak != 66 {
		t.Fatalf("deep Values() early break = %d, want 66", gotBreak)
	}
	gotEMBreak := 0
	for range em.Values() {
		gotEMBreak++
		break
	}
	if gotEMBreak != 1 {
		t.Fatalf("em Values() early break = %d, want 1", gotEMBreak)
	}
	emDeep := NewSliceMap[int, int]()
	for i := 0; i < 10; i++ {
		emDeep.Set([]int{i}, i)
	}
	gotEMRootAll := 0
	for range emDeep.Values() {
		gotEMRootAll++
	}
	if gotEMRootAll != 10 {
		t.Fatalf("emDeep Values() count = %d, want 10", gotEMRootAll)
	}
	gotEMRootBreak := 0
	for range emDeep.Values() {
		gotEMRootBreak++
		break
	}
	if gotEMRootBreak != 1 {
		t.Fatalf("emDeep Values() early break = %d, want 1", gotEMRootBreak)
	}

	// Transformed self-AddAll and panic recovery on SliceSet.
	s := NewSliceSet[byte]()
	s.AddAll(slices.Values([][]byte{{'a'}, {'b'}}))
	s.AddAll(func(yield func([]byte) bool) {
		for k := range s.All() {
			if !yield(append(slices.Clone(k), '!')) {
				return
			}
		}
	})
	if s.Len() != 4 || !s.Has([]byte("a!")) || !s.Has([]byte("b!")) {
		t.Fatalf("transformed self-AddAll failed: %s", s.String())
	}
	var gotPanic any
	func() {
		defer func() { gotPanic = recover() }()
		for range s.All() {
			panic("boom")
		}
	}()
	if gotPanic != "boom" {
		t.Fatalf("All panic = %v, want boom", gotPanic)
	}
	if s.m.inBulk || s.m.selfIter {
		t.Fatalf("flags leaked after range panic: inBulk=%v selfIter=%v", s.m.inBulk, s.m.selfIter)
	}
	gotPanic = nil
	func() {
		defer func() { gotPanic = recover() }()
		s.AddAll(func(yield func([]byte) bool) {
			for k := range s.All() {
				if !s.m.inBulk || !s.m.selfIter {
					t.Errorf("expected inBulk && selfIter during self-iter AddAll")
				}
				if !yield(k) {
					return
				}
				panic("boom")
			}
		})
	}()
	if gotPanic != "boom" {
		t.Fatalf("AddAll panic = %v, want boom", gotPanic)
	}
	if s.m.inBulk || s.m.selfIter {
		t.Fatalf("flags leaked after AddAll panic: inBulk=%v selfIter=%v", s.m.inBulk, s.m.selfIter)
	}
}

func TestSliceMap_EdgeMapDemotionAndLazyClear(t *testing.T) {
	t.Parallel()
	m := NewSliceMap[int, int]()
	if m.root != nil {
		t.Fatal("expected lazy nil root on new SliceMap")
	}
	for i := range 10 {
		m.Set([]int{i}, i)
	}
	if m.root.edgeMap == nil || len(m.root.edgeMap) != 10 {
		t.Fatalf("expected promotion to edgeMap with 10 entries, got %v", m.root.edgeMap)
	}
	for i := 5; i < 10; i++ {
		m.Delete([]int{i})
	}
	if m.root.edgeMap == nil {
		t.Fatal("expected edgeMap to remain while child count > sliceSmallLimit/2")
	}
	m.Delete([]int{4})
	if m.root.edgeMap != nil || len(m.root.edges) != 4 {
		t.Fatalf("expected demotion to edges slice of len 4, got edgeMap=%v edges=%d", m.root.edgeMap, len(m.root.edges))
	}
	for i := range 4 {
		if v, ok := m.Get([]int{i}); !ok || v != i {
			t.Fatalf("Get([%d]) = (%d, %v), want (%d, true)", i, v, ok, i)
		}
	}

	// Re-promote and delete all via edgeMap path directly to exercise len==0 cleanup.
	for i := 4; i < 10; i++ {
		m.Set([]int{i}, i)
	}
	for i := range 10 {
		m.DeletePrefix([]int{i})
	}
	if m.root.edgeMap != nil || len(m.root.edges) != 0 {
		t.Fatalf("expected empty node after deleting all children")
	}

	m.Set([]int{1, 2}, 99)
	m.Clear()
	if m.root != nil || m.Len() != 0 {
		t.Fatalf("expected nil root and Len 0 after Clear, got root=%v len=%d", m.root, m.Len())
	}
}

func TestSlice_NaNPanics(t *testing.T) {
	t.Parallel()
	t.Run("SliceMap_Set_NaN", func(t *testing.T) {
		t.Parallel()
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected panic on NaN slice key element")
			}
		}()
		NewSliceMap[float64, int]().Set([]float64{1, math.NaN()}, 42)
	})
	t.Run("SliceSet_Add_NaN", func(t *testing.T) {
		t.Parallel()
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected panic on NaN slice element")
			}
		}()
		NewSliceSet[float64]().Add([]float64{math.NaN()})
	})
}

func TestSliceSet_Difference_EqualLenNoDropBuf(t *testing.T) {
	// Not parallel: testing.AllocsPerRun is incompatible with t.Parallel.
	s := NewSliceSet[int]()
	key := []int{1, 2}
	other := NewSliceSet[int]()
	other.Add(key)
	eqAllocs := testing.AllocsPerRun(20, func() {
		s.Add(key)
		s.Difference(other)
	})
	other.Add([]int{3, 4})
	ltAllocs := testing.AllocsPerRun(20, func() {
		s.Add(key)
		s.Difference(other)
	})
	if eqAllocs >= ltAllocs {
		t.Fatalf("expected equal-len allocs (%v) < shorter-s allocs (%v)", eqAllocs, ltAllocs)
	}
	if s.Len() != 0 {
		t.Fatalf("Len() = %d, want 0", s.Len())
	}
}
