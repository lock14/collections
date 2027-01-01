package trie

import (
	"slices"
	"testing"
)

type kv struct {
	k string
	v int
}

func TestStringMap_BasicAndRemove(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T, *StringMap[int])
	}{
		{
			name: "empty_state_and_missing_lookups",
			check: func(t *testing.T, m *StringMap[int]) {
				if m.Len() != 0 {
					t.Errorf("expected empty map, got size %d", m.Len())
				}
				if v, ok := m.Get("a"); ok || v != 0 {
					t.Errorf("Get('a') = (%d, %v), want (0, false)", v, ok)
				}
				if m.Has("a") {
					t.Errorf("ContainsKey('a') should be false")
				}
				// Removing missing keys (empty, nil children, or missing
				// branch) is a no-op.
				m.Delete("")
				m.Delete("missing")
				if m.Len() != 0 {
					t.Errorf("expected map to stay empty")
				}
			},
		},
		{
			name: "put_overwrite_empty_key_and_remove_pruning",
			check: func(t *testing.T, m *StringMap[int]) {
				m.Set("", 99)
				m.Set("a", 1)
				m.Set("ab", 2)
				m.Set("abc", 3)
				m.Set("ab", 20) // Overwrite existing key.

				if m.Len() != 4 {
					t.Fatalf("expected size 4, got %d", m.Len())
				}
				if v, ok := m.Get(""); !ok || v != 99 {
					t.Errorf("Get('') = (%d, %v)", v, ok)
				}
				if v, ok := m.Get("ab"); !ok || v != 20 {
					t.Errorf("Get('ab') = (%d, %v)", v, ok)
				}

				// Remove absent deeper keys ("abcd" hits nil children, and
				// "ax" hits a missing child branch).
				m.Delete("abcd")
				m.Delete("ax")
				if m.Len() != 4 {
					t.Errorf("expected size 4, got %d", m.Len())
				}

				// Remove intermediate key "ab" (keeps child "abc"); the second
				// call hits an unvalued node at depth == len(key).
				m.Delete("ab")
				m.Delete("ab")
				if m.Has("ab") || !m.Has("abc") || m.Len() != 3 {
					t.Errorf("unexpected state after removing 'ab': %s", m)
				}

				// Remove leaf "abc" (prunes 'c' and 'b' up to valued 'a').
				m.Delete("abc")
				if m.Has("abc") || !m.Has("a") || m.HasPrefix("ab") {
					t.Errorf("expected 'ab' branch pruned after removing 'abc'")
				}

				// Remove empty key "".
				m.Delete("")
				if m.Has("") || m.Len() != 1 {
					t.Errorf("expected size 1 after removing '', got %d", m.Len())
				}

				m.Clear()
				if m.Len() != 0 {
					t.Errorf("expected empty after Clear")
				}
			},
		},
		{
			name: "string_representation",
			check: func(t *testing.T, m *StringMap[int]) {
				sm := m
				if got := sm.String(); got != "map[]" {
					t.Errorf("expected map[], got %s", got)
				}
				m.Set("b", 2)
				if got := sm.String(); got != "map[b:2]" {
					t.Errorf("expected map[b:2], got %s", got)
				}
				m.Set("a", 1)
				if got := sm.String(); got != "map[a:1 b:2]" {
					t.Errorf("expected map[a:1 b:2], got %s", got)
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.check(t, NewMap[int]())
		})
	}
}

