package labeledgraph

import (
	"slices"
	"strings"
	"testing"
)

type edgePair struct {
	u, v int
}

func collectEdges(seq func(func(int, int) bool)) []edgePair {
	var out []edgePair
	seq(func(u, v int) bool {
		out = append(out, edgePair{u: u, v: v})
		return true
	})
	slices.SortFunc(out, func(a, b edgePair) int {
		if a.u != b.u {
			return a.u - b.u
		}
		return a.v - b.v
	})
	return out
}

func collectUndirectedEdges(seq func(func(int, int) bool)) []edgePair {
	var out []edgePair
	seq(func(u, v int) bool {
		if u > v {
			u, v = v, u
		}
		out = append(out, edgePair{u: u, v: v})
		return true
	})
	slices.SortFunc(out, func(a, b edgePair) int {
		if a.u != b.u {
			return a.u - b.u
		}
		return a.v - b.v
	})
	return out
}

func collectLabeledNeighborEdges(seq func(func(int, string) bool)) []Edge[int, string] {
	var out []Edge[int, string]
	seq(func(v int, lbl string) bool {
		out = append(out, Edge[int, string]{To: v, Label: lbl})
		return true
	})
	slices.SortFunc(out, func(a, b Edge[int, string]) int {
		if a.To != b.To {
			return a.To - b.To
		}
		return strings.Compare(a.Label, b.Label)
	})
	return out
}

func collectLabeledEdges(seq func(func(Edge[int, string]) bool)) []Edge[int, string] {
	var out []Edge[int, string]
	seq(func(e Edge[int, string]) bool {
		out = append(out, e)
		return true
	})
	slices.SortFunc(out, func(a, b Edge[int, string]) int {
		if a.From != b.From {
			return a.From - b.From
		}
		if a.To != b.To {
			return a.To - b.To
		}
		return strings.Compare(a.Label, b.Label)
	})
	return out
}

func collectUndirectedLabeledEdges(seq func(func(Edge[int, string]) bool)) []Edge[int, string] {
	var out []Edge[int, string]
	seq(func(e Edge[int, string]) bool {
		if e.From > e.To {
			e.From, e.To = e.To, e.From
		}
		out = append(out, e)
		return true
	})
	slices.SortFunc(out, func(a, b Edge[int, string]) int {
		if a.From != b.From {
			return a.From - b.From
		}
		if a.To != b.To {
			return a.To - b.To
		}
		return strings.Compare(a.Label, b.Label)
	})
	return out
}

func assertPanicsWithValue(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected panic %q, got none", want)
		}
		if r != want {
			t.Fatalf("expected panic %q, got %v", want, r)
		}
	}()
	fn()
}

func TestNew(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name         string
		opts         []Option
		wantDirected bool
		wantPanic    bool
	}{
		{
			name:         "default undirected",
			opts:         nil,
			wantDirected: false,
		},
		{
			name:         "directed",
			opts:         []Option{WithDirected()},
			wantDirected: true,
		},
		{
			name:         "zero capacity",
			opts:         []Option{WithCapacity(0)},
			wantDirected: false,
		},
		{
			name:         "positive capacity and directed",
			opts:         []Option{WithDirected(), WithCapacity(64)},
			wantDirected: true,
		},
		{
			name:      "negative capacity panics",
			opts:      []Option{WithCapacity(-1)},
			wantPanic: true,
		},
		{
			name:      "nil option panics",
			opts:      []Option{nil},
			wantPanic: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.wantPanic {
				want := "labeledgraph: capacity cannot be negative"
				if tc.name == "nil option panics" {
					want = "labeledgraph: option cannot be nil"
				}
				assertPanicsWithValue(t, want, func() {
					New[int, string](tc.opts...)
				})
				return
			}
			g := New[int, string](tc.opts...)
			if g == nil {
				t.Fatal("expected non-nil graph")
			}
			if g.Directed() != tc.wantDirected {
				t.Errorf("Directed() = %v, want %v", g.Directed(), tc.wantDirected)
			}
			if g.VertexCount() != 0 || g.EdgeCount() != 0 {
				t.Errorf("VertexCount()=%d EdgeCount()=%d, want 0, 0", g.VertexCount(), g.EdgeCount())
			}
		})
	}
}

func TestNewDirected(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		opts      []Option
		wantPanic string
	}{
		{
			name: "default directed",
			opts: nil,
		},
		{
			name: "with capacity",
			opts: []Option{WithCapacity(16)},
		},
		{
			name:      "negative capacity panics",
			opts:      []Option{WithCapacity(-1)},
			wantPanic: "labeledgraph: capacity cannot be negative",
		},
		{
			name:      "nil option panics",
			opts:      []Option{nil},
			wantPanic: "labeledgraph: option cannot be nil",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.wantPanic != "" {
				assertPanicsWithValue(t, tc.wantPanic, func() {
					NewDirected[int, string](tc.opts...)
				})
				return
			}
			g := NewDirected[int, string](tc.opts...)
			if !g.Directed() || g.VertexCount() != 0 || g.EdgeCount() != 0 {
				t.Fatalf("unexpected directed graph: directed=%v v=%d e=%d", g.Directed(), g.VertexCount(), g.EdgeCount())
			}
		})
	}
}

