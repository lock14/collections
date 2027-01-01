package trie_test

import (
	"fmt"
	"maps"
	"slices"

	"github.com/lock14/collections/trie"
)

func ExampleNewMap() {
	m := trie.NewMap[int]()
	m.Set("apple", 1)
	m.Set("app", 2)
	m.Set("ape", 3)
	m.Set("bat", 4)
	v, ok := m.Get("app")
	fmt.Printf("Get('app'): %d, %v\nSize: %d\n", v, ok, m.Len())
	// Output:
	// Get('app'): 2, true
	// Size: 4
}

func ExampleNewSet() {
	s := trie.NewSet()
	s.Add("go")
	s.Add("golang")
	s.Add("gopher")
	s.Add("rust")
	fmt.Println("Has prefix 'go':", s.HasPrefix("go"))
	for elem := range s.ElementsWithPrefix("go") {
		fmt.Println("-", elem)
	}
	// Output:
	// Has prefix 'go': true
	// - go
	// - golang
	// - gopher
}

func ExampleNewSliceMap() {
	m := trie.NewSliceMap[byte, string]()
	m.Set([]byte{192, 168, 0, 1}, "router")
	m.Set([]byte{192, 168, 0, 100}, "laptop")
	k, v, ok := m.LongestPrefixOf([]byte{192, 168, 0, 100, 255})
	fmt.Printf("Matched: %v -> %s (found: %v)\n", k, v, ok)
	// Output:
	// Matched: [192 168 0 100] -> laptop (found: true)
}

func ExampleNewSliceSet() {
	s := trie.NewSliceSet[string]()
	s.Add([]string{"usr", "local"})
	s.Add([]string{"usr", "local", "bin"})
	longest, ok := s.LongestPrefixOf([]string{"usr", "local", "bin", "go"})
	fmt.Println(longest, ok)
	// Output:
	// [usr local bin] true
}

func ExampleStringMap_Set() {
	m := trie.NewMap[int]()
	m.Set("a", 1)
	m.Set("b", 2)
	fmt.Println(m)
	// Output:
	// map[a:1 b:2]
}

func ExampleStringMap_SetAll() {
	m := trie.NewMap[int]()
	m.SetAll(maps.All(map[string]int{"a": 1, "b": 2}))
	fmt.Println(m)
	// Output:
	// map[a:1 b:2]
}

func ExampleStringMap_Get() {
	m := trie.NewMap[int]()
	m.Set("k", 42)
	fmt.Println(m.Get("k"))
	// Output:
	// 42 true
}

func ExampleStringMap_Has() {
	m := trie.NewMap[int]()
	m.Set("k", 1)
	fmt.Printf("has k: %v, has x: %v\n", m.Has("k"), m.Has("x"))
	// Output:
	// has k: true, has x: false
}

func ExampleStringMap_Delete() {
	m := trie.NewMap[int]()
	m.Set("a", 1)
	m.Set("b", 2)
	m.Delete("a")
	fmt.Println(m)
	// Output:
	// map[b:2]
}

func ExampleStringMap_DeletePrefix() {
	m := trie.NewMap[int]()
	m.Set("tmp/a", 1)
	m.Set("tmp/b", 2)
	m.Set("var/log", 3)
	m.DeletePrefix("tmp/")
	fmt.Println(m)
	// Output:
	// map[var/log:3]
}

func ExampleStringMap_Clear() {
	m := trie.NewMap[int]()
	m.Set("a", 1)
	m.Clear()
	fmt.Println(m.Len(), m)
	// Output:
	// 0 map[]
}

func ExampleStringMap_Len() {
	m := trie.NewMap[int]()
	m.Set("a", 1)
	m.Set("b", 2)
	fmt.Println(m.Len())
	// Output:
	// 2
}

func ExampleStringMap_All() {
	m := trie.NewMap[int]()
	m.Set("a", 1)
	m.Set("b", 2)
	for k, v := range m.All() {
		fmt.Printf("%s:%d\n", k, v)
	}
	// Output:
	// a:1
	// b:2
}

