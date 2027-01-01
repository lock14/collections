package labeledgraph

import (
	"slices"
	"strings"
	"testing"

	"github.com/lock14/collections/internal/proptest"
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

func assertUndirectedInvariants[V comparable, L comparable](t *rapid.T, g *Undirected[V, L]) {
	t.Helper()
	proptest.Equal(t, "freeVerts+vertexID == len(verts)", len(g.freeVerts)+len(g.vertexID), len(g.verts))
	proptest.Equal(t, "freeEdges+edgeCount == len(edges)", len(g.freeEdges)+g.edgeCount, len(g.edges))
	proptest.Equal(t, "len(edgeIndex) == edgeCount", len(g.edgeIndex), g.edgeCount)

	liveVerts := 0
	for i := range g.verts {
		vt := &g.verts[i]
		if !vt.alive {
			proptest.Equal(t, "dead vertex head == 0", vt.head, int32(0))
			proptest.Equal(t, "dead vertex deg == 0", vt.deg, int32(0))
			continue
		}
		liveVerts++
		id, ok := g.vertexID[vt.key]
		proptest.True(t, "live vertex in vertexID", ok)
		proptest.Equal(t, "vertexID bijection", id, int32(i))

		// Walk incidence list and verify acyclicity, prev links, and degree.
		cnt := int32(0)
		prev := int32(0)
		for eIdx := vt.head; eIdx != 0; {
			cnt++
			proptest.True(t, "incidence list acyclic", cnt <= int32(len(g.edges)))
			e := &g.edges[eIdx-1]
			proptest.True(t, "incident edge alive", e.alive)
			var ep, en int32
			if e.u == int32(i) {
				ep, en = e.uPrev, e.uNext
			} else {
				proptest.Equal(t, "edge touches vertex", e.v, int32(i))
				ep, en = e.vPrev, e.vNext
			}
			proptest.Equal(t, "incidence prev link", ep, prev)
			prev = eIdx
			eIdx = en
		}
		proptest.Equal(t, "deg matches incidence list length", vt.deg, cnt)
	}
	proptest.Equal(t, "liveVerts == len(vertexID)", liveVerts, len(g.vertexID))

	liveEdges := 0
	for i := range g.edges {
		e := &g.edges[i]
		if !e.alive {
			continue
		}
		liveEdges++
		proptest.True(t, "canonical u <= v", e.u <= e.v)
		proptest.True(t, "u alive", g.verts[e.u].alive)
		proptest.True(t, "v alive", g.verts[e.v].alive)
		idx, ok := g.edgeIndex[edgeKey(e.u, e.v)]
		proptest.True(t, "live edge in edgeIndex", ok)
		proptest.Equal(t, "edgeIndex bijection", idx, int32(i+1))
	}
	proptest.Equal(t, "liveEdges == edgeCount", liveEdges, g.edgeCount)
}

func assertDirectedInvariants[V comparable, L comparable](t *rapid.T, g *Directed[V, L]) {
	t.Helper()
	proptest.Equal(t, "freeVerts+vertexID == len(verts)", len(g.freeVerts)+len(g.vertexID), len(g.verts))
	proptest.Equal(t, "freeEdges+edgeCount == len(edges)", len(g.freeEdges)+g.edgeCount, len(g.edges))
	proptest.Equal(t, "len(edgeIndex) == edgeCount", len(g.edgeIndex), g.edgeCount)

	liveVerts := 0
	outTotal := int32(0)
	inTotal := int32(0)
	for i := range g.verts {
		vt := &g.verts[i]
		if !vt.alive {
			proptest.Equal(t, "dead vertex outHead == 0", vt.outHead, int32(0))
			proptest.Equal(t, "dead vertex inHead == 0", vt.inHead, int32(0))
			proptest.Equal(t, "dead vertex outDeg == 0", vt.outDeg, int32(0))
			proptest.Equal(t, "dead vertex inDeg == 0", vt.inDeg, int32(0))
			continue
		}
		liveVerts++
		id, ok := g.vertexID[vt.key]
		proptest.True(t, "live vertex in vertexID", ok)
		proptest.Equal(t, "vertexID bijection", id, int32(i))

		oc := int32(0)
		prev := int32(0)
		for eIdx := vt.outHead; eIdx != 0; {
			oc++
			proptest.True(t, "out list acyclic", oc <= int32(len(g.edges)))
			e := &g.edges[eIdx-1]
			proptest.True(t, "out edge alive", e.alive)
			proptest.Equal(t, "out edge from", e.from, int32(i))
			proptest.Equal(t, "out edge prev", e.outPrev, prev)
			prev = eIdx
			eIdx = e.outNext
		}
		proptest.Equal(t, "outDeg accurate", vt.outDeg, oc)
		outTotal += oc

		ic := int32(0)
		prev = 0
		for eIdx := vt.inHead; eIdx != 0; {
			ic++
			proptest.True(t, "in list acyclic", ic <= int32(len(g.edges)))
			e := &g.edges[eIdx-1]
			proptest.True(t, "in edge alive", e.alive)
			proptest.Equal(t, "in edge to", e.to, int32(i))
			proptest.Equal(t, "in edge prev", e.inPrev, prev)
			prev = eIdx
			eIdx = e.inNext
		}
		proptest.Equal(t, "inDeg accurate", vt.inDeg, ic)
		inTotal += ic
	}
	proptest.Equal(t, "liveVerts == len(vertexID)", liveVerts, len(g.vertexID))
	proptest.Equal(t, "edgeCount == outTotal", g.edgeCount, int(outTotal))
	proptest.Equal(t, "edgeCount == inTotal", g.edgeCount, int(inTotal))

	liveEdges := 0
	for i := range g.edges {
		e := &g.edges[i]
		if !e.alive {
			continue
		}
		liveEdges++
		proptest.True(t, "from alive", g.verts[e.from].alive)
		proptest.True(t, "to alive", g.verts[e.to].alive)
		idx, ok := g.edgeIndex[edgeKey(e.from, e.to)]
		proptest.True(t, "live edge in edgeIndex", ok)
		proptest.Equal(t, "edgeIndex bijection", idx, int32(i+1))
	}
	proptest.Equal(t, "liveEdges == edgeCount", liveEdges, g.edgeCount)
}

func TestLabeledGraph_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "Undirected/Stateful_model_and_invariants", func(t *rapid.T) {
		g := NewUndirected[int, int]()
		verts := make(map[int]struct{})
		edgeMap := make(map[edgePair]int)
		vGen := rapid.IntRange(0, 10)
		lGen := rapid.IntRange(-50, 50)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertUndirectedInvariants(t, g)
				proptest.Equal(t, "VertexCount", g.VertexCount(), len(verts))
				proptest.Equal(t, "EdgeCount", g.EdgeCount(), len(edgeMap))
				seen := make(map[edgePair]struct{}, len(edgeMap))
				for e := range g.Edges() {
					key := canonicalUndirected(e.From, e.To)
					_, dup := seen[key]
					proptest.False(t, "duplicate edge", dup)
					seen[key] = struct{}{}
					proptest.Equal(t, "edge label", e.Label, edgeMap[key])
				}
				proptest.Equal(t, "len(Edges)", len(seen), len(edgeMap))
				for v := range verts {
					deg, ok := g.Degree(v)
					proptest.True(t, "Degree ok", ok)
					nCount := 0
					for w, lbl := range g.Neighbors(v) {
						nCount++
						proptest.Equal(t, "neighbor label", lbl, edgeMap[canonicalUndirected(v, w)])
					}
					proptest.Equal(t, "len(Neighbors) == Degree", nCount, deg)
				}
				s := g.String()
				proptest.True(t, "String format", strings.HasPrefix(s, "graph[") && strings.HasSuffix(s, "]"))
			},
			"AddVertex": func(t *rapid.T) {
				v := vGen.Draw(t, "v")
				g.AddVertex(v)
				verts[v] = struct{}{}
			},
			"DeleteVertex": func(t *rapid.T) {
				v := vGen.Draw(t, "v")
				g.DeleteVertex(v)
				delete(verts, v)
				for e := range edgeMap {
					if e.u == v || e.v == v {
						delete(edgeMap, e)
					}
				}
			},
			"AddEdge": func(t *rapid.T) {
				u := vGen.Draw(t, "u")
				v := vGen.Draw(t, "v")
				l := lGen.Draw(t, "l")
				g.AddEdge(u, v, l)
				verts[u] = struct{}{}
				verts[v] = struct{}{}
				edgeMap[canonicalUndirected(u, v)] = l
			},
			"DeleteEdge": func(t *rapid.T) {
				u := vGen.Draw(t, "u")
				v := vGen.Draw(t, "v")
				g.DeleteEdge(u, v)
				delete(edgeMap, canonicalUndirected(u, v))
			},
			"SetLabel": func(t *rapid.T) {
				u := vGen.Draw(t, "u")
				v := vGen.Draw(t, "v")
				l := lGen.Draw(t, "l")
				key := canonicalUndirected(u, v)
				_, existed := edgeMap[key]
				got := g.SetLabel(u, v, l)
				proptest.Equal(t, "SetLabel bool", got, existed)
				if existed {
					edgeMap[key] = l
				}
			},
			"Clear": func(_ *rapid.T) {
				g.Clear()
				clear(verts)
				clear(edgeMap)
			},
		})
	})

	proptest.Check(t, "Directed/Stateful_model_and_invariants", func(t *rapid.T) {
		g := NewDirected[int, int]()
		verts := make(map[int]struct{})
		edgeMap := make(map[edgePair]int)
		vGen := rapid.IntRange(0, 10)
		lGen := rapid.IntRange(-50, 50)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertDirectedInvariants(t, g)
				proptest.Equal(t, "VertexCount", g.VertexCount(), len(verts))
				proptest.Equal(t, "EdgeCount", g.EdgeCount(), len(edgeMap))
				seen := make(map[edgePair]struct{}, len(edgeMap))
				for e := range g.Edges() {
					key := edgePair{u: e.From, v: e.To}
					_, dup := seen[key]
					proptest.False(t, "duplicate edge", dup)
					seen[key] = struct{}{}
					proptest.Equal(t, "edge label", e.Label, edgeMap[key])
				}
				proptest.Equal(t, "len(Edges)", len(seen), len(edgeMap))
				for v := range verts {
					inD, _ := g.InDegree(v)
					outD, _ := g.OutDegree(v)
					deg, _ := g.Degree(v)
					proptest.Equal(t, "Degree == in+out", deg, inD+outD)
					sc := 0
					for w, lbl := range g.Successors(v) {
						sc++
						proptest.Equal(t, "successor label", lbl, edgeMap[edgePair{u: v, v: w}])
					}
					pc := 0
					for u, lbl := range g.Predecessors(v) {
						pc++
						proptest.Equal(t, "predecessor label", lbl, edgeMap[edgePair{u: u, v: v}])
					}
					proptest.Equal(t, "len(Successors) == OutDegree", sc, outD)
					proptest.Equal(t, "len(Predecessors) == InDegree", pc, inD)
				}
				s := g.String()
				proptest.True(t, "String format", strings.HasPrefix(s, "digraph[") && strings.HasSuffix(s, "]"))
			},
			"AddVertex": func(t *rapid.T) {
				v := vGen.Draw(t, "v")
				g.AddVertex(v)
				verts[v] = struct{}{}
			},
			"DeleteVertex": func(t *rapid.T) {
				v := vGen.Draw(t, "v")
				g.DeleteVertex(v)
				delete(verts, v)
				for e := range edgeMap {
					if e.u == v || e.v == v {
						delete(edgeMap, e)
					}
				}
			},
			"AddEdge": func(t *rapid.T) {
				u := vGen.Draw(t, "u")
				v := vGen.Draw(t, "v")
				l := lGen.Draw(t, "l")
				g.AddEdge(u, v, l)
				verts[u] = struct{}{}
				verts[v] = struct{}{}
				edgeMap[edgePair{u: u, v: v}] = l
			},
			"DeleteEdge": func(t *rapid.T) {
				u := vGen.Draw(t, "u")
				v := vGen.Draw(t, "v")
				g.DeleteEdge(u, v)
				delete(edgeMap, edgePair{u: u, v: v})
			},
			"SetLabel": func(t *rapid.T) {
				u := vGen.Draw(t, "u")
				v := vGen.Draw(t, "v")
				l := lGen.Draw(t, "l")
				key := edgePair{u: u, v: v}
				_, existed := edgeMap[key]
				got := g.SetLabel(u, v, l)
				proptest.Equal(t, "SetLabel bool", got, existed)
				if existed {
					edgeMap[key] = l
				}
			},
			"Clear": func(_ *rapid.T) {
				g.Clear()
				clear(verts)
				clear(edgeMap)
			},
		})
	})

	proptest.Check(t, "NonComparable/Slice_labels_Equal_and_Clone_isolation", func(t *rapid.T) {
		u1 := NewUndirected[int, []int]()
		u2 := NewUndirected[int, []int]()
		d1 := NewDirected[int, []int]()
		d2 := NewDirected[int, []int]()
		n := rapid.IntRange(0, 15).Draw(t, "n")
		for range n {
			a := rapid.IntRange(0, 6).Draw(t, "a")
			b := rapid.IntRange(0, 6).Draw(t, "b")
			lbl := rapid.SliceOfN(rapid.IntRange(0, 5), 0, 4).Draw(t, "lbl")
			u1.AddEdge(a, b, slices.Clone(lbl))
			u2.AddEdge(b, a, slices.Clone(lbl))
			d1.AddEdge(a, b, slices.Clone(lbl))
			d2.AddEdge(a, b, slices.Clone(lbl))
		}
		proptest.True(t, "Undirected Equal", u1.Equal(u2, slices.Equal[[]int]))
		proptest.True(t, "Directed Equal", d1.Equal(d2, slices.Equal[[]int]))
		uc := u1.Clone()
		dc := d1.Clone()
		uc.AddVertex(99)
		dc.AddVertex(99)
		proptest.False(t, "Undirected clone isolated", u1.HasVertex(99))
		proptest.False(t, "Directed clone isolated", d1.HasVertex(99))
	})

	wAlgo := proptest.NewWitness(t, "has_cycle", "is_dag", "nontrivial_scc")
	proptest.Check(t, "Algorithms/Topo_Cycle_SCC_Reach_and_Dijkstra", func(t *rapid.T) {
		dg := NewDirected[int, int]()
		rev := NewDirected[int, int]()
		ug := NewUndirected[int, int]()
		nVerts := rapid.IntRange(1, 10).Draw(t, "nVerts")
		for v := range nVerts {
			dg.AddVertex(v)
			rev.AddVertex(v)
			ug.AddVertex(v)
		}
		nEdges := rapid.IntRange(0, 20).Draw(t, "nEdges")
		for range nEdges {
			u := rapid.IntRange(0, nVerts-1).Draw(t, "u")
			v := rapid.IntRange(0, nVerts-1).Draw(t, "v")
			w := rapid.IntRange(0, 15).Draw(t, "w")
			dg.AddEdge(u, v, w)
			rev.AddEdge(v, u, w)
			ug.AddEdge(u, v, w)
		}

		order, acyclic := dg.TopologicalSort()
		cycle, hasCycle := dg.FindCycle()
		proptest.Equal(t, "hasCycle == !acyclic", hasCycle, !acyclic)
		if acyclic {
			pos := make(map[int]int, len(order))
			for i, v := range order {
				pos[v] = i
			}
			for e := range dg.Edges() {
				proptest.True(t, "topo edge order", pos[e.From] < pos[e.To])
			}
		} else {
			proptest.True(t, "cycle closed", len(cycle) >= 2 && cycle[0] == cycle[len(cycle)-1])
			for i := range len(cycle) - 1 {
				proptest.True(t, "cycle edge exists", dg.HasEdge(cycle[i], cycle[i+1]))
			}
		}

		if acyclic {
			wAlgo.Hit("is_dag")
		} else {
			wAlgo.Hit("has_cycle")
		}
		// SCC partition check against independent Floyd-Warshall reachability.
		sccs := dg.StronglyConnectedComponents()
		sccID := make(map[int]int, nVerts)
		for i, comp := range sccs {
			proptest.True(t, "SCC non-empty", len(comp) > 0)
			if len(comp) >= 2 {
				wAlgo.Hit("nontrivial_scc")
			}
			for _, v := range comp {
				proptest.True(t, "SCC vertex in range", v >= 0 && v < nVerts)
				_, dup := sccID[v]
				proptest.False(t, "SCC disjoint", dup)
				sccID[v] = i
			}
		}
		proptest.Equal(t, "SCC covers all vertices", len(sccID), nVerts)
		reach := make([][]bool, nVerts)
		for i := range nVerts {
			reach[i] = make([]bool, nVerts)
			reach[i][i] = true
		}
		for e := range dg.Edges() {
			reach[e.From][e.To] = true
		}
		for k := range nVerts {
			for i := range nVerts {
				for j := range nVerts {
					if reach[i][k] && reach[k][j] {
						reach[i][j] = true
					}
				}
			}
		}
		for u := range nVerts {
			for v := range nVerts {
				mutual := reach[u][v] && reach[v][u]
				proptest.Equal(t, "SCC iff mutual reachability", sccID[u] == sccID[v], mutual)
			}
		}
		for e := range dg.Edges() {
			// Reverse topological order: edges go from higher index to lower
			// or equal index.
			proptest.True(t, "SCC condensation order", sccID[e.From] >= sccID[e.To])
		}

		// Ancestors == Reachable on reversed graph.
		target := rapid.IntRange(0, nVerts-1).Draw(t, "target")
		anc := dg.Ancestors(target)
		revReach := rev.Reachable(target)
		slices.Sort(anc)
		slices.Sort(revReach)
		proptest.SliceEqual(t, "Ancestors == rev.Reachable", anc, revReach)

		// Undirected ConnectedComponents partition check against independent reachability.
		comps := ug.ConnectedComponents()
		ccID := make(map[int]int, nVerts)
		for i, c := range comps {
			proptest.True(t, "CC non-empty", len(c) > 0)
			for _, v := range c {
				proptest.True(t, "CC vertex in range", v >= 0 && v < nVerts)
				_, dup := ccID[v]
				proptest.False(t, "CC disjoint", dup)
				ccID[v] = i
			}
		}
		proptest.Equal(t, "ConnectedComponents covers all", len(ccID), nVerts)
		ureach := make([][]bool, nVerts)
		for i := range nVerts {
			ureach[i] = make([]bool, nVerts)
			ureach[i][i] = true
		}
		for e := range ug.Edges() {
			ureach[e.From][e.To] = true
			ureach[e.To][e.From] = true
		}
		for k := range nVerts {
			for i := range nVerts {
				for j := range nVerts {
					if ureach[i][k] && ureach[k][j] {
						ureach[i][j] = true
					}
				}
			}
		}
		for u := range nVerts {
			for v := range nVerts {
				proptest.Equal(t, "CC iff undirected reachable", ccID[u] == ccID[v], ureach[u][v])
			}
		}

		// Dijkstra vs Bellman-Ford on directed graph.
		start := rapid.IntRange(0, nVerts-1).Draw(t, "start")
		goal := rapid.IntRange(0, nVerts-1).Draw(t, "goal")
		path, dist, ok := ShortestPathDirected(dg, start, goal, func(w int) int { return w })
		bfDist := make(map[int]int, nVerts)
		bfDist[start] = 0
		for range nVerts - 1 {
			for e := range dg.Edges() {
				if du, seen := bfDist[e.From]; seen {
					nd := du + e.Label
					if dv, seenV := bfDist[e.To]; !seenV || nd < dv {
						bfDist[e.To] = nd
					}
				}
			}
		}
		wantDist, wantOK := bfDist[goal]
		proptest.Equal(t, "Dijkstra ok == BF ok", ok, wantOK)
		if ok {
			proptest.Equal(t, "Dijkstra dist == BF dist", dist, wantDist)
			sum := 0
			for i := range len(path) - 1 {
				lbl, has := dg.Label(path[i], path[i+1])
				proptest.True(t, "path edge exists", has)
				sum += lbl
			}
			proptest.Equal(t, "path weight sum", sum, dist)
		}
	})
	wAlgo.Verify()
}

