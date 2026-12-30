package labeledgraph_test

import (
	"fmt"

	"github.com/lock14/collections/labeledgraph"
)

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
	fmt.Println(g.HasEdge("A", "B"), g.HasEdge("B", "A"))
	// Output:
	// true false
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
	fmt.Println(g.HasVertex("A"))
	// Output:
	// true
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
	fmt.Println(g.HasVertex("A"), g.HasVertex("B"))
	// Output:
	// true false
}

func ExampleUndirected_HasEdge() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 3)
	fmt.Println(g.HasEdge("A", "B"), g.HasEdge("B", "A"))
	// Output:
	// true true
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
	fmt.Println(a.Equal(b, func(x, y int) bool { return x == y }))
	// Output:
	// true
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
	fmt.Println(g.HasVertex("A"))
	// Output:
	// true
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
	fmt.Println(g.HasVertex("A"), g.HasVertex("B"))
	// Output:
	// true false
}

func ExampleDirected_HasEdge() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 3)
	fmt.Println(g.HasEdge("A", "B"), g.HasEdge("B", "A"))
	// Output:
	// true false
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
	fmt.Println(inB, okB, inA, okA)
	// Output:
	// 1 true 0 true
}

func ExampleDirected_OutDegree() {
	g := labeledgraph.NewDirected[string, int]()
	g.AddEdge("A", "B", 1)
	outA, okA := g.OutDegree("A")
	outB, okB := g.OutDegree("B")
	fmt.Println(outA, okA, outB, okB)
	// Output:
	// 1 true 0 true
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
	fmt.Println(a.Equal(b, func(x, y int) bool { return x == y }))
	// Output:
	// true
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