func TestStringMap_PrefixOperationsAndIterators(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T, *StringMap[int])
	}{
		{
			name: "has_prefix_longest_shortest_and_prefixes_of",
			check: func(t *testing.T, m *StringMap[int]) {
				if m.HasPrefix("") || m.HasPrefix("a") {
					t.Errorf("expected HasPrefix false on empty map")
				}
				if _, _, ok := m.LongestPrefixOf("abc"); ok {
					t.Errorf("expected LongestPrefixOf false on empty map")
				}
				if _, _, ok := m.ShortestPrefixOf("abc"); ok {
					t.Errorf("expected ShortestPrefixOf false on empty map")
				}

				for _, p := range []kv{{"app", 1}, {"apple", 2}, {"ape", 3}, {"bat", 4}} {
					m.Set(p.k, p.v)
				}
				if !m.HasPrefix("") || !m.HasPrefix("ap") || !m.HasPrefix("apple") || m.HasPrefix("applex") || m.HasPrefix("z") {
					t.Errorf("HasPrefix checks failed")
				}

				if lk, lv, ok := m.LongestPrefixOf("apple pie"); !ok || lk != "apple" || lv != 2 {
					t.Errorf("LongestPrefixOf = (%q, %d, %v)", lk, lv, ok)
				}
				if _, _, ok := m.LongestPrefixOf("zebra"); ok {
					t.Errorf("expected LongestPrefixOf('zebra') false")
				}
				if sk, sv, ok := m.ShortestPrefixOf("apple pie"); !ok || sk != "app" || sv != 1 {
					t.Errorf("ShortestPrefixOf = (%q, %d, %v)", sk, sv, ok)
				}
				if _, _, ok := m.ShortestPrefixOf("ap"); ok {
					t.Errorf("expected ShortestPrefixOf('ap') false")
				}
				if _, _, ok := m.ShortestPrefixOf("apple_extra"); !ok {
					t.Errorf("expected ShortestPrefixOf('apple_extra') true")
				}
				// Exercise nil-children break in ShortestPrefixOf when a leaf
				// has nil children.
				m2 := NewMap[int]()
				m2.Set("x", 1)
				if _, _, ok := m2.ShortestPrefixOf("y"); ok {
					t.Errorf("expected false")
				}
				m3 := NewMap[int]()
				m3.Set("xy", 1)
				if _, _, ok := m3.ShortestPrefixOf("x"); ok {
					t.Errorf("expected false on intermediate non-valued prefix")
				}
				// Putting "" at the root makes ShortestPrefixOf and
				// LongestPrefixOf match "".
				m.Set("", 0)
				if sk, sv, ok := m.ShortestPrefixOf("anything"); !ok || sk != "" || sv != 0 {
					t.Errorf("ShortestPrefixOf with root key = (%q, %d, %v)", sk, sv, ok)
				}
				if lk, lv, ok := m.LongestPrefixOf("unrelated"); !ok || lk != "" || lv != 0 {
					t.Errorf("LongestPrefixOf with root key = (%q, %d, %v)", lk, lv, ok)
				}
			},
		},
		{
			name: "remove_prefix_all_branches",
			check: func(t *testing.T, m *StringMap[int]) {
				// Empty map branches (depth == 0 and depth < len-1 with nil
				// children).
				m.DeletePrefix("x")
				m.DeletePrefix("xyz")

				m.Set("a", 1)
				// Depth == len-1 nil children ("ab" when "a" is leaf).
				m.DeletePrefix("ab")
				// Depth < len-1 nil children ("abc" when "a" is leaf).
				m.DeletePrefix("abc")
				if m.Len() != 1 {
					t.Errorf("expected size 1, got %d", m.Len())
				}

				m.Set("ac", 2)
				// Missing child at depth == len-1 ("ab" when "a" has 'c').
				m.DeletePrefix("ab")
				// Missing child at depth < len-1 ("bx" when root only has 'a').
				m.DeletePrefix("bx")
				if m.Len() != 2 {
					t.Errorf("expected size 2, got %d", m.Len())
				}

				// Deep RemovePrefix prunes unvalued intermediate ancestors.
				m.Set("p/q/r1", 10)
				m.Set("p/q/r2", 20)
				m.DeletePrefix("p/q")
				if m.HasPrefix("p") || m.Len() != 2 {
					t.Errorf("expected 'p' ancestor pruned and size 2, got size=%d hasPrefix(p)=%v", m.Len(), m.HasPrefix("p"))
				}

				// Empty prefix clears the map.
				m.DeletePrefix("")
				if m.Len() != 0 {
					t.Errorf("expected empty map after RemovePrefix('')")
				}
			},
		},
		{
			name: "iterators_empty_missing_full_and_early_exits",
			check: func(t *testing.T, m *StringMap[int]) {
				// Empty map iterators return nil slices.
				if slices.Collect(m.Keys()) != nil || slices.Collect(m.Values()) != nil {
					t.Errorf("expected empty iterators on empty map")
				}
				if slices.Collect(m.KeysWithPrefix("a")) != nil || slices.Collect(m.ValuesWithPrefix("a")) != nil {
					t.Errorf("expected empty prefix iterators on missing prefix")
				}

				m.Set("", 0)
				m.Set("a", 1)
				m.Set("ab", 2)
				m.Set("b", 3)

				if got := slices.Collect(m.Keys()); !slices.Equal(got, []string{"", "a", "ab", "b"}) {
					t.Errorf("Keys() = %v", got)
				}
				if got := slices.Collect(m.Values()); !slices.Equal(got, []int{0, 1, 2, 3}) {
					t.Errorf("Values() = %v", got)
				}
				if got := slices.Collect(m.KeysWithPrefix("a")); !slices.Equal(got, []string{"a", "ab"}) {
					t.Errorf("KeysWithPrefix('a') = %v", got)
				}
				if got := slices.Collect(m.ValuesWithPrefix("a")); !slices.Equal(got, []int{1, 2}) {
					t.Errorf("ValuesWithPrefix('a') = %v", got)
				}
				if slices.Collect(m.KeysWithPrefix("missing")) != nil || slices.Collect(m.ValuesWithPrefix("missing")) != nil {
					t.Errorf("expected nil on missing prefix")
				}

				// Early exits at stop=1 (root) and stop=2 (child) across All,
				// Keys, Values, EntriesWithPrefix, KeysWithPrefix,
				// ValuesWithPrefix, and PrefixesOf.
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
					for range m.PrefixesOf("abx") {
						c++
						if c == stop {
							break
						}
					}
					if c != stop {
						t.Errorf("PrefixesOf stop=%d got %d", stop, c)
					}
				}

				// PrefixesOf hitting nil children ("abxyz" after leaf "ab")
				// and a missing child ("ac" on non-leaf "a").
				var pKeys []string
				for k := range m.PrefixesOf("abxyz") {
					pKeys = append(pKeys, k)
				}
				if !slices.Equal(pKeys, []string{"", "a", "ab"}) {
					t.Errorf("PrefixesOf('abxyz') = %v", pKeys)
				}
				pKeys = nil
				for k := range m.PrefixesOf("ac") {
					pKeys = append(pKeys, k)
				}
				if !slices.Equal(pKeys, []string{"", "a"}) {
					t.Errorf("PrefixesOf('ac') = %v", pKeys)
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
				for range m.KeysWithPrefix("a") {
					c++
					break
				}
				if c != 1 {
					t.Errorf("KeysWithPrefix early exit failed")
				}
				c = 0
				for range m.ValuesWithPrefix("a") {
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
			tc.check(t, NewMap[int]())
		})
	}
}

