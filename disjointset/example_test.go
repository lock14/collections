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

func ExampleDisjointSet_Union() {
	d := disjointset.New[int]()
	fmt.Println(d.Union(1, 2))
	fmt.Println(d.Union(2, 3))
	fmt.Println(d.Union(1, 3))
	// Output:
	// true
	// true
	// false
}

func ExampleDisjointSet_Find() {
	d := disjointset.New[string]()
	d.Union("a", "b")
	ra, okA := d.Find("a")
	rb, okB := d.Find("b")
	_, okC := d.Find("c")
	fmt.Println(okA && okB && ra == rb, okC)
	// Output:
	// true false
}

func ExampleDisjointSet_Connected() {
	d := disjointset.New[string]()
	d.Union("node-1", "node-2")
	fmt.Println(d.Connected("node-1", "node-2"), d.Connected("node-1", "node-3"))
	// Output:
	// true false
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

func ExampleDisjointSet_All() {
	d := disjointset.New[string]()
	d.Add("a")
	d.Add("b")
	d.Add("c")
	for elem := range d.All() {
		fmt.Println(elem)
	}
	// Output:
	// a
	// b
	// c
}
