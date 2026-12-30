package labeledgraph_test

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/lock14/collections/hashset"
	"github.com/lock14/collections/heap"
	"github.com/lock14/collections/labeledgraph"
)

func ExampleNew() {
	g := labeledgraph.New[string, int](labeledgraph.WithDirected(), labeledgraph.WithCapacity(16))
	g.AddEdge("A", "B", 5)
	fmt.Println(g.Directed(), g.VertexCount(), g.EdgeCount())
	// Output:
	// true 2 1
}

func ExampleNewDirected() {
	g := labeledgraph.NewDirected[string, int](labeledgraph.WithCapacity(16))
	g.AddEdge("A", "B", 5)
	fmt.Println(g.Directed(), g.HasEdge("A", "B"), g.HasEdge("B", "A"))
	// Output:
	// true true false
}

func ExampleLabeledGraph() {
	// Create a directed graph with string vertices and string edge labels
	// (relationships).
	g := labeledgraph.New[string, string](labeledgraph.WithDirected())

	g.AddEdge("Alice", "Bob", "Knows")
	g.AddEdge("Bob", "Charlie", "Likes")
	g.AddEdge("Alice", "Charlie", "Dislikes")

	for v, lbl := range g.LabeledOutEdges("Alice") {
		fmt.Printf("Alice %s %s\n", lbl, v)
	}

	// Unordered output:
	// Alice Knows Bob
	// Alice Dislikes Charlie
}

func ExampleLabeledGraph_HasVertex() {
	g := labeledgraph.New[int, string]()
	g.AddVertex(1)
	fmt.Println(g.HasVertex(1))
	fmt.Println(g.HasVertex(2))
	// Output:
	// true
	// false
}

func ExampleLabeledGraph_AddVertex() {
	g := labeledgraph.New[int, string]()
	g.AddVertex(1)
	fmt.Println(g.HasVertex(1))
	// Output:
	// true
}

func ExampleLabeledGraph_DeleteVertex() {
	g := labeledgraph.New[int, string]()
	g.AddEdge(1, 2, "A")
	g.DeleteVertex(1)
	fmt.Println(g.HasVertex(1))
	fmt.Println(g.HasVertex(2))
	fmt.Println(g.HasEdge(1, 2))
	// Output:
	// false
	// true
	// false
}

func ExampleLabeledGraph_HasEdge() {
	g := labeledgraph.New[int, string]()
	g.AddEdge(1, 2, "A")
	fmt.Println(g.HasEdge(1, 2))
	fmt.Println(g.HasEdge(2, 3))
	// Output:
	// true
	// false
}

func ExampleLabeledGraph_AddEdge() {
	g := labeledgraph.New[int, string]()
	g.AddEdge(1, 2, "A")
	fmt.Println(g.HasEdge(1, 2))
	// Output:
	// true
}

func ExampleLabeledGraph_DeleteEdge() {
	g := labeledgraph.New[int, string]()
	g.AddEdge(1, 2, "A")
	g.DeleteEdge(1, 2)
	fmt.Println(g.HasEdge(1, 2))
	// Output:
	// false
}

func ExampleLabeledGraph_SetLabel() {
	g := labeledgraph.New[int, string]()
	g.AddEdge(1, 2, "A")
	g.SetLabel(1, 2, "B")
	l, _ := g.Label(1, 2)
	fmt.Println(l)
	// Output:
	// B
}

func ExampleLabeledGraph_Directed() {
	g1 := labeledgraph.New[int, string]()
	g2 := labeledgraph.New[int, string](labeledgraph.WithDirected())
	fmt.Println(g1.Directed())
	fmt.Println(g2.Directed())
	// Output:
	// false
	// true
}

func ExampleLabeledGraph_VertexCount() {
	g := labeledgraph.New[int, string]()
	g.AddVertex(1)
	g.AddVertex(2)
	fmt.Println(g.VertexCount())
	// Output:
	// 2
}

func ExampleLabeledGraph_EdgeCount() {
	g := labeledgraph.New[int, string]()
	g.AddEdge(1, 2, "A")
	g.AddEdge(2, 3, "B")
	fmt.Println(g.EdgeCount())
	// Output:
	// 2
}

func ExampleLabeledGraph_Label() {
	g := labeledgraph.New[int, string]()
	g.AddEdge(1, 2, "A")
	l1, ok1 := g.Label(1, 2)
	l2, ok2 := g.Label(2, 3)
	fmt.Println(l1, ok1)
	fmt.Println(l2, ok2)
	// Output:
	// A true
	//  false
}