func TestLabeledGraph_ZeroValue(t *testing.T) {
	t.Parallel()

	var g1 LabeledGraph[int, string]
	if g1.VertexCount() != 0 || g1.EdgeCount() != 0 || g1.Directed() {
		t.Fatalf("unexpected zero-value state: v=%d e=%d directed=%v", g1.VertexCount(), g1.EdgeCount(), g1.Directed())
	}
	if g1.HasVertex(1) || g1.HasEdge(1, 2) {
		t.Fatalf("expected HasVertex and HasEdge false on zero value")
	}
	if _, ok := g1.Label(1, 2); ok {
		t.Fatalf("expected Label false on zero value")
	}
	if _, ok := g1.Degree(1); ok {
		t.Fatalf("expected Degree false on zero value")
	}
	if g1.SetLabel(1, 2, "x") {
		t.Fatalf("expected SetLabel false on zero value")
	}
	g1.DeleteVertex(1)
	g1.DeleteEdge(1, 2)
	if got := g1.String(); got != "graph[]" {
		t.Fatalf("String() = %q, want graph[]", got)
	}
	g1.AddVertex(1)
	if !g1.HasVertex(1) || g1.VertexCount() != 1 {
		t.Fatalf("AddVertex on zero value failed")
	}
	g1.Clear()
	if g1.VertexCount() != 0 {
		t.Fatalf("Clear on zero-initialized graph failed")
	}

	var g2 LabeledGraph[int, string]
	g2.AddEdge(1, 2, "x")
	if !g2.HasEdge(1, 2) || !g2.HasEdge(2, 1) || g2.EdgeCount() != 1 {
		t.Fatalf("AddEdge on zero value failed")
	}
}

func TestLabeledGraph_VertexOperations(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name         string
		opts         []Option
		setup        func(*LabeledGraph[int, string])
		remove       int
		wantOrder    int
		wantSize     int
		wantPresent  []int
		wantAbsent   []int
		wantEdgeGone [][2]int
		wantEdgeKept [][2]int
	}{
		{
			name: "add new and duplicate vertices then remove missing",
			setup: func(g *LabeledGraph[int, string]) {
				g.AddVertex(1)
				g.AddVertex(1)
				g.AddVertex(2)
			},
			remove:      99,
			wantOrder:   2,
			wantSize:    0,
			wantPresent: []int{1, 2},
			wantAbsent:  []int{99},
		},
		{
			name: "undirected remove vertex with incident edges and self loop",
			setup: func(g *LabeledGraph[int, string]) {
				g.AddEdge(1, 2, "a")
				g.AddEdge(2, 3, "b")
				g.AddEdge(2, 2, "self")
				g.AddEdge(3, 4, "c")
			},
			remove:       2,
			wantOrder:    3,
			wantSize:     1,
			wantPresent:  []int{1, 3, 4},
			wantAbsent:   []int{2},
			wantEdgeGone: [][2]int{{1, 2}, {2, 1}, {2, 3}, {3, 2}, {2, 2}},
			wantEdgeKept: [][2]int{{3, 4}, {4, 3}},
		},
		{
			name: "directed remove vertex with incoming outgoing and self loop",
			opts: []Option{WithDirected()},
			setup: func(g *LabeledGraph[int, string]) {
				g.AddEdge(1, 2, "in")
				g.AddEdge(2, 3, "out")
				g.AddEdge(2, 2, "self")
				g.AddEdge(3, 4, "keep")
			},
			remove:       2,
			wantOrder:    3,
			wantSize:     1,
			wantPresent:  []int{1, 3, 4},
			wantAbsent:   []int{2},
			wantEdgeGone: [][2]int{{1, 2}, {2, 3}, {2, 2}},
			wantEdgeKept: [][2]int{{3, 4}},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := New[int, string](tc.opts...)
			tc.setup(g)
			g.DeleteVertex(tc.remove)

			if g.VertexCount() != tc.wantOrder {
				t.Errorf("VertexCount() = %d, want %d", g.VertexCount(), tc.wantOrder)
			}
			if g.EdgeCount() != tc.wantSize {
				t.Errorf("EdgeCount() = %d, want %d", g.EdgeCount(), tc.wantSize)
			}
			for _, v := range tc.wantPresent {
				if !g.HasVertex(v) {
					t.Errorf("expected vertex %d to be present", v)
				}
			}
			for _, v := range tc.wantAbsent {
				if g.HasVertex(v) {
					t.Errorf("expected vertex %d to be absent", v)
				}
			}
			for _, e := range tc.wantEdgeGone {
				if g.HasEdge(e[0], e[1]) {
					t.Errorf("expected edge (%d, %d) to be absent", e[0], e[1])
				}
			}
			for _, e := range tc.wantEdgeKept {
				if !g.HasEdge(e[0], e[1]) {
					t.Errorf("expected edge (%d, %d) to be present", e[0], e[1])
				}
			}
		})
	}
}

