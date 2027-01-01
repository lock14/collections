package trie

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/lock14/collections/hashset"
	"github.com/lock14/collections/internal/proptest"
	"github.com/lock14/collections/linkedhashmap"
	"github.com/lock14/collections/linkedhashset"
	"github.com/lock14/collections/treemap"
	"github.com/lock14/collections/treeset"
	"pgregory.net/rapid"
)

// genUTF8Key generates compact strings mixing ASCII, null bytes, and 2-, 3-,
// and 4-byte UTF-8 runes (without spaces so String() token checks apply).
func genUTF8Key() *rapid.Generator[string] {
	alphabet := []rune{'a', 'b', 'c', '\x00', 'é', 'ê', '中', '🚀'}
	return rapid.StringOfN(rapid.RuneFrom(alphabet), 0, 5, 20)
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

func assertStringMapInvariants[V comparable](t *rapid.T, m *StringMap[V]) {
	t.Helper()
	proptest.True(t, "bulk flags quiescent", !m.inBulk && !m.selfIter)
	if m.root == nil {
		proptest.Equal(t, "nil root has zero size", m.size, 0)
		return
	}
	proptest.Equal(t, "root prefix empty", m.root.prefix, "")
	var zero V
	count := 0
	var walk func(n *stringNode[V], isRoot bool)
	walk = func(n *stringNode[V], isRoot bool) {
		proptest.Equal(t, "edgeByte and children length match", len(n.edgeByte), len(n.children))
		if !isRoot {
			proptest.True(t, "non-root prefix non-empty", len(n.prefix) > 0)
			proptest.True(t, "compressed radix: terminal or branching >= 2", n.hasValue || len(n.children) >= 2)
		}
		if n.hasValue {
			count++
		} else {
			proptest.Equal(t, "non-terminal node value zeroed", n.value, zero)
		}
		for i, child := range n.children {
			eb := n.edgeByte[i]
			if i > 0 {
				proptest.True(t, "edges strictly sorted", n.edgeByte[i-1] < eb)
			}
			proptest.True(t, "child non-nil", child != nil)
			proptest.True(t, "edge byte matches child prefix[0]", len(child.prefix) > 0 && child.prefix[0] == eb)
			walk(child, false)
		}
	}
	walk(m.root, true)
	proptest.Equal(t, "size == terminal node count", m.size, count)
}

func assertSliceMapInvariants[E comparable, V comparable](t *rapid.T, m *SliceMap[E, V]) {
	t.Helper()
	proptest.True(t, "bulk flags quiescent", !m.inBulk && !m.selfIter)
	if m.root == nil {
		proptest.Equal(t, "nil root has zero size", m.size, 0)
		return
	}
	proptest.Equal(t, "root prefix empty", len(m.root.prefix), 0)
	var zero V
	count := 0
	var walk func(n *sliceNode[E, V], isRoot bool)
	walk = func(n *sliceNode[E, V], isRoot bool) {
		proptest.False(t, "edges and edgeMap mutually exclusive", n.edges != nil && n.edgeMap != nil)
		cc := n.childCount()
		if !isRoot {
			proptest.True(t, "non-root prefix non-empty", len(n.prefix) > 0)
			proptest.True(t, "compressed radix: terminal or branching >= 2", n.hasValue || cc >= 2)
		}
		if n.hasValue {
			count++
		} else {
			proptest.Equal(t, "non-terminal node value zeroed", n.value, zero)
		}
		if n.edgeMap != nil {
			for elem, child := range n.edgeMap {
				proptest.True(t, "child non-nil", child != nil)
				proptest.True(t, "edge elem matches child prefix[0]", len(child.prefix) > 0 && child.prefix[0] == elem)
				walk(child, false)
			}
		} else {
			for _, e := range n.edges {
				proptest.True(t, "child non-nil", e.child != nil)
				proptest.True(t, "edge elem matches child prefix[0]", len(e.child.prefix) > 0 && e.child.prefix[0] == e.elem)
				walk(e.child, false)
			}
		}
	}
	walk(m.root, true)
	proptest.Equal(t, "size == terminal node count", m.size, count)
}

func TestTrie_Properties(t *testing.T) {
	t.Parallel()
	checkTrieStringProperties(t)
	checkTrieSliceMapProperties(t)
	checkTrieSliceSetProperties(t)
	checkTrieIsomorphisms(t)
}

func checkTrieStringProperties(t *testing.T) {
	t.Helper()
	t.Run("StringMap_Contract", func(t *testing.T) {
		proptest.Map(t, proptest.MapSpec[string, int]{
			New:         func() proptest.MapContract[string, int] { return NewMap[int]() },
			Key:         genUTF8Key(),
			Value:       rapid.IntRange(-50, 50),
			OrderedIter: true,
			CheckInternal: func(t *rapid.T, m proptest.MapContract[string, int]) {
				assertStringMapInvariants(t, m.(*StringMap[int]))
			},
		})
	})

	t.Run("StringSet_Contract", func(t *testing.T) {
		proptest.Set(t, proptest.SetSpec[*StringSet, string]{
			New:         func() *StringSet { return NewSet() },
			Elem:        genUTF8Key(),
			OrderedIter: true,
			CheckInternal: func(t *rapid.T, s *StringSet) {
				assertStringMapInvariants(t, &s.m)
			},
		})
	})

	proptest.Check(t, "StringMap/UTF8_prefix_laws_String_and_early_break", func(t *rapid.T) {
		m := NewMap[int]()
		model := make(map[string]int)
		keyGen := genUTF8Key()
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
				assertStringMapInvariants(t, m)
				wantAll := sortedKeysWithPrefix("")
				gotK, gotV := proptest.CollectSeq2(m.All())
				proptest.SliceEqual(t, "All lexicographical keys", gotK, wantAll)
				var sb strings.Builder
				sb.WriteString("map[")
				for i, k := range wantAll {
					if i > 0 {
						sb.WriteByte(' ')
					}
					proptest.Equal(t, "All val", gotV[i], model[k])
					fmt.Fprintf(&sb, "%s:%d", k, model[k])
					// Fixed-point and stored-prefix laws on every stored key.
					lk, lv, lok := m.LongestPrefixOf(k)
					proptest.True(t, "LongestPrefixOf(stored) ok", lok)
					proptest.Equal(t, "LongestPrefixOf(stored) == k", lk, k)
					proptest.Equal(t, "LongestPrefixOf(stored) == v", lv, model[k])
					proptest.True(t, "HasPrefix(stored)", m.HasPrefix(k))
				}
				sb.WriteByte(']')
				proptest.Equal(t, "String sorted format", m.String(), sb.String())
				proptest.Equal(t, "HasPrefix(\"\") == !Empty", m.HasPrefix(""), len(model) > 0)
			},
			"Put": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := valGen.Draw(t, "v")
				m.Set(k, v)
				model[k] = v
			},
			"Remove": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				m.Delete(k)
				delete(model, k)
			},
			"RemovePrefix": func(t *rapid.T) {
				p := keyGen.Draw(t, "p")
				m.DeletePrefix(p)
				for k := range model {
					if strings.HasPrefix(k, p) {
						delete(model, k)
					}
				}
			},
			"PrefixQueries_and_EarlyBreak": func(t *rapid.T) {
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
				proptest.AssertSeqEarlyBreak(t, "ValuesWithPrefix break", m.ValuesWithPrefix(p), wantV, limit)
				proptest.AssertSeq2EarlyBreak(t, "EntriesWithPrefix break", m.EntriesWithPrefix(p), wantK, wantV, limit)
			},
			"PrefixesOf_Chain_and_EarlyBreak": func(t *rapid.T) {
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
				limit := rapid.IntRange(0, len(wantK)+1).Draw(t, "limit")
				proptest.AssertSeq2EarlyBreak(t, "PrefixesOf break", m.PrefixesOf(q), wantK, wantV, limit)

				sk, sv, sok := m.ShortestPrefixOf(q)
				lk, lv, lok := m.LongestPrefixOf(q)
				proptest.Equal(t, "ShortestPrefixOf ok", sok, len(wantK) > 0)
				proptest.Equal(t, "LongestPrefixOf ok", lok, len(wantK) > 0)
				if len(wantK) > 0 {
					proptest.Equal(t, "ShortestPrefixOf key", sk, wantK[0])
					proptest.Equal(t, "ShortestPrefixOf val", sv, wantV[0])
					proptest.Equal(t, "LongestPrefixOf key", lk, wantK[len(wantK)-1])
					proptest.Equal(t, "LongestPrefixOf val", lv, wantV[len(wantV)-1])
					proptest.True(t, "Shortest is prefix of Longest", strings.HasPrefix(lk, sk))
				}
			},
			"Clear": func(_ *rapid.T) {
				m.Clear()
				clear(model)
			},
		})
	})

	proptest.Check(t, "StringSet/Lexicographical_Remove_String_and_early_break", func(t *rapid.T) {
		s := NewSet()
		model := make(map[string]struct{})
		keyGen := genUTF8Key()

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertStringMapInvariants(t, &s.m)
				want := make([]string, 0, len(model))
				for k := range model {
					want = append(want, k)
				}
				slices.Sort(want)
				proptest.SliceEqual(t, "All sorted", proptest.CollectSeq(s.All()), want)
				proptest.Equal(t, "String sorted", s.String(), fmt.Sprint(want))
			},
			"Add": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				s.Add(k)
				model[k] = struct{}{}
			},
			"Delete_smallest": func(t *rapid.T) {
				if len(model) == 0 {
					return
				}
				want := make([]string, 0, len(model))
				for k := range model {
					want = append(want, k)
				}
				slices.Sort(want)
				target := want[0]
				s.Delete(target)
				delete(model, target)
			},
			"PrefixQueries_and_EarlyBreak": func(t *rapid.T) {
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
				limit := rapid.IntRange(0, len(want)+1).Draw(t, "limit")
				proptest.AssertSeqEarlyBreak(t, "ElementsWithPrefix break", s.ElementsWithPrefix(p), want, limit)

				q := keyGen.Draw(t, "q")
				var wantPre []string
				for i := 0; i <= len(q); i++ {
					if _, ok := model[q[:i]]; ok {
						wantPre = append(wantPre, q[:i])
					}
				}
				proptest.SliceEqual(t, "PrefixesOf", proptest.CollectSeq(s.PrefixesOf(q)), wantPre)
				limitQ := rapid.IntRange(0, len(wantPre)+1).Draw(t, "limitQ")
				proptest.AssertSeqEarlyBreak(t, "PrefixesOf break", s.PrefixesOf(q), wantPre, limitQ)
			},
			"Clear": func(_ *rapid.T) {
				s.Clear()
				clear(model)
			},
		})
	})
}

