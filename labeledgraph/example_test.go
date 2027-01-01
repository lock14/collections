package labeledgraph_test

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/lock14/collections/hashset"
	"github.com/lock14/collections/heap"
	"github.com/lock14/collections/labeledgraph"
	"github.com/lock14/collections/prioritymap"
)

func ExampleDirected_shortestPath() {
	// Dijkstra's shortest path on a weighted directed graph using PriorityMap
	// for clean O(log V) in-place distance relaxation without stale entries.
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 4)
	g.AddEdge("A", "C", 2)
	g.AddEdge("B", "C", 5)
	g.AddEdge("B", "D", 10)
	g.AddEdge("C", "E", 3)
	g.AddEdge("E", "D", 4)
	g.AddEdge("D", "F", 11)

	start := "A"
	pq := prioritymap.New[string, int]()
	distances := map[string]int{start: 0}
	previous := make(map[string]string)
	pq.Set(start, 0)

	for pq.Len() > 0 {
		vertex, dist, _ := pq.Pop()
		for next, weight := range g.Successors(vertex) {
			cand := dist + weight
			if prev, seen := distances[next]; !seen || cand < prev {
				distances[next] = cand
				previous[next] = vertex
				pq.Set(next, cand)
			}
		}
	}

	for _, v := range []string{"A", "B", "C", "D", "E", "F"} {
		fmt.Printf("Distance from %s to %s: %d\n", start, v, distances[v])
	}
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

func ExampleUndirected_minimumSpanningTree() {
	// Prim's Minimum Spanning Tree on a weighted undirected graph.
	g := labeledgraph.NewUndirected[string, int]()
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

	pq := heap.NewFunc[labeledgraph.Edge[string, int]](
		func(a, b labeledgraph.Edge[string, int]) int {
			return cmp.Compare(a.Label, b.Label)
		},
	)
	visited := hashset.New[string]()
	mstEdges := 0
	totalCost := 0

	start := "A"
	visited.Add(start)
	for to, weight := range g.Neighbors(start) {
		pq.Push(labeledgraph.Edge[string, int]{From: start, To: to, Label: weight})
	}

	for pq.Len() > 0 {
		e, _ := pq.Pop()
		if visited.Has(e.To) {
			continue
		}
		visited.Add(e.To)
		mstEdges++
		totalCost += e.Label
		for next, weight := range g.Neighbors(e.To) {
			if !visited.Has(next) {
				pq.Push(labeledgraph.Edge[string, int]{From: e.To, To: next, Label: weight})
			}
		}
	}

	fmt.Printf("Total MST Cost: %d\n", totalCost)
	fmt.Printf("MST Edge Count: %d\n", mstEdges)

	// Output:
	// Total MST Cost: 37
	// MST Edge Count: 8
}

func ExampleDirected_relationships() {
	// Create a directed graph with string vertices and string edge labels
	// (relationships).
	g := labeledgraph.NewDirected[string, string]()

	g.AddEdge("Alice", "Bob", "Knows")
	g.AddEdge("Bob", "Charlie", "Likes")
	g.AddEdge("Alice", "Charlie", "Dislikes")

	for to, rel := range g.Successors("Alice") {
		fmt.Printf("Alice %s %s\n", rel, to)
	}

	// Unordered output:
	// Alice Knows Bob
	// Alice Dislikes Charlie
}

func ExampleNewUndirected() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 5)
	fmt.Println(g.Label("A", "B"))
	// Output:
	// 5 true
}

func ExampleNewDirected() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 5)
	fmt.Printf("A->B: %v, B->A: %v\n", g.HasEdge("A", "B"), g.HasEdge("B", "A"))
	// Output:
	// A->B: true, B->A: false
}

func ExampleWithCapacity() {
	g := labeledgraph.NewDirected[string, int](labeledgraph.WithCapacity(16))
	g.AddEdge("A", "B", 1)
	fmt.Println(g.VertexCount(), g.EdgeCount())
	// Output:
	// 2 1
}

func ExampleUndirected_AddVertex() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddVertex("A")
	fmt.Printf("has A: %v, vertices: %d\n", g.HasVertex("A"), g.VertexCount())
	// Output:
	// has A: true, vertices: 1
}

