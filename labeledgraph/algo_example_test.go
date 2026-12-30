package labeledgraph_test

import (
	"fmt"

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