func TestLabeledGraph_EdgeAndLabelOperations(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		opts  []Option
		check func(*testing.T, *LabeledGraph[int, string])
	}{
		{
			name: "undirected add overwrite setLabel and removeEdge",
			check: func(t *testing.T, g *LabeledGraph[int, string]) {
				g.AddVertex(1)
				g.AddEdge(1, 2, "initial")
				if g.VertexCount() != 2 || g.EdgeCount() != 1 {
					t.Fatalf("VertexCount()=%d EdgeCount()=%d, want 2, 1", g.VertexCount(), g.EdgeCount())
				}
				if !g.HasEdge(1, 2) || !g.HasEdge(2, 1) {
					t.Error("expected undirected edge (1, 2) and (2, 1)")
				}

				// Overwrite existing edge label without incrementing Size.
				g.AddEdge(2, 1, "overwritten")
				if g.EdgeCount() != 1 {
					t.Errorf("EdgeCount() after overwrite = %d, want 1", g.EdgeCount())
				}
				if lbl, ok := g.Label(1, 2); !ok || lbl != "overwritten" {
					t.Errorf("Label(1, 2) = (%q, %v), want (\"overwritten\", true)", lbl, ok)
				}

				// SetLabel updates both directions in undirected graph.
				if !g.SetLabel(1, 2, "updated") {
					t.Error("expected SetLabel(1, 2) to return true")
				}
				if lblRev, ok := g.Label(2, 1); !ok || lblRev != "updated" {
					t.Errorf("Label(2, 1) = (%q, %v), want (\"updated\", true)", lblRev, ok)
				}

				// SetLabel and Label on a missing vertex or missing edge.
				if g.SetLabel(99, 1, "noop") || g.SetLabel(1, 99, "noop") {
					t.Error("expected SetLabel on missing vertex to return false")
				}
				if _, ok := g.Label(99, 1); ok {
					t.Error("expected Label(99, 1) ok=false")
				}
				if _, ok := g.Label(1, 99); ok {
					t.Error("expected Label(1, 99) ok=false")
				}
				if g.HasEdge(99, 1) || g.HasEdge(1, 99) {
					t.Error("expected missing edges to return false")
				}

				// DeleteEdge on a missing vertex or missing edge is a no-op.
				g.DeleteEdge(99, 1)
				g.DeleteEdge(1, 99)
				if g.EdgeCount() != 1 {
					t.Errorf("EdgeCount() = %d, want 1", g.EdgeCount())
				}

				g.DeleteEdge(1, 2)
				if g.EdgeCount() != 0 || g.HasEdge(1, 2) || g.HasEdge(2, 1) {
					t.Error("expected edge (1, 2) removed")
				}
			},
		},
		{
			name: "directed add overwrite setLabel removeEdge and clear",
			opts: []Option{WithDirected()},
			check: func(t *testing.T, g *LabeledGraph[int, string]) {
				g.AddEdge(1, 2, "forward")
				if g.VertexCount() != 2 || g.EdgeCount() != 1 {
					t.Fatalf("VertexCount()=%d EdgeCount()=%d, want 2, 1", g.VertexCount(), g.EdgeCount())
				}
				if !g.HasEdge(1, 2) || g.HasEdge(2, 1) {
					t.Error("expected directed edge (1, 2) only")
				}

				// Overwrite existing directed edge.
				g.AddEdge(1, 2, "forward2")
				if g.EdgeCount() != 1 {
					t.Errorf("EdgeCount() after overwrite = %d, want 1", g.EdgeCount())
				}

				// SetLabel only updates existing directed direction.
				g.SetLabel(1, 2, "forward3")
				g.SetLabel(2, 1, "ignored")
				if lbl, ok := g.Label(1, 2); !ok || lbl != "forward3" {
					t.Errorf("Label(1, 2) = (%q, %v), want (\"forward3\", true)", lbl, ok)
				}
				if _, ok := g.Label(2, 1); ok {
					t.Error("expected Label(2, 1) ok=false")
				}

				// Reverse edge is distinct in directed graph.
				g.AddEdge(2, 1, "backward")
				if g.EdgeCount() != 2 {
					t.Errorf("EdgeCount() = %d, want 2", g.EdgeCount())
				}
				g.DeleteEdge(1, 2)
				if g.EdgeCount() != 1 || g.HasEdge(1, 2) || !g.HasEdge(2, 1) {
					t.Error("expected only (2, 1) remaining")
				}

				g.Clear()
				if g.VertexCount() != 0 || g.EdgeCount() != 0 {
					t.Errorf("after Clear: VertexCount()=%d EdgeCount()=%d, want 0, 0", g.VertexCount(), g.EdgeCount())
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := New[int, string](tc.opts...)
			tc.check(t, g)
		})
	}
}

