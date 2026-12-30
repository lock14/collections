package disjointset_test

import (
	"fmt"

	"github.com/lock14/collections/disjointset"
)

func Example() {
	d := disjointset.New[string]()
	d.Union("svc-a", "svc-b")
	d.Union("svc-b", "svc-c")
	d.Add("svc-d")

	fmt.Println("sets:", d.SetCount())
	fmt.Println("a-c connected:", d.Connected("svc-a", "svc-c"))
	fmt.Println("a-d connected:", d.Connected("svc-a", "svc-d"))
	// Output:
	// sets: 2
	// a-c connected: true
	// a-d connected: false
}

func ExampleDisjointSet_SetSize() {
	d := disjointset.New[int]()
	d.Union(1, 2)
	d.Union(2, 3)

	size, ok := d.SetSize(1)
	fmt.Println(size, ok)
	// Output:
	// 3 true
}
