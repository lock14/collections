package graph_test

import (
	"testing"

	"github.com/lock14/collections/graph"
)

const benchSize = 1000

var (
	sinkInt  int
	sinkBool bool
)

func buildBenchDirected(n int) *graph.Directed[int] {
	g := graph.NewDirected[int](graph.WithCapacity(n))
	for i := range n {
		g.AddEdge(i, (i+1)%n)
		g.AddEdge(i, (i+7)%n)
		g.AddEdge(i, (i+31)%n)
		g.AddEdge(i, (i+127)%n)
	}
	return g
}

func buildBenchUndirected(n int) *graph.Undirected[int] {
	g := graph.NewUndirected[int](graph.WithCapacity(n))
	for i := range n {
		g.AddEdge(i, (i+1)%n)
		g.AddEdge(i, (i+7)%n)
	}
	return g
}

func BenchmarkDirected_AddDeleteVertex(b *testing.B) {
	g := buildBenchDirected(benchSize)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		v := benchSize + (i & 1023)
		g.AddVertex(v)
		g.DeleteVertex(v)
	}
}

func BenchmarkDirected_AddDeleteEdge(b *testing.B) {
	g := buildBenchDirected(benchSize)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		u := i % benchSize
		v := (u + 503) % benchSize
		g.AddEdge(u, v)
		g.DeleteEdge(u, v)
	}
}

func BenchmarkDirected_HasEdge(b *testing.B) {
	g := buildBenchDirected(benchSize)
	b.ReportAllocs()
	var ok bool
	for i := 0; b.Loop(); i++ {
		u := i % benchSize
		ok = g.HasEdge(u, (u+1)%benchSize)
	}
	sinkBool = ok
}

func BenchmarkDirected_Successors(b *testing.B) {
	g := buildBenchDirected(benchSize)
	b.ReportAllocs()
	var sum int
	for i := 0; b.Loop(); i++ {
		for v := range g.Successors(i % benchSize) {
			sum += v
		}
	}
	sinkInt = sum
}

func BenchmarkDirected_Edges(b *testing.B) {
	g := buildBenchDirected(benchSize)
	b.ReportAllocs()
	var sum int
	for b.Loop() {
		for u, v := range g.Edges() {
			sum += u + v
		}
	}
	sinkInt = sum
}

func BenchmarkUndirected_HasEdge(b *testing.B) {
	g := buildBenchUndirected(benchSize)
	b.ReportAllocs()
	var ok bool
	for i := 0; b.Loop(); i++ {
		u := i % benchSize
		ok = g.HasEdge(u, (u+1)%benchSize)
	}
	sinkBool = ok
}

func BenchmarkUndirected_Neighbors(b *testing.B) {
	g := buildBenchUndirected(benchSize)
	b.ReportAllocs()
	var sum int
	for i := 0; b.Loop(); i++ {
		for v := range g.Neighbors(i % benchSize) {
			sum += v
		}
	}
	sinkInt = sum
}

func BenchmarkUndirected_Edges(b *testing.B) {
	g := buildBenchUndirected(benchSize)
	b.ReportAllocs()
	var sum int
	for b.Loop() {
		for u, v := range g.Edges() {
			sum += u + v
		}
	}
	sinkInt = sum
}

func BenchmarkDirected_AddVertex_Preallocated(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		g := graph.NewDirected[int](graph.WithCapacity(benchSize))
		for i := range benchSize {
			g.AddVertex(i)
		}
		sinkInt = g.VertexCount()
	}
}

func BenchmarkDirected_Vertices(b *testing.B) {
	g := buildBenchDirected(benchSize)
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for v := range g.Vertices() {
			sum += v
		}
		sinkInt = sum
	}
}

func BenchmarkDirected_Predecessors(b *testing.B) {
	g := buildBenchDirected(benchSize)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sum := 0
		for v := range g.Predecessors(i % benchSize) {
			sum += v
		}
		sinkInt = sum
	}
}

func BenchmarkDirected_TopologicalSort(b *testing.B) {
	g := graph.NewDirected[int](graph.WithCapacity(benchSize))
	for i := range benchSize - 1 {
		g.AddEdge(i, i+1)
	}
	b.ReportAllocs()
	for b.Loop() {
		order, ok := g.TopologicalSort()
		sinkInt = len(order)
		sinkBool = ok
	}
}

func BenchmarkDirected_FindCycle(b *testing.B) {
	g := graph.NewDirected[int](graph.WithCapacity(benchSize))
	for i := range benchSize - 1 {
		g.AddEdge(i, i+1)
	}
	b.ReportAllocs()
	for b.Loop() {
		cyc, ok := g.FindCycle()
		sinkInt = len(cyc)
		sinkBool = ok
	}
}

func BenchmarkDirected_ShortestPath(b *testing.B) {
	g := graph.NewDirected[int](graph.WithCapacity(benchSize))
	for i := range benchSize - 1 {
		g.AddEdge(i, i+1)
		if i+3 < benchSize {
			g.AddEdge(i, i+3)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		path, ok := g.ShortestPath(0, benchSize-1)
		sinkInt = len(path)
		sinkBool = ok
	}
}

func BenchmarkDirected_StronglyConnectedComponents(b *testing.B) {
	g := buildBenchDirected(benchSize)
	b.ReportAllocs()
	for b.Loop() {
		sinkInt = len(g.StronglyConnectedComponents())
	}
}

func BenchmarkUndirected_ConnectedComponents(b *testing.B) {
	g := buildBenchUndirected(benchSize)
	b.ReportAllocs()
	for b.Loop() {
		sinkInt = len(g.ConnectedComponents())
	}
}
