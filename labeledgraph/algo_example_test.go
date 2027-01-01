package labeledgraph_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/labeledgraph"
)

func ExampleShortestPathDirected() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("a", "b", 10)
	g.AddEdge("a", "c", 2)
	g.AddEdge("c", "b", 3)
	path, dist, ok := labeledgraph.ShortestPathDirected(g, "a", "b", func(w int) int { return w })
	fmt.Println(ok, dist, path)
	// Output:
	// true 5 [a c b]
}

func ExampleShortestPathUndirected() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("a", "b", 10)
	g.AddEdge("a", "c", 2)
	g.AddEdge("c", "b", 3)
	path, dist, ok := labeledgraph.ShortestPathUndirected(g, "a", "b", func(w int) int { return w })
	fmt.Println(ok, dist, path)
	// Output:
	// true 5 [a c b]
}

func ExampleDirected_TopologicalSort() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("parse", "typecheck", 1)
	g.AddEdge("typecheck", "compile", 2)
	order, ok := g.TopologicalSort()
	fmt.Println(ok, order)
	// Output:
	// true [parse typecheck compile]
}

func ExampleDirected_FindCycle() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("a", "b", 1)
	g.AddEdge("b", "a", 1)
	cycle, ok := g.FindCycle()
	fmt.Printf("found: %v, len: %d, closed: %v\n", ok, len(cycle), cycle[0] == cycle[len(cycle)-1])
	// Output:
	// found: true, len: 3, closed: true
}

func ExampleDirected_StronglyConnectedComponents() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("a", "b", 1)
	g.AddEdge("b", "a", 1)
	g.AddEdge("b", "c", 1)
	fmt.Println(len(g.StronglyConnectedComponents()))
	// Output:
	// 2
}

func ExampleDirected_Reachable() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("a", "b", 1)
	g.AddEdge("b", "c", 1)
	r := g.Reachable("a")
	slices.Sort(r)
	fmt.Println(r)
	// Output:
	// [a b c]
}

func ExampleDirected_Ancestors() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("a", "b", 1)
	g.AddEdge("b", "c", 1)
	anc := g.Ancestors("c")
	slices.Sort(anc)
	fmt.Println(anc)
	// Output:
	// [a b c]
}

func ExampleUndirected_ConnectedComponents() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("a", "b", 1)
	g.AddEdge("c", "d", 1)
	fmt.Println(len(g.ConnectedComponents()))
	// Output:
	// 2
}

func ExampleUndirected_Reachable() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("a", "b", 1)
	g.AddEdge("b", "c", 1)
	r := g.Reachable("a")
	slices.Sort(r)
	fmt.Println(r)
	// Output:
	// [a b c]
}
