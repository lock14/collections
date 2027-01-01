package linkedhashmap_test

import (
	"fmt"

	"github.com/lock14/collections/linkedhashmap"
)

func ExampleLinkedHashMap() {
	// LinkedHashMap is a hash map that preserves insertion order.
	m := linkedhashmap.New[string, string]()

	m.Set("First", "A")
	m.Set("Second", "B")
	m.Set("Third", "C")

	// Updating an existing key does not change its position in insertion
	// order.
	m.Set("First", "A+")

	fmt.Println("Iterating over LinkedHashMap:")
	for k, v := range m.All() {
		fmt.Printf("- %s: %s\n", k, v)
	}

	// Output:
	// Iterating over LinkedHashMap:
	// - First: A+
	// - Second: B
	// - Third: C
}

func ExampleLinkedHashMap_lruCache() {
	// A LinkedHashMap can be used as an LRU cache by configuring it with
	// WithAccessOrder and WithMaxElements (or via NewLRU).
	cache := linkedhashmap.New[int, string](
		linkedhashmap.WithAccessOrder(),
		linkedhashmap.WithMaxElements(3),
	)

	cache.Set(1, "one")
	cache.Set(2, "two")
	cache.Set(3, "three")

	// Accessing 1 moves it to the end (most recently used).
	_, _ = cache.Get(1)

	// Inserting 4 evicts the eldest element (which is now 2).
	cache.Set(4, "four")

	for k, v := range cache.All() {
		fmt.Printf("%d: %s\n", k, v)
	}

	// Output:
	// 3: three
	// 1: one
	// 4: four
}

func ExampleNew() {
	m := linkedhashmap.New[string, int]()
	m.Set("first", 1)
	m.Set("second", 2)
	fmt.Println(m)
	// Output:
	// map[first:1 second:2]
}

func ExampleNewLRU() {
	m := linkedhashmap.NewLRU[string, int](2)
	m.Set("a", 1)
	m.Set("b", 2)
	m.Set("c", 3)
	fmt.Println(m)
	// Output:
	// map[b:2 c:3]
}

func ExampleWithCapacity() {
	m := linkedhashmap.New[string, int](linkedhashmap.WithCapacity(16))
	m.Set("k", 1)
	fmt.Println(m)
	// Output:
	// map[k:1]
}

func ExampleWithInsertionOrder() {
	m := linkedhashmap.New[string, int](linkedhashmap.WithInsertionOrder())
	m.Set("a", 1)
	m.Set("b", 2)
	_, _ = m.Get("a")
	fmt.Println(m)
	// Output:
	// map[a:1 b:2]
}

func ExampleWithAccessOrder() {
	m := linkedhashmap.New[string, int](linkedhashmap.WithAccessOrder())
	m.Set("a", 1)
	m.Set("b", 2)
	_, _ = m.Get("a")
	fmt.Println(m)
	// Output:
	// map[b:2 a:1]
}

func ExampleWithMaxElements() {
	m := linkedhashmap.New[string, int](linkedhashmap.WithMaxElements(2))
	m.Set("a", 1)
	m.Set("b", 2)
	m.Set("c", 3)
	fmt.Println(m)
	// Output:
	// map[b:2 c:3]
}

func ExampleLinkedHashMap_Set() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	fmt.Println(m)
	// Output:
	// map[a:1 b:2]
}

func ExampleLinkedHashMap_SetAll() {
	src := linkedhashmap.New[string, int]()
	src.Set("a", 1)
	src.Set("b", 2)
	dst := linkedhashmap.New[string, int]()
	dst.SetAll(src.All())
	fmt.Println(dst)
	// Output:
	// map[a:1 b:2]
}

func ExampleLinkedHashMap_SetFirst() {
	m := linkedhashmap.New[string, int]()
	m.Set("b", 2)
	m.SetFirst("a", 1)
	fmt.Println(m)
	// Output:
	// map[a:1 b:2]
}

func ExampleLinkedHashMap_SetLast() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	m.SetLast("b", 2)
	fmt.Println(m)
	// Output:
	// map[a:1 b:2]
}

func ExampleLinkedHashMap_Get() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	fmt.Println(m.Get("a"))
	// Output:
	// 1 true
}

func ExampleLinkedHashMap_Has() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	fmt.Printf("a: %v, b: %v\n", m.Has("a"), m.Has("b"))
	// Output:
	// a: true, b: false
}

func ExampleLinkedHashMap_Delete() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	m.Delete("a")
	fmt.Println(m)
	// Output:
	// map[b:2]
}

func ExampleLinkedHashMap_First() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	fmt.Println(m.First())
	// Output:
	// a 1 true
}

func ExampleLinkedHashMap_Last() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	fmt.Println(m.Last())
	// Output:
	// b 2 true
}

func ExampleLinkedHashMap_PopFirst() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	k, v, ok := m.PopFirst()
	fmt.Println(k, v, ok, m)
	// Output:
	// a 1 true map[b:2]
}

func ExampleLinkedHashMap_PopLast() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	k, v, ok := m.PopLast()
	fmt.Println(k, v, ok, m)
	// Output:
	// b 2 true map[a:1]
}

func ExampleLinkedHashMap_Len() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	fmt.Println(m.Len())
	// Output:
	// 1
}

func ExampleLinkedHashMap_Clear() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	m.Clear()
	fmt.Println(m.Len(), m)
	// Output:
	// 0 map[]
}

func ExampleLinkedHashMap_All() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	for k, v := range m.All() {
		fmt.Printf("%s=%d\n", k, v)
	}
	// Output:
	// a=1
	// b=2
}

func ExampleLinkedHashMap_Keys() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	for k := range m.Keys() {
		fmt.Println(k)
	}
	// Output:
	// a
	// b
}

func ExampleLinkedHashMap_Values() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	for v := range m.Values() {
		fmt.Println(v)
	}
	// Output:
	// 1
	// 2
}

func ExampleLinkedHashMap_Backward() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	for k, v := range m.Backward() {
		fmt.Printf("%s=%d\n", k, v)
	}
	// Output:
	// b=2
	// a=1
}

func ExampleLinkedHashMap_BackwardKeys() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	for k := range m.BackwardKeys() {
		fmt.Println(k)
	}
	// Output:
	// b
	// a
}

func ExampleLinkedHashMap_BackwardValues() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	for v := range m.BackwardValues() {
		fmt.Println(v)
	}
	// Output:
	// 2
	// 1
}

func ExampleLinkedHashMap_String() {
	m := linkedhashmap.New[string, int]()
	m.Set("a", 1)
	fmt.Println(m.String())
	// Output:
	// map[a:1]
}

func ExampleLinkedHashMap_Peek() {
	m := linkedhashmap.NewLRU[string, int](2)
	m.Set("a", 1)
	m.Set("b", 2)
	v, ok := m.Peek("a")
	first, _, _ := m.First()
	fmt.Println(v, ok, first)
	// Output:
	// 1 true a
}

func ExampleLinkedHashMap_SetEvict() {
	m := linkedhashmap.NewLRU[string, int](2)
	m.Set("a", 1)
	m.Set("b", 2)
	ek, ev, evicted := m.SetEvict("c", 3)
	fmt.Println(ek, ev, evicted)
	// Output:
	// a 1 true
}
