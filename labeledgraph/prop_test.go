package labeledgraph

import (
	"slices"
	"strings"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func canonicalPair(u, v int, directed bool) edgePair {
	if !directed && u > v {
		return edgePair{u: v, v: u}
	}
	return edgePair{u: u, v: v}
}

func collectSortedLabeledEdges(seq func(func(Edge[int, int]) bool)) []Edge[int, int] {
	var out []Edge[int, int]
	seq(func(e Edge[int, int]) bool {
		out = append(out, e)
		return true
	})
	slices.SortFunc(out, func(a, b Edge[int, int]) int {
		if a.From != b.From {
			return a.From - b.From
		}
		if a.To != b.To {
			return a.To - b.To
		}
		return a.Label - b.Label
	})
	return out
}

func reachableSet[L any](g *LabeledGraph[int, L], start int) map[int]bool {
	visited := make(map[int]bool)
	if !g.HasVertex(start) {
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

func assertLabeledGraphInvariants[V comparable, L comparable](t *rapid.T, g *LabeledGraph[V, L]) {
	t.Helper()
	ids := make(map[uint64]struct{}, len(g.nodes))
	outTotal := 0
	inTotal := 0
	selfLoops := 0

	for u, eu := range g.nodes {
		proptest.True(t, "id < nextID", eu.id < g.nextID)
		_, dupID := ids[eu.id]
		proptest.False(t, "vertex id unique", dupID)
		ids[eu.id] = struct{}{}

		outTotal += len(eu.out)
		if _, loop := eu.out[u]; loop {
			selfLoops++
		}

		if g.isDirected {
			inTotal += len(eu.in)
			for v := range eu.out {
				ev, ok := g.nodes[v]
				proptest.True(t, "out target exists", ok)
				_, mirror := ev.in[u]
				proptest.True(t, "directed out mirrors in", mirror)
			}
			for prev := range eu.in {
				ep, ok := g.nodes[prev]
				proptest.True(t, "in source exists", ok)
				_, mirror := ep.out[u]
				proptest.True(t, "directed in mirrors out", mirror)
			}
		} else {
			proptest.True(t, "undirected in map nil", eu.in == nil)
			for v, lbl := range eu.out {
				ev, ok := g.nodes[v]
				proptest.True(t, "undirected neighbor exists", ok)
				revLbl, sym := ev.out[u]
				proptest.True(t, "undirected adjacency symmetric", sym)
				proptest.Equal(t, "undirected labels equal", revLbl, lbl)
			}
		}
	}

	if g.isDirected {
		proptest.Equal(t, "directed edgeCount == outTotal", g.edgeCount, outTotal)
		proptest.Equal(t, "directed edgeCount == inTotal", g.edgeCount, inTotal)
	} else {
		proptest.Equal(t, "undirected 2*edgeCount == outTotal+selfLoops", 2*g.edgeCount, outTotal+selfLoops)
	}
}

func assertGraphMatchesModel(
	t *rapid.T,
	g *LabeledGraph[int, int],
	directed bool,
	verts map[int]struct{},
	edgeMap map[edgePair]int,
) {
	t.Helper()
	assertLabeledGraphInvariants(t, g)
	proptest.Equal(t, "Directed", g.Directed(), directed)
	proptest.Equal(t, "Order", g.VertexCount(), len(verts))
	proptest.Equal(t, "Size", g.EdgeCount(), len(edgeMap))

	gotVerts := proptest.CollectSeq(g.Vertices())
	proptest.Equal(t, "len(Vertices)", len(gotVerts), len(verts))
	for _, v := range gotVerts {
		_, ok := verts[v]
		proptest.True(t, "yielded vertex in model", ok)
		proptest.True(t, "HasVertex", g.HasVertex(v))
	}

	seenEdges := make(map[edgePair]struct{}, len(edgeMap))
	for u, v := range g.Edges() {
		key := canonicalPair(u, v, directed)
		_, dup := seenEdges[key]
		proptest.False(t, "Edges() yielded duplicate", dup)
		seenEdges[key] = struct{}{}

		wantLbl, ok := edgeMap[key]
		proptest.True(t, "Edges() edge in model", ok)
		proptest.True(t, "HasEdge", g.HasEdge(u, v))
		gotLbl, hasLbl := g.Label(u, v)
		proptest.True(t, "Label ok", hasLbl)
		proptest.Equal(t, "Label val", gotLbl, wantLbl)
	}
	proptest.Equal(t, "len(Edges) == Size", len(seenEdges), len(edgeMap))

	seenLabeledEdges := make(map[edgePair]struct{}, len(edgeMap))
	for e := range g.LabeledEdges() {
		key := canonicalPair(e.From, e.To, directed)
		_, dup := seenLabeledEdges[key]
		proptest.False(t, "LabeledEdges() yielded duplicate", dup)
		seenLabeledEdges[key] = struct{}{}
		wantLbl, ok := edgeMap[key]
		proptest.True(t, "LabeledEdges() edge in model", ok)
		proptest.Equal(t, "LabeledEdges() Label == Label(u, v)", e.Label, wantLbl)
	}
	proptest.Equal(t, "len(LabeledEdges) == Size", len(seenLabeledEdges), len(edgeMap))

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
		if _, loop := edgeMap[edgePair{u: v, v: v}]; loop {
			selfLoops++
		}

		outEdges := collectEdges(g.OutEdges(v))
		inEdges := collectEdges(g.InEdges(v))
		incEdges := collectEdges(g.IncidentEdges(v))
		proptest.Equal(t, "len(OutEdges) == OutDegree", len(outEdges), outDeg)
		proptest.Equal(t, "len(InEdges) == InDegree", len(inEdges), inDeg)

		toLabeled := func(pairs []edgePair) []Edge[int, int] {
			res := make([]Edge[int, int], len(pairs))
			for i, p := range pairs {
				lbl, ok := g.Label(p.u, p.v)
				proptest.True(t, "Label ok for pair", ok)
				res[i] = Edge[int, int]{From: p.u, To: p.v, Label: lbl}
			}
			return res
		}
		collectSeq2AsEdges := func(seq func(func(int, int) bool), isIn bool) []Edge[int, int] {
			var out []Edge[int, int]
			seq(func(w, lbl int) bool {
				if isIn {
					out = append(out, Edge[int, int]{From: w, To: v, Label: lbl})
				} else {
					out = append(out, Edge[int, int]{From: v, To: w, Label: lbl})
				}
				return true
			})
			slices.SortFunc(out, func(a, b Edge[int, int]) int {
				if a.From != b.From {
					return a.From - b.From
				}
				if a.To != b.To {
					return a.To - b.To
				}
				return a.Label - b.Label
			})
			return out
		}
		proptest.SliceEqual(t, "LabeledOutEdges bijection", collectSeq2AsEdges(g.LabeledOutEdges(v), false), toLabeled(outEdges))
		proptest.SliceEqual(t, "LabeledInEdges bijection", collectSeq2AsEdges(g.LabeledInEdges(v), true), toLabeled(inEdges))
		proptest.SliceEqual(t, "LabeledIncidentEdges bijection", collectSortedLabeledEdges(g.LabeledIncidentEdges(v)), toLabeled(incEdges))

		// Verify exact set agreement across Neighbors, Successors,
		// Predecessors, OutEdges, and InEdges.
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
			if _, loop := edgeMap[edgePair{u: v, v: v}]; loop {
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
		proptest.Equal(t, "directed handshaking out", outDegSum, len(edgeMap))
		proptest.Equal(t, "directed handshaking in", inDegSum, len(edgeMap))
	} else {
		proptest.Equal(t, "undirected handshaking", degSum+selfLoops, 2*len(edgeMap))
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
		proptest.Equal(t, "String token count", len(tokens), len(edgeMap)+isolated)
	}
}

func runLabeledGraphStateMachine(t *rapid.T, directed bool) {
	var opts []Option
	if directed {
		opts = append(opts, WithDirected())
	}
	g := New[int, int](opts...)
	verts := make(map[int]struct{})
	edgeMap := make(map[edgePair]int)
	vGen := rapid.IntRange(0, 10)
	lGen := rapid.IntRange(-50, 50)

	t.Repeat(map[string]func(*rapid.T){
		"": func(t *rapid.T) {
			assertGraphMatchesModel(t, g, directed, verts, edgeMap)
		},
		"AddVertex": func(t *rapid.T) {
			v := vGen.Draw(t, "v")
			g.AddVertex(v)
			verts[v] = struct{}{}
		},
		"DeleteVertex_exact_Size_delta": func(t *rapid.T) {
			v := vGen.Draw(t, "v")
			existed := g.HasVertex(v)
			orderBefore := g.VertexCount()
			sizeBefore := g.EdgeCount()
			var expectedDrop int
			if existed {
				if directed {
					inD, _ := g.InDegree(v)
					outD, _ := g.OutDegree(v)
					expectedDrop = inD + outD
					if g.HasEdge(v, v) {
						expectedDrop--
					}
				} else {
					expectedDrop, _ = g.Degree(v)
				}
			}

			g.DeleteVertex(v)
			delete(verts, v)
			for e := range edgeMap {
				if e.u == v || e.v == v {
					delete(edgeMap, e)
				}
			}
			if existed {
				proptest.Equal(t, "Order - 1", g.VertexCount(), orderBefore-1)
				proptest.Equal(t, "exact Size delta", g.EdgeCount(), sizeBefore-expectedDrop)
			}
		},
		"AddEdge": func(t *rapid.T) {
			u := vGen.Draw(t, "u")
			v := vGen.Draw(t, "v")
			l := lGen.Draw(t, "l")
			g.AddEdge(u, v, l)
			verts[u] = struct{}{}
			verts[v] = struct{}{}
			edgeMap[canonicalPair(u, v, directed)] = l
		},
		"DeleteEdge_preserves_endpoints": func(t *rapid.T) {
			u := vGen.Draw(t, "u")
			v := vGen.Draw(t, "v")
			orderBefore := g.VertexCount()
			g.DeleteEdge(u, v)
			proptest.Equal(t, "DeleteEdge preserves Order", g.VertexCount(), orderBefore)
			delete(edgeMap, canonicalPair(u, v, directed))
		},
		"SetLabel": func(t *rapid.T) {
			u := vGen.Draw(t, "u")
			v := vGen.Draw(t, "v")
			l := lGen.Draw(t, "l")
			g.SetLabel(u, v, l)
			key := canonicalPair(u, v, directed)
			if _, exists := edgeMap[key]; exists {
				edgeMap[key] = l
			}
		},
		"MissingVertex_full_contract": func(t *rapid.T) {
			const missing = 999
			v := vGen.Draw(t, "v")
			proptest.False(t, "HasVertex(missing)", g.HasVertex(missing))
			proptest.False(t, "HasEdge(missing, v)", g.HasEdge(missing, v))
			proptest.False(t, "HasEdge(v, missing)", g.HasEdge(v, missing))
			lbl, hasLbl := g.Label(missing, v)
			proptest.False(t, "Label(missing, v) ok", hasLbl)
			proptest.Equal(t, "Label(missing, v) zero", lbl, 0)
			_, okD := g.Degree(missing)
			_, okI := g.InDegree(missing)
			_, okO := g.OutDegree(missing)
			proptest.False(t, "Degrees(missing)", okD || okI || okO)

			proptest.SliceEqual(t, "Neighbors(missing)", proptest.CollectSeq(g.Neighbors(missing)), nil)
			proptest.SliceEqual(t, "Successors(missing)", proptest.CollectSeq(g.Successors(missing)), nil)
			proptest.SliceEqual(t, "Predecessors(missing)", proptest.CollectSeq(g.Predecessors(missing)), nil)
			ik, _ := proptest.CollectSeq2(g.IncidentEdges(missing))
			ink, _ := proptest.CollectSeq2(g.InEdges(missing))
			outk, _ := proptest.CollectSeq2(g.OutEdges(missing))
			proptest.SliceEqual(t, "IncidentEdges(missing)", ik, nil)
			proptest.SliceEqual(t, "InEdges(missing)", ink, nil)
			proptest.SliceEqual(t, "OutEdges(missing)", outk, nil)
			proptest.SliceEqual(t, "LabeledIncidentEdges(missing)", proptest.CollectSeq(g.LabeledIncidentEdges(missing)), nil)
			linK, _ := proptest.CollectSeq2(g.LabeledInEdges(missing))
			loutK, _ := proptest.CollectSeq2(g.LabeledOutEdges(missing))
			proptest.SliceEqual(t, "LabeledInEdges(missing)", linK, nil)
			proptest.SliceEqual(t, "LabeledOutEdges(missing)", loutK, nil)

			// Absent mutations are no-ops.
			g.DeleteVertex(missing)
			g.DeleteEdge(missing, v)
			g.SetLabel(missing, v, 42)
		},
		"Iterator_contracts": func(t *rapid.T) {
			v := vGen.Draw(t, "v")
			proptest.AssertSeqContract(t, "Vertices", g.Vertices(), false)
			proptest.AssertSeqContract(t, "Neighbors", g.Neighbors(v), false)
			proptest.AssertSeqContract(t, "Successors", g.Successors(v), false)
			proptest.AssertSeqContract(t, "Predecessors", g.Predecessors(v), false)
			proptest.AssertSeqContract(t, "LabeledEdges", g.LabeledEdges(), false)
			proptest.AssertSeqContract(t, "LabeledIncidentEdges", g.LabeledIncidentEdges(v), false)
			linP, _ := proptest.CollectSeq2Prefix(g.LabeledInEdges(v), 1)
			proptest.True(t, "LabeledInEdges prefix(1)", len(linP) <= 1)
			loutP, _ := proptest.CollectSeq2Prefix(g.LabeledOutEdges(v), 1)
			proptest.True(t, "LabeledOutEdges prefix(1)", len(loutP) <= 1)
			proptest.True(t, "Edges prefix(0)", len(func() []int { k, _ := proptest.CollectSeq2Prefix(g.Edges(), 0); return k }()) == 0)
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
			clear(edgeMap)
		},
	})
}

func TestLabeledGraph_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "Undirected/Stateful_model_invariants_and_iterators", func(t *rapid.T) {
		runLabeledGraphStateMachine(t, false)
	})

	proptest.Check(t, "Directed/Stateful_model_invariants_and_iterators", func(t *rapid.T) {
		runLabeledGraphStateMachine(t, true)
	})

	proptest.Check(t, "Labels/Directed_antiparallel_SetLabel_isolation_and_non_comparable_labels", func(t *rapid.T) {
		// Directed anti-parallel SetLabel updates only the specified direction.
		dg := New[int, string](WithDirected())
		dg.AddEdge(1, 2, "fwd")
		dg.AddEdge(2, 1, "rev")
		dg.SetLabel(1, 2, "fwd-updated")
		fwdL, _ := dg.Label(1, 2)
		revL, _ := dg.Label(2, 1)
		proptest.Equal(t, "directed forward updated", fwdL, "fwd-updated")
		proptest.Equal(t, "directed reverse untouched", revL, "rev")

		// Non-comparable []int labels with custom slices.Equal.
		ug1 := New[int, []int]()
		ug2 := New[int, []int]()
		n := rapid.IntRange(0, 15).Draw(t, "n")
		for range n {
			u := rapid.IntRange(0, 6).Draw(t, "u")
			v := rapid.IntRange(0, 6).Draw(t, "v")
			lbl := rapid.SliceOfN(rapid.IntRange(0, 5), 0, 4).Draw(t, "lbl")
			ug1.AddEdge(u, v, slices.Clone(lbl))
			ug2.AddEdge(v, u, slices.Clone(lbl))
		}
		proptest.True(t, "non-comparable slice labels Equal", ug1.Equal(ug2, slices.Equal[[]int]))
	})

	proptest.Check(t, "Reachability/BFS_equivalence_monotonicity_and_Clone_SetLabel_invariance", func(t *rapid.T) {
		ug := New[int, int]()
		n := rapid.IntRange(0, 18).Draw(t, "n")
		for range n {
			u := rapid.IntRange(0, 8).Draw(t, "u")
			v := rapid.IntRange(0, 8).Draw(t, "v")
			ug.AddEdge(u, v, 1)
		}

		// On undirected graphs, reachability is an equivalence relation.
		verts := proptest.CollectSeq(ug.Vertices())
		reach := make(map[int]map[int]bool, len(verts))
		for _, v := range verts {
			reach[v] = reachableSet(ug, v)
			proptest.True(t, "reachable reflexive", reach[v][v])
		}
		for _, u := range verts {
			for _, v := range verts {
				proptest.Equal(t, "reachable symmetric", reach[u][v], reach[v][u])
				for _, w := range verts {
					if reach[u][v] && reach[v][w] {
						proptest.True(t, "reachable transitive", reach[u][w])
					}
				}
			}
		}

		// SetLabel and Clone preserve reachability; AddEdge is monotonic.
		cloned := ug.Clone()
		for u, v := range ug.Edges() {
			ug.SetLabel(u, v, 99)
		}
		for _, v := range verts {
			proptest.Equal(t, "SetLabel preserves reachability", len(reachableSet(ug, v)), len(reach[v]))
			proptest.Equal(t, "Clone preserves reachability", len(reachableSet(cloned, v)), len(reach[v]))
		}
		ug.AddEdge(0, 8, 5)
		for _, u := range verts {
			after := reachableSet(ug, u)
			for w := range reach[u] {
				proptest.True(t, "AddEdge monotonic on reachability", after[w])
			}
		}
	})

	proptest.Check(t, "CloneAndEqual/Equivalence_sensitivity_and_order_independence", func(t *rapid.T) {
		directed := rapid.Bool().Draw(t, "directed")
		var opts []Option
		if directed {
			opts = append(opts, WithDirected())
		}
		intEq := func(a, b int) bool { return a == b }

		// Directedness mismatch is never Equal (even when empty).
		proptest.False(t, "empty directed != undirected", New[int, int]().Equal(New[int, int](WithDirected()), intEq))

		type rawEdge struct{ u, v, l int }
		edgeGen := rapid.Custom(func(t *rapid.T) rawEdge {
			return rawEdge{
				u: rapid.IntRange(0, 8).Draw(t, "u"),
				v: rapid.IntRange(0, 8).Draw(t, "v"),
				l: rapid.IntRange(-20, 20).Draw(t, "l"),
			}
		})
		es := rapid.SliceOfN(edgeGen, 0, 20).Draw(t, "edges")

		g1 := New[int, int](opts...)
		finalEdges := make(map[edgePair]int, len(es))
		for _, e := range es {
			g1.AddEdge(e.u, e.v, e.l)
			finalEdges[canonicalPair(e.u, e.v, directed)] = e.l
		}
		ordered := make([]rawEdge, 0, len(finalEdges))
		for pair, l := range finalEdges {
			ordered = append(ordered, rawEdge{u: pair.u, v: pair.v, l: l})
		}
		slices.Reverse(ordered)
		g2 := New[int, int](opts...)
		for _, e := range ordered {
			if !directed {
				g2.AddEdge(e.v, e.u, e.l)
			} else {
				g2.AddEdge(e.u, e.v, e.l)
			}
		}

		var nilG *LabeledGraph[int, int]
		proptest.True(t, "nil.Equal(nil)", nilG.Equal(nil, intEq))
		proptest.False(t, "g1.Equal(nil)", g1.Equal(nil, intEq))
		proptest.True(t, "reflexive", g1.Equal(g1, intEq))
		proptest.True(t, "order independent g1==g2", g1.Equal(g2, intEq))
		proptest.True(t, "symmetric g2==g1", g2.Equal(g1, intEq))

		cloned := g1.Clone()
		assertLabeledGraphInvariants(t, cloned)
		proptest.True(t, "g1.Equal(cloned)", g1.Equal(cloned, intEq))

		// Single-label mutation at identical topology breaks Equal.
		if g1.EdgeCount() > 0 {
			for u, v := range cloned.Edges() {
				old, _ := cloned.Label(u, v)
				cloned.SetLabel(u, v, old+1)
				break
			}
			proptest.False(t, "SetLabel change breaks Equal", g1.Equal(cloned, intEq))
		}

		// Adding an isolated vertex breaks Equal.
		cloned2 := g1.Clone()
		cloned2.AddVertex(100)
		proptest.False(t, "isolated vertex breaks Equal", g1.Equal(cloned2, intEq))
		proptest.False(t, "original unaffected", g1.HasVertex(100))
	})

	proptest.Check(t, "Options/Capacity_equivalence_and_negative_panic", func(t *rapid.T) {
		capVal := rapid.IntRange(0, 64).Draw(t, "capVal")
		gCap := New[int, int](WithCapacity(capVal))
		gDef := New[int, int]()
		gCap.AddEdge(1, 2, 10)
		gDef.AddEdge(1, 2, 10)
		proptest.True(t, "WithCapacity equivalent", gCap.Equal(gDef, func(a, b int) bool { return a == b }))

		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New[int, int](WithCapacity(neg))
		})
	})
}

