package hashmap_test

import (
	"fmt"

	"github.com/lock14/collections/hashmap"
)

func ExampleNew() {
	m := hashmap.New[string, int]()
	m.Set("apples", 3)
	m.Set("oranges", 5)

	for k, v := range m.All() {
		fmt.Printf("%s=%d\n", k, v)
	}
	// Unordered output:
	// apples=3
	// oranges=5
}
