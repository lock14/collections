package labeledgraph_test

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/lock14/collections/hashset"
	"github.com/lock14/collections/heap"
	"github.com/lock14/collections/labeledgraph"
)

func ExampleNewUndirected() {
	g := labeledgraph.NewUndirected[string, int](labeledgraph.WithCapacity(16))
	g.AddEdge("A", "B", 5)
	fmt.Println(g.HasEdge("A", "B"), g.HasEdge("B", "A"), g.EdgeCount())
	// Output:
	// true true 1
}

func ExampleNewDirected() {
	g := labeledgraph.NewDirected[string, int](labeledgraph.WithCapacity(16))
	g.AddEdge("A", "B", 5)
	fmt.Println(g.HasEdge("A", "B"), g.HasEdge("B", "A"), g.EdgeCount())
	// Output:
	// true false 1
}

func ExampleDirected() {
	g := labeledgraph.NewDirected[string, string]()
	g.AddEdge("Alice", "Bob", "Knows")
	g.AddEdge("Bob", "Charlie", "Likes")
	g.AddEdge("Alice", "Charlie", "Dislikes")

	for to, relation := range g.Successors("Alice") {
		fmt.Printf("Alice %s %s\n", relation, to)
	}
	// Unordered output:
	// Alice Knows Bob
	// Alice Dislikes Charlie
}

func ExampleUndirected() {
	g := labeledgraph.NewUndirected[string, int]()
	g.AddEdge("A", "B", 4)
	g.AddEdge("B", "C", 6)

	total := 0
	for e := range g.Edges() {
		total += e.Label
	}
	fmt.Println(total)
	// Output:
	// 10
}

func ExampleDirected_shortestPath() {
	g := labeledgraph.NewDirected[string, int]()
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

	pq := heap.NewFunc[pathNode](func(a, b pathNode) int {
		return cmp.Compare(a.dist, b.dist)
	})
	distances := map[string]int{"A": 0}
	previous := make(map[string]string)
	pq.Push(pathNode{vertex: "A", dist: 0})

	for pq.Len() > 0 {
		current, _ := pq.Pop()
		if current.dist > distances[current.vertex] {
			continue
		}
		for to, weight := range g.Successors(current.vertex) {
			nextDist := current.dist + weight
			if d, ok := distances[to]; !ok || nextDist < d {
				distances[to] = nextDist
				previous[to] = current.vertex
				pq.Push(pathNode{vertex: to, dist: nextDist})
			}
		}
	}

	var path []string
	for curr := "F"; curr != ""; curr = previous[curr] {
		path = append(path, curr)
	}
	slices.Reverse(path)
	fmt.Printf("Distance A->F: %d, path: %v\n", distances["F"], path)
	// Output:
	// Distance A->F: 20, path: [A C E D F]
}

func ExampleUndirected_minimumSpanningTree() {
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

	pq := heap.NewFunc[labeledgraph.Edge[string, int]](func(a, b labeledgraph.Edge[string, int]) int {
		return cmp.Compare(a.Label, b.Label)
	})
	visited := hashset.New[string]()
	visited.Add("A")
	for to, weight := range g.Neighbors("A") {
		pq.Push(labeledgraph.Edge[string, int]{From: "A", To: to, Label: weight})
	}

	totalCost := 0
	edgeCount := 0
	for pq.Len() > 0 {
		e, _ := pq.Pop()
		if visited.Has(e.To) {
			continue
		}
		visited.Add(e.To)
		totalCost += e.Label
		edgeCount++
		for to, weight := range g.Neighbors(e.To) {
			if !visited.Has(to) {
				pq.Push(labeledgraph.Edge[string, int]{From: e.To, To: to, Label: weight})
			}
		}
	}
	fmt.Printf("Total MST Cost: %d, Edges: %d\n", totalCost, edgeCount)
	// Output:
	// Total MST Cost: 37, Edges: 8
}
