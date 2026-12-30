package hashmap_test

import (
	"fmt"

	"github.com/lock14/collections/hashmap"
)

func ExampleHashMap_groupBy() {
	// Group records by category using HashMap.Get and HashMap.Set.
	items := []struct{ category, name string }{
		{"fruit", "apple"},
		{"veg", "carrot"},
		{"fruit", "banana"},
	}
	groups := hashmap.New[string, []string]()
	for _, item := range items {
		cur, _ := groups.Get(item.category)
		groups.Set(item.category, append(cur, item.name))
	}
	for k, v := range groups.All() {
		fmt.Printf("%s: %v\n", k, v)
	}
	// Unordered output:
	// fruit: [apple banana]
	// veg: [carrot]
}

func ExampleHashMap() {
	// HashMap provides O(1) average time complexity for key-value lookups.
	m := hashmap.New[string, int]()

	m.Set("Alice", 25)
	m.Set("Bob", 30)
	m.Set("Charlie", 35)

	age, ok := m.Get("Bob")
	fmt.Printf("Bob: %d (found: %t)\n", age, ok)

	// Update an existing key.
	m.Set("Alice", 26)

	for k, v := range m.All() {
		fmt.Printf("Entry %s: %d\n", k, v)
	}

	// Unordered output:
	// Bob: 30 (found: true)
	// Entry Alice: 26
	// Entry Bob: 30
	// Entry Charlie: 35
}

func ExampleNew() {
	m := hashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	fmt.Println(m.Len())
	// Output:
	// 2
}

func ExampleWrap() {
	raw := map[string]int{"a": 1}
	m := hashmap.Wrap(raw)
	m.Set("b", 2)
	fmt.Println(m.Len(), raw["b"])
	// Output:
	// 2 2
}

func ExampleWithCapacity() {
	m := hashmap.New[string, int](hashmap.WithCapacity(32))
	m.Set("k", 42)
	v, ok := m.Get("k")
	fmt.Println(v, ok)
	// Output:
	// 42 true
}

func ExampleHashMap_Set() {
	m := hashmap.New[string, int]()
	m.Set("k", 1)
	m.Set("k", 2)
	v, _ := m.Get("k")
	fmt.Println(v)
	// Output:
	// 2
}

func ExampleHashMap_SetAll() {
	src := hashmap.New[string, int]()
	src.Set("a", 1)
	src.Set("b", 2)
	dst := hashmap.New[string, int]()
	dst.SetAll(src.All())
	fmt.Println(dst.Len())
	// Output:
	// 2
}

func ExampleHashMap_Get() {
	m := hashmap.New[string, int]()
	m.Set("answer", 42)
	v, ok := m.Get("answer")
	_, missing := m.Get("none")
	fmt.Println(v, ok, missing)
	// Output:
	// 42 true false
}

func ExampleHashMap_Has() {
	m := hashmap.New[string, int]()
	m.Set("a", 1)
	fmt.Println(m.Has("a"), m.Has("b"))
	// Output:
	// true false
}

func ExampleHashMap_Delete() {
	m := hashmap.New[string, int]()
	m.Set("a", 1)
	m.Delete("a")
	m.Delete("missing")
	fmt.Println(m.Len())
	// Output:
	// 0
}

func ExampleHashMap_Len() {
	m := hashmap.New[string, int]()
	m.Set("a", 1)
	fmt.Println(m.Len())
	// Output:
	// 1
}

func ExampleHashMap_Clear() {
	m := hashmap.New[string, int]()
	m.Set("a", 1)
	m.Clear()
	fmt.Println(m.Len(), m)
	// Output:
	// 0 map[]
}

func ExampleHashMap_All() {
	m := hashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	for k, v := range m.All() {
		fmt.Printf("%s=%d\n", k, v)
	}
	// Unordered output:
	// a=1
	// b=2
}

func ExampleHashMap_Keys() {
	m := hashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	for k := range m.Keys() {
		fmt.Println(k)
	}
	// Unordered output:
	// a
	// b
}

func ExampleHashMap_Values() {
	m := hashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	for v := range m.Values() {
		fmt.Println(v)
	}
	// Unordered output:
	// 1
	// 2
}

func ExampleHashMap_String() {
	m := hashmap.New[string, int]()
	m.Set("a", 1)
	fmt.Println(m.String())
	// Output:
	// map[a:1]
}