func ExampleStringMap_Keys() {
	m := trie.NewMap[int]()
	m.Set("b", 2)
	m.Set("a", 1)
	fmt.Println(slices.Collect(m.Keys()))
	// Output:
	// [a b]
}

func ExampleStringMap_Values() {
	m := trie.NewMap[int]()
	m.Set("b", 2)
	m.Set("a", 1)
	fmt.Println(slices.Collect(m.Values()))
	// Output:
	// [1 2]
}

func ExampleStringMap_HasPrefix() {
	m := trie.NewMap[int]()
	m.Set("alpha", 1)
	fmt.Printf("prefix al: %v, prefix ga: %v\n", m.HasPrefix("al"), m.HasPrefix("ga"))
	// Output:
	// prefix al: true, prefix ga: false
}

func ExampleStringMap_KeysWithPrefix() {
	m := trie.NewMap[int]()
	m.Set("ape", 1)
	m.Set("app", 2)
	m.Set("bat", 3)
	fmt.Println(slices.Collect(m.KeysWithPrefix("ap")))
	// Output:
	// [ape app]
}

func ExampleStringMap_ValuesWithPrefix() {
	m := trie.NewMap[int]()
	m.Set("app", 1)
	m.Set("apple", 2)
	m.Set("bat", 3)
	fmt.Println(slices.Collect(m.ValuesWithPrefix("app")))
	// Output:
	// [1 2]
}

func ExampleStringMap_EntriesWithPrefix() {
	m := trie.NewMap[int]()
	m.Set("app", 1)
	m.Set("apple", 2)
	m.Set("bat", 3)
	for k, v := range m.EntriesWithPrefix("app") {
		fmt.Printf("%s:%d\n", k, v)
	}
	// Output:
	// app:1
	// apple:2
}

func ExampleStringMap_LongestPrefixOf() {
	m := trie.NewMap[int]()
	m.Set("/api/", 1)
	m.Set("/api/v1/users", 2)
	fmt.Println(m.LongestPrefixOf("/api/v1/users/42"))
	// Output:
	// /api/v1/users 2 true
}

func ExampleStringMap_ShortestPrefixOf() {
	m := trie.NewMap[string]()
	m.Set("/api", "root")
	m.Set("/api/v1", "v1")
	fmt.Println(m.ShortestPrefixOf("/api/v1/items"))
	// Output:
	// /api root true
}

func ExampleStringMap_PrefixesOf() {
	m := trie.NewMap[int]()
	m.Set("a", 1)
	m.Set("ab", 2)
	for k, v := range m.PrefixesOf("abc") {
		fmt.Printf("%s:%d\n", k, v)
	}
	// Output:
	// a:1
	// ab:2
}

func ExampleStringMap_String() {
	m := trie.NewMap[int]()
	m.Set("a", 1)
	fmt.Println(m.String())
	// Output:
	// map[a:1]
}

func ExampleStringSet_Add() {
	s := trie.NewSet()
	s.Add("go")
	fmt.Println(s)
	// Output:
	// [go]
}

func ExampleStringSet_AddAll() {
	s := trie.NewSet()
	s.AddAll(slices.Values([]string{"b", "a"}))
	fmt.Println(s)
	// Output:
	// [a b]
}

func ExampleStringSet_Delete() {
	s := trie.NewSet()
	s.AddAll(slices.Values([]string{"a", "b"}))
	s.Delete("a")
	fmt.Println(s)
	// Output:
	// [b]
}

func ExampleStringSet_DeleteAll() {
	s := trie.NewSet()
	s.AddAll(slices.Values([]string{"a", "b", "c"}))
	s.DeleteAll(slices.Values([]string{"b"}))
	fmt.Println(s)
	// Output:
	// [a c]
}

func ExampleStringSet_DeleteFunc() {
	s := trie.NewSet()
	s.AddAll(slices.Values([]string{"a", "bb", "ccc"}))
	s.DeleteFunc(func(v string) bool { return len(v) == 2 })
	fmt.Println(s)
	// Output:
	// [a ccc]
}

