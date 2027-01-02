package labeledgraph_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/labeledgraph"
)

func ExampleShortestPathDirected() {
	// Compute the lowest-latency route across weighted directed links.
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 10)
	g.AddEdge("A", "C", 2)
	g.AddEdge("C", "E", 3)
	g.AddEdge("E", "B", 1)

	path, total, ok := labeledgraph.ShortestPathDirected(
		g, "A", "B", func(ms int) int { return ms },
	)
	fmt.Printf("found: %v, total latency: %dms, path: %v\n", ok, total, path)
	// Output:
	// found: true, total latency: 6ms, path: [A C E B]
}

func ExampleShortestPathUndirected() {
	// Compute the shortest distance across symmetric weighted road segments.
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("north", "south", 20)
	g.AddEdge("north", "central", 6)
	g.AddEdge("central", "south", 7)

	path, dist, ok := labeledgraph.ShortestPathUndirected(
		g, "north", "south", func(km int) int { return km },
	)
	fmt.Printf("found: %v, distance: %dkm, path: %v\n", ok, dist, path)
	// Output:
	// found: true, distance: 13km, path: [north central south]
}

func ExampleDirected_TopologicalSort() {
	// Order a weighted build graph and inspect cycles and components.
	dag := labeledgraph.NewDirected[string, int]()
	dag.AddEdge("parse", "typecheck", 10)
	dag.AddEdge("typecheck", "compile", 40)
	order, acyclic := dag.TopologicalSort()

	cyclic := labeledgraph.NewDirected[string, int]()
	cyclic.AddEdge("svc-a", "svc-b", 5)
	cyclic.AddEdge("svc-b", "svc-a", 5)
	cyclic.AddEdge("svc-b", "store", 2)
	cycle, hasCycle := cyclic.FindCycle()
	sccs := cyclic.StronglyConnectedComponents()

	fmt.Printf("dag acyclic: %v, order: %v\n", acyclic, order)
	fmt.Printf("cycle found: %v, len: %d, closed: %v, sccs: %d\n",
		hasCycle, len(cycle), cycle[0] == cycle[len(cycle)-1], len(sccs))
	// Output:
	// dag acyclic: true, order: [parse typecheck compile]
	// cycle found: true, len: 3, closed: true, sccs: 2
}

func ExampleDirected_Reachable() {
	// Trace downstream reachable services and upstream ancestors.
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("db", "api", 4)
	g.AddEdge("api", "web", 8)
	g.AddEdge("api", "worker", 3)

	down := g.Reachable("db")
	up := g.Ancestors("web")
	slices.Sort(down)
	slices.Sort(up)

	fmt.Printf("downstream of db: %v\n", down)
	fmt.Printf("upstream of web: %v\n", up)
	// Output:
	// downstream of db: [api db web worker]
	// upstream of web: [api db web]
}

func ExampleUndirected_ConnectedComponents() {
	// Identify isolated network segments and reachable peers.
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("east-1", "east-2", 1)
	g.AddEdge("west-1", "west-2", 2)

	comps := g.ConnectedComponents()
	reach := g.Reachable("east-1")
	slices.Sort(reach)

	fmt.Printf("components: %d, reachable from east-1: %v\n",
		len(comps), reach)
	// Output:
	// components: 2, reachable from east-1: [east-1 east-2]
}