func TestLabeledGraph_Complexity(t *testing.T) {
	dg := New[int, int](WithDirected(), WithCapacity(512))
	ug := New[int, int](WithCapacity(512))
	for i := range 512 {
		dg.AddEdge(i, (i+1)%512, i)
		dg.AddEdge(i, (i+7)%512, i)
		ug.AddEdge(i, (i+1)%512, i)
		ug.AddEdge(i, (i+7)%512, i)
	}

	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Contains_Label_and_Degrees", func() {
		sinkBool = dg.HasVertex(10) && dg.HasEdge(10, 11)
		lbl, _ := dg.Label(10, 11)
		deg, _ := dg.Degree(10)
		inD, _ := dg.InDegree(10)
		outD, _ := dg.OutDegree(10)
		sink = lbl + deg + inD + outD
	})
	proptest.AssertZeroAllocsIter(t, "Neighbors_Successors_Predecessors", func() {
		sum := 0
		for v := range dg.Neighbors(10) {
			sum += v
		}
		for v := range dg.Successors(10) {
			sum += v
		}
		for v := range dg.Predecessors(10) {
			sum += v
		}
		sink = sum
	})
	proptest.AssertZeroAllocsIter(t, "Directed_Edges_and_IncidentEdges", func() {
		sum := 0
		for u, v := range dg.Edges() {
			sum += u + v
			break
		}
		for u, v := range dg.IncidentEdges(10) {
			sum += u + v
		}
		for u, v := range dg.InEdges(10) {
			sum += u + v
		}
		for u, v := range dg.OutEdges(10) {
			sum += u + v
		}
		sink = sum
	})
	proptest.AssertZeroAllocsIter(t, "Undirected_Edges_and_IncidentEdges", func() {
		sum := 0
		for u, v := range ug.Edges() {
			sum += u + v
			break
		}
		for u, v := range ug.IncidentEdges(10) {
			sum += u + v
		}
		for u, v := range ug.InEdges(10) {
			sum += u + v
		}
		for u, v := range ug.OutEdges(10) {
			sum += u + v
		}
		sink = sum
	})
	proptest.AssertZeroAllocsIter(t, "Directed_LabeledEdgeIterators", func() {
		sum := 0
		for e := range dg.LabeledEdges() {
			sum += e.From + e.To + e.Label
			break
		}
		for e := range dg.LabeledIncidentEdges(10) {
			sum += e.From + e.To + e.Label
		}
		for w, lbl := range dg.LabeledInEdges(10) {
			sum += w + lbl
		}
		for w, lbl := range dg.LabeledOutEdges(10) {
			sum += w + lbl
		}
		sink = sum
	})
	proptest.AssertZeroAllocsIter(t, "Undirected_LabeledEdgeIterators", func() {
		sum := 0
		for e := range ug.LabeledEdges() {
			sum += e.From + e.To + e.Label
			break
		}
		for e := range ug.LabeledIncidentEdges(10) {
			sum += e.From + e.To + e.Label
		}
		for w, lbl := range ug.LabeledInEdges(10) {
			sum += w + lbl
		}
		for w, lbl := range ug.LabeledOutEdges(10) {
			sum += w + lbl
		}
		sink = sum
	})
	_, _ = sink, sinkBool
}