func ExampleStringSet_RetainFunc() {
	s := trie.NewSet()
	s.AddAll(slices.Values([]string{"a", "bb", "ccc"}))
	s.RetainFunc(func(v string) bool { return len(v) >= 2 })
	fmt.Println(s)
	// Output:
	// [bb ccc]
}

func ExampleStringSet_Union() {
	a := trie.NewSet()
	a.Add("a")
	b := trie.NewSet()
	b.Add("b")
	a.Union(b)
	fmt.Println(a)
	// Output:
	// [a b]
}

func ExampleStringSet_Intersect() {
	a := trie.NewSet()
	a.AddAll(slices.Values([]string{"a", "b"}))
	b := trie.NewSet()
	b.AddAll(slices.Values([]string{"b", "c"}))
	a.Intersect(b)
	fmt.Println(a)
	// Output:
	// [b]
}

func ExampleStringSet_Difference() {
	a := trie.NewSet()
	a.AddAll(slices.Values([]string{"a", "b"}))
	b := trie.NewSet()
	b.Add("b")
	a.Difference(b)
	fmt.Println(a)
	// Output:
	// [a]
}

func ExampleStringSet_Equal() {
	a := trie.NewSet()
	a.AddAll(slices.Values([]string{"a", "b"}))
	b := trie.NewSet()
	b.AddAll(slices.Values([]string{"b", "a"}))
	c := trie.NewSet()
	c.Add("a")
	fmt.Printf("a==b: %v, a==c: %v\n", a.Equal(b), a.Equal(c))
	// Output:
	// a==b: true, a==c: false
}

func ExampleStringSet_DeletePrefix() {
	s := trie.NewSet()
	s.Add("tmp/a")
	s.Add("var/log")
	s.DeletePrefix("tmp/")
	fmt.Println(s)
	// Output:
	// [var/log]
}

func ExampleStringSet_Clear() {
	s := trie.NewSet()
	s.Add("a")
	s.Clear()
	fmt.Println(s.Len(), s)
	// Output:
	// 0 []
}

func ExampleStringSet_Has() {
	s := trie.NewSet()
	s.Add("a")
	fmt.Printf("has a: %v, has b: %v\n", s.Has("a"), s.Has("b"))
	// Output:
	// has a: true, has b: false
}

func ExampleStringSet_HasAll() {
	s := trie.NewSet()
	s.AddAll(slices.Values([]string{"a", "b", "c"}))
	fmt.Printf("has {a,c}: %v, has {a,d}: %v\n",
		s.HasAll(slices.Values([]string{"a", "c"})),
		s.HasAll(slices.Values([]string{"a", "d"})))
	// Output:
	// has {a,c}: true, has {a,d}: false
}

func ExampleStringSet_Len() {
	s := trie.NewSet()
	s.Add("a")
	fmt.Println(s.Len())
	// Output:
	// 1
}

func ExampleStringSet_All() {
	s := trie.NewSet()
	s.AddAll(slices.Values([]string{"b", "a"}))
	fmt.Println(slices.Collect(s.All()))
	// Output:
	// [a b]
}

func ExampleStringSet_HasPrefix() {
	s := trie.NewSet()
	s.Add("alpha")
	fmt.Printf("prefix al: %v, prefix zz: %v\n", s.HasPrefix("al"), s.HasPrefix("zz"))
	// Output:
	// prefix al: true, prefix zz: false
}

func ExampleStringSet_ElementsWithPrefix() {
	s := trie.NewSet()
	s.AddAll(slices.Values([]string{"app", "apple", "bat"}))
	fmt.Println(slices.Collect(s.ElementsWithPrefix("app")))
	// Output:
	// [app apple]
}

func ExampleStringSet_LongestPrefixOf() {
	s := trie.NewSet()
	s.AddAll(slices.Values([]string{"a", "ab"}))
	fmt.Println(s.LongestPrefixOf("abc"))
	// Output:
	// ab true
}

