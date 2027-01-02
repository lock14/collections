package graph_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/graph"
)

func ExampleDirected_buildPipeline() {
	// Model build dependencies and use TopologicalSort and ShortestPath
	// directly to schedule tasks and trace dependency chains.
	g := graph.NewDirected[string](graph.WithCapacity(6))
	g.AddVertex("docs")
	g.AddEdge("parse", "typecheck")
	g.AddEdge("typecheck", "codegen")
	g.AddEdge("codegen", "link")

	order, acyclic := g.TopologicalSort()
	path, reachable := g.ShortestPath("parse", "link")
	deg, _ := g.Degree("typecheck")
	inDeg, _ := g.InDegree("typecheck")
	outDeg, _ := g.OutDegree("typecheck")

	succs := slices.Collect(g.Successors("typecheck"))
	preds := slices.Collect(g.Predecessors("typecheck"))
	slices.Sort(succs)
	slices.Sort(preds)

	fmt.Printf("vertices: %d, edges: %d, has docs: %v, parse->link: %v\n",
		g.VertexCount(), g.EdgeCount(), g.HasVertex("docs"), g.HasEdge("parse", "link"))
	fmt.Printf("typecheck degree: %d (in=%d, out=%d), preds=%v, succs=%v\n",
		deg, inDeg, outDeg, preds, succs)
	fmt.Printf("acyclic: %v, order: %v\n", acyclic, order)
	fmt.Printf("shortest path parse->link (found=%v): %v\n", reachable, path)
	// Output:
	// vertices: 5, edges: 3, has docs: true, parse->link: false
	// typecheck degree: 2 (in=1, out=1), preds=[parse], succs=[codegen]
	// acyclic: true, order: [docs parse typecheck codegen link]
	// shortest path parse->link (found=true): [parse typecheck codegen link]
}

func ExampleDirected_editAndCompare() {
	// Clone, mutate, inspect edges/vertices, compare equality, and reset.
	base := graph.NewDirected[string]()
	base.AddEdge("A", "B")
	base.AddEdge("B", "C")
	copyGraph := base.Clone()

	sameBefore := base.Equal(copyGraph)
	copyGraph.DeleteEdge("B", "C")
	copyGraph.DeleteVertex("C")
	sameAfter := base.Equal(copyGraph)

	verts := slices.Collect(base.Vertices())
	slices.Sort(verts)
	var edges []string
	for from, to := range base.Edges() {
		edges = append(edges, fmt.Sprintf("%s->%s", from, to))
	}
	slices.Sort(edges)

	fmt.Printf("base: %s, vertices=%v, edges=%v\n", base.String(), verts, edges)
	fmt.Printf("equal before edit: %v, after edit: %v\n", sameBefore, sameAfter)

	copyGraph.Clear()
	fmt.Printf("after clear: %s (vertices=%d, edges=%d)\n",
		copyGraph.String(), copyGraph.VertexCount(), copyGraph.EdgeCount())
	// Output:
	// base: digraph[A -> B, B -> C], vertices=[A B C], edges=[A->B B->C]
	// equal before edit: true, after edit: false
	// after clear: digraph[] (vertices=0, edges=0)
}

func ExampleUndirected_networkTopology() {
	// Model symmetric links between hosts and find the fewest-hop route.
	net := graph.NewUndirected[string](graph.WithCapacity(6))
	net.AddVertex("bastion")
	net.AddEdge("gateway", "app-a")
	net.AddEdge("gateway", "app-b")
	net.AddEdge("app-a", "db")
	net.AddEdge("app-b", "relay")
	net.AddEdge("relay", "db")

	deg, _ := net.Degree("gateway")
	neighbors := slices.Collect(net.Neighbors("gateway"))
	slices.Sort(neighbors)
	path, ok := net.ShortestPath("gateway", "db")

	fmt.Printf("vertices: %d, edges: %d, has bastion: %v, app-a--gateway: %v\n",
		net.VertexCount(), net.EdgeCount(),
		net.HasVertex("bastion"), net.HasEdge("app-a", "gateway"))
	fmt.Printf("gateway degree: %d, neighbors=%v\n", deg, neighbors)
	fmt.Printf("route gateway->db (found=%v, hops=%d): %v\n",
		ok, len(path)-1, path)
	// Output:
	// vertices: 6, edges: 5, has bastion: true, app-a--gateway: true
	// gateway degree: 2, neighbors=[app-a app-b]
	// route gateway->db (found=true, hops=2): [gateway app-a db]
}

func ExampleUndirected_editAndCompare() {
	// Clone an undirected graph, verify symmetry-aware equality, remove a
	// vertex and edge, then clear all state.
	a := graph.NewUndirected[string]()
	a.AddEdge("A", "B")
	a.AddEdge("B", "C")
	b := a.Clone()

	sameBefore := a.Equal(b)
	b.DeleteEdge("A", "B")
	b.DeleteVertex("A")
	sameAfter := a.Equal(b)

	verts := slices.Collect(a.Vertices())
	slices.Sort(verts)
	var edges []string
	for u, v := range a.Edges() {
		edges = append(edges, fmt.Sprintf("%s-%s", u, v))
	}
	slices.Sort(edges)

	fmt.Printf("graph: %s, vertices=%v, edges=%v\n", a.String(), verts, edges)
	fmt.Printf("equal before edit: %v, after edit: %v\n", sameBefore, sameAfter)

	b.Clear()
	fmt.Printf("after clear: %s (vertices=%d, edges=%d)\n",
		b.String(), b.VertexCount(), b.EdgeCount())
	// Output:
	// graph: graph[A - B, B - C], vertices=[A B C], edges=[A-B B-C]
	// equal before edit: true, after edit: false
	// after clear: graph[] (vertices=0, edges=0)
}
