package graph_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/arraydeque"
	"github.com/lock14/collections/graph"
	"github.com/lock14/collections/hashset"
)

func ExampleDirected_topologicalSort() {
	// Kahn's topological sort orders build tasks so every dependency runs
	// before its dependents.
	g := graph.NewDirected[string]()
	g.AddEdge("parse", "typecheck")
	g.AddEdge("typecheck", "codegen")
	g.AddEdge("codegen", "link")

	inDeg := make(map[string]int, g.VertexCount())
	q := arraydeque.New[string]()
	for v := range g.Vertices() {
		d, _ := g.InDegree(v)
		inDeg[v] = d
		if d == 0 {
			q.PushBack(v)
		}
	}

	var order []string
	for q.Len() > 0 {
		u, _ := q.PopFront()
		order = append(order, u)
		for next := range g.Successors(u) {
			inDeg[next]--
			if inDeg[next] == 0 {
				q.PushBack(next)
			}
		}
	}
	fmt.Println(order)
	// Output:
	// [parse typecheck codegen link]
}

func ExampleUndirected_shortestPath() {
	// Breadth-first search finds a shortest-hop path in an unweighted graph.
	g := graph.NewUndirected[string]()
	g.AddEdge("A", "B")
	g.AddEdge("B", "D")
	g.AddEdge("A", "C")
	g.AddEdge("C", "D")

	visited := hashset.New[string]()
	prev := make(map[string]string)
	q := arraydeque.New[string]()
	visited.Add("A")
	q.PushBack("A")

	for q.Len() > 0 {
		u, _ := q.PopFront()
		if u == "D" {
			break
		}
		for n := range g.Neighbors(u) {
			if !visited.Has(n) {
				visited.Add(n)
				prev[n] = u
				q.PushBack(n)
			}
		}
	}

	var path []string
	for cur := "D"; cur != ""; cur = prev[cur] {
		path = append(path, cur)
	}
	slices.Reverse(path)
	fmt.Println("hops:", len(path)-1)
	// Output:
	// hops: 2
}

func ExampleDirected_traversal() {
	// Build a diamond DAG and inspect outgoing and incoming adjacency.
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

func ExampleUndirected_neighbors() {
	// Build an undirected graph and list neighbors of vertex "A".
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

func ExampleNewUndirected() {
	g := graph.NewUndirected[string]()
	g.AddEdge("A", "B")
	fmt.Printf("A-B: %v, B-A: %v\n", g.HasEdge("A", "B"), g.HasEdge("B", "A"))
	// Output:
	// A-B: true, B-A: true
}

func ExampleNewDirected() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	fmt.Printf("A->B: %v, B->A: %v\n", g.HasEdge("A", "B"), g.HasEdge("B", "A"))
	// Output:
	// A->B: true, B->A: false
}

func ExampleWithCapacity() {
	g := graph.NewUndirected[int](graph.WithCapacity(16))
	g.AddEdge(1, 2)
	fmt.Println(g.VertexCount(), g.EdgeCount())
	// Output:
	// 2 1
}

func ExampleUndirected_AddVertex() {
	g := graph.NewUndirected[string]()
	g.AddVertex("A")
	fmt.Printf("has A: %v, vertices: %d\n", g.HasVertex("A"), g.VertexCount())
	// Output:
	// has A: true, vertices: 1
}

func ExampleUndirected_DeleteVertex() {
	g := graph.NewUndirected[string]()
	g.AddEdge("A", "B")
	g.DeleteVertex("A")
	fmt.Println(g.VertexCount(), g.EdgeCount())
	// Output:
	// 1 0
}

func ExampleUndirected_AddEdge() {
	g := graph.NewUndirected[string]()
	g.AddEdge("A", "B")
	fmt.Println(g.EdgeCount())
	// Output:
	// 1
}

func ExampleUndirected_DeleteEdge() {
	g := graph.NewUndirected[string]()
	g.AddEdge("A", "B")
	g.DeleteEdge("A", "B")
	fmt.Println(g.EdgeCount())
	// Output:
	// 0
}

func ExampleUndirected_HasVertex() {
	g := graph.NewUndirected[string]()
	g.AddVertex("A")
	fmt.Printf("has A: %v, has B: %v\n", g.HasVertex("A"), g.HasVertex("B"))
	// Output:
	// has A: true, has B: false
}

func ExampleUndirected_HasEdge() {
	g := graph.NewUndirected[string]()
	g.AddEdge("A", "B")
	fmt.Printf("A-B: %v, A-C: %v\n", g.HasEdge("A", "B"), g.HasEdge("A", "C"))
	// Output:
	// A-B: true, A-C: false
}

func ExampleUndirected_VertexCount() {
	g := graph.NewUndirected[string]()
	g.AddEdge("A", "B")
	fmt.Println(g.VertexCount())
	// Output:
	// 2
}

func ExampleUndirected_EdgeCount() {
	g := graph.NewUndirected[string]()
	g.AddEdge("A", "B")
	fmt.Println(g.EdgeCount())
	// Output:
	// 1
}

func ExampleUndirected_Degree() {
	g := graph.NewUndirected[string]()
	g.AddEdge("A", "B")
	g.AddEdge("A", "C")
	fmt.Println(g.Degree("A"))
	// Output:
	// 2 true
}

func ExampleUndirected_Vertices() {
	g := graph.NewUndirected[string]()
	g.AddEdge("A", "B")
	for v := range g.Vertices() {
		fmt.Println(v)
	}
	// Unordered output:
	// A
	// B
}

func ExampleUndirected_Neighbors() {
	g := graph.NewUndirected[string]()
	g.AddEdge("A", "B")
	g.AddEdge("A", "C")
	for n := range g.Neighbors("A") {
		fmt.Println(n)
	}
	// Unordered output:
	// B
	// C
}

func ExampleUndirected_Edges() {
	g := graph.NewUndirected[string]()
	g.AddEdge("A", "B")
	for u, v := range g.Edges() {
		fmt.Println(u, v)
	}
	// Output:
	// A B
}

func ExampleUndirected_Clone() {
	g := graph.NewUndirected[string]()
	g.AddEdge("A", "B")
	cp := g.Clone()
	cp.AddVertex("C")
	fmt.Println(g.VertexCount(), cp.VertexCount())
	// Output:
	// 2 3
}

func ExampleUndirected_Equal() {
	a := graph.NewUndirected[string]()
	a.AddEdge("A", "B")
	b := graph.NewUndirected[string]()
	b.AddEdge("B", "A")
	c := graph.NewUndirected[string]()
	c.AddEdge("A", "C")
	fmt.Printf("a==b: %v, a==c: %v\n", a.Equal(b), a.Equal(c))
	// Output:
	// a==b: true, a==c: false
}

func ExampleUndirected_Clear() {
	g := graph.NewUndirected[string]()
	g.AddEdge("A", "B")
	g.Clear()
	fmt.Println(g.VertexCount(), g.EdgeCount())
	// Output:
	// 0 0
}

func ExampleUndirected_String() {
	g := graph.NewUndirected[string]()
	g.AddVertex("A")
	fmt.Println(g.String())
	// Output:
	// graph[A]
}

func ExampleDirected_AddVertex() {
	g := graph.NewDirected[string]()
	g.AddVertex("A")
	fmt.Printf("has A: %v, vertices: %d\n", g.HasVertex("A"), g.VertexCount())
	// Output:
	// has A: true, vertices: 1
}

func ExampleDirected_DeleteVertex() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	g.DeleteVertex("A")
	fmt.Println(g.VertexCount(), g.EdgeCount())
	// Output:
	// 1 0
}

