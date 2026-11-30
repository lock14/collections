package trie

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func genSmallString() *rapid.Generator[string] {
	return rapid.StringOfN(rapid.RuneFrom([]rune{'a', 'b', 'c', 'd'}), 0, 6, 6)
}

func genSmallIntSlice() *rapid.Generator[[]int] {
	return rapid.SliceOfN(rapid.IntRange(0, 3), 0, 6)
}

func encodeSliceKey(s []int) string {
	var sb strings.Builder
	for i, x := range s {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(strconv.Itoa(x))
	}
	return sb.String()
}

func hasSlicePrefix(k, prefix []int) bool {
	return len(k) >= len(prefix) && slices.Equal(k[:len(prefix)], prefix)
}

func assertStringMapInvariants[V comparable](t *rapid.T, m *stringMap[V]) {
	t.Helper()
	proptest.True(t, "root non-nil", m.root != nil)
	var zero V
	count := 0
	var walk func(n *stringNode[V], isRoot bool)
	walk = func(n *stringNode[V], isRoot bool) {
		if !isRoot {
			proptest.True(t, "strict pruning: no dead non-root node", n.hasValue || len(n.children) > 0)
		}
		if n.hasValue {
			count++
		} else {
			proptest.Equal(t, "non-terminal node value zeroed", n.value, zero)
		}
		for _, child := range n.children {
			proptest.True(t, "child non-nil", child != nil)
			walk(child, false)
		}
	}
	walk(m.root, true)
	proptest.Equal(t, "size == terminal node count", m.size, count)
}

func assertSliceMapInvariants[E comparable, V comparable](t *rapid.T, m *sliceMap[E, V]) {
	t.Helper()
	proptest.True(t, "root non-nil", m.root != nil)
	var zero V
	count := 0
	var walk func(n *sliceNode[E, V], isRoot bool)
	walk = func(n *sliceNode[E, V], isRoot bool) {
		if !isRoot {
			proptest.True(t, "strict pruning: no dead non-root node", n.hasValue || len(n.children) > 0)
		}
		if n.hasValue {
			count++
		} else {
			proptest.Equal(t, "non-terminal node value zeroed", n.value, zero)
		}
		for _, child := range n.children {
			proptest.True(t, "child non-nil", child != nil)
			walk(child, false)
		}
	}
	walk(m.root, true)
	proptest.Equal(t, "size == terminal node count", m.size, count)
}

