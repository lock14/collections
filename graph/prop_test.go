package graph

import (
	"slices"
	"strings"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"github.com/lock14/collections/labeledgraph"
	"pgregory.net/rapid"
)

func canonicalPair(u, v int, directed bool) edgePair {
	if !directed && u > v {
		return edgePair{u: v, v: u}
	}
	return edgePair{u: u, v: v}
}

func reachableSet(g *Graph[int], start int) map[int]bool {
	visited := make(map[int]bool)
	if !g.ContainsVertex(start) {
		return visited
	}
	queue := []int{start}
	visited[start] = true
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for next := range g.Successors(curr) {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	return visited
}

func assertGraphMatchesModel(
	t *rapid.T,
	g *Graph[int],
	directed bool,
	verts map[int]struct{},
	edgeSet map[edgePair]struct{},
) {
	t.Helper()
	proptest.Equal(t, "Directed", g.Directed(), directed)
	proptest.Equal(t, "Order", g.Order(), len(verts))
	proptest.Equal(t, "Size", g.Size(), len(edgeSet))

	gotVerts := proptest.CollectSeq(g.Vertices())
	proptest.Equal(t, "len(Vertices)", len(gotVerts), len(verts))
	for _, v := range gotVerts {
		_, ok := verts[v]
		proptest.True(t, "yielded vertex in model", ok)
		proptest.True(t, "ContainsVertex", g.ContainsVertex(v))
	}

	seenEdges := make(map[edgePair]struct{}, len(edgeSet))
	for u, v := range g.Edges() {
		key := canonicalPair(u, v, directed)
		_, dup := seenEdges[key]
		proptest.False(t, "Edges() yielded duplicate", dup)
		seenEdges[key] = struct{}{}
		_, ok := edgeSet[key]
		proptest.True(t, "Edges() edge in model", ok)
		proptest.True(t, "ContainsEdge", g.ContainsEdge(u, v))
	}
	proptest.Equal(t, "len(Edges) == Size", len(seenEdges), len(edgeSet))

	degSum := 0
	inDegSum := 0
	outDegSum := 0
	selfLoops := 0
	isolated := 0
	for v := range verts {
		deg, okD := g.Degree(v)
		inDeg, okI := g.InDegree(v)
		outDeg, okO := g.OutDegree(v)
		proptest.True(t, "Degree ok", okD && okI && okO)
		degSum += deg
		inDegSum += inDeg
		outDegSum += outDeg
		if deg == 0 {
			isolated++
		}
		if _, loop := edgeSet[edgePair{u: v, v: v}]; loop {
			selfLoops++
		}

		outEdges := collectEdges(g.OutEdges(v))
		inEdges := collectEdges(g.InEdges(v))
		incEdges := collectEdges(g.IncidentEdges(v))
		proptest.Equal(t, "len(OutEdges) == OutDegree", len(outEdges), outDeg)
		proptest.Equal(t, "len(InEdges) == InDegree", len(inEdges), inDeg)

		wantSuccs := make([]int, len(outEdges))
		for i, e := range outEdges {
			proptest.Equal(t, "OutEdges source", e.u, v)
			wantSuccs[i] = e.v
		}
		slices.Sort(wantSuccs)

		wantPreds := make([]int, len(inEdges))
		for i, e := range inEdges {
			proptest.Equal(t, "InEdges target", e.v, v)
			wantPreds[i] = e.u
		}
		slices.Sort(wantPreds)

		gotNeighbors := proptest.CollectSeq(g.Neighbors(v))
		slices.Sort(gotNeighbors)
		gotSuccs := proptest.CollectSeq(g.Successors(v))
		slices.Sort(gotSuccs)
		gotPreds := proptest.CollectSeq(g.Predecessors(v))
		slices.Sort(gotPreds)

		proptest.SliceEqual(t, "Neighbors == Successors", gotNeighbors, gotSuccs)
		proptest.SliceEqual(t, "Successors == OutEdges targets", gotSuccs, wantSuccs)
		proptest.SliceEqual(t, "Predecessors == InEdges sources", gotPreds, wantPreds)

		if directed {
			proptest.Equal(t, "directed Degree == In+Out", deg, inDeg+outDeg)
			wantInc := deg
			if _, loop := edgeSet[edgePair{u: v, v: v}]; loop {
				wantInc--
			}
			proptest.Equal(t, "directed IncidentEdges dedupes self-loop", len(incEdges), wantInc)
		} else {
			proptest.Equal(t, "undirected Degree == InDegree", deg, inDeg)
			proptest.Equal(t, "undirected Degree == OutDegree", deg, outDeg)
			proptest.SliceEqual(t, "undirected Predecessors == Neighbors", gotPreds, gotNeighbors)
			proptest.SliceEqual(t, "undirected IncidentEdges == OutEdges", incEdges, outEdges)
		}
	}
	if directed {
		proptest.Equal(t, "directed handshaking out", outDegSum, len(edgeSet))
		proptest.Equal(t, "directed handshaking in", inDegSum, len(edgeSet))
	} else {
		proptest.Equal(t, "undirected handshaking", degSum+selfLoops, 2*len(edgeSet))
	}

	str := g.String()
	wantPrefix := "graph["
	if directed {
		wantPrefix = "digraph["
	}
	proptest.True(t, "String prefix/suffix", strings.HasPrefix(str, wantPrefix) && strings.HasSuffix(str, "]"))
	inner := strings.TrimSuffix(strings.TrimPrefix(str, wantPrefix), "]")
	if len(verts) == 0 {
		proptest.Equal(t, "empty String inner", inner, "")
	} else {
		tokens := strings.Split(inner, ", ")
		proptest.Equal(t, "String token count", len(tokens), len(edgeSet)+isolated)
	}
}

func runGraphStateMachine(t *rapid.T, directed bool) {
	var opts []Option
	if directed {
		opts = append(opts, WithDirected())
	}
	g := New[int](opts...)
	verts := make(map[int]struct{})
	edgeSet := make(map[edgePair]struct{})
	vGen := rapid.IntRange(0, 10)

	t.Repeat(map[string]func(*rapid.T){
		"": func(t *rapid.T) {
			assertGraphMatchesModel(t, g, directed, verts, edgeSet)
		},
		"AddVertex_idempotent": func(t *rapid.T) {
			v := vGen.Draw(t, "v")
			g.AddVertex(v)
			g.AddVertex(v)
			verts[v] = struct{}{}
		},
		"RemoveVertex_exact_Size_delta": func(t *rapid.T) {
			v := vGen.Draw(t, "v")
			existed := g.ContainsVertex(v)
			orderBefore := g.Order()
			sizeBefore := g.Size()
			var expectedDrop int
			if existed {
				if directed {
					inD, _ := g.InDegree(v)
					outD, _ := g.OutDegree(v)
					expectedDrop = inD + outD
					if g.ContainsEdge(v, v) {
						expectedDrop--
					}
				} else {
					expectedDrop, _ = g.Degree(v)
				}
			}
			g.RemoveVertex(v)
			delete(verts, v)
			for e := range edgeSet {
				if e.u == v || e.v == v {
					delete(edgeSet, e)
				}
			}
			if existed {
				proptest.Equal(t, "Order - 1", g.Order(), orderBefore-1)
				proptest.Equal(t, "exact Size delta", g.Size(), sizeBefore-expectedDrop)
			}
		},
		"AddEdge_idempotent": func(t *rapid.T) {
			u := vGen.Draw(t, "u")
			v := vGen.Draw(t, "v")
			g.AddEdge(u, v)
			if !directed {
				g.AddEdge(v, u)
			} else {
				g.AddEdge(u, v)
			}
			verts[u] = struct{}{}
			verts[v] = struct{}{}
			edgeSet[canonicalPair(u, v, directed)] = struct{}{}
		},
		"RemoveEdge_preserves_endpoints": func(t *rapid.T) {
			u := vGen.Draw(t, "u")
			v := vGen.Draw(t, "v")
			orderBefore := g.Order()
			g.RemoveEdge(u, v)
			proptest.Equal(t, "RemoveEdge preserves Order", g.Order(), orderBefore)
			delete(edgeSet, canonicalPair(u, v, directed))
		},
		"MissingVertex_and_Iterators": func(t *rapid.T) {
			const missing = 999
			v := vGen.Draw(t, "v")
			proptest.False(t, "ContainsVertex(missing)", g.ContainsVertex(missing))
			proptest.False(t, "ContainsEdge(missing, v)", g.ContainsEdge(missing, v))
			_, okD := g.Degree(missing)
			_, okI := g.InDegree(missing)
			_, okO := g.OutDegree(missing)
			proptest.False(t, "Degrees(missing)", okD || okI || okO)
			proptest.SliceEqual(t, "Neighbors(missing)", proptest.CollectSeq(g.Neighbors(missing)), nil)
			proptest.SliceEqual(t, "Successors(missing)", proptest.CollectSeq(g.Successors(missing)), nil)
			proptest.SliceEqual(t, "Predecessors(missing)", proptest.CollectSeq(g.Predecessors(missing)), nil)
			g.RemoveVertex(missing)
			g.RemoveEdge(missing, v)

			proptest.AssertSeqContract(t, "Vertices", g.Vertices(), false)
			proptest.AssertSeqContract(t, "Neighbors", g.Neighbors(v), false)
			ek, _ := proptest.CollectSeq2Prefix(g.Edges(), 1)
			proptest.True(t, "Edges prefix(1)", len(ek) <= 1)
			ik, _ := proptest.CollectSeq2Prefix(g.IncidentEdges(v), 1)
			proptest.True(t, "IncidentEdges prefix(1)", len(ik) <= 1)
			ink, _ := proptest.CollectSeq2Prefix(g.InEdges(v), 1)
			proptest.True(t, "InEdges prefix(1)", len(ink) <= 1)
			outk, _ := proptest.CollectSeq2Prefix(g.OutEdges(v), 1)
			proptest.True(t, "OutEdges prefix(1)", len(outk) <= 1)
		},
		"Clear": func(_ *rapid.T) {
			g.Clear()
			clear(verts)
			clear(edgeSet)
		},
	})
}

func TestGraph_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "Undirected/Stateful_model_invariants_and_iterators", func(t *rapid.T) {
		runGraphStateMachine(t, false)
	})

	proptest.Check(t, "Directed/Stateful_model_invariants_and_iterators", func(t *rapid.T) {
		runGraphStateMachine(t, true)
	})

	proptest.Check(t, "Reachability/BFS_equivalence_monotonicity_and_Clone_invariance", func(t *rapid.T) {
		ug := New[int]()
		n := rapid.IntRange(0, 18).Draw(t, "n")
		for range n {
			ug.AddEdge(rapid.IntRange(0, 8).Draw(t, "u"), rapid.IntRange(0, 8).Draw(t, "v"))
		}
		verts := proptest.CollectSeq(ug.Vertices())
		reach := make(map[int]map[int]bool, len(verts))
		for _, v := range verts {
			reach[v] = reachableSet(ug, v)
			proptest.True(t, "reflexive", reach[v][v])
		}
		for _, u := range verts {
			for _, v := range verts {
				proptest.Equal(t, "symmetric", reach[u][v], reach[v][u])
				for _, w := range verts {
					if reach[u][v] && reach[v][w] {
						proptest.True(t, "transitive", reach[u][w])
					}
				}
			}
		}

		cloned := ug.Clone()
		for _, v := range verts {
			proptest.Equal(t, "Clone preserves reachability", len(reachableSet(cloned, v)), len(reach[v]))
		}
		ug.AddEdge(0, 8)
		for _, u := range verts {
			after := reachableSet(ug, u)
			for w := range reach[u] {
				proptest.True(t, "AddEdge monotonic", after[w])
			}
		}
	})

	proptest.Check(t, "CloneAndEqual/Equivalence_sensitivity_and_order_independence", func(t *rapid.T) {
		directed := rapid.Bool().Draw(t, "directed")
		var opts []Option
		if directed {
			opts = append(opts, WithDirected())
		}
		proptest.False(t, "empty directed != undirected", New[int]().Equal(New[int](WithDirected())))

		pairGen := rapid.Custom(func(t *rapid.T) edgePair {
			return edgePair{
				u: rapid.IntRange(0, 8).Draw(t, "u"),
				v: rapid.IntRange(0, 8).Draw(t, "v"),
			}
		})
		es := rapid.SliceOfN(pairGen, 0, 20).Draw(t, "edges")

		g1 := New[int](opts...)
		for _, e := range es {
			g1.AddEdge(e.u, e.v)
		}
		rev := slices.Clone(es)
		slices.Reverse(rev)
		g2 := New[int](opts...)
		for _, e := range rev {
			if !directed {
				g2.AddEdge(e.v, e.u)
			} else {
				g2.AddEdge(e.u, e.v)
			}
		}

		var nilG *Graph[int]
		proptest.True(t, "nil.Equal(nil)", nilG.Equal(nil))
		proptest.False(t, "g1.Equal(nil)", g1.Equal(nil))
		proptest.True(t, "reflexive", g1.Equal(g1))
		proptest.True(t, "order independent g1==g2", g1.Equal(g2))
		proptest.True(t, "symmetric g2==g1", g2.Equal(g1))

		cloned := g1.Clone()
		proptest.True(t, "g1.Equal(cloned)", g1.Equal(cloned))
		cloned.AddVertex(100)
		proptest.False(t, "isolated vertex breaks Equal", g1.Equal(cloned))
		proptest.False(t, "original unaffected", g1.ContainsVertex(100))
	})

	proptest.Check(t, "Isomorphism/Matches_LabeledGraph_void_on_all_operations", func(t *rapid.T) {
		directed := rapid.Bool().Draw(t, "directed")
		var gOpts []Option
		var lgOpts []labeledgraph.Option
		if directed {
			gOpts = append(gOpts, WithDirected())
			lgOpts = append(lgOpts, labeledgraph.WithDirected())
		}
		g := New[int](gOpts...)
		lg := labeledgraph.New[int, struct{}](lgOpts...)
		vGen := rapid.IntRange(0, 8)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				proptest.Equal(t, "Directed", g.Directed(), lg.Directed())
				proptest.Equal(t, "Order", g.Order(), lg.Order())
				proptest.Equal(t, "Size", g.Size(), lg.Size())
				for v := range g.Vertices() {
					proptest.True(t, "lg.ContainsVertex", lg.ContainsVertex(v))
					gd, _ := g.Degree(v)
					lgd, _ := lg.Degree(v)
					proptest.Equal(t, "Degree", gd, lgd)
				}
			},
			"AddVertex": func(t *rapid.T) {
				v := vGen.Draw(t, "v")
				g.AddVertex(v)
				lg.AddVertex(v)
			},
			"RemoveVertex": func(t *rapid.T) {
				v := vGen.Draw(t, "v")
				g.RemoveVertex(v)
				lg.RemoveVertex(v)
			},
			"AddEdge": func(t *rapid.T) {
				u := vGen.Draw(t, "u")
				v := vGen.Draw(t, "v")
				g.AddEdge(u, v)
				lg.AddEdge(u, v, struct{}{})
			},
			"RemoveEdge": func(t *rapid.T) {
				u := vGen.Draw(t, "u")
				v := vGen.Draw(t, "v")
				g.RemoveEdge(u, v)
				lg.RemoveEdge(u, v)
			},
			"Clear": func(_ *rapid.T) {
				g.Clear()
				lg.Clear()
			},
		})
	})

	proptest.Check(t, "Options/Capacity_equivalence_and_eager_negative_panic", func(t *rapid.T) {
		capVal := rapid.IntRange(0, 64).Draw(t, "capVal")
		gCap := New[int](WithCapacity(capVal))
		gDef := New[int]()
		gCap.AddEdge(1, 2)
		gDef.AddEdge(1, 2)
		proptest.True(t, "WithCapacity equivalent", gCap.Equal(gDef))

		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New[int](WithCapacity(neg))
		})
	})
}