func checkTrieSliceMapProperties(t *testing.T) {
	t.Helper()
	proptest.Check(t, "SliceMap/Full_methods_snapshot_isolation_String_and_early_break", func(t *rapid.T) {
		m := NewSliceMap[int, *int]()
		type entry struct {
			key []int
			val *int
		}
		model := make(map[string]entry)
		keyGen := genSmallIntSlice()

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertSliceMapInvariants(t, m)
				proptest.Equal(t, "Size", m.Len(), len(model))
				proptest.Equal(t, "Empty", m.Len() == 0, len(model) == 0)
				proptest.Equal(t, "HasPrefix(nil)", m.HasPrefix(nil), len(model) > 0)
				proptest.Equal(t, "HasPrefix([])", m.HasPrefix([]int{}), len(model) > 0)

				// All(), Keys(), Values(), String(), and early break on all 3.
				allK, allV := proptest.CollectSeq2(m.All())
				proptest.Equal(t, "len(All)", len(allK), len(model))
				for i, k := range allK {
					proptest.True(t, "All key non-nil", k != nil)
					e, ok := model[encodeSliceKey(k)]
					proptest.True(t, "All key in model", ok)
					proptest.Equal(t, "All val", allV[i], e.val)
					if len(k) > 0 {
						k[0] = -777
					}
				}
				keysOnly := proptest.CollectSeq(m.Keys())
				valsOnly := proptest.CollectSeq(m.Values())
				proptest.Equal(t, "len(Keys)", len(keysOnly), len(model))
				proptest.Equal(t, "len(Values)", len(valsOnly), len(model))
				_, _ = proptest.CollectSeq2Prefix(m.All(), 1)
				_ = proptest.CollectSeqPrefix(m.Keys(), 1)
				_ = proptest.CollectSeqPrefix(m.Values(), 1)

				str := m.String()
				if len(model) == 0 {
					proptest.Equal(t, "empty String", str, "map[]")
				} else {
					proptest.True(t, "String map[...] format", strings.HasPrefix(str, "map[") && strings.HasSuffix(str, "]"))
				}
			},
			"Put_with_caller_mutation": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := rapid.Int().Draw(t, "v")
				p := &v
				saved := slices.Clone(k)
				m.Set(k, p)
				if len(k) > 0 {
					k[0] = 999
				}
				model[encodeSliceKey(saved)] = entry{key: saved, val: p}
			},
			"Nil_and_empty_slice_equivalent": func(t *rapid.T) {
				v := rapid.Int().Draw(t, "v")
				p := &v
				m.Set(nil, p)
				model[""] = entry{key: []int{}, val: p}
				got, ok := m.Get([]int{})
				proptest.True(t, "Get([]) finds nil-inserted key", ok)
				proptest.Equal(t, "Get([]) val", got, p)
			},
			"Remove": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				m.Delete(k)
				delete(model, encodeSliceKey(k))
			},
			"RemovePrefix": func(t *rapid.T) {
				p := keyGen.Draw(t, "p")
				m.DeletePrefix(p)
				for ek, e := range model {
					if hasSlicePrefix(e.key, p) {
						delete(model, ek)
					}
				}
			},
			"PrefixQueries_snapshot_and_early_break": func(t *rapid.T) {
				p := keyGen.Draw(t, "p")
				savedP := slices.Clone(p)
				want := make(map[string]*int)
				for ek, e := range model {
					if hasSlicePrefix(e.key, savedP) {
						want[ek] = e.val
					}
				}

				// Create iterators before mutating caller's p slice to verify
				// prefix snapshotting at iterator construction time.
				entriesSeq := m.EntriesWithPrefix(p)
				keysSeq := m.KeysWithPrefix(p)
				valsSeq := m.ValuesWithPrefix(p)
				if len(p) > 0 {
					p[0] = 888
				}

				gotK, gotV := proptest.CollectSeq2(entriesSeq)
				proptest.Equal(t, "EntriesWithPrefix count", len(gotK), len(want))
				for i, k := range gotK {
					proptest.Equal(t, "EntriesWithPrefix val", gotV[i], want[encodeSliceKey(k)])
					if len(k) > 0 {
						k[0] = -888
					}
				}
				proptest.Equal(t, "KeysWithPrefix count", len(proptest.CollectSeq(keysSeq)), len(want))
				proptest.Equal(t, "ValuesWithPrefix count", len(proptest.CollectSeq(valsSeq)), len(want))
				_, _ = proptest.CollectSeq2Prefix(m.EntriesWithPrefix(savedP), 1)
				_ = proptest.CollectSeqPrefix(m.KeysWithPrefix(savedP), 1)
				_ = proptest.CollectSeqPrefix(m.ValuesWithPrefix(savedP), 1)

				// PrefixesOf snapshot, extrema, slice isolation, and break.
				q := keyGen.Draw(t, "q")
				savedQ := slices.Clone(q)
				prefSeq := m.PrefixesOf(q)
				if len(q) > 0 {
					q[0] = 777
				}
				var wantPre []entry
				for i := 0; i <= len(savedQ); i++ {
					if e, ok := model[encodeSliceKey(savedQ[:i])]; ok {
						wantPre = append(wantPre, e)
					}
				}
				gotPK, gotPV := proptest.CollectSeq2(prefSeq)
				proptest.Equal(t, "PrefixesOf count", len(gotPK), len(wantPre))
				for i, e := range wantPre {
					proptest.SliceEqual(t, "PrefixesOf key", gotPK[i], e.key)
					proptest.Equal(t, "PrefixesOf val", gotPV[i], e.val)
				}
				limit := rapid.IntRange(0, len(wantPre)+1).Draw(t, "limit")
				pkBreak, _ := proptest.CollectSeq2Prefix(m.PrefixesOf(savedQ), limit)
				proptest.Equal(t, "PrefixesOf break len", len(pkBreak), min(limit, len(wantPre)))

				sk, _, sok := m.ShortestPrefixOf(savedQ)
				lk, _, lok := m.LongestPrefixOf(savedQ)
				proptest.Equal(t, "Shortest ok", sok, len(wantPre) > 0)
				proptest.Equal(t, "Longest ok", lok, len(wantPre) > 0)
				if len(wantPre) > 0 {
					proptest.SliceEqual(t, "Shortest key", sk, wantPre[0].key)
					proptest.SliceEqual(t, "Longest key", lk, wantPre[len(wantPre)-1].key)
					if len(sk) > 0 {
						sk[0] = -555
					}
					if len(lk) > 0 {
						lk[0] = -666
					}
				}
			},
			"Clear": func(_ *rapid.T) {
				m.Clear()
				clear(model)
			},
		})
	})
}

