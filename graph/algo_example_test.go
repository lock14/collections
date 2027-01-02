package graph_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/graph"
)

func ExampleDirected_TopologicalSort() {
	// Order compiler passes so every pass runs after its prerequisites.
	g := graph.NewDirected[string]()
	g.AddEdge("parse", "typecheck")
	g.AddEdge("typecheck", "optimize")
	g.AddEdge("optimize", "emit")

	order, ok := g.TopologicalSort()
	fmt.Printf("acyclic: %v, order: %v\n", ok, order)
	// Output:
	// acyclic: true, order: [parse typecheck optimize emit]
}

func ExampleDirected_FindCycle() {
	// Detect circular service dependencies and group strongly connected
	// components.
	g := graph.NewDirected[string]()
	g.AddEdge("auth", "billing")
	g.AddEdge("billing", "auth")
	g.AddEdge("billing", "ledger")

	cycle, ok := g.FindCycle()
	sccs := g.StronglyConnectedComponents()
	fmt.Printf("cycle found: %v, len: %d, closed: %v, sccs: %d\n",
		ok, len(cycle), cycle[0] == cycle[len(cycle)-1], len(sccs))
	// Output:
	// cycle found: true, len: 3, closed: true, sccs: 2
}

func ExampleDirected_Reachable() {
	// Compute downstream blast radius and upstream ancestors for a node.
	g := graph.NewDirected[string]()
	g.AddEdge("db", "api")
	g.AddEdge("api", "web")
	g.AddEdge("api", "mobile")

	downstream := g.Reachable("db")
	upstream := g.Ancestors("web")
	slices.Sort(downstream)
	slices.Sort(upstream)

	fmt.Printf("downstream of db: %v\n", downstream)
	fmt.Printf("upstream of web: %v\n", upstream)
	// Output:
	// downstream of db: [api db mobile web]
	// upstream of web: [api db web]
}

func ExampleUndirected_ConnectedComponents() {
	// Partition a disconnected cluster into reachable host groups.
	g := graph.NewUndirected[string]()
	g.AddEdge("east-1", "east-2")
	g.AddEdge("west-1", "west-2")

	comps := g.ConnectedComponents()
	reach := g.Reachable("east-1")
	slices.Sort(reach)

	fmt.Printf("components: %d, reachable from east-1: %v\n",
		len(comps), reach)
	// Output:
	// components: 2, reachable from east-1: [east-1 east-2]
}
