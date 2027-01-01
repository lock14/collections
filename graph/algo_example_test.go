package graph_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/graph"
)

func ExampleDirected_TopologicalSort() {
	g := graph.NewDirected[string]()
	g.AddEdge("parse", "typecheck")
	g.AddEdge("typecheck", "compile")
	order, ok := g.TopologicalSort()
	fmt.Println(ok, order)
	// Output:
	// true [parse typecheck compile]
}

func ExampleDirected_FindCycle() {
	g := graph.NewDirected[string]()
	g.AddEdge("a", "b")
	g.AddEdge("b", "a")
	cycle, ok := g.FindCycle()
	fmt.Printf("found: %v, len: %d, closed: %v\n", ok, len(cycle), cycle[0] == cycle[len(cycle)-1])
	// Output:
	// found: true, len: 3, closed: true
}

func ExampleDirected_ShortestPath() {
	g := graph.NewDirected[string]()
	g.AddEdge("a", "b")
	g.AddEdge("b", "c")
	path, ok := g.ShortestPath("a", "c")
	fmt.Println(ok, path)
	// Output:
	// true [a b c]
}

func ExampleDirected_Reachable() {
	g := graph.NewDirected[string]()
	g.AddEdge("a", "b")
	g.AddEdge("b", "c")
	r := g.Reachable("a")
	slices.Sort(r)
	fmt.Println(r)
	// Output:
	// [a b c]
}

func ExampleDirected_Ancestors() {
	g := graph.NewDirected[string]()
	g.AddEdge("a", "b")
	g.AddEdge("b", "c")
	anc := g.Ancestors("c")
	slices.Sort(anc)
	fmt.Println(anc)
	// Output:
	// [a b c]
}

func ExampleUndirected_ConnectedComponents() {
	g := graph.NewUndirected[string]()
	g.AddEdge("a", "b")
	g.AddEdge("c", "d")
	fmt.Println(len(g.ConnectedComponents()))
	// Output:
	// 2
}

func ExampleUndirected_ShortestPath() {
	g := graph.NewUndirected[string]()
	g.AddEdge("a", "b")
	g.AddEdge("b", "c")
	g.AddEdge("a", "c")
	path, ok := g.ShortestPath("a", "c")
	fmt.Println(ok, path)
	// Output:
	// true [a c]
}

func ExampleDirected_StronglyConnectedComponents() {
	g := graph.NewDirected[string]()
	g.AddEdge("a", "b")
	g.AddEdge("b", "a")
	g.AddEdge("b", "c")
	fmt.Println(len(g.StronglyConnectedComponents()))
	// Output:
	// 2
}

func ExampleUndirected_Reachable() {
	g := graph.NewUndirected[string]()
	g.AddEdge("a", "b")
	g.AddEdge("b", "c")
	r := g.Reachable("a")
	slices.Sort(r)
	fmt.Println(r)
	// Output:
	// [a b c]
}