func checkTrieSliceSetProperties(t *testing.T) {
	t.Helper()
	proptest.Check(t, "SliceSet/Bulk_ops_self_aliasing_extrema_String_and_early_break", func(t *rapid.T) {
		s := NewSliceSet[int]()
		model := make(map[string][]int)
		keyGen := genSmallIntSlice()

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertSliceMapInvariants(t, &s.m)
				proptest.Equal(t, "Size", s.Len(), len(model))
				proptest.Equal(t, "Empty", s.Len() == 0, len(model) == 0)
				proptest.True(t, "HasAll(self)", s.HasAll(s.All()))
				str := s.String()
				if len(model) == 0 {
					proptest.Equal(t, "empty String", str, "[]")
				} else {
					proptest.True(t, "String [...] format", strings.HasPrefix(str, "[") && strings.HasSuffix(str, "]"))
				}
			},
			"Add": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				s.Add(k)
				model[encodeSliceKey(k)] = slices.Clone(k)
			},
			"AddAll_and_self_AddAll": func(t *rapid.T) {
				ks := rapid.SliceOfN(keyGen, 0, 5).Draw(t, "ks")
				s.AddAll(slices.Values(ks))
				for _, k := range ks {
					model[encodeSliceKey(k)] = slices.Clone(k)
				}
				s.AddAll(s.All())
			},
			"RemoveElement": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				s.Delete(k)
				delete(model, encodeSliceKey(k))
			},
			"DeleteAll": func(t *rapid.T) {
				ks := rapid.SliceOfN(keyGen, 0, 5).Draw(t, "ks")
				s.DeleteAll(slices.Values(ks))
				for _, k := range ks {
					delete(model, encodeSliceKey(k))
				}
			},
			"DeleteFunc": func(t *rapid.T) {
				ks := rapid.SliceOfN(keyGen, 0, 5).Draw(t, "ks")
				drop := make(map[string]struct{}, len(ks))
				for _, k := range ks {
					drop[encodeSliceKey(k)] = struct{}{}
				}
				s.DeleteFunc(func(k []int) bool {
					_, ok := drop[encodeSliceKey(k)]
					return ok
				})
				for ek := range drop {
					delete(model, ek)
				}
			},
			"RetainFunc": func(t *rapid.T) {
				ks := rapid.SliceOfN(keyGen, 0, 6).Draw(t, "ks")
				keep := make(map[string]struct{}, len(ks))
				for _, k := range ks {
					keep[encodeSliceKey(k)] = struct{}{}
				}
				s.RetainFunc(func(k []int) bool {
					_, ok := keep[encodeSliceKey(k)]
					return ok
				})
				for ek := range model {
					if _, ok := keep[ek]; !ok {
						delete(model, ek)
					}
				}
			},
			"Intersect": func(t *rapid.T) {
				if rapid.Bool().Draw(t, "selfAlias") {
					s.Intersect(s)
					return
				}
				ks := rapid.SliceOfN(keyGen, 0, 6).Draw(t, "ks")
				keep := make(map[string]struct{}, len(ks))
				for _, k := range ks {
					keep[encodeSliceKey(k)] = struct{}{}
				}
				other := NewSliceSet[int]()
				other.AddAll(slices.Values(ks))
				s.Intersect(other)
				for ek := range model {
					if _, ok := keep[ek]; !ok {
						delete(model, ek)
					}
				}
			},
			"Union": func(t *rapid.T) {
				ks := rapid.SliceOfN(keyGen, 0, 5).Draw(t, "ks")
				other := NewSliceSet[int]()
				other.AddAll(slices.Values(ks))
				s.Union(other)
				for _, k := range ks {
					model[encodeSliceKey(k)] = slices.Clone(k)
				}
			},
			"Difference": func(t *rapid.T) {
				ks := rapid.SliceOfN(keyGen, 0, 5).Draw(t, "ks")
				other := NewSliceSet[int]()
				other.AddAll(slices.Values(ks))
				s.Difference(other)
				for _, k := range ks {
					delete(model, encodeSliceKey(k))
				}
			},
			"Prefix_Extrema_and_EarlyBreak": func(t *rapid.T) {
				q := keyGen.Draw(t, "q")
				var wantPre [][]int
				for i := 0; i <= len(q); i++ {
					if k, ok := model[encodeSliceKey(q[:i])]; ok {
						wantPre = append(wantPre, k)
					}
				}
				gotPre := proptest.CollectSeq(s.PrefixesOf(q))
				proptest.Equal(t, "PrefixesOf count", len(gotPre), len(wantPre))
				for i := range wantPre {
					proptest.SliceEqual(t, "PrefixesOf[i]", gotPre[i], wantPre[i])
				}
				sp, sok := s.ShortestPrefixOf(q)
				lp, lok := s.LongestPrefixOf(q)
				proptest.Equal(t, "Shortest ok", sok, len(wantPre) > 0)
				proptest.Equal(t, "Longest ok", lok, len(wantPre) > 0)
				if len(wantPre) > 0 {
					proptest.SliceEqual(t, "Shortest", sp, wantPre[0])
					proptest.SliceEqual(t, "Longest", lp, wantPre[len(wantPre)-1])
				}
				_ = proptest.CollectSeqPrefix(s.All(), 1)
				_ = proptest.CollectSeqPrefix(s.ElementsWithPrefix(q), 1)
				_ = proptest.CollectSeqPrefix(s.PrefixesOf(q), 1)
			},
			"SelfDeleteAll": func(_ *rapid.T) {
				s.DeleteAll(s.All())
				clear(model)
			},
		})
	})
}