func ExampleLabeledGraph_Degree() {
	g := labeledgraph.New[int, string]()
	g.AddEdge(1, 2, "A")
	g.AddEdge(1, 3, "B")
	deg, ok := g.Degree(1)
	fmt.Println(deg, ok)
	// Output:
	// 2 true
}

func ExampleLabeledGraph_InDegree() {
	g := labeledgraph.New[int, string](labeledgraph.WithDirected())
	g.AddEdge(1, 2, "A")
	g.AddEdge(3, 2, "B")
	deg, ok := g.InDegree(2)
	fmt.Println(deg, ok)
	// Output:
	// 2 true
}

func ExampleLabeledGraph_OutDegree() {
	g := labeledgraph.New[int, string](labeledgraph.WithDirected())
	g.AddEdge(1, 2, "A")
	g.AddEdge(1, 3, "B")
	deg, ok := g.OutDegree(1)
	fmt.Println(deg, ok)
	// Output:
	// 2 true
}

func ExampleLabeledGraph_Vertices() {
	g := labeledgraph.New[int, string]()
	g.AddVertex(1)
	g.AddVertex(2)
	g.AddVertex(3)

	for v := range g.Vertices() {
		fmt.Println(v)
	}
	// Unordered output:
	// 1
	// 2
	// 3
}

func ExampleLabeledGraph_Neighbors() {
	g := labeledgraph.New[int, string]()
	g.AddEdge(1, 2, "A")
	g.AddEdge(1, 3, "B")

	for v := range g.Neighbors(1) {
		fmt.Println(v)
	}
	// Unordered output:
	// 2
	// 3
}

func ExampleLabeledGraph_Successors() {
	g := labeledgraph.New[int, string](labeledgraph.WithDirected())
	g.AddEdge(1, 2, "A")
	g.AddEdge(1, 3, "B")
	g.AddEdge(3, 1, "C") // In-edge shouldn't be counted in successors

	for v := range g.Successors(1) {
		fmt.Println(v)
	}
	// Unordered output:
	// 2
	// 3
}

func ExampleLabeledGraph_Predecessors() {
	g := labeledgraph.New[int, string](labeledgraph.WithDirected())
	g.AddEdge(1, 2, "A")
	g.AddEdge(3, 2, "B")
	g.AddEdge(2, 4, "C") // Out-edge shouldn't be counted in predecessors

	for u := range g.Predecessors(2) {
		fmt.Println(u)
	}
	// Unordered output:
	// 1
	// 3
}

func ExampleLabeledGraph_Edges() {
	g := labeledgraph.New[int, string](labeledgraph.WithDirected())
	g.AddEdge(1, 2, "A")
	g.AddEdge(2, 3, "B")

	for u, v := range g.Edges() {
		l, _ := g.Label(u, v)
		fmt.Printf("%d->%d: %s\n", u, v, l)
	}
	// Unordered output:
	// 1->2: A
	// 2->3: B
}

func ExampleLabeledGraph_Edges_undirected() {
	g := labeledgraph.New[string, int]()
	g.AddEdge("A", "B", 4)
	g.AddEdge("B", "C", 6)

	totalWeight := 0
	for u, v := range g.Edges() {
		w, _ := g.Label(u, v)
		totalWeight += w
	}
	fmt.Println(totalWeight)
	// Output:
	// 10
}

func ExampleLabeledGraph_IncidentEdges() {
	g := labeledgraph.New[int, string](labeledgraph.WithDirected())
	g.AddEdge(1, 2, "A")
	g.AddEdge(3, 2, "B")
	g.AddEdge(2, 4, "C")

	for u, v := range g.IncidentEdges(2) {
		l, _ := g.Label(u, v)
		fmt.Printf("%d->%d: %s\n", u, v, l)
	}
	// Unordered output:
	// 1->2: A
	// 2->4: C
	// 3->2: B
}

func ExampleLabeledGraph_InEdges() {
	g := labeledgraph.New[int, string](labeledgraph.WithDirected())
	g.AddEdge(1, 2, "A")
	g.AddEdge(3, 2, "B")
	g.AddEdge(2, 4, "C")

	for u, v := range g.InEdges(2) {
		l, _ := g.Label(u, v)
		fmt.Printf("%d->%d: %s\n", u, v, l)
	}
	// Unordered output:
	// 1->2: A
	// 3->2: B
}

