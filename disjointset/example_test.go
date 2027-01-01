package disjointset_test

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/lock14/collections/disjointset"
)

func ExampleDisjointSet_kruskalMST() {
	// Kruskal's Minimum Spanning Tree sorts edges by ascending weight and
	// accepts each edge only when Union merges two distinct components.
	type edge struct {
		u, v   string
		weight int
	}
	edges := []edge{
		{"A", "B", 4},
		{"A", "C", 2},
		{"B", "C", 1},
		{"B", "D", 5},
		{"C", "D", 8},
	}
	slices.SortFunc(edges, func(a, b edge) int {
		return cmp.Compare(a.weight, b.weight)
	})

	d := disjointset.New[string]()
	total := 0
	for _, e := range edges {
		if d.Union(e.u, e.v) {
			total += e.weight
			fmt.Printf("%s-%s (%d)\n", e.u, e.v, e.weight)
		}
	}
	fmt.Println("total cost:", total)
	// Output:
	// B-C (1)
	// A-C (2)
	// B-D (5)
	// total cost: 8
}

func ExampleDisjointSet_connectedComponents() {
	// Track connected service clusters and detect redundant (cycle-forming)
	// edges using Union's boolean return value.
	d := disjointset.New[string]()
	edges := [][2]string{
		{"api", "auth"},
		{"auth", "db"},
		{"api", "db"}, // Redundant edge closes a cycle.
		{"worker", "queue"},
	}
	for _, e := range edges {
		merged := d.Union(e[0], e[1])
		if !merged {
			fmt.Printf("cycle edge: %s-%s\n", e[0], e[1])
		}
	}
	size, _ := d.SetSize("api")
	fmt.Println("components:", d.SetCount(), "api cluster size:", size)
	// Output:
	// cycle edge: api-db
	// components: 2 api cluster size: 3
}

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

func ExampleNew() {
	d := disjointset.New[int]()
	d.Add(1)
	d.Add(2)
	fmt.Println(d.Len(), d.SetCount())
	// Output:
	// 2 2
}

func ExampleWithCapacity() {
	d := disjointset.New[int](disjointset.WithCapacity(32))
	d.Add(1)
	fmt.Println(d)
	// Output:
	// [1]
}

func ExampleDisjointSet_Add() {
	d := disjointset.New[string]()
	fmt.Printf("first: %v, duplicate: %v, set: %s\n", d.Add("a"), d.Add("a"), d)
	// Output:
	// first: true, duplicate: false, set: [a]
}

func ExampleDisjointSet_AddAll() {
	d := disjointset.New[string]()
	d.AddAll(slices.Values([]string{"a", "b", "a"}))
	fmt.Println(d.Len(), d.SetCount())
	// Output:
	// 2 2
}

func ExampleDisjointSet_Union() {
	d := disjointset.New[int]()
	fmt.Println("union(1,2):", d.Union(1, 2))
	fmt.Println("union(2,3):", d.Union(2, 3))
	fmt.Println("union(1,3):", d.Union(1, 3))
	// Output:
	// union(1,2): true
	// union(2,3): true
	// union(1,3): false
}

func ExampleDisjointSet_Find() {
	d := disjointset.New[string]()
	d.Union("a", "b")
	ra, okA := d.Find("a")
	rb, okB := d.Find("b")
	_, okC := d.Find("c")
	fmt.Printf("same root: %v, found c: %v\n", okA && okB && ra == rb, okC)
	// Output:
	// same root: true, found c: false
}

func ExampleDisjointSet_Connected() {
	d := disjointset.New[string]()
	d.Union("node-1", "node-2")
	fmt.Printf("1-2: %v, 1-3: %v\n",
		d.Connected("node-1", "node-2"), d.Connected("node-1", "node-3"))
	// Output:
	// 1-2: true, 1-3: false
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

func ExampleDisjointSet_Has() {
	d := disjointset.New[string]()
	d.Add("a")
	fmt.Printf("a: %v, b: %v\n", d.Has("a"), d.Has("b"))
	// Output:
	// a: true, b: false
}

func ExampleDisjointSet_Len() {
	d := disjointset.New[int]()
	d.Union(1, 2)
	fmt.Println(d.Len())
	// Output:
	// 2
}

func ExampleDisjointSet_SetCount() {
	d := disjointset.New[int]()
	d.Union(1, 2)
	d.Add(3)
	fmt.Println(d.SetCount())
	// Output:
	// 2
}

func ExampleDisjointSet_Clear() {
	d := disjointset.New[int]()
	d.Union(1, 2)
	d.Clear()
	fmt.Println(d.Len(), d.SetCount(), d)
	// Output:
	// 0 0 []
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

func ExampleDisjointSet_String() {
	d := disjointset.New[int]()
	d.AddAll(slices.Values([]int{1, 2, 3}))
	fmt.Println(d.String())
	// Output:
	// [1 2 3]
}