func checkTrieIsomorphisms(t *testing.T) {
	t.Helper()
	proptest.Check(t, "Isomorphism/Four_way_Set_equivalence_including_UTF8_ordering", func(t *rapid.T) {
		hs := hashset.New[string]()
		lhs := linkedhashset.New[string]()
		ts := treeset.New[string]()
		trs := NewSet()
		keyGen := genUTF8Key()

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				n := ts.Len()
				proptest.Equal(t, "hs.Size", hs.Len(), n)
				proptest.Equal(t, "lhs.Size", lhs.Len(), n)
				proptest.Equal(t, "trs.Size", trs.Len(), n)
				proptest.True(t, "hs == trs members", hs.HasAll(trs.All()) && trs.HasAll(hs.All()))
				proptest.True(t, "lhs == trs members", lhs.HasAll(trs.All()) && trs.HasAll(lhs.All()))

				// TreeSet[string] and trie.Set iterate in UTF-8 byte order.
				proptest.SliceEqual(t, "TreeSet.All == trie.Set.All", proptest.CollectSeq(ts.All()), proptest.CollectSeq(trs.All()))
				proptest.Equal(t, "TreeSet.String == trie.Set.String", ts.String(), trs.String())
			},
			"Add": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				hs.Add(k)
				lhs.Add(k)
				ts.Add(k)
				trs.Add(k)
			},
			"AddAll": func(t *rapid.T) {
				ks := rapid.SliceOfN(keyGen, 0, 5).Draw(t, "ks")
				hs.AddAll(slices.Values(ks))
				lhs.AddAll(slices.Values(ks))
				ts.AddAll(slices.Values(ks))
				trs.AddAll(slices.Values(ks))
			},
			"RemoveElement": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				hs.Delete(k)
				lhs.Delete(k)
				ts.Delete(k)
				trs.Delete(k)
			},
			"Delete_smallest_TreeSet_vs_Trie": func(t *rapid.T) {
				if ts.Len() == 0 {
					return
				}
				gotTS, okTS := ts.PopFirst()
				proptest.True(t, "TreeSet.PopFirst ok", okTS)
				trs.Delete(gotTS)
				hs.Delete(gotTS)
				lhs.Delete(gotTS)
			},
			"Clear": func(_ *rapid.T) {
				hs.Clear()
				lhs.Clear()
				ts.Clear()
				trs.Clear()
			},
		})
	})

	proptest.Check(t, "Isomorphism/Three_way_Map_equivalence_including_UTF8_ordering", func(t *rapid.T) {
		lhm := linkedhashmap.New[string, int]()
		tm := treemap.New[string, int]()
		trm := NewMap[int]()
		keyGen := genUTF8Key()
		valGen := rapid.IntRange(-50, 50)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				n := tm.Len()
				proptest.Equal(t, "lhm.Size", lhm.Len(), n)
				proptest.Equal(t, "trm.Size", trm.Len(), n)

				// Both TreeMap[string, int] and trie.Map use UTF-8 byte order.
				tmK, tmV := proptest.CollectSeq2(tm.All())
				trK, trV := proptest.CollectSeq2(trm.All())
				proptest.SliceEqual(t, "TreeMap.All keys == trie.Map.All keys", tmK, trK)
				proptest.SliceEqual(t, "TreeMap.All vals == trie.Map.All vals", tmV, trV)
				proptest.Equal(t, "TreeMap.String == trie.Map.String", tm.String(), trm.String())
				for i, k := range tmK {
					lv, lok := lhm.Get(k)
					proptest.True(t, "lhm ContainsKey", lok)
					proptest.Equal(t, "lhm val", lv, tmV[i])
				}
			},
			"Put": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := valGen.Draw(t, "v")
				lhm.Set(k, v)
				tm.Set(k, v)
				trm.Set(k, v)
			},
			"Remove": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				lhm.Delete(k)
				tm.Delete(k)
				trm.Delete(k)
			},
			"Clear": func(_ *rapid.T) {
				lhm.Clear()
				tm.Clear()
				trm.Clear()
			},
		})
	})
}

