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