func ExampleLabeledGraph_OutEdges() {
	g := labeledgraph.New[int, string](labeledgraph.WithDirected())
	g.AddEdge(1, 2, "A")
	g.AddEdge(3, 2, "B")
	g.AddEdge(2, 4, "C")
	g.AddEdge(2, 5, "D")

	for u, v := range g.OutEdges(2) {
		l, _ := g.Label(u, v)
		fmt.Printf("%d->%d: %s\n", u, v, l)
	}
	// Unordered output:
	// 2->4: C
	// 2->5: D
}

func ExampleLabeledGraph_LabeledEdges() {
	g := labeledgraph.New[int, string](labeledgraph.WithDirected())
	g.AddEdge(1, 2, "A")
	g.AddEdge(2, 3, "B")

	for e := range g.LabeledEdges() {
		fmt.Printf("%d->%d: %s\n", e.From, e.To, e.Label)
	}
	// Unordered output:
	// 1->2: A
	// 2->3: B
}

func ExampleLabeledGraph_LabeledIncidentEdges() {
	g := labeledgraph.New[int, string](labeledgraph.WithDirected())
	g.AddEdge(1, 2, "A")
	g.AddEdge(3, 2, "B")
	g.AddEdge(2, 4, "C")

	for e := range g.LabeledIncidentEdges(2) {
		fmt.Printf("%d->%d: %s\n", e.From, e.To, e.Label)
	}
	// Unordered output:
	// 1->2: A
	// 2->4: C
	// 3->2: B
}

func ExampleLabeledGraph_LabeledInEdges() {
	g := labeledgraph.New[int, string](labeledgraph.WithDirected())
	g.AddEdge(1, 2, "A")
	g.AddEdge(3, 2, "B")
	g.AddEdge(2, 4, "C")

	for u, lbl := range g.LabeledInEdges(2) {
		fmt.Printf("%d->2: %s\n", u, lbl)
	}
	// Unordered output:
	// 1->2: A
	// 3->2: B
}

func ExampleLabeledGraph_LabeledOutEdges() {
	g := labeledgraph.New[int, string](labeledgraph.WithDirected())
	g.AddEdge(1, 2, "A")
	g.AddEdge(2, 3, "B")
	g.AddEdge(2, 4, "C")

	for v, lbl := range g.LabeledOutEdges(2) {
		fmt.Printf("2->%d: %s\n", v, lbl)
	}
	// Unordered output:
	// 2->3: B
	// 2->4: C
}

func ExampleLabeledGraph_Clear() {
	g := labeledgraph.New[int, string]()
	g.AddEdge(1, 2, "A")
	g.Clear()
	fmt.Println(g.VertexCount())
	fmt.Println(g.EdgeCount())
	// Output:
	// 0
	// 0
}

func ExampleLabeledGraph_Clone() {
	g1 := labeledgraph.New[int, string]()
	g1.AddEdge(1, 2, "A")
	g2 := g1.Clone()
	fmt.Println(g1.HasEdge(1, 2))
	fmt.Println(g2.HasEdge(1, 2))

	g1.DeleteEdge(1, 2)
	fmt.Println(g1.HasEdge(1, 2))
	fmt.Println(g2.HasEdge(1, 2))
	// Output:
	// true
	// true
	// false
	// true
}

func ExampleLabeledGraph_Equal() {
	g1 := labeledgraph.New[int, string]()
	g1.AddEdge(1, 2, "A")

	g2 := labeledgraph.New[int, string]()
	g2.AddEdge(1, 2, "A")

	g3 := labeledgraph.New[int, string]()
	g3.AddEdge(1, 2, "B")

	eq := func(l1, l2 string) bool { return l1 == l2 }
	fmt.Println(g1.Equal(g2, eq))
	fmt.Println(g1.Equal(g3, eq))
	// Output:
	// true
	// false
}

func ExampleLabeledGraph_String() {
	g := labeledgraph.New[int, string](labeledgraph.WithDirected())
	g.AddEdge(1, 2, "A")
	fmt.Println(g.String())
	// Output:
	// digraph[1 -> 2: A]
}