func countStringPathHops[V any](root *stringNode[V], key string) (int64, bool, V) {
	var hops int64
	var zero V
	cur := root
	pos := 0
	for pos < len(key) {
		hops++
		idx, ok := findStringChild(cur.edgeByte, key[pos])
		if !ok {
			return hops, false, zero
		}
		child := cur.children[idx]
		if len(key)-pos < len(child.prefix) || key[pos:pos+len(child.prefix)] != child.prefix {
			return hops, false, zero
		}
		pos += len(child.prefix)
		cur = child
	}
	return hops, cur.hasValue, cur.value
}

func TestTrie_Complexity(t *testing.T) {
	sm := NewMap[int]()
	ss := NewSet()
	slm := NewSliceMap[int, int]()
	for i := range 2_000 {
		k := fmt.Sprintf("svc/v1/item/%08d", i)
		sm.Set(k, i)
		ss.Add(k)
		slm.Set([]int{1, i / 64, i % 64}, i)
	}

	probe := "svc/v1/item/00000500"
	probeSub := probe + "/sub"
	sliceProbe := []int{1, 5, 10}
	slicePrefix := []int{1, 5}
	var sink int
	var sinkStr string
	var sinkBool bool

	proptest.AssertZeroAllocs(t, "StringMap_Get_ContainsKey_HasPrefix", func() {
		sink, sinkBool = sm.Get(probe)
		sinkBool = sinkBool && sm.Has(probe) && sm.HasPrefix("svc/v1/")
	})
	proptest.AssertZeroAllocs(t, "StringMap_Longest_and_ShortestPrefix", func() {
		sinkStr, sink, sinkBool = sm.LongestPrefixOf(probeSub)
		_, _, _ = sm.ShortestPrefixOf(probeSub)
	})
	proptest.AssertZeroAllocs(t, "StringSet_Contains_Size_Empty", func() {
		sinkBool = ss.Has(probe) && ss.Len() != 0
		sink = ss.Len()
	})
	proptest.AssertZeroAllocs(t, "SliceMap_Get_ContainsKey_HasPrefix", func() {
		sink, sinkBool = slm.Get(sliceProbe)
		sinkBool = sinkBool && slm.Has(sliceProbe) && slm.HasPrefix(slicePrefix)
	})
	if !sinkBool {
		t.Fatal("expected SliceMap hit for probe and prefix")
	}
	proptest.AssertZeroAllocsIter(t, "StringMap_Values_EarlyBreak", func() int {
		cnt := 0
		for v := range sm.Values() {
			sink = v
			cnt++
			break
		}
		return cnt
	})
	proptest.AssertZeroAllocsIter(t, "SliceMap_Values_EarlyBreak", func() int {
		cnt := 0
		for v := range slm.Values() {
			sink = v
			cnt++
			break
		}
		return cnt
	})
	_, _, _ = sink, sinkStr, sinkBool

	// Lookup hops equal len(key) regardless of whether Size() is 10 or 50,000.
	small := NewMap[int]()
	large := NewMap[int]()
	for i := range 10 {
		small.Set(fmt.Sprintf("svc/v1/item/%08d", i), i)
	}
	for i := range 50_000 {
		large.Set(fmt.Sprintf("svc/v1/item/%08d", i), i)
	}
	target := "svc/v1/item/00000007"
	hopsSmall, foundSmall, valSmall := countStringPathHops(small.root, target)
	hopsLarge, foundLarge, valLarge := countStringPathHops(large.root, target)
	if !foundSmall || valSmall != 7 || !foundLarge || valLarge != 7 {
		t.Fatalf("path walk failed to find target: small=(%v,%d) large=(%v,%d)", foundSmall, valSmall, foundLarge, valLarge)
	}
	if v, ok := small.Get(target); !ok || v != 7 {
		t.Fatalf("small.Get(%q) = (%d, %v), want (7, true)", target, v, ok)
	}
	if v, ok := large.Get(target); !ok || v != 7 {
		t.Fatalf("large.Get(%q) = (%d, %v), want (7, true)", target, v, ok)
	}
	if hopsSmall > 2 || hopsLarge > 6 {
		t.Fatalf("radix path compression exceeded hop bounds: small=%d (max 2) large=%d (max 6)", hopsSmall, hopsLarge)
	}
}

