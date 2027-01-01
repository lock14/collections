package bimap_test

import (
	"fmt"
	"maps"

	"github.com/lock14/collections/bimap"
)

func ExampleBiMap_stringInterner() {
	// Assign stable integer IDs to unique symbol names with O(1) lookup in
	// both directions.
	intern := bimap.New[int, string]()
	intern.Set(1, "SELECT")
	intern.Set(2, "FROM")
	intern.Set(3, "WHERE")

	sym, _ := intern.Get(2)
	id, _ := intern.GetKey("WHERE")
	fmt.Printf("id=2 -> %s, WHERE -> %d\n", sym, id)

	// Reassigning a value atomically displaces its previous key to preserve
	// the 1-to-1 bijection.
	intern.Set(10, "SELECT")
	fmt.Println("old id 1 present:", intern.Has(1), "len:", intern.Len())
	// Output:
	// id=2 -> FROM, WHERE -> 3
	// old id 1 present: false len: 3
}

func Example() {
	m := bimap.New[int, string]()
	m.Set(1, "alpha")
	m.Set(2, "beta")

	name, _ := m.Get(1)
	id, _ := m.GetKey("beta")
	fmt.Println(name, id)
	// Output:
	// alpha 2
}

func ExampleNew() {
	m := bimap.New[string, int]()
	m.Set("one", 1)
	fmt.Println(m)
	// Output:
	// map[one:1]
}

func ExampleWithCapacity() {
	m := bimap.New[int, string](bimap.WithCapacity(32))
	m.Set(1, "one")
	fmt.Println(m.Len())
	// Output:
	// 1
}

func ExampleBiMap_Set() {
	m := bimap.New[int, string]()
	m.Set(1, "alpha")
	m.Set(2, "alpha") // displaces (1, "alpha")

	fmt.Printf("len=%d has1=%v has2=%v\n", m.Len(), m.Has(1), m.Has(2))
	// Output:
	// len=1 has1=false has2=true
}

func ExampleBiMap_SetAll() {
	m := bimap.New[string, int]()
	m.SetAll(maps.All(map[string]int{"a": 1, "b": 2}))
	fmt.Println(m.Len())
	// Output:
	// 2
}

func ExampleBiMap_Get() {
	m := bimap.New[string, int]()
	m.Set("ok", 200)
	fmt.Println(m.Get("ok"))
	// Output:
	// 200 true
}

func ExampleBiMap_GetKey() {
	m := bimap.New[string, int]()
	m.Set("ok", 200)

	k, ok := m.GetKey(200)
	fmt.Println(k, ok)
	// Output:
	// ok true
}

func ExampleBiMap_Has() {
	m := bimap.New[string, int]()
	m.Set("ok", 200)
	fmt.Printf("ok: %v, missing: %v\n", m.Has("ok"), m.Has("missing"))
	// Output:
	// ok: true, missing: false
}

func ExampleBiMap_HasValue() {
	m := bimap.New[string, int]()
	m.Set("ok", 200)
	fmt.Printf("200: %v, 404: %v\n", m.HasValue(200), m.HasValue(404))
	// Output:
	// 200: true, 404: false
}

func ExampleBiMap_Delete() {
	m := bimap.New[string, int]()
	m.Set("ok", 200)
	m.Delete("ok")
	fmt.Println(m.Len(), m.HasValue(200))
	// Output:
	// 0 false
}

func ExampleBiMap_DeleteValue() {
	m := bimap.New[string, int]()
	m.Set("ok", 200)
	m.DeleteValue(200)

	fmt.Println(m.Len(), m.Has("ok"))
	// Output:
	// 0 false
}

func ExampleBiMap_Len() {
	m := bimap.New[int, string]()
	m.Set(1, "one")
	fmt.Println(m.Len())
	// Output:
	// 1
}

func ExampleBiMap_Clear() {
	m := bimap.New[int, string]()
	m.Set(1, "one")
	m.Clear()
	fmt.Println(m.Len(), m)
	// Output:
	// 0 map[]
}

func ExampleBiMap_Clone() {
	m := bimap.New[int, string]()
	m.Set(1, "one")
	cp := m.Clone()
	cp.Set(2, "two")

	fmt.Println(m.Len(), cp.Len())
	// Output:
	// 1 2
}

func ExampleBiMap_All() {
	m := bimap.New[string, int]()
	m.Set("x", 10)
	m.Set("y", 20)

	for k, v := range m.All() {
		fmt.Printf("%s=%d\n", k, v)
	}
	// Unordered output:
	// x=10
	// y=20
}

func ExampleBiMap_Keys() {
	m := bimap.New[string, int]()
	m.Set("x", 10)
	m.Set("y", 20)
	for k := range m.Keys() {
		fmt.Println(k)
	}
	// Unordered output:
	// x
	// y
}

func ExampleBiMap_Values() {
	m := bimap.New[string, int]()
	m.Set("x", 10)
	m.Set("y", 20)
	for v := range m.Values() {
		fmt.Println(v)
	}
	// Unordered output:
	// 10
	// 20
}

func ExampleBiMap_String() {
	m := bimap.New[string, int]()
	m.Set("x", 10)
	fmt.Println(m.String())
	// Output:
	// map[x:10]
}
