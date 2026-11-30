package graph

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

	// Edges yields exactly Size() unique edges (self-loops once).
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
			if _, loop := edgeSet[edgePair{u: v, v: v}]; loop {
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
		"AddVertex": func(t *rapid.T) {
			v := vGen.Draw(t, "v")
			g.AddVertex(v)
			verts[v] = struct{}{}
		},
		"RemoveVertex": func(t *rapid.T) {
			v := vGen.Draw(t, "v")
			g.RemoveVertex(v)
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
			verts[u] = struct{}{}
			verts[v] = struct{}{}
			edgeSet[canonicalPair(u, v, directed)] = struct{}{}
		},
		"RemoveEdge": func(t *rapid.T) {
			u := vGen.Draw(t, "u")
			v := vGen.Draw(t, "v")
			g.RemoveEdge(u, v)
			delete(edgeSet, canonicalPair(u, v, directed))
		},
		"EarlyBreak_all_iterators": func(t *rapid.T) {
			v := vGen.Draw(t, "v")
			proptest.True(t, "Vertices break", len(proptest.CollectSeqPrefix(g.Vertices(), 1)) <= 1)
			proptest.True(t, "Neighbors break", len(proptest.CollectSeqPrefix(g.Neighbors(v), 1)) <= 1)
			proptest.True(t, "Successors break", len(proptest.CollectSeqPrefix(g.Successors(v), 1)) <= 1)
			proptest.True(t, "Predecessors break", len(proptest.CollectSeqPrefix(g.Predecessors(v), 1)) <= 1)
			ek, _ := proptest.CollectSeq2Prefix(g.Edges(), 1)
			proptest.True(t, "Edges break", len(ek) <= 1)
			ik, _ := proptest.CollectSeq2Prefix(g.IncidentEdges(v), 1)
			proptest.True(t, "IncidentEdges break", len(ik) <= 1)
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

	proptest.Check(t, "CloneAndEqual/Equivalence_isolation_and_order_independence", func(t *rapid.T) {
		directed := rapid.Bool().Draw(t, "directed")
		var opts []Option
		if directed {
			opts = append(opts, WithDirected())
		}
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
		cloned.AddEdge(100, 101)
		proptest.False(t, "mutation breaks equality", g1.Equal(cloned))
		proptest.False(t, "original unaffected", g1.ContainsVertex(100))
	})

	proptest.Check(t, "Options/Negative_capacity_panics", func(t *rapid.T) {
		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New[int](WithCapacity(neg))
		})
	})
}
