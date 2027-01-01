package labeledgraph

import (
	"math"
	"slices"
	"strings"
	"testing"
)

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

func collectSortedLabeledEdges(seq func(func(Edge[int, string]) bool)) []Edge[int, string] {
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

func TestNewUndirected(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		opts      []Option
		wantPanic string
	}{
		{name: "default", opts: nil},
		{name: "zero_capacity", opts: []Option{WithCapacity(0)}},
		{name: "positive_capacity", opts: []Option{WithCapacity(32)}},
		{
			name:      "negative_capacity_panics",
			opts:      []Option{WithCapacity(-1)},
			wantPanic: "labeledgraph: capacity cannot be negative",
		},
		{
			name:      "nil_option_panics",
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
					NewUndirected[int, string](tc.opts...)
				})
				return
			}
			g := NewUndirected[int, string](tc.opts...)
			if g.VertexCount() != 0 || g.EdgeCount() != 0 {
				t.Fatalf("got v=%d e=%d, want 0, 0", g.VertexCount(), g.EdgeCount())
			}
		})
	}
}

func TestUndirected_ZeroValue(t *testing.T) {
	t.Parallel()

	var g1 Undirected[int, string]
	if g1.VertexCount() != 0 || g1.EdgeCount() != 0 {
		t.Fatalf("expected empty zero-value graph")
	}
	if g1.HasVertex(1) || g1.HasEdge(1, 2) {
		t.Fatalf("expected HasVertex and HasEdge false")
	}
	if _, ok := g1.Label(1, 2); ok {
		t.Fatalf("expected Label false")
	}
	if _, ok := g1.Degree(1); ok {
		t.Fatalf("expected Degree false")
	}
	if g1.SetLabel(1, 2, "x") {
		t.Fatalf("expected SetLabel false")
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
	if g1.VertexCount() != 0 || g1.EdgeCount() != 0 {
		t.Fatalf("Clear failed")
	}

	var g2 Undirected[int, string]
	g2.AddEdge(1, 2, "edge")
	if !g2.HasEdge(1, 2) || !g2.HasEdge(2, 1) || g2.EdgeCount() != 1 {
		t.Fatalf("AddEdge on zero value failed")
	}
}

func TestUndirected_MutationsAndQueries(t *testing.T) {
	t.Parallel()

	g := NewUndirected[int, string]()
	g.AddVertex(1)
	g.AddVertex(1) // duplicate no-op
	if g.VertexCount() != 1 {
		t.Fatalf("VertexCount() = %d, want 1", g.VertexCount())
	}

	g.AddEdge(1, 2, "initial")
	if !g.HasEdge(1, 2) || !g.HasEdge(2, 1) || g.VertexCount() != 2 || g.EdgeCount() != 1 {
		t.Fatalf("unexpected state after AddEdge(1, 2)")
	}

	// Overwrite label from reverse direction.
	g.AddEdge(2, 1, "overwritten")
	if g.EdgeCount() != 1 {
		t.Fatalf("EdgeCount() after overwrite = %d, want 1", g.EdgeCount())
	}
	if lbl, ok := g.Label(1, 2); !ok || lbl != "overwritten" {
		t.Fatalf("Label(1, 2) = (%q, %v)", lbl, ok)
	}

	// SetLabel updates both directions on existing edge only.
	if !g.SetLabel(1, 2, "updated") {
		t.Fatalf("SetLabel(1, 2) = false, want true")
	}
	if lbl, ok := g.Label(2, 1); !ok || lbl != "updated" {
		t.Fatalf("Label(2, 1) = (%q, %v)", lbl, ok)
	}
	if g.SetLabel(99, 1, "noop") || g.SetLabel(1, 99, "noop") {
		t.Fatalf("SetLabel on missing edge should return false")
	}
	if _, ok := g.Label(99, 1); ok {
		t.Fatalf("Label(99, 1) should return false")
	}
	if _, ok := g.Label(1, 99); ok {
		t.Fatalf("Label(1, 99) should return false")
	}

	// Self-loop handling across AddEdge, SetLabel, Degree, and DeleteEdge.
	g.AddEdge(2, 2, "loop")
	if g.EdgeCount() != 2 || !g.HasEdge(2, 2) {
		t.Fatalf("unexpected self-loop state: e=%d", g.EdgeCount())
	}
	if !g.SetLabel(2, 2, "loop2") {
		t.Fatalf("SetLabel self-loop failed")
	}
	if deg, ok := g.Degree(2); !ok || deg != 2 {
		t.Fatalf("Degree(2) = (%d, %v), want (2, true)", deg, ok)
	}

	// Delete missing vertex/edge are no-ops.
	g.DeleteVertex(99)
	g.DeleteEdge(99, 1)
	g.DeleteEdge(1, 99)
	if g.EdgeCount() != 2 {
		t.Fatalf("EdgeCount() = %d, want 2", g.EdgeCount())
	}

	// DeleteEdge on self-loop and normal edge.
	g.DeleteEdge(2, 2)
	if g.EdgeCount() != 1 || g.HasEdge(2, 2) {
		t.Fatalf("DeleteEdge(2, 2) failed")
	}
	g.AddEdge(2, 3, "b")
	g.AddEdge(3, 4, "c")
	g.DeleteVertex(2)
	if g.VertexCount() != 3 || g.EdgeCount() != 1 || g.HasVertex(2) || g.HasEdge(1, 2) || !g.HasEdge(3, 4) {
		t.Fatalf("DeleteVertex(2) failed: v=%d e=%d", g.VertexCount(), g.EdgeCount())
	}
}

func TestUndirected_CloneEqualAndIterators(t *testing.T) {
	t.Parallel()

	strEq := func(a, b string) bool { return a == b }

	var nilG *Undirected[int, string]
	if !nilG.Equal(nil, strEq) || nilG.Equal(NewUndirected[int, string](), strEq) {
		t.Fatalf("nil Equal check failed")
	}
	if NewUndirected[int, string]().Equal(nil, strEq) {
		t.Fatalf("non-nil Equal nil should be false")
	}
	assertPanicsWithValue(t, "labeledgraph: labelEq cannot be nil", func() {
		NewUndirected[int, string]().Equal(NewUndirected[int, string](), nil)
	})

	g1 := NewUndirected[int, string]()
	g1.AddEdge(1, 2, "a")
	g1.AddEdge(2, 3, "b")
	g1.AddEdge(1, 1, "loop")
	g1.AddVertex(10)

	g2 := g1.Clone()
	calls := 0
	if !g1.Equal(g2, func(a, b string) bool {
		calls++
		return a == b
	}) {
		t.Fatalf("cloned graphs should be equal")
	}
	if calls != g1.EdgeCount() {
		t.Fatalf("labelEq called %d times, want %d", calls, g1.EdgeCount())
	}

	g3 := g2.Clone()
	g3.SetLabel(1, 2, "changed")
	if g1.Equal(g3, strEq) {
		t.Fatalf("expected label mismatch to return false")
	}
	g4 := g2.Clone()
	g4.AddEdge(1, 10, "extra")
	if g1.Equal(g4, strEq) {
		t.Fatalf("expected edge count mismatch to return false")
	}
	gExtraVert := g2.Clone()
	gExtraVert.AddVertex(99)
	if g1.Equal(gExtraVert, strEq) {
		t.Fatalf("expected vertex count mismatch with equal edge count to return false")
	}
	g5 := NewUndirected[int, string]()
	g5.AddVertex(1)
	g6 := NewUndirected[int, string]()
	g6.AddVertex(2)
	if g5.Equal(g6, strEq) {
		t.Fatalf("expected different vertices to return false")
	}
	g7 := NewUndirected[int, string]()
	g7.AddEdge(1, 2, "a")
	g8 := NewUndirected[int, string]()
	g8.AddEdge(1, 3, "a")
	g8.AddVertex(2)
	g7.AddVertex(3)
	if g7.Equal(g8, strEq) {
		t.Fatalf("expected different target edge to return false")
	}

	// Iterators: missing vertex, full traversal, and early break.
	for range g1.Neighbors(99) {
		t.Fatalf("expected empty Neighbors(99)")
	}
	verts := slices.Collect(g1.Vertices())
	slices.Sort(verts)
	if !slices.Equal(verts, []int{1, 2, 3, 10}) {
		t.Fatalf("Vertices() = %v", verts)
	}
	count := 0
	for range g1.Vertices() {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("Vertices early break count = %d", count)
	}
	nCount := 0
	for range g1.Neighbors(1) {
		nCount++
	}
	if nCount != 2 {
		t.Fatalf("Neighbors(1) count = %d, want 2", nCount)
	}
	nCount = 0
	for range g1.Neighbors(1) {
		nCount++
		break
	}
	if nCount != 1 {
		t.Fatalf("Neighbors early break count = %d", nCount)
	}

	wantEdges := []Edge[int, string]{
		{From: 1, To: 1, Label: "loop"},
		{From: 1, To: 2, Label: "a"},
		{From: 2, To: 3, Label: "b"},
	}
	if got := collectSortedLabeledEdges(g1.Edges()); !slices.Equal(got, wantEdges) {
		t.Fatalf("Edges() = %v, want %v", got, wantEdges)
	}
	eCount := 0
	for range g1.Edges() {
		eCount++
		break
	}
	if eCount != 1 {
		t.Fatalf("Edges early break count = %d", eCount)
	}

	// String formatting with edges, self-loop, and isolated vertices.
	g1.AddVertex(20)
	s := g1.String()
	if !strings.HasPrefix(s, "graph[") || !strings.HasSuffix(s, "]") {
		t.Fatalf("unexpected String(): %q", s)
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(s, "graph["), "]")
	tokens := strings.Split(inner, ", ")
	if len(tokens) != 5 || !slices.Contains(tokens, "1 - 1: loop") || !slices.Contains(tokens, "10") || !slices.Contains(tokens, "20") {
		t.Fatalf("unexpected String() tokens: %v", tokens)
	}
}

func TestUndirected_ArenaReuseUnlinkAndReset(t *testing.T) {
	t.Parallel()
	g := NewUndirected[int, int]()

	// Build multi-edge incidence lists covering u/v orientations and
	// head/middle/tail unlinks.
	g.AddEdge(0, 1, 1)
	g.AddEdge(0, 2, 2)
	g.AddEdge(0, 3, 3)
	g.AddEdge(2, 1, 4)
	g.AddEdge(3, 1, 5)
	g.AddEdge(0, 0, 6) // self-loop
	if deg, ok := g.Degree(0); !ok || deg != 4 {
		t.Fatalf("Degree(0) = (%d, %v), want (4, true)", deg, ok)
	}
	g.DeleteEdge(0, 2)
	g.DeleteEdge(0, 0)
	g.DeleteEdge(3, 1)
	g.DeleteEdge(0, 3)
	g.DeleteEdge(2, 1)
	g.DeleteEdge(0, 1)
	if g.EdgeCount() != 0 {
		t.Fatalf("expected 0 edges, got %d", g.EdgeCount())
	}

	// Reuse freed vertex and edge slots.
	g.AddEdge(0, 1, 77)
	if lbl, ok := g.Label(1, 0); !ok || lbl != 77 {
		t.Fatalf("Label(1,0) = (%d, %v), want (77, true)", lbl, ok)
	}
	g.DeleteVertex(3)
	g.AddVertex(4)
	if !g.HasVertex(4) || g.HasVertex(3) {
		t.Fatal("vertex slot reuse failed")
	}

	// Empty drain resets storage.
	big := NewUndirected[int, int](WithCapacity(16))
	if big.vertexID == nil || cap(big.verts) != 16 {
		t.Fatalf("expected preallocated vertex capacity 16, got %d", cap(big.verts))
	}
	zero := NewUndirected[int, int]()
	if zero.vertexID != nil || zero.verts != nil {
		t.Fatal("expected nil storage for zero-capacity NewUndirected")
	}
	for i := range 10 {
		big.AddEdge(i, i+1, i)
	}
	for i := range 11 {
		big.DeleteVertex(i)
	}
	if big.vertexID != nil || big.verts != nil || big.edges != nil || big.edgeIndex != nil {
		t.Fatal("expected nil backing storage after empty drain")
	}

	// Missing target checks.
	g.DeleteEdge(0, 999)
	if g.SetLabel(0, 999, 1) || g.HasEdge(0, 999) {
		t.Fatal("expected false for missing target")
	}
	if _, ok := g.Label(0, 999); ok {
		t.Fatal("expected Label false for missing target")
	}
}

func TestUndirected_Compaction(t *testing.T) {
	t.Parallel()
	// Verify compaction threshold: totalArena=64 compacts at nV+nE==16, not 17.
	thr := NewUndirected[int, int]()
	for i := range 64 {
		thr.AddVertex(i)
	}
	for i := 17; i < 64; i++ {
		thr.DeleteVertex(i)
	}
	if len(thr.verts) != 64 {
		t.Fatalf("expected no compaction at 17/64, got len(verts)=%d", len(thr.verts))
	}
	thr.DeleteVertex(16)
	if len(thr.verts) != 16 || thr.freeVerts != nil {
		t.Fatalf("expected compaction at 16/64, got len(verts)=%d free=%d", len(thr.verts), len(thr.freeVerts))
	}

	// Non-zero edges boundary: 32 vertices + 32 edges (64 slots); 17 live does
	// not compact, deleting one edge to 16 live compacts both arenas.
	eb := NewUndirected[int, int]()
	for i := range 32 {
		eb.AddEdge(i, (i+1)%32, i)
	}
	for i := 10; i < 32; i++ {
		eb.DeleteVertex(i)
	}
	// Surviving: 10 verts (0..9) + 9 edges (0-1..8-9) = 19 live; delete 2 edges -> 17 live.
	eb.DeleteEdge(0, 1)
	eb.DeleteEdge(1, 2)
	if len(eb.verts)+len(eb.edges) != 64 {
		t.Fatalf("expected no compaction at 17/64 with edges, got verts=%d edges=%d", len(eb.verts), len(eb.edges))
	}
	eb.DeleteEdge(2, 3)
	if len(eb.verts) != 10 || len(eb.edges) != 6 || eb.freeVerts != nil || eb.freeEdges != nil {
		t.Fatalf("expected compaction at 16/64 with edges, got verts=%d edges=%d freeV=%d freeE=%d",
			len(eb.verts), len(eb.edges), len(eb.freeVerts), len(eb.freeEdges))
	}

	g := NewUndirected[int, int]()
	for i := range 120 {
		g.AddEdge(i, i+1, i*10)
	}
	// Multi-edge surviving subgraph with self-loop and non-zero degrees.
	g.AddEdge(0, 0, 999)
	g.AddEdge(0, 2, 111)
	g.AddEdge(0, 3, 222)
	for i := 10; i <= 120; i++ {
		g.DeleteVertex(i)
	}
	if g.VertexCount() != 10 {
		t.Fatalf("VertexCount() = %d, want 10", g.VertexCount())
	}
	if len(g.verts) >= 64 || len(g.edges) >= 64 {
		t.Fatalf("arena not compacted: len(verts)=%d len(edges)=%d", len(g.verts), len(g.edges))
	}
	if lbl, ok := g.Label(0, 0); !ok || lbl != 999 {
		t.Fatalf("self-loop lost after compaction: (%d, %v)", lbl, ok)
	}
	if deg, ok := g.Degree(0); !ok || deg != 4 {
		t.Fatalf("Degree(0) = (%d, %v), want (4, true)", deg, ok)
	}
	for i := range 9 {
		if lbl, ok := g.Label(i, i+1); !ok || lbl != i*10 {
			t.Fatalf("edge (%d,%d) = (%d,%v), want (%d,true)", i, i+1, lbl, ok, i*10)
		}
	}
	// Verify below-threshold (totalArena=63) does not compact.
	small := NewUndirected[int, int]()
	for i := range 63 {
		small.AddVertex(i)
	}
	for i := 10; i < 63; i++ {
		small.DeleteVertex(i)
	}
	if len(small.verts) != 63 {
		t.Fatalf("expected no compaction at totalArena=63, got len(verts)=%d", len(small.verts))
	}
}

func TestUndirected_NaNVertexPanics(t *testing.T) {
	t.Parallel()
	assertPanicsWithValue(t, "labeledgraph: vertex cannot be NaN", func() {
		NewUndirected[float64, int]().AddVertex(math.NaN())
	})
	g := NewUndirected[float64, int]()
	assertPanicsWithValue(t, "labeledgraph: vertex cannot be NaN", func() {
		g.AddEdge(1.0, math.NaN(), 7)
	})
	if g.VertexCount() != 0 || g.EdgeCount() != 0 {
		t.Fatalf("AddEdge(1, NaN) mutated graph: V=%d E=%d", g.VertexCount(), g.EdgeCount())
	}
}