func TestGraph_Complexity(t *testing.T) {
	dg := New[int](WithDirected(), WithCapacity(512))
	ug := New[int](WithCapacity(512))
	for i := range 512 {
		dg.AddEdge(i, (i+1)%512)
		ug.AddEdge(i, (i+1)%512)
	}

	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Contains_and_Degrees", func() {
		sinkBool = dg.ContainsVertex(10) && dg.ContainsEdge(10, 11)
		deg, _ := dg.Degree(10)
		inD, _ := dg.InDegree(10)
		outD, _ := dg.OutDegree(10)
		sink = deg + inD + outD
	})
	proptest.AssertZeroAllocsIter(t, "Undirected_Edges_and_Neighbors", func() {
		sum := 0
		for v := range ug.Neighbors(10) {
			sum += v
		}
		for u, v := range ug.InEdges(10) {
			sum += u + v
		}
		for u, v := range ug.OutEdges(10) {
			sum += u + v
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

	proptest.AssertBigO(t, "ContainsEdge_Deg4", proptest.BigO1, proptest.GraphSizes, func(n int) func(int) {
		g := New[int](WithDirected(), WithCapacity(n))
		for i := range n {
			g.AddEdge(i, (i+1)%n)
			g.AddEdge(i, (i+2)%n)
		}
		return func(iters int) {
			for i := range iters {
				u := i % n
				sinkBool = g.ContainsEdge(u, (u+1)%n)
			}
		}
	})

	proptest.AssertBigOBatch(t, "Clear", proptest.BigO1, proptest.GraphSizes, 16, func(n, batch int) func() {
		graphs := make([]*Graph[int], batch)
		for b := range graphs {
			g := New[int](WithCapacity(n))
			for i := range n {
				g.AddEdge(i, (i+1)%n)
			}
			graphs[b] = g
		}
		return func() {
			for _, g := range graphs {
				g.Clear()
			}
		}
	})

	proptest.AssertBigO(t, "Edges_Undirected", proptest.BigON, proptest.GraphSizes, func(n int) func(int) {
		g := New[int](WithCapacity(n))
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