func TestLabeledGraph_Complexity(t *testing.T) {
	dg := NewDirected[int, int](WithCapacity(512))
	ug := NewUndirected[int, int](WithCapacity(512))
	for i := range 512 {
		dg.AddEdge(i, (i+1)%512, i)
		dg.AddEdge(i, (i+7)%512, i)
		ug.AddEdge(i, (i+1)%512, i)
		ug.AddEdge(i, (i+7)%512, i)
	}

	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Directed_reads", func() {
		sinkBool = dg.HasVertex(10) && dg.HasEdge(10, 11)
		lbl, _ := dg.Label(10, 11)
		deg, _ := dg.Degree(10)
		inD, _ := dg.InDegree(10)
		outD, _ := dg.OutDegree(10)
		sink = lbl + deg + inD + outD
	})
	proptest.AssertZeroAllocs(t, "Undirected_reads", func() {
		sinkBool = ug.HasVertex(10) && ug.HasEdge(10, 11)
		lbl, _ := ug.Label(10, 11)
		deg, _ := ug.Degree(10)
		sink = lbl + deg
	})
	proptest.AssertZeroAllocsIter(t, "Directed_iterators", func() int {
		sum, n := 0, 0
		for w, lbl := range dg.Successors(10) {
			sum += w + lbl
			n++
		}
		for u, lbl := range dg.Predecessors(10) {
			sum += u + lbl
			n++
		}
		for e := range dg.Edges() {
			sum += e.From + e.To + e.Label
			n++
			break
		}
		sink = sum
		return n
	})
	proptest.AssertZeroAllocsIter(t, "Undirected_iterators", func() int {
		sum, n := 0, 0
		for w, lbl := range ug.Neighbors(10) {
			sum += w + lbl
			n++
		}
		for e := range ug.Edges() {
			sum += e.From + e.To + e.Label
			n++
			break
		}
		sink = sum
		return n
	})
	_, _ = sink, sinkBool
}