func TestLabeledGraph_Degrees(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		opts       []Option
		setup      func(*LabeledGraph[int, string])
		vertex     int
		wantOK     bool
		wantDeg    int
		wantInDeg  int
		wantOutDeg int
	}{
		{
			name:   "missing vertex undirected",
			setup:  func(_ *LabeledGraph[int, string]) {},
			vertex: 42,
			wantOK: false,
		},
		{
			name:   "missing vertex directed",
			opts:   []Option{WithDirected()},
			setup:  func(_ *LabeledGraph[int, string]) {},
			vertex: 42,
			wantOK: false,
		},
		{
			name: "undirected vertex degrees are synonymous",
			setup: func(g *LabeledGraph[int, string]) {
				g.AddEdge(1, 2, "a")
				g.AddEdge(1, 3, "b")
			},
			vertex:     1,
			wantOK:     true,
			wantDeg:    2,
			wantInDeg:  2,
			wantOutDeg: 2,
		},
		{
			name: "directed vertex distinct in and out degrees",
			opts: []Option{WithDirected()},
			setup: func(g *LabeledGraph[int, string]) {
				g.AddEdge(1, 2, "a")
				g.AddEdge(3, 2, "b")
				g.AddEdge(2, 4, "c")
			},
			vertex:     2,
			wantOK:     true,
			wantDeg:    3,
			wantInDeg:  2,
			wantOutDeg: 1,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := New[int, string](tc.opts...)
			tc.setup(g)

			if deg, ok := g.Degree(tc.vertex); ok != tc.wantOK || deg != tc.wantDeg {
				t.Errorf("Degree(%d) = (%d, %v), want (%d, %v)", tc.vertex, deg, ok, tc.wantDeg, tc.wantOK)
			}
			if inDeg, ok := g.InDegree(tc.vertex); ok != tc.wantOK || inDeg != tc.wantInDeg {
				t.Errorf("InDegree(%d) = (%d, %v), want (%d, %v)", tc.vertex, inDeg, ok, tc.wantInDeg, tc.wantOK)
			}
			if outDeg, ok := g.OutDegree(tc.vertex); ok != tc.wantOK || outDeg != tc.wantOutDeg {
				t.Errorf("OutDegree(%d) = (%d, %v), want (%d, %v)", tc.vertex, outDeg, ok, tc.wantOutDeg, tc.wantOK)
			}
		})
	}
}

func TestLabeledGraph_CloneAndEqual(t *testing.T) {
	t.Parallel()

	strEq := func(a, b string) bool { return a == b }

	cases := []struct {
		name  string
		build func() (g1, g2 *LabeledGraph[int, string])
		want  bool
	}{
		{
			name: "both nil",
			build: func() (*LabeledGraph[int, string], *LabeledGraph[int, string]) {
				return nil, nil
			},
			want: true,
		},
		{
			name: "nil receiver vs non-nil",
			build: func() (*LabeledGraph[int, string], *LabeledGraph[int, string]) {
				return nil, New[int, string]()
			},
			want: false,
		},
		{
			name: "non-nil receiver vs nil",
			build: func() (*LabeledGraph[int, string], *LabeledGraph[int, string]) {
				return New[int, string](), nil
			},
			want: false,
		},
		{
			name: "directed vs undirected",
			build: func() (*LabeledGraph[int, string], *LabeledGraph[int, string]) {
				return New[int, string](WithDirected()), New[int, string]()
			},
			want: false,
		},
		{
			name: "different vertex order",
			build: func() (*LabeledGraph[int, string], *LabeledGraph[int, string]) {
				g1 := New[int, string]()
				g1.AddVertex(1)
				return g1, New[int, string]()
			},
			want: false,
		},
		{
			name: "different edge count",
			build: func() (*LabeledGraph[int, string], *LabeledGraph[int, string]) {
				g1 := New[int, string]()
				g1.AddEdge(1, 2, "a")
				g2 := New[int, string]()
				g2.AddVertex(1)
				g2.AddVertex(2)
				return g1, g2
			},
			want: false,
		},
		{
			name: "different vertex sets with same order and size",
			build: func() (*LabeledGraph[int, string], *LabeledGraph[int, string]) {
				g1 := New[int, string]()
				g1.AddVertex(1)
				g2 := New[int, string]()
				g2.AddVertex(2)
				return g1, g2
			},
			want: false,
		},
		{
			name: "different out-degree distribution with same vertices and size",
			build: func() (*LabeledGraph[int, string], *LabeledGraph[int, string]) {
				g1 := New[int, string](WithDirected())
				g1.AddEdge(1, 2, "a")
				g2 := New[int, string](WithDirected())
				g2.AddEdge(2, 1, "a")
				return g1, g2
			},
			want: false,
		},
		{
			name: "different target edges with identical per-vertex out-degree",
			build: func() (*LabeledGraph[int, string], *LabeledGraph[int, string]) {
				g1 := New[int, string](WithDirected())
				g1.AddEdge(1, 2, "a")
				g1.AddEdge(2, 3, "a")
				g1.AddEdge(3, 1, "a")
				g2 := New[int, string](WithDirected())
				g2.AddEdge(1, 3, "a")
				g2.AddEdge(3, 2, "a")
				g2.AddEdge(2, 1, "a")
				return g1, g2
			},
			want: false,
		},
		{
			name: "different edge labels",
			build: func() (*LabeledGraph[int, string], *LabeledGraph[int, string]) {
				g1 := New[int, string](WithDirected())
				g1.AddEdge(1, 2, "a")
				g2 := New[int, string](WithDirected())
				g2.AddEdge(1, 2, "b")
				return g1, g2
			},
			want: false,
		},
		{
			name: "cloned directed graph is equal and deep-isolated",
			build: func() (*LabeledGraph[int, string], *LabeledGraph[int, string]) {
				g1 := New[int, string](WithDirected())
				g1.AddEdge(1, 2, "a")
				g1.AddEdge(2, 3, "b")
				g2 := g1.Clone()

				// Mutating a second clone must not affect g1 or g2.
				g3 := g2.Clone()
				g3.SetLabel(1, 2, "mutated")
				g3.AddEdge(3, 1, "extra")
				return g1, g2
			},
			want: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g1, g2 := tc.build()
			if got := g1.Equal(g2, strEq); got != tc.want {
				t.Errorf("Equal() = %v, want %v", got, tc.want)
			}
		})
	}

	t.Run("nil labelEq panics even on empty graphs", func(t *testing.T) {
		t.Parallel()
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected panic for nil labelEq")
			}
		}()
		New[int, string]().Equal(New[int, string](), nil)
	})

	t.Run("undirected Equal calls labelEq once per edge", func(t *testing.T) {
		t.Parallel()
		g1 := New[int, string]()
		g2 := New[int, string]()
		g1.AddEdge(1, 2, "a")
		g1.AddEdge(2, 3, "b")
		g1.AddEdge(1, 1, "loop")
		g2.AddEdge(1, 2, "a")
		g2.AddEdge(2, 3, "b")
		g2.AddEdge(1, 1, "loop")

		calls := 0
		if !g1.Equal(g2, func(a, b string) bool {
			calls++
			return a == b
		}) {
			t.Fatal("expected graphs to be equal")
		}
		if calls != g1.EdgeCount() {
			t.Errorf("labelEq called %d times, want %d", calls, g1.EdgeCount())
		}
	})
}