func ExampleLabeledGraph_shortestPath() {
	// Create a directed graph with string vertices and int edge weights
	// (distances).
	g := labeledgraph.New[string, int](labeledgraph.WithDirected())

	// Add edges and their weights
	g.AddEdge("A", "B", 4)
	g.AddEdge("A", "C", 2)
	g.AddEdge("B", "C", 5)
	g.AddEdge("B", "D", 10)
	g.AddEdge("C", "E", 3)
	g.AddEdge("E", "D", 4)
	g.AddEdge("D", "F", 11)

	type pathNode struct {
		vertex string
		dist   int
	}

	// Compute the shortest path from "A" to all other nodes.
	start := "A"

	// Priority queue to select the node with the minimum distance
	pq := heap.NewFunc[pathNode](func(a, b pathNode) int {
		return cmp.Compare(a.dist, b.dist)
	})

	// Map to store the shortest known distance to each node
	distances := make(map[string]int)

	// Map to store the previous node to reconstruct the path
	previous := make(map[string]string)

	distances[start] = 0
	pq.Push(pathNode{vertex: start, dist: 0})

	for pq.Len() > 0 {
		current, _ := pq.Pop()

		// Skip stale queue entries when a shorter path already exists.
		if current.dist > distances[current.vertex] {
			continue
		}

		for to, weight := range g.LabeledOutEdges(current.vertex) {
			newDist := current.dist + weight

			// Record the neighbor if unvisited or reachable via a shorter path.
			if d, visited := distances[to]; !visited || newDist < d {
				distances[to] = newDist
				previous[to] = current.vertex
				pq.Push(pathNode{vertex: to, dist: newDist})
			}
		}
	}

	// Print shortest distances from A
	for _, v := range []string{"A", "B", "C", "D", "E", "F"} {
		fmt.Printf("Distance from %s to %s: %d\n", start, v, distances[v])
	}

	// Reconstruct shortest path to F
	var path []string
	for curr := "F"; curr != ""; curr = previous[curr] {
		path = append(path, curr)
	}
	slices.Reverse(path)
	fmt.Printf("Shortest path to F: %v\n", path)

	// Output:
	// Distance from A to A: 0
	// Distance from A to B: 4
	// Distance from A to C: 2
	// Distance from A to D: 9
	// Distance from A to E: 5
	// Distance from A to F: 20
	// Shortest path to F: [A C E D F]
}

func ExampleLabeledGraph_minimumSpanningTree() {
	// Create an undirected graph with string vertices and int edge weights.
	g := labeledgraph.New[string, int]()

	// Add edges for a connected network.
	g.AddEdge("A", "B", 4)
	g.AddEdge("A", "H", 8)
	g.AddEdge("B", "C", 8)
	g.AddEdge("B", "H", 11)
	g.AddEdge("C", "I", 2)
	g.AddEdge("C", "F", 4)
	g.AddEdge("C", "D", 7)
	g.AddEdge("D", "E", 9)
	g.AddEdge("D", "F", 14)
	g.AddEdge("E", "F", 10)
	g.AddEdge("F", "G", 2)
	g.AddEdge("G", "I", 6)
	g.AddEdge("G", "H", 1)
	g.AddEdge("H", "I", 7)

	// Priority queue to select the minimum weight edge.
	pq := heap.NewFunc[labeledgraph.Edge[string, int]](
		func(a, b labeledgraph.Edge[string, int]) int {
			return cmp.Compare(a.Label, b.Label)
		},
	)

	visited := hashset.New[string]()
	mstEdges := make([]labeledgraph.Edge[string, int], 0)
	totalCost := 0

	// Start from arbitrary vertex "A".
	start := "A"
	visited.Add(start)

	// Add all edges from the start vertex to the queue.
	for to, weight := range g.LabeledOutEdges(start) {
		pq.Push(labeledgraph.Edge[string, int]{From: start, To: to, Label: weight})
	}

	for pq.Len() > 0 {
		e, _ := pq.Pop()

		// If the destination is already visited, this edge forms a cycle in
		// the MST.
		if visited.Has(e.To) {
			continue
		}

		// Include edge in MST.
		visited.Add(e.To)
		mstEdges = append(mstEdges, e)
		totalCost += e.Label

		// Add new outgoing edges from the newly visited vertex to the queue.
		for to, weight := range g.LabeledOutEdges(e.To) {
			if !visited.Has(to) {
				pq.Push(labeledgraph.Edge[string, int]{From: e.To, To: to, Label: weight})
			}
		}
	}

	fmt.Printf("Total MST Cost: %d\n", totalCost)
	fmt.Printf("MST Edge Count: %d\n", len(mstEdges))

	// Output:
	// Total MST Cost: 37
	// MST Edge Count: 8
}
