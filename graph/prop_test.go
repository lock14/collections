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

	wSP := proptest.NewWitness(t, "directed_reachable", "directed_unreachable", "undirected_reachable", "undirected_unreachable")
	proptest.Check(t, "Algorithms/ShortestPath_matches_BFS_depth", func(t *rapid.T) {
		dg := NewDirected[int]()
		ug := NewUndirected[int]()
		nVerts := rapid.IntRange(2, 10).Draw(t, "nVerts")
		for v := range nVerts {
			dg.AddVertex(v)
			ug.AddVertex(v)
		}
		dirAdj := make([][]int, nVerts)
		undirAdj := make([][]int, nVerts)
		nEdges := rapid.IntRange(0, 18).Draw(t, "nEdges")
		for range nEdges {
			u := rapid.IntRange(0, nVerts-1).Draw(t, "u")
			v := rapid.IntRange(0, nVerts-1).Draw(t, "v")
			dg.AddEdge(u, v)
			ug.AddEdge(u, v)
			dirAdj[u] = append(dirAdj[u], v)
			undirAdj[u] = append(undirAdj[u], v)
			undirAdj[v] = append(undirAdj[v], u)
		}
		bfsDist := func(adj [][]int, src, dst int) int {
			dist := make([]int, len(adj))
			for i := range dist {
				dist[i] = -1
			}
			dist[src] = 0
			q := []int{src}
			for len(q) > 0 {
				u := q[0]
				q = q[1:]
				if u == dst {
					return dist[u]
				}
				for _, w := range adj[u] {
					if dist[w] == -1 {
						dist[w] = dist[u] + 1
						q = append(q, w)
					}
				}
			}
			return -1
		}
		start := rapid.IntRange(0, nVerts-1).Draw(t, "start")
		goal := rapid.IntRange(0, nVerts-1).Draw(t, "goal")

		wantDirDist := bfsDist(dirAdj, start, goal)
		p, ok := dg.ShortestPath(start, goal)
		proptest.Equal(t, "directed ShortestPath ok", ok, wantDirDist >= 0)
		if ok {
			wSP.Hit("directed_reachable")
			proptest.Equal(t, "directed dist", len(p)-1, wantDirDist)
			proptest.Equal(t, "start", p[0], start)
			proptest.Equal(t, "goal", p[len(p)-1], goal)
			for i := range len(p) - 1 {
				proptest.True(t, "directed path edge", dg.HasEdge(p[i], p[i+1]))
			}
		} else {
			wSP.Hit("directed_unreachable")
		}
		wantUndirDist := bfsDist(undirAdj, start, goal)
		pu, okU := ug.ShortestPath(start, goal)
		proptest.Equal(t, "undirected ShortestPath ok", okU, wantUndirDist >= 0)
		if okU {
			wSP.Hit("undirected_reachable")
			proptest.Equal(t, "undirected dist", len(pu)-1, wantUndirDist)
			proptest.Equal(t, "undirected start", pu[0], start)
			proptest.Equal(t, "undirected goal", pu[len(pu)-1], goal)
			for i := range len(pu) - 1 {
				proptest.True(t, "undirected path edge", ug.HasEdge(pu[i], pu[i+1]))
			}
		} else {
			wSP.Hit("undirected_unreachable")
		}
	})
	wSP.Verify()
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
	proptest.AssertZeroAllocsIter(t, "Directed_iterators", func() int {
		sum, n := 0, 0
		for v := range dg.Successors(10) {
			sum += v
			n++
		}
		for u := range dg.Predecessors(10) {
			sum += u
			n++
		}
		for u, v := range dg.Edges() {
			sum += u + v
			n++
			break
		}
		sink = sum
		return n
	})
	proptest.AssertZeroAllocsIter(t, "Undirected_iterators", func() int {
		sum, n := 0, 0
		for v := range ug.Neighbors(10) {
			sum += v
			n++
		}
		for u, v := range ug.Edges() {
			sum += u + v
			n++
			break
		}
		sink = sum
		return n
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