func TestLabeledGraph_Iterators(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		opts  []Option
		check func(*testing.T, *LabeledGraph[int, string])
	}{
		{
			name: "undirected iterators full and early termination",
			check: func(t *testing.T, g *LabeledGraph[int, string]) {
				g.AddEdge(1, 2, "a")
				g.AddEdge(1, 3, "b")

				// Missing vertex iterators yield nothing.
				if got := slices.Collect(g.Neighbors(99)); len(got) != 0 {
					t.Errorf("Neighbors(99) = %v, want empty", got)
				}
				if got := slices.Collect(g.Successors(99)); len(got) != 0 {
					t.Errorf("Successors(99) = %v, want empty", got)
				}
				if got := slices.Collect(g.Predecessors(99)); len(got) != 0 {
					t.Errorf("Predecessors(99) = %v, want empty", got)
				}
				if got := collectEdges(g.IncidentEdges(99)); len(got) != 0 {
					t.Errorf("IncidentEdges(99) = %v, want empty", got)
				}
				if got := collectEdges(g.InEdges(99)); len(got) != 0 {
					t.Errorf("InEdges(99) = %v, want empty", got)
				}
				if got := collectEdges(g.OutEdges(99)); len(got) != 0 {
					t.Errorf("OutEdges(99) = %v, want empty", got)
				}
				if got := collectLabeledEdges(g.LabeledIncidentEdges(99)); len(got) != 0 {
					t.Errorf("LabeledIncidentEdges(99) = %v, want empty", got)
				}
				if got := collectLabeledNeighborEdges(g.LabeledInEdges(99)); len(got) != 0 {
					t.Errorf("LabeledInEdges(99) = %v, want empty", got)
				}
				if got := collectLabeledNeighborEdges(g.LabeledOutEdges(99)); len(got) != 0 {
					t.Errorf("LabeledOutEdges(99) = %v, want empty", got)
				}

				verts := slices.Collect(g.Vertices())
				slices.Sort(verts)
				if !slices.Equal(verts, []int{1, 2, 3}) {
					t.Errorf("Vertices() = %v, want [1 2 3]", verts)
				}

				neighbors := slices.Collect(g.Neighbors(1))
				slices.Sort(neighbors)
				if !slices.Equal(neighbors, []int{2, 3}) {
					t.Errorf("Neighbors(1) = %v, want [2 3]", neighbors)
				}

				preds := slices.Collect(g.Predecessors(1))
				slices.Sort(preds)
				if !slices.Equal(preds, []int{2, 3}) {
					t.Errorf("Predecessors(1) = %v, want [2 3]", preds)
				}

				if got, want := collectUndirectedEdges(g.Edges()), []edgePair{{1, 2}, {1, 3}}; !slices.Equal(got, want) {
					t.Errorf("Edges() = %v, want %v", got, want)
				}
				if got, want := collectEdges(g.IncidentEdges(1)), []edgePair{{1, 2}, {1, 3}}; !slices.Equal(got, want) {
					t.Errorf("IncidentEdges(1) = %v, want %v", got, want)
				}
				if got, want := collectEdges(g.InEdges(1)), []edgePair{{2, 1}, {3, 1}}; !slices.Equal(got, want) {
					t.Errorf("InEdges(1) = %v, want %v", got, want)
				}
				if got, want := collectEdges(g.OutEdges(1)), []edgePair{{1, 2}, {1, 3}}; !slices.Equal(got, want) {
					t.Errorf("OutEdges(1) = %v, want %v", got, want)
				}

				wantUndirLabeled := []Edge[int, string]{{From: 1, To: 2, Label: "a"}, {From: 1, To: 3, Label: "b"}}
				if got := collectUndirectedLabeledEdges(g.LabeledEdges()); !slices.Equal(got, wantUndirLabeled) {
					t.Errorf("LabeledEdges() = %v, want %v", got, wantUndirLabeled)
				}
				if got := collectLabeledEdges(g.LabeledIncidentEdges(1)); !slices.Equal(got, wantUndirLabeled) {
					t.Errorf("LabeledIncidentEdges(1) = %v, want %v", got, wantUndirLabeled)
				}
				wantOutNeighbor := []Edge[int, string]{{To: 2, Label: "a"}, {To: 3, Label: "b"}}
				if got := collectLabeledNeighborEdges(g.LabeledOutEdges(1)); !slices.Equal(got, wantOutNeighbor) {
					t.Errorf("LabeledOutEdges(1) = %v, want %v", got, wantOutNeighbor)
				}
				if got := collectLabeledNeighborEdges(g.LabeledInEdges(1)); !slices.Equal(got, wantOutNeighbor) {
					t.Errorf("LabeledInEdges(1) = %v, want %v", got, wantOutNeighbor)
				}

				// Early termination across all undirected iterators.
				count := 0
				for range g.Vertices() {
					count++
					break
				}
				if count != 1 {
					t.Errorf("Vertices early break count = %d, want 1", count)
				}

				count = 0
				for range g.Successors(1) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("Successors early break count = %d, want 1", count)
				}

				count = 0
				for range g.Predecessors(1) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("Predecessors early break count = %d, want 1", count)
				}

				count = 0
				for range g.Edges() {
					count++
					break
				}
				if count != 1 {
					t.Errorf("Edges early break count = %d, want 1", count)
				}

				count = 0
				for range g.IncidentEdges(1) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("IncidentEdges early break count = %d, want 1", count)
				}

				count = 0
				for range g.InEdges(1) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("InEdges early break count = %d, want 1", count)
				}

				count = 0
				for range g.OutEdges(1) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("OutEdges early break count = %d, want 1", count)
				}

				count = 0
				for range g.LabeledEdges() {
					count++
					break
				}
				if count != 1 {
					t.Errorf("LabeledEdges early break count = %d, want 1", count)
				}

				count = 0
				for range g.LabeledIncidentEdges(1) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("LabeledIncidentEdges early break count = %d, want 1", count)
				}

				count = 0
				for range g.LabeledInEdges(1) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("LabeledInEdges early break count = %d, want 1", count)
				}

				count = 0
				for range g.LabeledOutEdges(1) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("LabeledOutEdges early break count = %d, want 1", count)
				}
			},
		},
		{
			name: "undirected edge deduplication with self-loops, mutations, and clone",
			check: func(t *testing.T, g *LabeledGraph[int, string]) {
				g.AddVertex(10)
				g.AddVertex(5)
				g.AddEdge(5, 10, "ab")
				g.AddEdge(5, 5, "self")
				g.AddEdge(10, 20, "bc")

				if got, want := collectUndirectedEdges(g.Edges()), []edgePair{{5, 5}, {5, 10}, {10, 20}}; !slices.Equal(got, want) {
					t.Errorf("Edges() = %v, want %v", got, want)
				}
				wantLabeled := []Edge[int, string]{
					{From: 5, To: 5, Label: "self"},
					{From: 5, To: 10, Label: "ab"},
					{From: 10, To: 20, Label: "bc"},
				}
				if got := collectUndirectedLabeledEdges(g.LabeledEdges()); !slices.Equal(got, wantLabeled) {
					t.Errorf("LabeledEdges() = %v, want %v", got, wantLabeled)
				}
				if got := len(collectUndirectedEdges(g.Edges())); got != g.EdgeCount() {
					t.Errorf("len(Edges()) = %d, want EdgeCount() %d", got, g.EdgeCount())
				}
				for u, v := range g.Edges() {
					if _, ok := g.Label(u, v); !ok {
						t.Errorf("Label(%d, %d) returned ok=false for yielded edge", u, v)
					}
				}
				if got, want := collectEdges(g.IncidentEdges(5)), []edgePair{{5, 5}, {5, 10}}; !slices.Equal(got, want) {
					t.Errorf("IncidentEdges(5) = %v, want %v", got, want)
				}
				if got, want := collectEdges(g.OutEdges(5)), []edgePair{{5, 5}, {5, 10}}; !slices.Equal(got, want) {
					t.Errorf("OutEdges(5) = %v, want %v", got, want)
				}
				if got, want := collectEdges(g.InEdges(5)), []edgePair{{5, 5}, {10, 5}}; !slices.Equal(got, want) {
					t.Errorf("InEdges(5) = %v, want %v", got, want)
				}

				// Verify fresh IDs avoid collisions after remove and re-add.
				g.DeleteVertex(5)
				g.AddEdge(5, 10, "readded")
				if got, want := collectUndirectedEdges(g.Edges()), []edgePair{{5, 10}, {10, 20}}; !slices.Equal(got, want) {
					t.Errorf("Edges() after remove/re-add = %v, want %v", got, want)
				}

				// Verify Clone keeps IDs and assigns fresh IDs to new vertices.
				cloned := g.Clone()
				cloned.AddEdge(10, 30, "cloned")
				g.AddEdge(20, 40, "orig")
				if got, want := collectUndirectedEdges(g.Edges()), []edgePair{{5, 10}, {10, 20}, {20, 40}}; !slices.Equal(got, want) {
					t.Errorf("orig Edges() after clone mutation = %v, want %v", got, want)
				}
				if got, want := collectUndirectedEdges(cloned.Edges()), []edgePair{{5, 10}, {10, 20}, {10, 30}}; !slices.Equal(got, want) {
					t.Errorf("cloned Edges() after clone mutation = %v, want %v", got, want)
				}

				// Clear resets IDs cleanly for subsequent insertions.
				g.Clear()
				g.AddEdge(1, 2, "fresh")
				g.AddEdge(2, 2, "loop")
				if got, want := collectUndirectedEdges(g.Edges()), []edgePair{{1, 2}, {2, 2}}; !slices.Equal(got, want) {
					t.Errorf("Edges() after Clear = %v, want %v", got, want)
				}
			},
		},
		{
			name: "directed iterators self-loop deduplication and early termination",
			opts: []Option{WithDirected()},
			check: func(t *testing.T, g *LabeledGraph[int, string]) {
				g.AddEdge(1, 2, "in1")
				g.AddEdge(3, 2, "in2")
				g.AddEdge(2, 2, "self")
				g.AddEdge(2, 4, "out1")
				g.AddEdge(2, 5, "out2")

				preds := slices.Collect(g.Predecessors(2))
				slices.Sort(preds)
				if !slices.Equal(preds, []int{1, 2, 3}) {
					t.Errorf("Predecessors(2) = %v, want [1 2 3]", preds)
				}

				succs := slices.Collect(g.Successors(2))
				slices.Sort(succs)
				if !slices.Equal(succs, []int{2, 4, 5}) {
					t.Errorf("Successors(2) = %v, want [2 4 5]", succs)
				}

				// Self-loop (2, 2) must yield once in Edges and IncidentEdges.
				if got, want := collectEdges(g.Edges()), []edgePair{{1, 2}, {2, 2}, {2, 4}, {2, 5}, {3, 2}}; !slices.Equal(got, want) {
					t.Errorf("Edges() = %v, want %v", got, want)
				}
				if got, want := collectEdges(g.IncidentEdges(2)), []edgePair{{1, 2}, {2, 2}, {2, 4}, {2, 5}, {3, 2}}; !slices.Equal(got, want) {
					t.Errorf("IncidentEdges(2) = %v, want %v", got, want)
				}
				if got, want := collectEdges(g.InEdges(2)), []edgePair{{1, 2}, {2, 2}, {3, 2}}; !slices.Equal(got, want) {
					t.Errorf("InEdges(2) = %v, want %v", got, want)
				}
				if got, want := collectEdges(g.OutEdges(2)), []edgePair{{2, 2}, {2, 4}, {2, 5}}; !slices.Equal(got, want) {
					t.Errorf("OutEdges(2) = %v, want %v", got, want)
				}

				wantDirLabeled := []Edge[int, string]{
					{From: 1, To: 2, Label: "in1"},
					{From: 2, To: 2, Label: "self"},
					{From: 2, To: 4, Label: "out1"},
					{From: 2, To: 5, Label: "out2"},
					{From: 3, To: 2, Label: "in2"},
				}
				if got := collectLabeledEdges(g.LabeledEdges()); !slices.Equal(got, wantDirLabeled) {
					t.Errorf("LabeledEdges() = %v, want %v", got, wantDirLabeled)
				}
				if got := collectLabeledEdges(g.LabeledIncidentEdges(2)); !slices.Equal(got, wantDirLabeled) {
					t.Errorf("LabeledIncidentEdges(2) = %v, want %v", got, wantDirLabeled)
				}
				wantDirIn := []Edge[int, string]{
					{To: 1, Label: "in1"},
					{To: 2, Label: "self"},
					{To: 3, Label: "in2"},
				}
				if got := collectLabeledNeighborEdges(g.LabeledInEdges(2)); !slices.Equal(got, wantDirIn) {
					t.Errorf("LabeledInEdges(2) = %v, want %v", got, wantDirIn)
				}
				wantDirOut := []Edge[int, string]{
					{To: 2, Label: "self"},
					{To: 4, Label: "out1"},
					{To: 5, Label: "out2"},
				}
				if got := collectLabeledNeighborEdges(g.LabeledOutEdges(2)); !slices.Equal(got, wantDirOut) {
					t.Errorf("LabeledOutEdges(2) = %v, want %v", got, wantDirOut)
				}

				// Anti-parallel directed edges (2, 4) and (4, 2) stay distinct.
				g.AddEdge(4, 2, "back")
				if got, want := collectEdges(g.Edges()), []edgePair{{1, 2}, {2, 2}, {2, 4}, {2, 5}, {3, 2}, {4, 2}}; !slices.Equal(got, want) {
					t.Errorf("Edges() with anti-parallel = %v, want %v", got, want)
				}

				// Early termination across directed iterators (both loops of
				// IncidentEdges and LabeledIncidentEdges).
				count := 0
				for range g.Edges() {
					count++
					break
				}
				if count != 1 {
					t.Errorf("Edges early break count = %d, want 1", count)
				}

				count = 0
				for range g.LabeledEdges() {
					count++
					break
				}
				if count != 1 {
					t.Errorf("LabeledEdges early break count = %d, want 1", count)
				}

				count = 0
				for range g.Predecessors(2) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("Predecessors early break count = %d, want 1", count)
				}

				count = 0
				for range g.InEdges(2) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("InEdges early break count = %d, want 1", count)
				}

				count = 0
				for range g.LabeledInEdges(2) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("LabeledInEdges early break count = %d, want 1", count)
				}

				count = 0
				for range g.LabeledOutEdges(2) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("LabeledOutEdges early break count = %d, want 1", count)
				}

				count = 0
				for range g.IncidentEdges(2) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("IncidentEdges(2) early break count = %d, want 1", count)
				}

				count = 0
				for range g.LabeledIncidentEdges(2) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("LabeledIncidentEdges(2) early break count = %d, want 1", count)
				}

				// Vertex 1 has only outgoing edges; add a second outgoing edge
				// so early break inside the ev.out loop is exercised.
				g.AddEdge(1, 6, "outFrom1")
				count = 0
				for range g.IncidentEdges(1) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("IncidentEdges(1) early break count = %d, want 1", count)
				}

				count = 0
				for range g.LabeledIncidentEdges(1) {
					count++
					break
				}
				if count != 1 {
					t.Errorf("LabeledIncidentEdges(1) early break count = %d, want 1", count)
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := New[int, string](tc.opts...)
			tc.check(t, g)
		})
	}
}

