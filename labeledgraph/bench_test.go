package labeledgraph_test

import (
	"testing"

	"github.com/lock14/collections/labeledgraph"
)

const benchSize = 1000

var (
	sinkInt  int
	sinkBool bool
	sinkStr  string
)

func buildBenchDirected(n int) *labeledgraph.Directed[int, string] {
	g := labeledgraph.NewDirected[int, string](labeledgraph.WithCapacity(n))
	for i := range n {
		g.AddEdge(i, (i+1)%n, "w1")
		g.AddEdge(i, (i+7)%n, "w2")
		g.AddEdge(i, (i+31)%n, "w3")
		g.AddEdge(i, (i+127)%n, "w4")
	}
	return g
}

func buildBenchUndirected(n int) *labeledgraph.Undirected[int, string] {
	g := labeledgraph.NewUndirected[int, string](labeledgraph.WithCapacity(n))
	for i := range n {
		g.AddEdge(i, (i+1)%n, "w1")
		g.AddEdge(i, (i+7)%n, "w2")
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
		g.AddEdge(u, v, "dyn")
		g.DeleteEdge(u, v)
	}
}

func BenchmarkDirected_AddVertex_Preallocated(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		g := labeledgraph.NewDirected[int, string](labeledgraph.WithCapacity(benchSize))
		for i := range benchSize {
			g.AddVertex(i)
		}
		sinkInt = g.VertexCount()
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

func BenchmarkDirected_Label(b *testing.B) {
	g := buildBenchDirected(benchSize)
	b.ReportAllocs()
	var (
		lbl string
		ok  bool
	)
	for i := 0; b.Loop(); i++ {
		u := i % benchSize
		lbl, ok = g.Label(u, (u+1)%benchSize)
	}
	sinkStr = lbl
	sinkBool = ok
}

func BenchmarkDirected_Successors(b *testing.B) {
	g := buildBenchDirected(benchSize)
	b.ReportAllocs()
	var sum int
	for i := 0; b.Loop(); i++ {
		for v, lbl := range g.Successors(i % benchSize) {
			sum += v + len(lbl)
		}
	}
	sinkInt = sum
}

func BenchmarkDirected_Predecessors(b *testing.B) {
	g := buildBenchDirected(benchSize)
	b.ReportAllocs()
	var sum int
	for i := 0; b.Loop(); i++ {
		for u, lbl := range g.Predecessors(i % benchSize) {
			sum += u + len(lbl)
		}
	}
	sinkInt = sum
}

func BenchmarkDirected_Edges(b *testing.B) {
	g := buildBenchDirected(benchSize)
	b.ReportAllocs()
	var sum int
	for b.Loop() {
		for e := range g.Edges() {
			sum += e.From + e.To + len(e.Label)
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
		for v, lbl := range g.Neighbors(i % benchSize) {
			sum += v + len(lbl)
		}
	}
	sinkInt = sum
}

func BenchmarkUndirected_Edges(b *testing.B) {
	g := buildBenchUndirected(benchSize)
	b.ReportAllocs()
	var sum int
	for b.Loop() {
		for e := range g.Edges() {
			sum += e.From + e.To + len(e.Label)
		}
	}
	sinkInt = sum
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

func BenchmarkDirected_TopologicalSort(b *testing.B) {
	g := labeledgraph.NewDirected[int, int](labeledgraph.WithCapacity(benchSize))
	for i := range benchSize - 1 {
		g.AddEdge(i, i+1, 1)
	}
	b.ReportAllocs()
	for b.Loop() {
		order, ok := g.TopologicalSort()
		sinkInt = len(order)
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

func BenchmarkShortestPathDirected(b *testing.B) {
	g := labeledgraph.NewDirected[int, int](labeledgraph.WithCapacity(benchSize))
	for i := range benchSize - 1 {
		g.AddEdge(i, i+1, 1)
		if i+3 < benchSize {
			g.AddEdge(i, i+3, 4)
		}
	}
	weight := func(w int) int { return w }
	b.ReportAllocs()
	for b.Loop() {
		path, dist, ok := labeledgraph.ShortestPathDirected(g, 0, benchSize-1, weight)
		sinkInt = len(path) + dist
		sinkBool = ok
	}
}

func BenchmarkDirected_FindCycle(b *testing.B) {
	g := labeledgraph.NewDirected[int, int](labeledgraph.WithCapacity(benchSize))
	for i := range benchSize - 1 {
		g.AddEdge(i, i+1, 1)
	}
	b.ReportAllocs()
	for b.Loop() {
		cyc, ok := g.FindCycle()
		sinkInt = len(cyc)
		sinkBool = ok
	}
}

func BenchmarkShortestPathUndirected(b *testing.B) {
	g := labeledgraph.NewUndirected[int, int](labeledgraph.WithCapacity(benchSize))
	for i := range benchSize - 1 {
		g.AddEdge(i, i+1, 1)
		if i+3 < benchSize {
			g.AddEdge(i, i+3, 4)
		}
	}
	weight := func(w int) int { return w }
	b.ReportAllocs()
	for b.Loop() {
		path, dist, ok := labeledgraph.ShortestPathUndirected(g, 0, benchSize-1, weight)
		sinkInt = len(path) + dist
		sinkBool = ok
	}
}
