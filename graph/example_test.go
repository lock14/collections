package graph_test

import (
	"fmt"

	"github.com/lock14/collections/graph"
)

func ExampleNewUndirected() {
	g := graph.NewUndirected[string](graph.WithCapacity(16))
	g.AddEdge("A", "B")
	fmt.Println(g.HasEdge("A", "B"), g.HasEdge("B", "A"), g.EdgeCount())
	// Output:
	// true true 1
}

func ExampleNewDirected() {
	g := graph.NewDirected[string](graph.WithCapacity(16))
	g.AddEdge("A", "B")
	fmt.Println(g.HasEdge("A", "B"), g.HasEdge("B", "A"), g.EdgeCount())
	// Output:
	// true false 1
}

func ExampleDirected() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	g.AddEdge("A", "C")
	g.AddEdge("B", "D")
	g.AddEdge("C", "D")

	for v := range g.Successors("A") {
		fmt.Printf("A -> %s\n", v)
	}
	for u := range g.Predecessors("D") {
		fmt.Printf("%s -> D\n", u)
	}
	// Unordered output:
	// A -> B
	// A -> C
	// B -> D
	// C -> D
}

func ExampleUndirected() {
	g := graph.NewUndirected[string]()
	g.AddEdge("A", "B")
	g.AddEdge("A", "C")

	for v := range g.Neighbors("A") {
		fmt.Println(v)
	}
	// Unordered output:
	// B
	// C
}

func ExampleDirected_topologicalOrder() {
	deps := graph.NewDirected[string]()
	deps.AddEdge("lex", "parse")
	deps.AddEdge("parse", "typecheck")
	deps.AddEdge("typecheck", "codegen")

	inDegree := make(map[string]int, deps.VertexCount())
	var queue []string
	for v := range deps.Vertices() {
		d, _ := deps.InDegree(v)
		inDegree[v] = d
		if d == 0 {
			queue = append(queue, v)
		}
	}

	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		fmt.Println(u)
		for next := range deps.Successors(u) {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	// Output:
	// lex
	// parse
	// typecheck
	// codegen
}