func TestStringSet_Operations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T, *StringSet)
	}{
		{
			name: "add_delete_has_and_clear",
			check: func(t *testing.T, s *StringSet) {
				if s.Len() != 0 {
					t.Errorf("expected empty set")
				}
				s.Add("hello")
				s.Add("world")
				if s.Len() != 2 || !s.Has("hello") || s.Has("missing") {
					t.Errorf("unexpected set state")
				}
				s.Delete("world")
				if s.Has("world") || s.Len() != 1 {
					t.Errorf("Delete failed")
				}
				s.Delete("hello")
				if s.Len() != 0 {
					t.Errorf("expected empty set after Delete")
				}
				s.Delete("missing")
			},
		},
		{
			name: "bulk_operations_and_self_aliasing",
			check: func(t *testing.T, s *StringSet) {
				other := NewSet()
				other.Add("a")
				// Exercise empty receiver fast paths.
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

				s.AddAll(slices.Values([]string{"a", "b", "c"}))
				if !s.HasAll(s.All()) || !s.HasAll(other.All()) {
					t.Errorf("HasAll failed")
				}
				other.Add("z")
				if s.HasAll(other.All()) {
					t.Errorf("HasAll non-subset should be false")
				}

				s.Intersect(s)
				if s.Len() != 3 {
					t.Errorf("Intersect(self) changed size to %d", s.Len())
				}

				keep := NewSet()
				keep.AddAll(slices.Values([]string{"b", "c", "x"}))
				s.Intersect(keep)
				if !slices.Equal(slices.Collect(s.All()), []string{"b", "c"}) {
					t.Errorf("Intersect failed: %v", slices.Collect(s.All()))
				}

				big := NewSet()
				big.AddAll(slices.Values([]string{"c", "d", "e", "f"}))
				s.Intersect(big)
				if !slices.Equal(slices.Collect(s.All()), []string{"c"}) {
					t.Errorf("Intersect(big) failed: %v", slices.Collect(s.All()))
				}

				s.Union(keep)
				if !slices.Equal(slices.Collect(s.All()), []string{"b", "c", "x"}) {
					t.Errorf("Union failed: %v", slices.Collect(s.All()))
				}
				if !s.Equal(keep) {
					t.Errorf("Equal failed")
				}
				s.Difference(keep)
				if s.Len() != 0 {
					t.Errorf("Difference failed")
				}

				s.AddAll(slices.Values([]string{"a", "b", "c"}))
				s.DeleteFunc(func(v string) bool { return v == "b" })
				if !slices.Equal(slices.Collect(s.All()), []string{"a", "c"}) {
					t.Errorf("DeleteFunc failed: %v", slices.Collect(s.All()))
				}
				s.RetainFunc(func(v string) bool { return v == "c" })
				if !slices.Equal(slices.Collect(s.All()), []string{"c"}) {
					t.Errorf("RetainFunc failed: %v", slices.Collect(s.All()))
				}

				s.DeleteAll(s.All())
				if s.Len() != 0 {
					t.Errorf("DeleteAll(self) should empty set")
				}
			},
		},
		{
			name: "prefix_operations_iterators_and_string",
			check: func(t *testing.T, s *StringSet) {
				ss := s
				if got := ss.String(); got != "[]" {
					t.Errorf("expected [], got %s", got)
				}
				s.AddAll(slices.Values([]string{"app", "apple", "bat"}))
				if got := ss.String(); got != "[app apple bat]" {
					t.Errorf("expected [app apple bat], got %s", got)
				}
				if !s.HasPrefix("ap") || s.HasPrefix("z") {
					t.Errorf("HasPrefix failed")
				}
				if lk, ok := s.LongestPrefixOf("apple pie"); !ok || lk != "apple" {
					t.Errorf("LongestPrefixOf = (%q, %v)", lk, ok)
				}
				if sk, ok := s.ShortestPrefixOf("apple pie"); !ok || sk != "app" {
					t.Errorf("ShortestPrefixOf = (%q, %v)", sk, ok)
				}
				if got := slices.Collect(s.ElementsWithPrefix("ap")); !slices.Equal(got, []string{"app", "apple"}) {
					t.Errorf("ElementsWithPrefix = %v", got)
				}
				if got := slices.Collect(s.PrefixesOf("apple pie")); !slices.Equal(got, []string{"app", "apple"}) {
					t.Errorf("PrefixesOf = %v", got)
				}

				// Exercise early iterator exits.
				c1 := 0
				for range s.All() {
					c1++
					break
				}
				c2 := 0
				for range s.PrefixesOf("apple pie") {
					c2++
					break
				}
				if c1 != 1 || c2 != 1 {
					t.Errorf("early break failed: %d, %d", c1, c2)
				}

				s.DeletePrefix("ap")
				if s.Len() != 1 || !s.Has("bat") {
					t.Errorf("RemovePrefix failed")
				}
				s.Clear()
				if s.Len() != 0 {
					t.Errorf("Clear failed")
				}

				m1 := NewMap[int]()
				m1.Set("a", 1)
				m1.Set("ab", 2)
				m2 := NewMap[int]()
				m2.SetAll(m1.All())
				m2.SetAll(m2.EntriesWithPrefix("a"))
				m2.SetAll(m2.PrefixesOf("ab"))
				if got := m2.String(); got != "map[a:1 ab:2]" {
					t.Errorf("m2.String() = %q, want %q", got, "map[a:1 ab:2]")
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.check(t, NewSet())
		})
	}
}