func ExampleStringSet_ShortestPrefixOf() {
	s := trie.NewSet()
	s.AddAll(slices.Values([]string{"a", "ab"}))
	fmt.Println(s.ShortestPrefixOf("abc"))
	// Output:
	// a true
}

func ExampleStringSet_PrefixesOf() {
	s := trie.NewSet()
	s.AddAll(slices.Values([]string{"a", "ab"}))
	fmt.Println(slices.Collect(s.PrefixesOf("abc")))
	// Output:
	// [a ab]
}

func ExampleStringSet_String() {
	s := trie.NewSet()
	s.Add("a")
	fmt.Println(s.String())
	// Output:
	// [a]
}

func ExampleSliceMap_Set() {
	m := trie.NewSliceMap[int, string]()
	m.Set([]int{1, 2}, "a")
	fmt.Println(m)
	// Output:
	// map[[1 2]:a]
}

func ExampleSliceMap_SetAll() {
	m := trie.NewSliceMap[int, int]()
	src := trie.NewSliceMap[int, int]()
	src.Set([]int{1}, 10)
	m.SetAll(src.All())
	fmt.Println(m)
	// Output:
	// map[[1]:10]
}

func ExampleSliceMap_Get() {
	m := trie.NewSliceMap[int, string]()
	m.Set([]int{1, 2}, "ok")
	fmt.Println(m.Get([]int{1, 2}))
	// Output:
	// ok true
}

func ExampleSliceMap_Has() {
	m := trie.NewSliceMap[int, int]()
	m.Set([]int{1}, 1)
	fmt.Printf("has [1]: %v, has [2]: %v\n", m.Has([]int{1}), m.Has([]int{2}))
	// Output:
	// has [1]: true, has [2]: false
}

func ExampleSliceMap_Delete() {
	m := trie.NewSliceMap[int, int]()
	m.Set([]int{1}, 1)
	m.Delete([]int{1})
	fmt.Println(m.Len())
	// Output:
	// 0
}

func ExampleSliceMap_DeletePrefix() {
	m := trie.NewSliceMap[int, int]()
	m.Set([]int{1, 2}, 1)
	m.Set([]int{2, 3}, 2)
	m.DeletePrefix([]int{1})
	fmt.Println(m)
	// Output:
	// map[[2 3]:2]
}

func ExampleSliceMap_Clear() {
	m := trie.NewSliceMap[int, int]()
	m.Set([]int{1}, 1)
	m.Clear()
	fmt.Println(m.Len())
	// Output:
	// 0
}

func ExampleSliceMap_Len() {
	m := trie.NewSliceMap[int, int]()
	m.Set([]int{1}, 1)
	fmt.Println(m.Len())
	// Output:
	// 1
}

func ExampleSliceMap_All() {
	m := trie.NewSliceMap[int, int]()
	m.Set([]int{1}, 10)
	m.Set([]int{2}, 20)
	for k, v := range m.All() {
		fmt.Printf("%v:%d\n", k, v)
	}
	// Unordered output:
	// [1]:10
	// [2]:20
}

func ExampleSliceMap_Keys() {
	m := trie.NewSliceMap[int, int]()
	m.Set([]int{1}, 10)
	m.Set([]int{2}, 20)
	for k := range m.Keys() {
		fmt.Println(k)
	}
	// Unordered output:
	// [1]
	// [2]
}

func ExampleSliceMap_Values() {
	m := trie.NewSliceMap[int, int]()
	m.Set([]int{1}, 10)
	m.Set([]int{2}, 20)
	for v := range m.Values() {
		fmt.Println(v)
	}
	// Unordered output:
	// 10
	// 20
}

func ExampleSliceMap_HasPrefix() {
	m := trie.NewSliceMap[int, int]()
	m.Set([]int{1, 2}, 1)
	fmt.Printf("prefix [1]: %v, prefix [9]: %v\n", m.HasPrefix([]int{1}), m.HasPrefix([]int{9}))
	// Output:
	// prefix [1]: true, prefix [9]: false
}