func TestTrie_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	var sinkBool bool

	// Fixed key length (m=20): Get and HasPrefix stay O(1) in entry count N.
	proptest.AssertBigO(t, "StringMap_Get_FixedKeyLen20", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		m := NewMap[int]()
		keys := make([]string, n)
		for i := range n {
			k := fmt.Sprintf("svc/v1/item/%08d", i)
			keys[i] = k
			m.Set(k, i)
		}
		return func(iters int) {
			for i := range iters {
				v, _ := m.Get(keys[i%n])
				sink = v
			}
		}
	})

	proptest.AssertBigO(t, "StringMap_HasPrefix_FixedLen", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		m := NewMap[int]()
		for i := range n {
			m.Set(fmt.Sprintf("svc/v1/item/%08d", i), i)
		}
		return func(iters int) {
			for range iters {
				sinkBool = m.HasPrefix("svc/v1/item/")
			}
		}
	})

	// Varying key length m: Get scales linearly O(m) with key length.
	keyLengths := []int{64, 256, 1024, 4096, 16384}
	proptest.AssertBigO(t, "StringMap_Get_ByKeyLength", proptest.BigON, keyLengths, func(mLen int) func(int) {
		tr := NewMap[int]()
		key := strings.Repeat("a", mLen)
		tr.Set(key, 1)
		return func(iters int) {
			for range iters {
				v, _ := tr.Get(key)
				sink = v
			}
		}
	})
	_, _ = sink, sinkBool
}