func TestStringTrie_InterfaceCompliance(t *testing.T) {
	t.Parallel()
	m := NewMap[int]()
	m.Set("a", 1)
	m.Set("ad", 3)

	strMap := *m
	if got := strMap.String(); got != "map[a:1 ad:3]" {
		t.Fatalf("strMap.String() = %q, want %q", got, "map[a:1 ad:3]")
	}

	s := NewSet()
	s.AddAll(slices.Values([]string{"go", "rust"}))
	if got := s.String(); got != "[go rust]" {
		t.Fatalf("s.String() = %q, want %q", got, "[go rust]")
	}
}

func TestStringTrie_ZeroValue(t *testing.T) {
	t.Parallel()
	var m StringMap[int]
	if m.Len() != 0 {
		t.Fatalf("Len() = %d, want 0", m.Len())
	}
	if v, ok := m.Get("a"); ok || v != 0 {
		t.Fatalf("Get(a) = (%d, %v), want (0, false)", v, ok)
	}
	if m.Has("a") || m.HasPrefix("a") {
		t.Fatalf("expected Has and HasPrefix false on zero-value StringMap")
	}
	m.Delete("a")
	m.DeletePrefix("a")
	if _, _, ok := m.LongestPrefixOf("abc"); ok {
		t.Fatalf("expected LongestPrefixOf false")
	}
	if _, _, ok := m.ShortestPrefixOf("abc"); ok {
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
	for range m.KeysWithPrefix("a") {
		t.Fatalf("expected empty KeysWithPrefix")
	}
	for range m.ValuesWithPrefix("a") {
		t.Fatalf("expected empty ValuesWithPrefix")
	}
	for range m.EntriesWithPrefix("a") {
		t.Fatalf("expected empty EntriesWithPrefix")
	}
	for range m.PrefixesOf("abc") {
		t.Fatalf("expected empty PrefixesOf")
	}
	if got := m.String(); got != "map[]" {
		t.Fatalf("String() = %q, want map[]", got)
	}
	m.Clear()
	m.Set("a", 1)
	if v, ok := m.Get("a"); !ok || v != 1 {
		t.Fatalf("Get(a) after Set = (%d, %v), want (1, true)", v, ok)
	}

	var s StringSet
	if s.Len() != 0 || s.Has("a") || s.HasPrefix("a") {
		t.Fatalf("expected empty zero-value StringSet")
	}
	s.Delete("a")
	s.DeletePrefix("a")
	if _, ok := s.LongestPrefixOf("abc"); ok {
		t.Fatalf("expected LongestPrefixOf false")
	}
	if _, ok := s.ShortestPrefixOf("abc"); ok {
		t.Fatalf("expected ShortestPrefixOf false")
	}
	for range s.ElementsWithPrefix("a") {
		t.Fatalf("expected empty ElementsWithPrefix")
	}
	for range s.PrefixesOf("abc") {
		t.Fatalf("expected empty PrefixesOf")
	}
	if got := s.String(); got != "[]" {
		t.Fatalf("String() = %q, want []", got)
	}
	s.Add("a")
	if !s.Has("a") || s.Len() != 1 {
		t.Fatalf("expected StringSet to contain 'a' after Add")
	}
}

func TestStringTrie_DeepKeyAndPanicSafety(t *testing.T) {
	t.Parallel()
	deepKey := string(make([]byte, 100_000))
	m := NewMap[int]()
	m.Set(deepKey, 42)
	if v, ok := m.Get(deepKey); !ok || v != 42 {
		t.Fatalf("Get(deepKey) = (%d, %v), want (42, true)", v, ok)
	}
	if !m.HasPrefix(deepKey[:50_000]) {
		t.Fatal("expected HasPrefix true for deepKey prefix")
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

	// Cover RemovePrefix keeping a valued ancestor, long prefix (>64 bytes)
	// in EntriesWithPrefix, and inBulk checks in Values/ValuesWithPrefix.
	m.Set(deepKey, 99)
	m.Set(deepKey[:100], 100)
	m.DeletePrefix(deepKey[:200])
	if !m.Has(deepKey[:100]) {
		t.Fatal("expected valued ancestor retained after RemovePrefix")
	}
	entries := 0
	for range m.EntriesWithPrefix(deepKey[:80]) {
		entries++
	}
	if entries != 1 {
		t.Fatalf("EntriesWithPrefix(len=80) = %d, want 1", entries)
	}
	m.SetAll(func(yield func(string, int) bool) {
		for range m.Values() {
			break
		}
		for range m.ValuesWithPrefix(deepKey[:80]) {
			break
		}
		_ = yield("x", 1)
	})
	if m.inBulk || m.selfIter {
		t.Fatalf("flags leaked after StringMap PutAll: inBulk=%v selfIter=%v", m.inBulk, m.selfIter)
	}
	if v, ok := m.Get("x"); !ok || v != 1 {
		t.Fatalf("Get(x) after self-iter SetAll = (%d, %v), want (1, true)", v, ok)
	}

	// Exercise RemovePrefix mismatch mid-edge and parent re-compression.
	rp := NewMap[int]()
	rp.Set("aa/bb", 1)
	rp.Set("aa/cc", 2)
	rp.Set("zz", 3)
	rp.DeletePrefix("aa/bx") // mid-edge mismatch
	if rp.Len() != 3 {
		t.Fatalf("mid-edge mismatch modified size: %d", rp.Len())
	}
	rp.DeletePrefix("aa/b") // deletes aa/bb and compresses aa/ -> aa/cc
	if rp.Len() != 2 || !rp.Has("aa/cc") || rp.Has("aa/bb") {
		t.Fatalf("unexpected state after RemovePrefix compression: %s", rp.String())
	}

	// Transformed self-AddAll and panic recovery on StringSet.
	s := NewSet()
	s.AddAll(slices.Values([]string{"a", "b"}))
	s.AddAll(func(yield func(string) bool) {
		for k := range s.All() {
			if !yield(k + "!") {
				return
			}
		}
	})
	if s.Len() != 4 || !s.Has("a!") || !s.Has("b!") {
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
		s.AddAll(func(yield func(string) bool) {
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

func TestStringSet_Difference_EqualLenNoDropBuf(t *testing.T) {
	// Not parallel: testing.AllocsPerRun is incompatible with t.Parallel.
	s := NewSet()
	other := NewSet()
	other.Add("a")
	eqAllocs := testing.AllocsPerRun(20, func() {
		s.Add("a")
		s.Difference(other)
	})
	other.Add("b")
	ltAllocs := testing.AllocsPerRun(20, func() {
		s.Add("a")
		s.Difference(other)
	})
	if eqAllocs >= ltAllocs {
		t.Fatalf("expected equal-len allocs (%v) < shorter-s allocs (%v)", eqAllocs, ltAllocs)
	}
	if s.Len() != 0 {
		t.Fatalf("Len() = %d, want 0", s.Len())
	}
}

func TestString_BytesReadMethods(t *testing.T) {
	t.Parallel()

	// Zero-value / empty trie.
	var emptyMap StringMap[int]
	var emptySet StringSet
	if _, ok := emptyMap.GetBytes([]byte("a")); ok || emptyMap.HasBytes([]byte("a")) || emptyMap.HasPrefixBytes(nil) || emptyMap.HasPrefixBytes([]byte("a")) {
		t.Fatal("expected false on empty StringMap")
	}
	if k, _, ok := emptyMap.LongestPrefixOfBytes([]byte("a")); ok || k != nil {
		t.Fatalf("empty LongestPrefixOfBytes = (%q, %v), want (nil, false)", k, ok)
	}
	if k, _, ok := emptyMap.ShortestPrefixOfBytes([]byte("a")); ok || k != nil {
		t.Fatalf("empty ShortestPrefixOfBytes = (%q, %v), want (nil, false)", k, ok)
	}
	if emptySet.HasBytes([]byte("a")) || emptySet.HasPrefixBytes([]byte("a")) {
		t.Fatal("expected false on empty StringSet")
	}

	m := NewMap[int]()
	s := NewSet()
	for k, v := range map[string]int{"app": 1, "apple": 2, "application": 3, "banana": 4} {
		m.Set(k, v)
		s.Add(k)
	}
	if v, ok := m.GetBytes([]byte("apple")); !ok || v != 2 {
		t.Fatalf("GetBytes(apple) = (%d, %v), want (2, true)", v, ok)
	}
	if _, ok := m.GetBytes([]byte("ap")); ok || m.HasBytes([]byte("ap")) || m.HasBytes([]byte("appx")) || m.HasBytes([]byte("z")) {
		t.Fatal("expected miss on non-terminal/partial/absent keys")
	}
	if !s.HasBytes([]byte("banana")) || s.HasBytes([]byte("ban")) || s.HasBytes([]byte("banx")) {
		t.Fatal("unexpected StringSet.HasBytes result")
	}
	if !m.HasPrefixBytes(nil) || !m.HasPrefixBytes([]byte("appl")) || !m.HasPrefixBytes([]byte("applic")) || m.HasPrefixBytes([]byte("appx")) || m.HasPrefixBytes([]byte("applicz")) || m.HasPrefixBytes([]byte("z")) {
		t.Fatal("unexpected StringMap.HasPrefixBytes result")
	}
	if !s.HasPrefixBytes([]byte("ban")) || s.HasPrefixBytes([]byte("bax")) {
		t.Fatal("unexpected StringSet.HasPrefixBytes result")
	}
	if k, v, ok := m.LongestPrefixOfBytes([]byte("applications")); !ok || string(k) != "application" || v != 3 {
		t.Fatalf("LongestPrefixOfBytes = (%q, %d, %v)", k, v, ok)
	}
	if k, v, ok := m.ShortestPrefixOfBytes([]byte("applications")); !ok || string(k) != "app" || v != 1 {
		t.Fatalf("ShortestPrefixOfBytes = (%q, %d, %v)", k, v, ok)
	}
	if k, ok := s.LongestPrefixOfBytes([]byte("applepie")); !ok || string(k) != "apple" {
		t.Fatalf("StringSet.LongestPrefixOfBytes = (%q, %v)", k, ok)
	}
	if k, ok := s.ShortestPrefixOfBytes([]byte("applepie")); !ok || string(k) != "app" {
		t.Fatalf("StringSet.ShortestPrefixOfBytes = (%q, %v)", k, ok)
	}
	if _, _, ok := m.LongestPrefixOfBytes([]byte("ap")); ok {
		t.Fatal("expected miss on partial LongestPrefixOfBytes")
	}
	if _, _, ok := m.LongestPrefixOfBytes([]byte("apx")); ok {
		t.Fatal("expected miss on mismatch LongestPrefixOfBytes")
	}
	if _, _, ok := m.ShortestPrefixOfBytes([]byte("ap")); ok {
		t.Fatal("expected miss on partial ShortestPrefixOfBytes")
	}
	if _, _, ok := m.ShortestPrefixOfBytes([]byte("z")); ok {
		t.Fatal("expected miss on absent ShortestPrefixOfBytes")
	}
	if _, _, ok := m.LongestPrefixOfBytes([]byte("z")); ok {
		t.Fatal("expected miss on absent LongestPrefixOfBytes")
	}
	if _, _, ok := m.ShortestPrefixOfBytes([]byte("apx")); ok {
		t.Fatal("expected miss on mismatch ShortestPrefixOfBytes")
	}

	// Empty key inserted explicitly.
	m.Set("", 99)
	s.Add("")
	if v, ok := m.GetBytes(nil); !ok || v != 99 || !s.HasBytes([]byte{}) {
		t.Fatal("expected empty key match")
	}
	if k, v, ok := m.LongestPrefixOfBytes([]byte("zzz")); !ok || len(k) != 0 || v != 99 {
		t.Fatalf("LongestPrefixOfBytes with empty key = (%q, %d, %v)", k, v, ok)
	}
	if k, v, ok := m.ShortestPrefixOfBytes([]byte("applications")); !ok || len(k) != 0 || v != 99 {
		t.Fatalf("ShortestPrefixOfBytes with empty key = (%q, %d, %v)", k, v, ok)
	}
}
