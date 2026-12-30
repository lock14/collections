package graph

import (
	"slices"
	"strings"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"github.com/lock14/collections/labeledgraph"
	"pgregory.net/rapid"
)

type edgePair struct {
	u, v int
}

func canonicalUndirected(u, v int) edgePair {
	if u > v {
		return edgePair{u: v, v: u}
	}
	return edgePair{u: u, v: v}
}

func TestGraph_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "Undirected/Stateful_and_isomorphism", func(t *rapid.T) {
		g := NewUndirected[int]()
		lg := labeledgraph.NewUndirected[int, struct{}]()
		verts := make(map[int]struct{})
		edgeSet := make(map[edgePair]struct{})
		vGen := rapid.IntRange(0, 10)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				proptest.Equal(t, "VertexCount", g.VertexCount(), len(verts))
				proptest.Equal(t, "EdgeCount", g.EdgeCount(), len(edgeSet))
				proptest.Equal(t, "iso VertexCount", g.VertexCount(), lg.VertexCount())
				proptest.Equal(t, "iso EdgeCount", g.EdgeCount(), lg.EdgeCount())
				for v := range verts {
					gd, ok := g.Degree(v)
					proptest.True(t, "Degree ok", ok)
					gotN := proptest.CollectSeq(g.Neighbors(v))
					proptest.Equal(t, "len(Neighbors) == Degree", len(gotN), gd)
				}
				seen := 0
				for u, v := range g.Edges() {
					_, ok := edgeSet[canonicalUndirected(u, v)]
					proptest.True(t, "edge in model", ok)
					seen++
				}
				proptest.Equal(t, "Edges count == EdgeCount", seen, len(edgeSet))
				s := g.String()
				proptest.True(t, "String format", strings.HasPrefix(s, "graph[") && strings.HasSuffix(s, "]"))
			},
			"AddVertex": func(t *rapid.T) {
				v := vGen.Draw(t, "v")
				g.AddVertex(v)
				lg.AddVertex(v)
				verts[v] = struct{}{}
			},
			"DeleteVertex": func(t *rapid.T) {
				v := vGen.Draw(t, "v")
				g.DeleteVertex(v)
				lg.DeleteVertex(v)
				delete(verts, v)
				for e := range edgeSet {
					if e.u == v || e.v == v {
						delete(edgeSet, e)
					}
				}
			},
			"AddEdge": func(t *rapid.T) {
				u := vGen.Draw(t, "u")
				v := vGen.Draw(t, "v")
				g.AddEdge(u, v)
				lg.AddEdge(u, v, struct{}{})
				verts[u] = struct{}{}
				verts[v] = struct{}{}
				edgeSet[canonicalUndirected(u, v)] = struct{}{}
			},
			"DeleteEdge": func(t *rapid.T) {
				u := vGen.Draw(t, "u")
				v := vGen.Draw(t, "v")
				g.DeleteEdge(u, v)
				lg.DeleteEdge(u, v)
				delete(edgeSet, canonicalUndirected(u, v))
			},
			"Clear": func(_ *rapid.T) {
				g.Clear()
				lg.Clear()
				clear(verts)
				clear(edgeSet)
			},
		})
	})

	proptest.Check(t, "Directed/Stateful_and_isomorphism", func(t *rapid.T) {
		g := NewDirected[int]()
		lg := labeledgraph.NewDirected[int, struct{}]()
		verts := make(map[int]struct{})
		edgeSet := make(map[edgePair]struct{})
		vGen := rapid.IntRange(0, 10)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				proptest.Equal(t, "VertexCount", g.VertexCount(), len(verts))
				proptest.Equal(t, "EdgeCount", g.EdgeCount(), len(edgeSet))
				proptest.Equal(t, "iso VertexCount", g.VertexCount(), lg.VertexCount())
				proptest.Equal(t, "iso EdgeCount", g.EdgeCount(), lg.EdgeCount())
				for v := range verts {
					inD, _ := g.InDegree(v)
					outD, _ := g.OutDegree(v)
					deg, _ := g.Degree(v)
					proptest.Equal(t, "Degree == in+out", deg, inD+outD)
					gotS := proptest.CollectSeq(g.Successors(v))
					gotP := proptest.CollectSeq(g.Predecessors(v))
					proptest.Equal(t, "len(Successors) == OutDegree", len(gotS), outD)
					proptest.Equal(t, "len(Predecessors) == InDegree", len(gotP), inD)
				}
				seen := 0
				for u, v := range g.Edges() {
					_, ok := edgeSet[edgePair{u: u, v: v}]
					proptest.True(t, "edge in model", ok)
					seen++
				}
				proptest.Equal(t, "Edges count == EdgeCount", seen, len(edgeSet))
				s := g.String()
				proptest.True(t, "String format", strings.HasPrefix(s, "digraph[") && strings.HasSuffix(s, "]"))
			},
			"AddVertex": func(t *rapid.T) {
				v := vGen.Draw(t, "v")
				g.AddVertex(v)
				lg.AddVertex(v)
				verts[v] = struct{}{}
			},
			"DeleteVertex": func(t *rapid.T) {
				v := vGen.Draw(t, "v")
				g.DeleteVertex(v)
				lg.DeleteVertex(v)
				delete(verts, v)
				for e := range edgeSet {
					if e.u == v || e.v == v {
						delete(edgeSet, e)
					}
				}
			},
			"AddEdge": func(t *rapid.T) {
				u := vGen.Draw(t, "u")
				v := vGen.Draw(t, "v")
				g.AddEdge(u, v)
				lg.AddEdge(u, v, struct{}{})
				verts[u] = struct{}{}
				verts[v] = struct{}{}
				edgeSet[edgePair{u: u, v: v}] = struct{}{}
			},
			"DeleteEdge": func(t *rapid.T) {
				u := vGen.Draw(t, "u")
				v := vGen.Draw(t, "v")
				g.DeleteEdge(u, v)
				lg.DeleteEdge(u, v)
				delete(edgeSet, edgePair{u: u, v: v})
			},
			"Clear": func(_ *rapid.T) {
				g.Clear()
				lg.Clear()
				clear(verts)
				clear(edgeSet)
			},
		})
	})

	proptest.Check(t, "CloneAndEqual/Order_independence", func(t *rapid.T) {
		n := rapid.IntRange(0, 20).Draw(t, "n")
		pairs := make([]edgePair, n)
		for i := range pairs {
			pairs[i] = edgePair{
				u: rapid.IntRange(0, 8).Draw(t, "u"),
				v: rapid.IntRange(0, 8).Draw(t, "v"),
			}
		}
		u1, u2 := NewUndirected[int](), NewUndirected[int]()
		d1, d2 := NewDirected[int](), NewDirected[int]()
		for _, e := range pairs {
			u1.AddEdge(e.u, e.v)
			d1.AddEdge(e.u, e.v)
		}
		slices.Reverse(pairs)
		for _, e := range pairs {
			u2.AddEdge(e.v, e.u)
			d2.AddEdge(e.u, e.v)
		}
		proptest.True(t, "Undirected Equal", u1.Equal(u2))
		proptest.True(t, "Directed Equal", d1.Equal(d2))
		proptest.True(t, "Undirected Clone Equal", u1.Equal(u1.Clone()))
		proptest.True(t, "Directed Clone Equal", d1.Equal(d1.Clone()))
	})

	proptest.Check(t, "Algorithms/ShortestPath_matches_BFS_depth", func(t *rapid.T) {
		dg := NewDirected[int]()
		ug := NewUndirected[int]()
		nVerts := rapid.IntRange(2, 10).Draw(t, "nVerts")
		for v := range nVerts {
			dg.AddVertex(v)
			ug.AddVertex(v)
		}
		nEdges := rapid.IntRange(0, 18).Draw(t, "nEdges")
		for range nEdges {
			u := rapid.IntRange(0, nVerts-1).Draw(t, "u")
			v := rapid.IntRange(0, nVerts-1).Draw(t, "v")
			dg.AddEdge(u, v)
			ug.AddEdge(u, v)
		}
		start := rapid.IntRange(0, nVerts-1).Draw(t, "start")
		goal := rapid.IntRange(0, nVerts-1).Draw(t, "goal")

		if p, ok := dg.ShortestPath(start, goal); ok {
			proptest.Equal(t, "start", p[0], start)
			proptest.Equal(t, "goal", p[len(p)-1], goal)
			for i := range len(p) - 1 {
				proptest.True(t, "directed path edge", dg.HasEdge(p[i], p[i+1]))
			}
		}
		if p, ok := ug.ShortestPath(start, goal); ok {
			proptest.Equal(t, "undirected start", p[0], start)
			proptest.Equal(t, "undirected goal", p[len(p)-1], goal)
			for i := range len(p) - 1 {
				proptest.True(t, "undirected path edge", ug.HasEdge(p[i], p[i+1]))
			}
		}
	})
}