func ExampleSliceMap_KeysWithPrefix() {
	m := trie.NewSliceMap[string, int]()
	m.Set([]string{"svc", "api"}, 1)
	m.Set([]string{"svc", "api", "v1"}, 2)
	m.Set([]string{"db", "main"}, 3)
	for k := range m.KeysWithPrefix([]string{"svc"}) {
		fmt.Println(k)
	}
	// Unordered output:
	// [svc api]
	// [svc api v1]
}

func ExampleSliceMap_ValuesWithPrefix() {
	m := trie.NewSliceMap[int, string]()
	m.Set([]int{1, 2}, "a")
	m.Set([]int{1, 3}, "b")
	m.Set([]int{2}, "c")
	for v := range m.ValuesWithPrefix([]int{1}) {
		fmt.Println(v)
	}
	// Unordered output:
	// a
	// b
}

func ExampleSliceMap_EntriesWithPrefix() {
	m := trie.NewSliceMap[int, string]()
	m.Set([]int{1, 2}, "a")
	m.Set([]int{2}, "b")
	for k, v := range m.EntriesWithPrefix([]int{1}) {
		fmt.Printf("%v:%s\n", k, v)
	}
	// Output:
	// [1 2]:a
}

func ExampleSliceMap_LongestPrefixOf() {
	m := trie.NewSliceMap[int, string]()
	m.Set([]int{1}, "a")
	m.Set([]int{1, 2}, "b")
	fmt.Println(m.LongestPrefixOf([]int{1, 2, 3}))
	// Output:
	// [1 2] b true
}

func ExampleSliceMap_ShortestPrefixOf() {
	m := trie.NewSliceMap[int, string]()
	m.Set([]int{1}, "a")
	m.Set([]int{1, 2}, "b")
	fmt.Println(m.ShortestPrefixOf([]int{1, 2, 3}))
	// Output:
	// [1] a true
}

func ExampleSliceMap_PrefixesOf() {
	m := trie.NewSliceMap[int, string]()
	m.Set([]int{1}, "a")
	m.Set([]int{1, 2}, "b")
	for k, v := range m.PrefixesOf([]int{1, 2, 3}) {
		fmt.Printf("%v:%s\n", k, v)
	}
	// Output:
	// [1]:a
	// [1 2]:b
}

func ExampleSliceMap_String() {
	m := trie.NewSliceMap[int, int]()
	m.Set([]int{1}, 2)
	fmt.Println(m.String())
	// Output:
	// map[[1]:2]
}

func ExampleSliceSet_Add() {
	s := trie.NewSliceSet[int]()
	s.Add([]int{1, 2})
	fmt.Println(s)
	// Output:
	// [[1 2]]
}

func ExampleSliceSet_AddAll() {
	s := trie.NewSliceSet[int]()
	s.AddAll(slices.Values([][]int{{1}, {2}}))
	fmt.Println(s.Len())
	// Output:
	// 2
}

func ExampleSliceSet_Delete() {
	s := trie.NewSliceSet[int]()
	s.Add([]int{1})
	s.Delete([]int{1})
	fmt.Println(s.Len())
	// Output:
	// 0
}

func ExampleSliceSet_DeleteAll() {
	s := trie.NewSliceSet[int]()
	s.AddAll(slices.Values([][]int{{1}, {2}}))
	s.DeleteAll(slices.Values([][]int{{1}}))
	fmt.Println(s)
	// Output:
	// [[2]]
}

func ExampleSliceSet_DeleteFunc() {
	s := trie.NewSliceSet[int]()
	s.AddAll(slices.Values([][]int{{1}, {1, 2}}))
	s.DeleteFunc(func(k []int) bool { return len(k) == 2 })
	fmt.Println(s)
	// Output:
	// [[1]]
}

