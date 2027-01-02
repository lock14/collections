package labeledgraph_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/labeledgraph"
)

func ExampleDirected_serviceDependencies() {
	// Track directed service calls annotated with latency in milliseconds.
	g := labeledgraph.NewDirected[string, int](labeledgraph.WithCapacity(6))
	g.AddVertex("metrics")
	g.AddEdge("edge", "api", 12)
	g.AddEdge("api", "auth", 8)
	g.AddEdge("api", "db", 25)

	updated := g.SetLabel("api", "auth", 5)
	lat, foundLat := g.Label("api", "auth")
	deg, _ := g.Degree("api")
	inDeg, _ := g.InDegree("api")
	outDeg, _ := g.OutDegree("api")

	var succs []string
	for to, ms := range g.Successors("api") {
		succs = append(succs, fmt.Sprintf("%s(%dms)", to, ms))
	}
	slices.Sort(succs)
	var preds []string
	for from, ms := range g.Predecessors("api") {
		preds = append(preds, fmt.Sprintf("%s(%dms)", from, ms))
	}
	slices.Sort(preds)

	fmt.Printf("vertices: %d, edges: %d, has metrics: %v, edge->api: %v\n",
		g.VertexCount(), g.EdgeCount(), g.HasVertex("metrics"), g.HasEdge("edge", "api"))
	fmt.Printf("updated api->auth: %v, latency: %dms (found=%v)\n",
		updated, lat, foundLat)
	fmt.Printf("api degree: %d (in=%d, out=%d), preds=%v, succs=%v\n",
		deg, inDeg, outDeg, preds, succs)
	// Output:
	// vertices: 5, edges: 3, has metrics: true, edge->api: true
	// updated api->auth: true, latency: 5ms (found=true)
	// api degree: 3 (in=1, out=2), preds=[edge(12ms)], succs=[auth(5ms) db(25ms)]
}

func ExampleDirected_editAndCompare() {
	// Clone a labeled directed graph, compare with a label equality
	// predicate, delete elements, and clear.
	a := labeledgraph.NewDirected[string, string]()
	a.AddEdge("Alice", "Bob", "knows")
	a.AddEdge("Bob", "Carol", "likes")
	b := a.Clone()
	eq := func(x, y string) bool { return x == y }

	sameBefore := a.Equal(b, eq)
	b.DeleteEdge("Bob", "Carol")
	b.DeleteVertex("Carol")
	sameAfter := a.Equal(b, eq)

	verts := slices.Collect(a.Vertices())
	slices.Sort(verts)
	var edges []string
	for e := range a.Edges() {
		edges = append(edges, fmt.Sprintf("%s-%s->%s", e.From, e.Label, e.To))
	}
	slices.Sort(edges)

	fmt.Printf("graph: %s, vertices=%v, edges=%v\n", a.String(), verts, edges)
	fmt.Printf("equal before edit: %v, after edit: %v\n", sameBefore, sameAfter)

	b.Clear()
	fmt.Printf("after clear: %s (vertices=%d, edges=%d)\n",
		b.String(), b.VertexCount(), b.EdgeCount())
	// Output:
	// graph: digraph[Alice -> Bob: knows, Bob -> Carol: likes], vertices=[Alice Bob Carol], edges=[Alice-knows->Bob Bob-likes->Carol]
	// equal before edit: true, after edit: false
	// after clear: digraph[] (vertices=0, edges=0)
}

func ExampleUndirected_roadNetwork() {
	// Model symmetric road segments weighted by distance in kilometers.
	roads := labeledgraph.NewUndirected[string, int](labeledgraph.WithCapacity(6))
	roads.AddVertex("island")
	roads.AddEdge("north", "hub", 10)
	roads.AddEdge("hub", "south", 15)

	updated := roads.SetLabel("south", "hub", 12)
	dist, found := roads.Label("hub", "south")
	deg, _ := roads.Degree("hub")

	var neighbors []string
	for n, km := range roads.Neighbors("hub") {
		neighbors = append(neighbors, fmt.Sprintf("%s(%dkm)", n, km))
	}
	slices.Sort(neighbors)

	fmt.Printf("vertices: %d, edges: %d, has island: %v, south-hub: %v\n",
		roads.VertexCount(), roads.EdgeCount(),
		roads.HasVertex("island"), roads.HasEdge("south", "hub"))
	fmt.Printf("updated south-hub: %v, distance: %dkm (found=%v)\n",
		updated, dist, found)
	fmt.Printf("hub degree: %d, neighbors=%v\n", deg, neighbors)
	// Output:
	// vertices: 4, edges: 2, has island: true, south-hub: true
	// updated south-hub: true, distance: 12km (found=true)
	// hub degree: 2, neighbors=[north(10km) south(12km)]
}

func ExampleUndirected_editAndCompare() {
	// Clone a labeled undirected graph, verify label-sensitive equality,
	// delete an edge and vertex, then reset.
	a := labeledgraph.NewUndirected[string, int]()
	a.AddEdge("A", "B", 5)
	a.AddEdge("B", "C", 8)
	b := a.Clone()
	eq := func(x, y int) bool { return x == y }

	sameBefore := a.Equal(b, eq)
	b.DeleteEdge("B", "C")
	b.DeleteVertex("C")
	sameAfter := a.Equal(b, eq)

	verts := slices.Collect(a.Vertices())
	slices.Sort(verts)
	var edges []string
	for e := range a.Edges() {
		edges = append(edges, fmt.Sprintf("%s-%s:%d", e.From, e.To, e.Label))
	}
	slices.Sort(edges)

	fmt.Printf("graph: %s, vertices=%v, edges=%v\n", a.String(), verts, edges)
	fmt.Printf("equal before edit: %v, after edit: %v\n", sameBefore, sameAfter)

	b.Clear()
	fmt.Printf("after clear: %s (vertices=%d, edges=%d)\n",
		b.String(), b.VertexCount(), b.EdgeCount())
	// Output:
	// graph: graph[A - B: 5, B - C: 8], vertices=[A B C], edges=[A-B:5 B-C:8]
	// equal before edit: true, after edit: false
	// after clear: graph[] (vertices=0, edges=0)
}
