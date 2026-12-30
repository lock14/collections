package bimap_test

import (
	"fmt"

	"github.com/lock14/collections/bimap"
)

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

func ExampleBiMap_Set() {
	m := bimap.New[int, string]()
	m.Set(1, "alpha")
	m.Set(2, "alpha") // displaces (1, "alpha")

	fmt.Println(m.Len(), m.Has(1), m.Has(2))
	// Output:
	// 1 false true
}

func ExampleBiMap_GetKey() {
	m := bimap.New[string, int]()
	m.Set("ok", 200)

	k, ok := m.GetKey(200)
	fmt.Println(k, ok, m.HasValue(404))
	// Output:
	// ok true false
}

func ExampleBiMap_DeleteValue() {
	m := bimap.New[string, int]()
	m.Set("ok", 200)
	m.DeleteValue(200)

	fmt.Println(m.Len(), m.Has("ok"))
	// Output:
	// 0 false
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