func fuzzKey(b []byte) string {
	out := make([]byte, len(b))
	for i, c := range b {
		out[i] = 'a' + (c % 4)
	}
	return string(out)
}

func stringMapFuzzSeeds() [][]byte {
	return [][]byte{
		{0, 2, 0, 1, 7, 0, 3, 0, 1, 2, 9, 2, 1, 0, 3, 3, 0, 1, 2},
		{0, 1, 0, 3, 1, 0, 4, 2, 0, 1, 1, 1, 0},
	}
}

func runStringMapFuzzScript(t *testing.T, script []byte, opsSeen *[5]bool) {
	t.Helper()
	if len(script) > 256 {
		script = script[:256]
	}
	m := NewMap[int]()
	model := make(map[string]int)
	ops := 0
	for i := 0; i < len(script) && ops < 64; ops++ {
		op := script[i] % 5
		i++
		if i >= len(script) {
			break
		}
		kLen := int(script[i]) % 6
		i++
		if i+kLen > len(script) {
			break
		}
		if opsSeen != nil {
			opsSeen[op] = true
		}
		k := fuzzKey(script[i : i+kLen])
		i += kLen
		switch op {
		case 0: // Set
			v := i
			m.Set(k, v)
			model[k] = v
		case 1: // Delete
			m.Delete(k)
			delete(model, k)
		case 2: // DeletePrefix
			m.DeletePrefix(k)
			for mk := range model {
				if strings.HasPrefix(mk, k) {
					delete(model, mk)
				}
			}
		case 3: // Prefix queries
			wantHasPrefix := false
			wantPrefKeys := 0
			for mk := range model {
				if strings.HasPrefix(mk, k) {
					wantHasPrefix = true
					wantPrefKeys++
				}
			}
			if m.HasPrefix(k) != wantHasPrefix {
				t.Fatalf("HasPrefix(%q) mismatch", k)
			}
			if got := len(slices.Collect(m.KeysWithPrefix(k))); got != wantPrefKeys {
				t.Fatalf("KeysWithPrefix(%q) len=%d want %d", k, got, wantPrefKeys)
			}
		case 4: // Longest/Shortest/PrefixesOf
			var wantL, wantS string
			hasL, hasS := false, false
			wantCount := 0
			for mk := range model {
				if strings.HasPrefix(k, mk) {
					wantCount++
					if !hasL || len(mk) > len(wantL) {
						wantL, hasL = mk, true
					}
					if !hasS || len(mk) < len(wantS) {
						wantS, hasS = mk, true
					}
				}
			}
			gl, gv, okL := m.LongestPrefixOf(k)
			if okL != hasL || (okL && (gl != wantL || gv != model[wantL])) {
				t.Fatalf("LongestPrefixOf(%q) mismatch", k)
			}
			gs, sv, okS := m.ShortestPrefixOf(k)
			if okS != hasS || (okS && (gs != wantS || sv != model[wantS])) {
				t.Fatalf("ShortestPrefixOf(%q) mismatch", k)
			}
			pCount := 0
			for pk, pv := range m.PrefixesOf(k) {
				if !strings.HasPrefix(k, pk) || model[pk] != pv {
					t.Fatalf("PrefixesOf(%q) invalid pair %q:%d", k, pk, pv)
				}
				pCount++
			}
			if pCount != wantCount {
				t.Fatalf("PrefixesOf(%q) count=%d want %d", k, pCount, wantCount)
			}
		}
		if m.Len() != len(model) {
			t.Fatalf("Len=%d want %d", m.Len(), len(model))
		}
		got, ok := m.Get(k)
		want, wantOK := model[k]
		if ok != wantOK || got != want {
			t.Fatalf("Get(%q) = (%d,%v), want (%d,%v)", k, got, ok, want, wantOK)
		}
	}
}

func FuzzStringMap(f *testing.F) {
	for _, s := range stringMapFuzzSeeds() {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, script []byte) {
		runStringMapFuzzScript(t, script, nil)
	})
}

func TestFuzzStringMap_SeedsCoverAllOpcodes(t *testing.T) {
	t.Parallel()
	var seen [5]bool
	for _, s := range stringMapFuzzSeeds() {
		runStringMapFuzzScript(t, s, &seen)
	}
	for op, ok := range seen {
		if !ok {
			t.Fatalf("FuzzStringMap seed corpus missed opcode %d", op)
		}
	}
}

