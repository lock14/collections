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
			proptest.True(t, "directed in map non-nil", eu.in != nil)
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
	proptest.Equal(t, "Order", g.Order(), len(verts))
	proptest.Equal(t, "Size", g.Size(), len(edgeMap))

	// Vertices iterator matches model.
	gotVerts := proptest.CollectSeq(g.Vertices())
	proptest.Equal(t, "len(Vertices)", len(gotVerts), len(verts))
	for _, v := range gotVerts {
		_, ok := verts[v]
		proptest.True(t, "yielded vertex in model", ok)
		proptest.True(t, "ContainsVertex", g.ContainsVertex(v))
	}

	// Edges iterator yields exactly Size() unique edges with matching labels.
	seenEdges := make(map[edgePair]struct{}, len(edgeMap))
	for u, v := range g.Edges() {
		key := canonicalPair(u, v, directed)
		_, dup := seenEdges[key]
		proptest.False(t, "Edges() yielded duplicate", dup)
		seenEdges[key] = struct{}{}

		wantLbl, ok := edgeMap[key]
		proptest.True(t, "Edges() edge in model", ok)
		proptest.True(t, "ContainsEdge", g.ContainsEdge(u, v))
		gotLbl, hasLbl := g.Label(u, v)
		proptest.True(t, "Label ok", hasLbl)
		proptest.Equal(t, "Label val", gotLbl, wantLbl)
	}
	proptest.Equal(t, "len(Edges) == Size", len(seenEdges), len(edgeMap))

	// Handshaking lemma and degree/incident consistency.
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

		outEdges := collectEdges(g.OutIncidentEdges(v))
		inEdges := collectEdges(g.InIncidentEdges(v))
		incEdges := collectEdges(g.IncidentEdges(v))
		proptest.Equal(t, "len(OutIncidentEdges) == OutDegree", len(outEdges), outDeg)
		proptest.Equal(t, "len(InIncidentEdges) == InDegree", len(inEdges), inDeg)
		for _, e := range outEdges {
			proptest.Equal(t, "OutIncidentEdges source", e.u, v)
		}
		for _, e := range inEdges {
			proptest.Equal(t, "InIncidentEdges target", e.v, v)
		}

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
			proptest.SliceEqual(t, "undirected IncidentEdges == OutIncidentEdges", incEdges, outEdges)
		}
	}
	if directed {
		proptest.Equal(t, "directed handshaking out", outDegSum, len(edgeMap))
		proptest.Equal(t, "directed handshaking in", inDegSum, len(edgeMap))
	} else {
		proptest.Equal(t, "undirected handshaking", degSum+selfLoops, 2*len(edgeMap))
	}

	// String() exact token count: Size() edges + isolated vertices.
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
		"RemoveVertex": func(t *rapid.T) {
			v := vGen.Draw(t, "v")
			g.RemoveVertex(v)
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
			edgeMap[canonicalPair(u, v, directed)] = l
		},
		"RemoveEdge": func(t *rapid.T) {
			u := vGen.Draw(t, "u")
			v := vGen.Draw(t, "v")
			g.RemoveEdge(u, v)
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
		"MissingVertex_queries_empty": func(t *rapid.T) {
			const missing = 999
			_, ok := g.Degree(missing)
			proptest.False(t, "Degree(missing)", ok)
			proptest.SliceEqual(t, "Neighbors(missing)", proptest.CollectSeq(g.Neighbors(missing)), nil)
			proptest.SliceEqual(t, "Predecessors(missing)", proptest.CollectSeq(g.Predecessors(missing)), nil)
			k, _ := proptest.CollectSeq2(g.IncidentEdges(missing))
			proptest.SliceEqual(t, "IncidentEdges(missing)", k, nil)
		},
		"EarlyBreak_all_iterators": func(t *rapid.T) {
			v := vGen.Draw(t, "v")
			proptest.True(t, "Vertices break", len(proptest.CollectSeqPrefix(g.Vertices(), 1)) <= 1)
			proptest.True(t, "Neighbors break", len(proptest.CollectSeqPrefix(g.Neighbors(v), 1)) <= 1)
			proptest.True(t, "Predecessors break", len(proptest.CollectSeqPrefix(g.Predecessors(v), 1)) <= 1)
			ek, _ := proptest.CollectSeq2Prefix(g.Edges(), 1)
			proptest.True(t, "Edges break", len(ek) <= 1)
			ik, _ := proptest.CollectSeq2Prefix(g.IncidentEdges(v), 1)
			proptest.True(t, "IncidentEdges break", len(ik) <= 1)
			ink, _ := proptest.CollectSeq2Prefix(g.InIncidentEdges(v), 1)
			proptest.True(t, "InIncidentEdges break", len(ink) <= 1)
			ok, _ := proptest.CollectSeq2Prefix(g.OutIncidentEdges(v), 1)
			proptest.True(t, "OutIncidentEdges break", len(ok) <= 1)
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

	proptest.Check(t, "CloneAndEqual/Equivalence_isolation_and_order_independence", func(t *rapid.T) {
		directed := rapid.Bool().Draw(t, "directed")
		var opts []Option
		if directed {
			opts = append(opts, WithDirected())
		}
		intEq := func(a, b int) bool { return a == b }

		type rawEdge struct{ u, v, l int }
		edgeGen := rapid.Custom(func(t *rapid.T) rawEdge {
			return rawEdge{
				u: rapid.IntRange(0, 8).Draw(t, "u"),
				v: rapid.IntRange(0, 8).Draw(t, "v"),
				l: rapid.IntRange(-20, 20).Draw(t, "l"),
			}
		})
		es := rapid.SliceOfN(edgeGen, 0, 20).Draw(t, "edges")

		// Build g1 in forward order and g2 by deduplicating then inserting in
		// reverse order so vertex IDs differ while structure is identical.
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

		// Clone equals original and stays isolated under mutations.
		cloned := g1.Clone()
		assertLabeledGraphInvariants(t, cloned)
		proptest.True(t, "g1.Equal(cloned)", g1.Equal(cloned, intEq))
		cloned.AddEdge(100, 101, 7)
		proptest.False(t, "mutation breaks equality", g1.Equal(cloned, intEq))
		proptest.False(t, "original unaffected by clone mutation", g1.ContainsVertex(100))
		assertLabeledGraphInvariants(t, cloned)
	})

	proptest.Check(t, "Options/Negative_capacity_panics", func(t *rapid.T) {
		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New[int, int](WithCapacity(neg))
		})
	})
}