func TestTrie_Properties(t *testing.T) {
	t.Parallel()

	t.Run("StringMap_Contract", func(t *testing.T) {
		proptest.MutableMap(t, proptest.MapSpec[string, int]{
			New:   func() collections.MutableMap[string, int] { return NewMap[int]() },
			Key:   genSmallString(),
			Value: rapid.IntRange(-50, 50),
			CheckInternal: func(t *rapid.T, m collections.MutableMap[string, int]) {
				assertStringMapInvariants(t, m.(*stringMap[int]))
			},
		})
	})

	t.Run("StringSet_Contract", func(t *testing.T) {
		proptest.MutableSet(t, proptest.SetSpec[string]{
			New:  func() collections.MutableSet[string] { return NewSet() },
			Elem: genSmallString(),
			CheckInternal: func(t *rapid.T, s collections.MutableSet[string]) {
				assertStringMapInvariants(t, s.(*stringSet).m)
			},
		})
	})

	proptest.Check(t, "StringMap/Prefix_queries_lexicographical_order_and_pruning", func(t *rapid.T) {
		m := NewMap[int]()
		model := make(map[string]int)
		keyGen := genSmallString()
		valGen := rapid.IntRange(-50, 50)

		sortedKeysWithPrefix := func(prefix string) []string {
			var out []string
			for k := range model {
				if strings.HasPrefix(k, prefix) {
					out = append(out, k)
				}
			}
			slices.Sort(out)
			return out
		}

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertStringMapInvariants(t, m.(*stringMap[int]))
				wantAll := sortedKeysWithPrefix("")
				gotK, gotV := proptest.CollectSeq2(m.All())
				proptest.SliceEqual(t, "All lexicographical keys", gotK, wantAll)
				for i, k := range wantAll {
					proptest.Equal(t, "All val", gotV[i], model[k])
				}
				proptest.Equal(t, "HasPrefix(\"\") == !Empty", m.HasPrefix(""), len(model) > 0)
			},
			"Put": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := valGen.Draw(t, "v")
				m.Put(k, v)
				model[k] = v
			},
			"Remove": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				m.Remove(k)
				delete(model, k)
			},
			"RemovePrefix": func(t *rapid.T) {
				p := keyGen.Draw(t, "p")
				m.RemovePrefix(p)
				for k := range model {
					if strings.HasPrefix(k, p) {
						delete(model, k)
					}
				}
			},
			"PrefixQueries": func(t *rapid.T) {
				p := keyGen.Draw(t, "p")
				wantK := sortedKeysWithPrefix(p)
				wantV := make([]int, len(wantK))
				for i, k := range wantK {
					wantV[i] = model[k]
				}
				proptest.Equal(t, "HasPrefix", m.HasPrefix(p), len(wantK) > 0)
				proptest.SliceEqual(t, "KeysWithPrefix", proptest.CollectSeq(m.KeysWithPrefix(p)), wantK)
				proptest.SliceEqual(t, "ValuesWithPrefix", proptest.CollectSeq(m.ValuesWithPrefix(p)), wantV)
				ek, ev := proptest.CollectSeq2(m.EntriesWithPrefix(p))
				proptest.SliceEqual(t, "EntriesWithPrefix keys", ek, wantK)
				proptest.SliceEqual(t, "EntriesWithPrefix vals", ev, wantV)

				limit := rapid.IntRange(0, len(wantK)+1).Draw(t, "limit")
				proptest.AssertSeqEarlyBreak(t, "KeysWithPrefix break", m.KeysWithPrefix(p), wantK, limit)
				proptest.AssertSeq2EarlyBreak(t, "EntriesWithPrefix break", m.EntriesWithPrefix(p), wantK, wantV, limit)
			},
			"PrefixesOf_and_Extrema": func(t *rapid.T) {
				q := keyGen.Draw(t, "q")
				var wantK []string
				var wantV []int
				for i := 0; i <= len(q); i++ {
					sub := q[:i]
					if v, ok := model[sub]; ok {
						wantK = append(wantK, sub)
						wantV = append(wantV, v)
					}
				}
				gotK, gotV := proptest.CollectSeq2(m.PrefixesOf(q))
				proptest.SliceEqual(t, "PrefixesOf keys", gotK, wantK)
				proptest.SliceEqual(t, "PrefixesOf vals", gotV, wantV)

				sk, sv, sok := m.ShortestPrefixOf(q)
				lk, lv, lok := m.LongestPrefixOf(q)
				proptest.Equal(t, "ShortestPrefixOf ok", sok, len(wantK) > 0)
				proptest.Equal(t, "LongestPrefixOf ok", lok, len(wantK) > 0)
				if len(wantK) > 0 {
					proptest.Equal(t, "ShortestPrefixOf key", sk, wantK[0])
					proptest.Equal(t, "ShortestPrefixOf val", sv, wantV[0])
					proptest.Equal(t, "LongestPrefixOf key", lk, wantK[len(wantK)-1])
					proptest.Equal(t, "LongestPrefixOf val", lv, wantV[len(wantV)-1])
				}
			},
			"Clear": func(_ *rapid.T) {
				m.Clear()
				clear(model)
			},
		})
	})

	proptest.Check(t, "StringSet/Lexicographical_Remove_and_prefix_laws", func(t *rapid.T) {
		s := NewSet()
		model := make(map[string]struct{})
		keyGen := genSmallString()

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertStringMapInvariants(t, s.(*stringSet).m)
				want := make([]string, 0, len(model))
				for k := range model {
					want = append(want, k)
				}
				slices.Sort(want)
				proptest.SliceEqual(t, "All sorted", proptest.CollectSeq(s.All()), want)
			},
			"Add": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				s.Add(k)
				model[k] = struct{}{}
			},
			"Remove_smallest": func(t *rapid.T) {
				if len(model) == 0 {
					proptest.Panics(t, "Remove on empty", func() { s.Remove() })
					return
				}
				want := make([]string, 0, len(model))
				for k := range model {
					want = append(want, k)
				}
				slices.Sort(want)
				got := s.Remove()
				proptest.Equal(t, "Remove yields smallest", got, want[0])
				delete(model, got)
			},
			"RemovePrefix": func(t *rapid.T) {
				p := keyGen.Draw(t, "p")
				s.RemovePrefix(p)
				for k := range model {
					if strings.HasPrefix(k, p) {
						delete(model, k)
					}
				}
			},
			"PrefixQueries": func(t *rapid.T) {
				p := keyGen.Draw(t, "p")
				var want []string
				for k := range model {
					if strings.HasPrefix(k, p) {
						want = append(want, k)
					}
				}
				slices.Sort(want)
				proptest.Equal(t, "HasPrefix", s.HasPrefix(p), len(want) > 0)
				proptest.SliceEqual(t, "ElementsWithPrefix", proptest.CollectSeq(s.ElementsWithPrefix(p)), want)

				q := keyGen.Draw(t, "q")
				var wantPre []string
				for i := 0; i <= len(q); i++ {
					if _, ok := model[q[:i]]; ok {
						wantPre = append(wantPre, q[:i])
					}
				}
				proptest.SliceEqual(t, "PrefixesOf", proptest.CollectSeq(s.PrefixesOf(q)), wantPre)
				sp, sok := s.ShortestPrefixOf(q)
				lp, lok := s.LongestPrefixOf(q)
				proptest.Equal(t, "Shortest ok", sok, len(wantPre) > 0)
				proptest.Equal(t, "Longest ok", lok, len(wantPre) > 0)
				if len(wantPre) > 0 {
					proptest.Equal(t, "Shortest", sp, wantPre[0])
					proptest.Equal(t, "Longest", lp, wantPre[len(wantPre)-1])
				}
			},
		})
	})

	proptest.Check(t, "SliceMap/Stateful_prefix_pruning_aliasing_and_nil_equivalence", func(t *rapid.T) {
		m := NewSliceMap[int, *int]()
		type entry struct {
			key []int
			val *int
		}
		model := make(map[string]entry)
		keyGen := genSmallIntSlice()

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertSliceMapInvariants(t, m.(*sliceMap[int, *int]))
				proptest.Equal(t, "Size", m.Size(), len(model))
				proptest.Equal(t, "Empty", m.Empty(), len(model) == 0)
				proptest.Equal(t, "HasPrefix(nil)", m.HasPrefix(nil), len(model) > 0)
				proptest.Equal(t, "HasPrefix([])", m.HasPrefix([]int{}), len(model) > 0)
			},
			"Put_with_caller_mutation": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := rapid.Int().Draw(t, "v")
				p := &v
				saved := slices.Clone(k)
				m.Put(k, p)
				// Mutate caller's slice after Put to verify isolation.
				if len(k) > 0 {
					k[0] = 999
				}
				model[encodeSliceKey(saved)] = entry{key: saved, val: p}
			},
			"Nil_and_empty_slice_equivalent": func(t *rapid.T) {
				v := rapid.Int().Draw(t, "v")
				p := &v
				m.Put(nil, p)
				model[""] = entry{key: []int{}, val: p}
				got, ok := m.Get([]int{})
				proptest.True(t, "Get([]) finds nil-inserted key", ok)
				proptest.Equal(t, "Get([]) val", got, p)
			},
			"Remove": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				m.Remove(k)
				delete(model, encodeSliceKey(k))
			},
			"RemovePrefix": func(t *rapid.T) {
				p := keyGen.Draw(t, "p")
				m.RemovePrefix(p)
				for ek, e := range model {
					if hasSlicePrefix(e.key, p) {
						delete(model, ek)
					}
				}
			},
			"PrefixQueries_and_yielded_key_isolation": func(t *rapid.T) {
				p := keyGen.Draw(t, "p")
				want := make(map[string]*int)
				for ek, e := range model {
					if hasSlicePrefix(e.key, p) {
						want[ek] = e.val
					}
				}
				proptest.Equal(t, "HasPrefix", m.HasPrefix(p), len(want) > 0)

				got := make(map[string]*int)
				for k, v := range m.EntriesWithPrefix(p) {
					proptest.True(t, "yielded key non-nil", k != nil)
					got[encodeSliceKey(k)] = v
					// Mutating yielded slice must not corrupt trie.
					if len(k) > 0 {
						k[0] = -999
					}
				}
				proptest.Equal(t, "EntriesWithPrefix count", len(got), len(want))
				for ek, wv := range want {
					proptest.Equal(t, "EntriesWithPrefix val", got[ek], wv)
				}

				// PrefixesOf / Shortest / Longest consistency.
				q := keyGen.Draw(t, "q")
				var wantPre []entry
				for i := 0; i <= len(q); i++ {
					if e, ok := model[encodeSliceKey(q[:i])]; ok {
						wantPre = append(wantPre, e)
					}
				}
				gotPK, gotPV := proptest.CollectSeq2(m.PrefixesOf(q))
				proptest.Equal(t, "PrefixesOf count", len(gotPK), len(wantPre))
				for i, e := range wantPre {
					proptest.SliceEqual(t, "PrefixesOf key", gotPK[i], e.key)
					proptest.Equal(t, "PrefixesOf val", gotPV[i], e.val)
				}
				sk, sv, sok := m.ShortestPrefixOf(q)
				lk, lv, lok := m.LongestPrefixOf(q)
				proptest.Equal(t, "Shortest ok", sok, len(wantPre) > 0)
				proptest.Equal(t, "Longest ok", lok, len(wantPre) > 0)
				if len(wantPre) > 0 {
					proptest.SliceEqual(t, "Shortest key", sk, wantPre[0].key)
					proptest.Equal(t, "Shortest val", sv, wantPre[0].val)
					proptest.SliceEqual(t, "Longest key", lk, wantPre[len(wantPre)-1].key)
					proptest.Equal(t, "Longest val", lv, wantPre[len(wantPre)-1].val)
				}
			},
			"Clear": func(_ *rapid.T) {
				m.Clear()
				clear(model)
			},
		})
	})

	proptest.Check(t, "SliceSet/Stateful_membership_prefix_and_drain", func(t *rapid.T) {
		s := NewSliceSet[int]()
		model := make(map[string][]int)
		keyGen := genSmallIntSlice()

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertSliceMapInvariants(t, s.(*sliceSet[int]).m)
				proptest.Equal(t, "Size", s.Size(), len(model))
				proptest.Equal(t, "Empty", s.Empty(), len(model) == 0)
			},
			"Add": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				s.Add(k)
				model[encodeSliceKey(k)] = slices.Clone(k)
			},
			"RemoveElement": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				s.RemoveElement(k)
				delete(model, encodeSliceKey(k))
			},
			"Remove": func(t *rapid.T) {
				if len(model) == 0 {
					proptest.Panics(t, "Remove on empty", func() { s.Remove() })
					return
				}
				got := s.Remove()
				ek := encodeSliceKey(got)
				_, ok := model[ek]
				proptest.True(t, "removed key existed", ok)
				delete(model, ek)
			},
			"RemovePrefix": func(t *rapid.T) {
				p := keyGen.Draw(t, "p")
				s.RemovePrefix(p)
				for ek, k := range model {
					if hasSlicePrefix(k, p) {
						delete(model, ek)
					}
				}
			},
			"Contains_and_ElementsWithPrefix": func(t *rapid.T) {
				p := keyGen.Draw(t, "p")
				wantCount := 0
				for _, k := range model {
					proptest.True(t, "Contains member", s.Contains(k))
					if hasSlicePrefix(k, p) {
						wantCount++
					}
				}
				proptest.Equal(t, "HasPrefix", s.HasPrefix(p), wantCount > 0)
				proptest.Equal(t, "ElementsWithPrefix count", len(proptest.CollectSeq(s.ElementsWithPrefix(p))), wantCount)
			},
			"Clear": func(_ *rapid.T) {
				s.Clear()
				clear(model)
			},
		})
	})
}