func ExampleSliceSet_RetainFunc() {
	s := trie.NewSliceSet[int]()
	s.AddAll(slices.Values([][]int{{1}, {1, 2}}))
	s.RetainFunc(func(k []int) bool { return len(k) == 2 })
	fmt.Println(s)
	// Output:
	// [[1 2]]
}

func ExampleSliceSet_Union() {
	a := trie.NewSliceSet[int]()
	a.Add([]int{1})
	b := trie.NewSliceSet[int]()
	b.Add([]int{2})
	a.Union(b)
	fmt.Println(a.Len())
	// Output:
	// 2
}

func ExampleSliceSet_Intersect() {
	a := trie.NewSliceSet[int]()
	a.AddAll(slices.Values([][]int{{1}, {2}}))
	b := trie.NewSliceSet[int]()
	b.Add([]int{2})
	a.Intersect(b)
	fmt.Println(a)
	// Output:
	// [[2]]
}

func ExampleSliceSet_Difference() {
	a := trie.NewSliceSet[int]()
	a.AddAll(slices.Values([][]int{{1}, {2}}))
	b := trie.NewSliceSet[int]()
	b.Add([]int{2})
	a.Difference(b)
	fmt.Println(a)
	// Output:
	// [[1]]
}

func ExampleSliceSet_Equal() {
	a := trie.NewSliceSet[int]()
	a.AddAll(slices.Values([][]int{{1}, {2}}))
	b := trie.NewSliceSet[int]()
	b.AddAll(slices.Values([][]int{{2}, {1}}))
	c := trie.NewSliceSet[int]()
	c.Add([]int{1})
	fmt.Printf("a==b: %v, a==c: %v\n", a.Equal(b), a.Equal(c))
	// Output:
	// a==b: true, a==c: false
}

func ExampleSliceSet_DeletePrefix() {
	s := trie.NewSliceSet[int]()
	s.Add([]int{1, 2})
	s.Add([]int{2, 3})
	s.DeletePrefix([]int{1})
	fmt.Println(s)
	// Output:
	// [[2 3]]
}

func ExampleSliceSet_Clear() {
	s := trie.NewSliceSet[int]()
	s.Add([]int{1})
	s.Clear()
	fmt.Println(s.Len())
	// Output:
	// 0
}

func ExampleSliceSet_Has() {
	s := trie.NewSliceSet[int]()
	s.Add([]int{1})
	fmt.Printf("has [1]: %v, has [2]: %v\n", s.Has([]int{1}), s.Has([]int{2}))
	// Output:
	// has [1]: true, has [2]: false
}

func ExampleSliceSet_HasAll() {
	s := trie.NewSliceSet[int]()
	s.AddAll(slices.Values([][]int{{1}, {2}}))
	fmt.Printf("has {[1]}: %v, has {[3]}: %v\n",
		s.HasAll(slices.Values([][]int{{1}})),
		s.HasAll(slices.Values([][]int{{3}})))
	// Output:
	// has {[1]}: true, has {[3]}: false
}

func ExampleSliceSet_Len() {
	s := trie.NewSliceSet[int]()
	s.Add([]int{1})
	fmt.Println(s.Len())
	// Output:
	// 1
}

func ExampleSliceSet_All() {
	s := trie.NewSliceSet[int]()
	s.AddAll(slices.Values([][]int{{1}, {2}}))
	for elem := range s.All() {
		fmt.Println(elem)
	}
	// Unordered output:
	// [1]
	// [2]
}

func ExampleSliceSet_HasPrefix() {
	s := trie.NewSliceSet[int]()
	s.Add([]int{1, 2})
	fmt.Printf("prefix [1]: %v, prefix [9]: %v\n", s.HasPrefix([]int{1}), s.HasPrefix([]int{9}))
	// Output:
	// prefix [1]: true, prefix [9]: false
}

func ExampleSliceSet_ElementsWithPrefix() {
	s := trie.NewSliceSet[int]()
	s.Add([]int{10, 0})
	s.Add([]int{10, 1})
	s.Add([]int{192, 168})
	for elem := range s.ElementsWithPrefix([]int{10}) {
		fmt.Println(elem)
	}
	// Unordered output:
	// [10 0]
	// [10 1]
}