func TestLabeledGraph_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	var sinkBool bool

	// Bounded out-degree (d=4): lookups and neighbors stay O(1) in V.
	proptest.AssertBigO(t, "HasEdge_and_Neighbors_Deg4", proptest.BigO1, proptest.GraphSizes, func(n int) func(int) {
		g := New[int, int](WithDirected(), WithCapacity(n))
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

	proptest.AssertBigOBatch(t, "DeleteVertex_BoundedDeg4", proptest.BigO1, proptest.GraphSizes, 16, func(n, batch int) func() {
		g := New[int, int](WithDirected(), WithCapacity(n+batch))
		for i := range n + batch {
			g.AddEdge(i, (i+1)%(n+batch), i)
			g.AddEdge(i, (i+2)%(n+batch), i)
		}
		return func() {
			for b := range batch {
				g.DeleteVertex(b)
			}
		}
	})

	proptest.AssertBigOBatch(t, "Clear", proptest.BigO1, proptest.GraphSizes, 16, func(n, batch int) func() {
		graphs := make([]*LabeledGraph[int, int], batch)
		for b := range graphs {
			g := New[int, int](WithCapacity(n))
			for i := range n {
				g.AddEdge(i, (i+1)%n, i)
			}
			graphs[b] = g
		}
		return func() {
			for _, g := range graphs {
				g.Clear()
			}
		}
	})

	proptest.AssertBigO(t, "Edges_Undirected_Deg4", proptest.BigON, proptest.GraphSizes, func(n int) func(int) {
		g := New[int, int](WithCapacity(n))
		for i := range n {
			g.AddEdge(i, (i+1)%n, i)
			g.AddEdge(i, (i+2)%n, i)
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