func sliceMapFuzzSeeds() [][]byte {
	return [][]byte{
		{0, 2, 0, 1, 0, 3, 0, 1, 2, 2, 1, 0, 3, 3, 0, 1, 2},
		{0, 0, 2, 0, 1, 1, 1, 2},
	}
}

func runSliceMapFuzzScript(t *testing.T, script []byte, opsSeen *[4]bool) {
	t.Helper()
	if len(script) > 256 {
		script = script[:256]
	}
	m := NewSliceMap[byte, int]()
	model := make(map[string]int)
	ops := 0
	for i := 0; i < len(script) && ops < 64; ops++ {
		op := script[i] % 4
		i++
		if i >= len(script) {
			break
		}
		kLen := int(script[i]) % 6
		i++
		if i+kLen > len(script) {
			break
		}
		if opsSeen != nil {
			opsSeen[op] = true
		}
		kb := make([]byte, kLen)
		for j := range kLen {
			kb[j] = script[i+j] % 4
		}
		i += kLen
		ks := string(kb)
		switch op {
		case 0:
			m.Set(kb, ops)
			model[ks] = ops
		case 1:
			m.Delete(kb)
			delete(model, ks)
		case 2:
			m.DeletePrefix(kb)
			for mk := range model {
				if strings.HasPrefix(mk, ks) {
					delete(model, mk)
				}
			}
		case 3:
			wantHas := false
			for mk := range model {
				if strings.HasPrefix(mk, ks) {
					wantHas = true
					break
				}
			}
			if m.HasPrefix(kb) != wantHas {
				t.Fatalf("HasPrefix mismatch")
			}
		}
		if m.Len() != len(model) {
			t.Fatalf("Len=%d want %d", m.Len(), len(model))
		}
		got, ok := m.Get(kb)
		want, wantOK := model[ks]
		if ok != wantOK || got != want {
			t.Fatalf("Get mismatch: got=(%d,%v) want=(%d,%v)", got, ok, want, wantOK)
		}
	}
}

func FuzzSliceMap(f *testing.F) {
	for _, s := range sliceMapFuzzSeeds() {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, script []byte) {
		runSliceMapFuzzScript(t, script, nil)
	})
}

func TestFuzzSliceMap_SeedsCoverAllOpcodes(t *testing.T) {
	t.Parallel()
	var seen [4]bool
	for _, s := range sliceMapFuzzSeeds() {
		runSliceMapFuzzScript(t, s, &seen)
	}
	for op, ok := range seen {
		if !ok {
			t.Fatalf("FuzzSliceMap seed corpus missed opcode %d", op)
		}
	}
}

func TestString_BytesMethods_Properties(t *testing.T) {
	t.Parallel()
	proptest.Check(t, "String_BytesMethods_Match_StringMethods", func(t *rapid.T) {
		m := NewMap[int]()
		s := NewSet()
		keys := rapid.SliceOfN(genUTF8Key(), 0, 25).Draw(t, "keys")
		for i, k := range keys {
			m.Set(k, i+1)
			s.Add(k)
		}
		queries := rapid.SliceOfN(genUTF8Key(), 1, 20).Draw(t, "queries")
		for _, q := range queries {
			qb := []byte(q)
			gv, gok := m.Get(q)
			bv, bok := m.GetBytes(qb)
			proptest.Equal(t, "GetBytes ok", bok, gok)
			proptest.Equal(t, "GetBytes val", bv, gv)
			proptest.Equal(t, "Map.HasBytes", m.HasBytes(qb), m.Has(q))
			proptest.Equal(t, "Set.HasBytes", s.HasBytes(qb), s.Has(q))
			proptest.Equal(t, "Map.HasPrefixBytes", m.HasPrefixBytes(qb), m.HasPrefix(q))
			proptest.Equal(t, "Set.HasPrefixBytes", s.HasPrefixBytes(qb), s.HasPrefix(q))

			lk, lv, lok := m.LongestPrefixOf(q)
			lbk, lbv, lbok := m.LongestPrefixOfBytes(qb)
			proptest.Equal(t, "Map.LongestPrefixOfBytes ok", lbok, lok)
			proptest.Equal(t, "Map.LongestPrefixOfBytes key", string(lbk), lk)
			proptest.Equal(t, "Map.LongestPrefixOfBytes val", lbv, lv)

			sk, sv, sok := m.ShortestPrefixOf(q)
			sbk, sbv, sbok := m.ShortestPrefixOfBytes(qb)
			proptest.Equal(t, "Map.ShortestPrefixOfBytes ok", sbok, sok)
			proptest.Equal(t, "Map.ShortestPrefixOfBytes key", string(sbk), sk)
			proptest.Equal(t, "Map.ShortestPrefixOfBytes val", sbv, sv)

			slk, slok := s.LongestPrefixOf(q)
			slbk, slbok := s.LongestPrefixOfBytes(qb)
			proptest.Equal(t, "Set.LongestPrefixOfBytes ok", slbok, slok)
			proptest.Equal(t, "Set.LongestPrefixOfBytes key", string(slbk), slk)

			ssk, ssok := s.ShortestPrefixOf(q)
			ssbk, ssbok := s.ShortestPrefixOfBytes(qb)
			proptest.Equal(t, "Set.ShortestPrefixOfBytes ok", ssbok, ssok)
			proptest.Equal(t, "Set.ShortestPrefixOfBytes key", string(ssbk), ssk)
		}
	})
}