func ExampleSliceSet_LongestPrefixOf() {
	s := trie.NewSliceSet[int]()
	s.AddAll(slices.Values([][]int{{1}, {1, 2}}))
	fmt.Println(s.LongestPrefixOf([]int{1, 2, 3}))
	// Output:
	// [1 2] true
}

func ExampleSliceSet_ShortestPrefixOf() {
	s := trie.NewSliceSet[int]()
	s.AddAll(slices.Values([][]int{{1}, {1, 2}}))
	fmt.Println(s.ShortestPrefixOf([]int{1, 2, 3}))
	// Output:
	// [1] true
}

func ExampleSliceSet_PrefixesOf() {
	s := trie.NewSliceSet[int]()
	s.AddAll(slices.Values([][]int{{1}, {1, 2}}))
	for elem := range s.PrefixesOf([]int{1, 2, 3}) {
		fmt.Println(elem)
	}
	// Output:
	// [1]
	// [1 2]
}

func ExampleSliceSet_String() {
	s := trie.NewSliceSet[int]()
	s.Add([]int{1})
	fmt.Println(s.String())
	// Output:
	// [[1]]
}

func ExampleStringMap_GetBytes() {
	m := trie.NewMap[int]()
	m.Set("apple", 7)
	v, ok := m.GetBytes([]byte("apple"))
	fmt.Println(v, ok)
	// Output:
	// 7 true
}

func ExampleStringMap_HasBytes() {
	m := trie.NewMap[int]()
	m.Set("apple", 7)
	fmt.Println("apple:", m.HasBytes([]byte("apple")), "pear:", m.HasBytes([]byte("pear")))
	// Output:
	// apple: true pear: false
}

func ExampleStringMap_HasPrefixBytes() {
	m := trie.NewMap[int]()
	m.Set("apple", 7)
	fmt.Println("app:", m.HasPrefixBytes([]byte("app")), "ban:", m.HasPrefixBytes([]byte("ban")))
	// Output:
	// app: true ban: false
}

func ExampleStringMap_LongestPrefixOfBytes() {
	m := trie.NewMap[int]()
	m.Set("app", 1)
	m.Set("apple", 2)
	k, v, ok := m.LongestPrefixOfBytes([]byte("applepie"))
	fmt.Println(string(k), v, ok)
	// Output:
	// apple 2 true
}

func ExampleStringMap_ShortestPrefixOfBytes() {
	m := trie.NewMap[int]()
	m.Set("app", 1)
	m.Set("apple", 2)
	k, v, ok := m.ShortestPrefixOfBytes([]byte("applepie"))
	fmt.Println(string(k), v, ok)
	// Output:
	// app 1 true
}

func ExampleStringSet_HasBytes() {
	s := trie.NewSet()
	s.Add("go")
	fmt.Println("go:", s.HasBytes([]byte("go")), "rust:", s.HasBytes([]byte("rust")))
	// Output:
	// go: true rust: false
}

func ExampleStringSet_HasPrefixBytes() {
	s := trie.NewSet()
	s.Add("golang")
	fmt.Println("go:", s.HasPrefixBytes([]byte("go")), "rs:", s.HasPrefixBytes([]byte("rs")))
	// Output:
	// go: true rs: false
}

func ExampleStringSet_LongestPrefixOfBytes() {
	s := trie.NewSet()
	s.Add("app")
	s.Add("apple")
	k, ok := s.LongestPrefixOfBytes([]byte("applepie"))
	fmt.Println(string(k), ok)
	// Output:
	// apple true
}

func ExampleStringSet_ShortestPrefixOfBytes() {
	s := trie.NewSet()
	s.Add("app")
	s.Add("apple")
	k, ok := s.ShortestPrefixOfBytes([]byte("applepie"))
	fmt.Println(string(k), ok)
	// Output:
	// app true
}