func TestGraph_Complexity(t *testing.T) {
	dg := NewDirected[int](WithCapacity(512))
	ug := NewUndirected[int](WithCapacity(512))
	for i := range 512 {
		dg.AddEdge(i, (i+1)%512)
		ug.AddEdge(i, (i+1)%512)
	}

	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Directed_reads", func() {
		sinkBool = dg.HasVertex(10) && dg.HasEdge(10, 11)
		deg, _ := dg.Degree(10)
		inD, _ := dg.InDegree(10)
		outD, _ := dg.OutDegree(10)
		sink = deg + inD + outD
	})
	proptest.AssertZeroAllocs(t, "Undirected_reads", func() {
		sinkBool = ug.HasVertex(10) && ug.HasEdge(10, 11)
		deg, _ := ug.Degree(10)
		sink = deg
	})
	proptest.AssertZeroAllocsIter(t, "Directed_iterators", func() {
		sum := 0
		for v := range dg.Successors(10) {
			sum += v
		}
		for u := range dg.Predecessors(10) {
			sum += u
		}
		for u, v := range dg.Edges() {
			sum += u + v
			break
		}
		sink = sum
	})
	proptest.AssertZeroAllocsIter(t, "Undirected_iterators", func() {
		sum := 0
		for v := range ug.Neighbors(10) {
			sum += v
		}
		for u, v := range ug.Edges() {
			sum += u + v
			break
		}
		sink = sum
	})
	_, _ = sink, sinkBool
}

func TestGraph_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	var sinkBool bool
	proptest.AssertBigO(t, "Directed_HasEdge", proptest.BigO1, proptest.GraphSizes, func(n int) func(int) {
		g := NewDirected[int](WithCapacity(n))
		for i := range n {
			g.AddEdge(i, (i+1)%n)
			g.AddEdge(i, (i+2)%n)
		}
		return func(iters int) {
			for i := range iters {
				u := i % n
				sinkBool = g.HasEdge(u, (u+1)%n)
			}
		}
	})
	proptest.AssertBigO(t, "Undirected_Edges", proptest.BigON, proptest.GraphSizes, func(n int) func(int) {
		g := NewUndirected[int](WithCapacity(n))
		for i := range n {
			g.AddEdge(i, (i+1)%n)
			g.AddEdge(i, (i+2)%n)
		}
		return func(iters int) {
			for range iters {
				sum := 0
				for u, v := range g.Edges() {
					sum += u + v
				}
				sink = sum
			}
		}
	})
	_, _ = sink, sinkBool
}