func ExampleDirected_AddEdge() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	fmt.Println(g.EdgeCount())
	// Output:
	// 1
}

func ExampleDirected_DeleteEdge() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	g.DeleteEdge("A", "B")
	fmt.Println(g.EdgeCount())
	// Output:
	// 0
}

func ExampleDirected_HasVertex() {
	g := graph.NewDirected[string]()
	g.AddVertex("A")
	fmt.Printf("has A: %v, has B: %v\n", g.HasVertex("A"), g.HasVertex("B"))
	// Output:
	// has A: true, has B: false
}

func ExampleDirected_HasEdge() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	fmt.Printf("A->B: %v, B->A: %v\n", g.HasEdge("A", "B"), g.HasEdge("B", "A"))
	// Output:
	// A->B: true, B->A: false
}

func ExampleDirected_VertexCount() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	fmt.Println(g.VertexCount())
	// Output:
	// 2
}

func ExampleDirected_EdgeCount() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	fmt.Println(g.EdgeCount())
	// Output:
	// 1
}

func ExampleDirected_Degree() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	g.AddEdge("C", "A")
	fmt.Println(g.Degree("A"))
	// Output:
	// 2 true
}

func ExampleDirected_InDegree() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	inB, okB := g.InDegree("B")
	inA, okA := g.InDegree("A")
	fmt.Printf("in(B): %d (ok=%v), in(A): %d (ok=%v)\n", inB, okB, inA, okA)
	// Output:
	// in(B): 1 (ok=true), in(A): 0 (ok=true)
}

func ExampleDirected_OutDegree() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	outA, okA := g.OutDegree("A")
	outB, okB := g.OutDegree("B")
	fmt.Printf("out(A): %d (ok=%v), out(B): %d (ok=%v)\n", outA, okA, outB, okB)
	// Output:
	// out(A): 1 (ok=true), out(B): 0 (ok=true)
}

func ExampleDirected_Vertices() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	for v := range g.Vertices() {
		fmt.Println(v)
	}
	// Unordered output:
	// A
	// B
}

func ExampleDirected_Successors() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	g.AddEdge("A", "C")
	for to := range g.Successors("A") {
		fmt.Println(to)
	}
	// Unordered output:
	// B
	// C
}

func ExampleDirected_Predecessors() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "C")
	g.AddEdge("B", "C")
	for from := range g.Predecessors("C") {
		fmt.Println(from)
	}
	// Unordered output:
	// A
	// B
}

func ExampleDirected_Edges() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	for from, to := range g.Edges() {
		fmt.Printf("%s->%s\n", from, to)
	}
	// Output:
	// A->B
}

func ExampleDirected_Clone() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	cp := g.Clone()
	cp.AddVertex("C")
	fmt.Println(g.VertexCount(), cp.VertexCount())
	// Output:
	// 2 3
}

func ExampleDirected_Equal() {
	a := graph.NewDirected[string]()
	a.AddEdge("A", "B")
	b := graph.NewDirected[string]()
	b.AddEdge("A", "B")
	c := graph.NewDirected[string]()
	c.AddEdge("B", "A")
	fmt.Printf("a==b: %v, a==c: %v\n", a.Equal(b), a.Equal(c))
	// Output:
	// a==b: true, a==c: false
}

func ExampleDirected_Clear() {
	g := graph.NewDirected[string]()
	g.AddEdge("A", "B")
	g.Clear()
	fmt.Println(g.VertexCount(), g.EdgeCount())
	// Output:
	// 0 0
}

func ExampleDirected_String() {
	g := graph.NewDirected[string]()
	g.AddVertex("A")
	fmt.Println(g.String())
	// Output:
	// digraph[A]
}