func TestLabeledGraph_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	var sinkBool bool
	proptest.AssertBigO(t, "Directed_HasEdge_and_Successors", proptest.BigO1, proptest.GraphSizes, func(n int) func(int) {
		g := NewDirected[int, int](WithCapacity(n))
		for i := range n {
			g.AddEdge(i, (i+1)%n, i)
			g.AddEdge(i, (i+2)%n, i)
			g.AddEdge(i, (i+3)%n, i)
			g.AddEdge(i, (i+4)%n, i)
		}
		return func(iters int) {
			for i := range iters {
				u := i % n
				sinkBool = g.HasEdge(u, (u+1)%n)
				sum := 0
				for v := range g.Successors(u) {
					sum += v
				}
				sink = sum
			}
		}
	})
	proptest.AssertBigO(t, "Undirected_Edges", proptest.BigON, proptest.GraphSizes, func(n int) func(int) {
		g := NewUndirected[int, int](WithCapacity(n))
		for i := range n {
			g.AddEdge(i, (i+1)%n, i)
			g.AddEdge(i, (i+2)%n, i)
		}
		return func(iters int) {
			for range iters {
				sum := 0
				for e := range g.Edges() {
					sum += e.From + e.To + e.Label
				}
				sink = sum
			}
		}
	})
	_, _ = sink, sinkBool
}