func ExampleUndirected_DeleteVertex() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 1)
	g.DeleteVertex("A")
	fmt.Println(g.VertexCount(), g.EdgeCount())
	// Output:
	// 1 0
}

func ExampleUndirected_AddEdge() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 10)
	fmt.Println(g.EdgeCount())
	// Output:
	// 1
}

func ExampleUndirected_DeleteEdge() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 10)
	g.DeleteEdge("A", "B")
	fmt.Println(g.EdgeCount())
	// Output:
	// 0
}

func ExampleUndirected_HasVertex() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddVertex("A")
	fmt.Printf("has A: %v, has B: %v\n", g.HasVertex("A"), g.HasVertex("B"))
	// Output:
	// has A: true, has B: false
}

func ExampleUndirected_HasEdge() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 3)
	fmt.Printf("A-B: %v, B-A: %v\n", g.HasEdge("A", "B"), g.HasEdge("B", "A"))
	// Output:
	// A-B: true, B-A: true
}

func ExampleUndirected_Label() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 7)
	fmt.Println(g.Label("B", "A"))
	// Output:
	// 7 true
}

func ExampleUndirected_SetLabel() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 7)
	ok := g.SetLabel("A", "B", 9)
	lbl, _ := g.Label("B", "A")
	fmt.Println(ok, lbl)
	// Output:
	// true 9
}

func ExampleUndirected_VertexCount() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 1)
	fmt.Println(g.VertexCount())
	// Output:
	// 2
}

func ExampleUndirected_EdgeCount() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 1)
	fmt.Println(g.EdgeCount())
	// Output:
	// 1
}

func ExampleUndirected_Degree() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 1)
	g.AddEdge("A", "C", 2)
	fmt.Println(g.Degree("A"))
	// Output:
	// 2 true
}

func ExampleUndirected_Vertices() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 1)
	for v := range g.Vertices() {
		fmt.Println(v)
	}
	// Unordered output:
	// A
	// B
}

func ExampleUndirected_Neighbors() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 1)
	g.AddEdge("A", "C", 2)
	for n, w := range g.Neighbors("A") {
		fmt.Printf("%s:%d\n", n, w)
	}
	// Unordered output:
	// B:1
	// C:2
}

func ExampleUndirected_Edges() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 5)
	for e := range g.Edges() {
		fmt.Printf("%s-%s:%d\n", e.From, e.To, e.Label)
	}
	// Output:
	// A-B:5
}

func ExampleUndirected_Clone() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 5)
	cp := g.Clone()
	cp.AddVertex("C")
	fmt.Println(g.VertexCount(), cp.VertexCount())
	// Output:
	// 2 3
}

func ExampleUndirected_Equal() {
	a := labeledgraph.NewUndirected[string, int]()
	a.AddEdge("A", "B", 5)
	b := labeledgraph.NewUndirected[string, int]()
	b.AddEdge("B", "A", 5)
	c := labeledgraph.NewUndirected[string, int]()
	c.AddEdge("A", "B", 9)
	eq := func(x, y int) bool { return x == y }
	fmt.Printf("a==b: %v, a==c: %v\n", a.Equal(b, eq), a.Equal(c, eq))
	// Output:
	// a==b: true, a==c: false
}

func ExampleUndirected_Clear() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 5)
	g.Clear()
	fmt.Println(g.VertexCount(), g.EdgeCount())
	// Output:
	// 0 0
}

func ExampleUndirected_String() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddVertex("A")
	fmt.Println(g.String())
	// Output:
	// graph[A]
}

func ExampleDirected_AddVertex() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddVertex("A")
	fmt.Printf("has A: %v, vertices: %d\n", g.HasVertex("A"), g.VertexCount())
	// Output:
	// has A: true, vertices: 1
}

func ExampleDirected_DeleteVertex() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 1)
	g.DeleteVertex("A")
	fmt.Println(g.VertexCount(), g.EdgeCount())
	// Output:
	// 1 0
}

func ExampleDirected_AddEdge() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 10)
	fmt.Println(g.EdgeCount())
	// Output:
	// 1
}