func TestLabeledGraph_String(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		opts       []Option
		setup      func(*LabeledGraph[int, string])
		wantExact  string
		wantPrefix string
		wantParts  []string
		wantCount  int
	}{
		{
			name:      "empty undirected",
			setup:     func(_ *LabeledGraph[int, string]) {},
			wantExact: "graph[]",
		},
		{
			name:      "empty directed",
			opts:      []Option{WithDirected()},
			setup:     func(_ *LabeledGraph[int, string]) {},
			wantExact: "digraph[]",
		},
		{
			name: "directed multiple edges and isolated vertices",
			opts: []Option{WithDirected()},
			setup: func(g *LabeledGraph[int, string]) {
				g.AddEdge(1, 2, "a")
				g.AddEdge(2, 3, "b")
				g.AddVertex(10)
				g.AddVertex(20)
			},
			wantPrefix: "digraph[",
			wantParts:  []string{"1 -> 2: a", "2 -> 3: b", "10", "20"},
			wantCount:  4,
		},
		{
			name: "directed only isolated vertices",
			opts: []Option{WithDirected()},
			setup: func(g *LabeledGraph[int, string]) {
				g.AddVertex(10)
				g.AddVertex(20)
			},
			wantPrefix: "digraph[",
			wantParts:  []string{"10", "20"},
			wantCount:  2,
		},
		{
			name: "undirected multiple edges, self-loop, and isolated vertices",
			setup: func(g *LabeledGraph[int, string]) {
				g.AddEdge(1, 2, "a")
				g.AddEdge(2, 3, "b")
				g.AddEdge(1, 1, "loop")
				g.AddVertex(10)
				g.AddVertex(20)
			},
			wantPrefix: "graph[",
			wantParts:  []string{"1 - 1: loop", "10", "20"},
			wantCount:  5,
		},
		{
			name: "undirected only isolated vertices",
			setup: func(g *LabeledGraph[int, string]) {
				g.AddVertex(10)
				g.AddVertex(20)
			},
			wantPrefix: "graph[",
			wantParts:  []string{"10", "20"},
			wantCount:  2,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := New[int, string](tc.opts...)
			tc.setup(g)

			got := g.String()
			if tc.wantExact != "" {
				if got != tc.wantExact {
					t.Errorf("String() = %q, want %q", got, tc.wantExact)
				}
				return
			}
			if !strings.HasPrefix(got, tc.wantPrefix) || !strings.HasSuffix(got, "]") {
				t.Fatalf("String() = %q, want prefix %q and suffix \"]\"", got, tc.wantPrefix)
			}
			inner := strings.TrimSuffix(strings.TrimPrefix(got, tc.wantPrefix), "]")
			tokens := strings.Split(inner, ", ")
			if tc.wantCount > 0 && len(tokens) != tc.wantCount {
				t.Errorf("String() token count = %d (%v), want %d", len(tokens), tokens, tc.wantCount)
			}
			for _, part := range tc.wantParts {
				if !slices.Contains(tokens, part) {
					t.Errorf("String() tokens %v missing %q", tokens, part)
				}
			}
		})
	}
}