func ExampleDirected_DeleteEdge() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 10)
	g.DeleteEdge("A", "B")
	fmt.Println(g.EdgeCount())
	// Output:
	// 0
}

func ExampleDirected_HasVertex() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddVertex("A")
	fmt.Printf("has A: %v, has B: %v\n", g.HasVertex("A"), g.HasVertex("B"))
	// Output:
	// has A: true, has B: false
}

func ExampleDirected_HasEdge() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 3)
	fmt.Printf("A->B: %v, B->A: %v\n", g.HasEdge("A", "B"), g.HasEdge("B", "A"))
	// Output:
	// A->B: true, B->A: false
}

func ExampleDirected_Label() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 7)
	fmt.Println(g.Label("A", "B"))
	// Output:
	// 7 true
}

func ExampleDirected_SetLabel() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 7)
	ok := g.SetLabel("A", "B", 9)
	lbl, _ := g.Label("A", "B")
	fmt.Println(ok, lbl)
	// Output:
	// true 9
}

func ExampleDirected_VertexCount() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 1)
	fmt.Println(g.VertexCount())
	// Output:
	// 2
}

func ExampleDirected_EdgeCount() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 1)
	fmt.Println(g.EdgeCount())
	// Output:
	// 1
}

func ExampleDirected_Degree() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 1)
	g.AddEdge("C", "A", 2)
	fmt.Println(g.Degree("A"))
	// Output:
	// 2 true
}

func ExampleDirected_InDegree() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 1)
	inB, okB := g.InDegree("B")
	inA, okA := g.InDegree("A")
	fmt.Printf("in(B): %d (ok=%v), in(A): %d (ok=%v)\n", inB, okB, inA, okA)
	// Output:
	// in(B): 1 (ok=true), in(A): 0 (ok=true)
}

func ExampleDirected_OutDegree() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 1)
	outA, okA := g.OutDegree("A")
	outB, okB := g.OutDegree("B")
	fmt.Printf("out(A): %d (ok=%v), out(B): %d (ok=%v)\n", outA, okA, outB, okB)
	// Output:
	// out(A): 1 (ok=true), out(B): 0 (ok=true)
}

func ExampleDirected_Vertices() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 1)
	for v := range g.Vertices() {
		fmt.Println(v)
	}
	// Unordered output:
	// A
	// B
}

func ExampleDirected_Successors() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 4)
	g.AddEdge("A", "C", 2)
	for to, w := range g.Successors("A") {
		fmt.Printf("%s:%d\n", to, w)
	}
	// Unordered output:
	// B:4
	// C:2
}

func ExampleDirected_Predecessors() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "C", 4)
	g.AddEdge("B", "C", 2)
	for from, w := range g.Predecessors("C") {
		fmt.Printf("%s:%d\n", from, w)
	}
	// Unordered output:
	// A:4
	// B:2
}

func ExampleDirected_Edges() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 5)
	for e := range g.Edges() {
		fmt.Printf("%s->%s:%d\n", e.From, e.To, e.Label)
	}
	// Output:
	// A->B:5
}

func ExampleDirected_Clone() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 5)
	cp := g.Clone()
	cp.AddVertex("C")
	fmt.Println(g.VertexCount(), cp.VertexCount())
	// Output:
	// 2 3
}

func ExampleDirected_Equal() {
	a := labeledgraph.NewDirected[string, int]()
	a.AddEdge("A", "B", 5)
	b := labeledgraph.NewDirected[string, int]()
	b.AddEdge("A", "B", 5)
	c := labeledgraph.NewDirected[string, int]()
	c.AddEdge("B", "A", 5)
	eq := func(x, y int) bool { return x == y }
	fmt.Printf("a==b: %v, a==c: %v\n", a.Equal(b, eq), a.Equal(c, eq))
	// Output:
	// a==b: true, a==c: false
}

func ExampleDirected_Clear() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 5)
	g.Clear()
	fmt.Println(g.VertexCount(), g.EdgeCount())
	// Output:
	// 0 0
}

func ExampleDirected_String() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddVertex("A")
	fmt.Println(g.String())
	// Output:
	// digraph[A]
}
