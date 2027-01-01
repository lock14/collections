package labeledgraph

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func collectSortedDirectedEdges(seq func(func(Edge[int, string]) bool)) []Edge[int, string] {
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

func TestNewDirected(t *testing.T) {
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
					NewDirected[int, string](tc.opts...)
				})
				return
			}
			g := NewDirected[int, string](tc.opts...)
			if g.VertexCount() != 0 || g.EdgeCount() != 0 {
				t.Fatalf("got v=%d e=%d, want 0, 0", g.VertexCount(), g.EdgeCount())
			}
		})
	}
}

func TestDirected_ZeroValue(t *testing.T) {
	t.Parallel()

	var g1 Directed[int, string]
	if g1.VertexCount() != 0 || g1.EdgeCount() != 0 {
		t.Fatalf("expected empty zero-value graph")
	}
	if g1.HasVertex(1) || g1.HasEdge(1, 2) {
		t.Fatalf("expected HasVertex and HasEdge false")
	}
	if _, ok := g1.Label(1, 2); ok {
		t.Fatalf("expected Label false")
	}
	if _, ok := g1.InDegree(1); ok {
		t.Fatalf("expected InDegree false")
	}
	if _, ok := g1.OutDegree(1); ok {
		t.Fatalf("expected OutDegree false")
	}
	if _, ok := g1.Degree(1); ok {
		t.Fatalf("expected Degree false")
	}
	if g1.SetLabel(1, 2, "x") {
		t.Fatalf("expected SetLabel false")
	}
	g1.DeleteVertex(1)
	g1.DeleteEdge(1, 2)
	if got := g1.String(); got != "digraph[]" {
		t.Fatalf("String() = %q, want digraph[]", got)
	}
	g1.AddVertex(1)
	if !g1.HasVertex(1) || g1.VertexCount() != 1 {
		t.Fatalf("AddVertex on zero value failed")
	}
	g1.Clear()
	if g1.VertexCount() != 0 || g1.EdgeCount() != 0 {
		t.Fatalf("Clear failed")
	}

	var g2 Directed[int, string]
	g2.AddEdge(1, 2, "fwd")
	if !g2.HasEdge(1, 2) || g2.HasEdge(2, 1) || g2.EdgeCount() != 1 {
		t.Fatalf("AddEdge on zero value failed")
	}
}

func TestDirected_MutationsAndDegrees(t *testing.T) {
	t.Parallel()

	g := NewDirected[int, string]()
	g.AddVertex(1)
	g.AddVertex(1) // duplicate no-op
	if g.VertexCount() != 1 {
		t.Fatalf("VertexCount() = %d, want 1", g.VertexCount())
	}

	g.AddEdge(1, 2, "fwd")
	if !g.HasEdge(1, 2) || g.HasEdge(2, 1) || g.EdgeCount() != 1 {
		t.Fatalf("unexpected directed edge state")
	}

	// Overwrite existing directed edge.
	g.AddEdge(1, 2, "fwd2")
	if g.EdgeCount() != 1 {
		t.Fatalf("EdgeCount() after overwrite = %d, want 1", g.EdgeCount())
	}
	if !g.SetLabel(1, 2, "fwd3") || g.SetLabel(2, 1, "ignored") || g.SetLabel(99, 1, "ignored") {
		t.Fatalf("unexpected SetLabel results")
	}
	if lbl, ok := g.Label(1, 2); !ok || lbl != "fwd3" {
		t.Fatalf("Label(1, 2) = (%q, %v)", lbl, ok)
	}
	if _, ok := g.Label(2, 1); ok {
		t.Fatalf("Label(2, 1) should be false")
	}
	if _, ok := g.Label(99, 1); ok {
		t.Fatalf("Label(99, 1) should be false")
	}

	// Anti-parallel edge and self-loop.
	g.AddEdge(2, 1, "rev")
	g.AddEdge(2, 2, "self")
	g.AddEdge(2, 3, "out")
	g.AddEdge(3, 4, "keep")
	if inD, ok := g.InDegree(2); !ok || inD != 2 {
		t.Fatalf("InDegree(2) = (%d, %v), want (2, true)", inD, ok)
	}
	if outD, ok := g.OutDegree(2); !ok || outD != 3 {
		t.Fatalf("OutDegree(2) = (%d, %v), want (3, true)", outD, ok)
	}
	if deg, ok := g.Degree(2); !ok || deg != 5 {
		t.Fatalf("Degree(2) = (%d, %v), want (5, true)", deg, ok)
	}

	// Missing delete no-ops.
	g.DeleteVertex(99)
	g.DeleteEdge(99, 1)
	g.DeleteEdge(1, 99)
	if g.EdgeCount() != 5 {
		t.Fatalf("EdgeCount() = %d, want 5", g.EdgeCount())
	}

	g.DeleteEdge(1, 2)
	if g.EdgeCount() != 4 || g.HasEdge(1, 2) || !g.HasEdge(2, 1) {
		t.Fatalf("DeleteEdge(1, 2) failed")
	}
	g.DeleteVertex(2)
	if g.VertexCount() != 3 || g.EdgeCount() != 1 || g.HasVertex(2) || !g.HasEdge(3, 4) {
		t.Fatalf("DeleteVertex(2) failed: v=%d e=%d", g.VertexCount(), g.EdgeCount())
	}
}

func TestDirected_CloneEqualAndIterators(t *testing.T) {
	t.Parallel()

	strEq := func(a, b string) bool { return a == b }

	var nilG *Directed[int, string]
	if !nilG.Equal(nil, strEq) || nilG.Equal(NewDirected[int, string](), strEq) {
		t.Fatalf("nil Equal check failed")
	}
	if NewDirected[int, string]().Equal(nil, strEq) {
		t.Fatalf("non-nil Equal nil should be false")
	}
	assertPanicsWithValue(t, "labeledgraph: labelEq cannot be nil", func() {
		NewDirected[int, string]().Equal(NewDirected[int, string](), nil)
	})

	g1 := NewDirected[int, string]()
	g1.AddEdge(1, 2, "a")
	g1.AddEdge(2, 3, "b")
	g1.AddEdge(2, 2, "self")
	g1.AddVertex(10)

	g2 := g1.Clone()
	if !g1.Equal(g2, strEq) {
		t.Fatalf("cloned graphs should be equal")
	}
	g3 := g2.Clone()
	g3.SetLabel(1, 2, "changed")
	if g1.Equal(g3, strEq) {
		t.Fatalf("expected label mismatch to return false")
	}
	g4 := g2.Clone()
	g4.AddEdge(3, 1, "extra")
	if g1.Equal(g4, strEq) {
		t.Fatalf("expected edge count mismatch to return false")
	}
	g5 := NewDirected[int, string]()
	g5.AddEdge(1, 2, "a")
	g6 := NewDirected[int, string]()
	g6.AddEdge(2, 1, "a")
	if g5.Equal(g6, strEq) {
		t.Fatalf("expected reversed directed edge to be unequal")
	}
	g7 := g2.Clone()
	g7.AddVertex(99)
	if g1.Equal(g7, strEq) {
		t.Fatalf("expected vertex count mismatch with equal edge count to return false")
	}
	g8 := NewDirected[int, string]()
	g8.AddVertex(10)
	g9 := NewDirected[int, string]()
	g9.AddVertex(20)
	if g8.Equal(g9, strEq) {
		t.Fatalf("expected disjoint single-vertex graphs to be unequal")
	}

	// Missing vertex iterators.
	for range g1.Successors(99) {
		t.Fatalf("expected empty Successors(99)")
	}
	for range g1.Predecessors(99) {
		t.Fatalf("expected empty Predecessors(99)")
	}

	// Full traversal and early breaks.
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

	succCount := 0
	for range g1.Successors(2) {
		succCount++
	}
	if succCount != 2 {
		t.Fatalf("Successors(2) count = %d, want 2", succCount)
	}
	succCount = 0
	for range g1.Successors(2) {
		succCount++
		break
	}
	if succCount != 1 {
		t.Fatalf("Successors early break count = %d", succCount)
	}

	predCount := 0
	for range g1.Predecessors(2) {
		predCount++
	}
	if predCount != 2 {
		t.Fatalf("Predecessors(2) count = %d, want 2", predCount)
	}
	predCount = 0
	for range g1.Predecessors(2) {
		predCount++
		break
	}
	if predCount != 1 {
		t.Fatalf("Predecessors early break count = %d", predCount)
	}

	wantEdges := []Edge[int, string]{
		{From: 1, To: 2, Label: "a"},
		{From: 2, To: 2, Label: "self"},
		{From: 2, To: 3, Label: "b"},
	}
	if got := collectSortedDirectedEdges(g1.Edges()); !slices.Equal(got, wantEdges) {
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

	g1.AddVertex(20)
	s := g1.String()
	if !strings.HasPrefix(s, "digraph[") || !strings.HasSuffix(s, "]") {
		t.Fatalf("unexpected String(): %q", s)
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(s, "digraph["), "]")
	tokens := strings.Split(inner, ", ")
	if len(tokens) != 5 || !slices.Contains(tokens, "1 -> 2: a") || !slices.Contains(tokens, "10") || !slices.Contains(tokens, "20") {
		t.Fatalf("unexpected String() tokens: %v", tokens)
	}
}

func TestDirected_ArenaReuseUnlinkAndReset(t *testing.T) {
	t.Parallel()
	g := NewDirected[int, int]()

	// Delete head, middle, and tail from both outHead and inHead lists.
	g.AddEdge(0, 1, 10)
	g.AddEdge(0, 2, 20)
	g.AddEdge(0, 3, 30)
	g.AddEdge(4, 1, 40)
	g.AddEdge(5, 1, 50)
	g.DeleteEdge(0, 2) // middle out, head/tail in
	g.DeleteEdge(0, 3) // head out
	g.DeleteEdge(4, 1) // middle in
	g.DeleteEdge(5, 1) // head in
	g.DeleteEdge(0, 1) // tail out & in
	if g.EdgeCount() != 0 {
		t.Fatalf("expected 0 edges, got %d", g.EdgeCount())
	}

	// Reuse freed edge and vertex slots.
	g.AddEdge(0, 1, 99)
	if len(g.freeEdges) == 0 {
		t.Fatal("expected reused free edge pool")
	}
	if lbl, ok := g.Label(0, 1); !ok || lbl != 99 {
		t.Fatalf("Label(0,1) = (%d, %v), want (99, true)", lbl, ok)
	}
	g.DeleteVertex(5)
	g.AddVertex(6)
	if !g.HasVertex(6) || g.HasVertex(5) {
		t.Fatal("vertex slot reuse failed")
	}

	// Empty drain resets backing slices and maps.
	big := NewDirected[int, int](WithCapacity(16))
	if big.vertexID == nil || cap(big.verts) != 16 {
		t.Fatalf("expected preallocated vertex capacity 16, got %d", cap(big.verts))
	}
	zero := NewDirected[int, int]()
	if zero.vertexID != nil || zero.verts != nil {
		t.Fatal("expected nil storage for zero-capacity NewDirected")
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

	// DeleteEdge when target vertex is missing.
	g.DeleteEdge(0, 999)
	if g.SetLabel(0, 999, 1) {
		t.Fatal("expected SetLabel false for missing target")
	}
	if g.HasEdge(0, 999) {
		t.Fatal("expected HasEdge false for missing target")
	}
	if _, ok := g.Label(0, 999); ok {
		t.Fatal("expected Label false for missing target")
	}
}

func TestDirected_Compaction(t *testing.T) {
	t.Parallel()
	// Verify compaction threshold: totalArena=64 compacts at nV+nE==16, not 17.
	thr := NewDirected[int, int]()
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
	eb := NewDirected[int, int]()
	for i := range 32 {
		eb.AddEdge(i, (i+1)%32, i)
	}
	for i := 10; i < 32; i++ {
		eb.DeleteVertex(i)
	}
	// Surviving: 10 verts (0..9) + 9 edges (0->1..8->9) = 19 live; delete 2 edges -> 17 live.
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

	g := NewDirected[int, int]()
	for i := range 120 {
		g.AddEdge(i, i+1, i*10)
	}
	// Multi-edge surviving subgraph exercising outPrev/inPrev and degrees.
	g.AddEdge(0, 0, 999)
	g.AddEdge(0, 2, 111)
	g.AddEdge(3, 2, 222)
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
	if deg, ok := g.OutDegree(0); !ok || deg != 3 {
		t.Fatalf("OutDegree(0) = (%d, %v), want (3, true)", deg, ok)
	}
	if deg, ok := g.InDegree(2); !ok || deg != 3 {
		t.Fatalf("InDegree(2) = (%d, %v), want (3, true)", deg, ok)
	}
	if deg, ok := g.Degree(2); !ok || deg != 4 {
		t.Fatalf("Degree(2) = (%d, %v), want (4, true)", deg, ok)
	}
	for i := range 9 {
		if lbl, ok := g.Label(i, i+1); !ok || lbl != i*10 {
			t.Fatalf("edge (%d,%d) = (%d,%v), want (%d,true)", i, i+1, lbl, ok, i*10)
		}
	}
	// Verify below-threshold (totalArena=63) does not compact.
	small := NewDirected[int, int]()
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

func TestDirected_NaNVertexPanics(t *testing.T) {
	t.Parallel()
	assertPanicsWithValue(t, "labeledgraph: vertex cannot be NaN", func() {
		NewDirected[float64, int]().AddVertex(math.NaN())
	})
	g := NewDirected[float64, int]()
	assertPanicsWithValue(t, "labeledgraph: vertex cannot be NaN", func() {
		g.AddEdge(1.0, math.NaN(), 7)
	})
	if g.VertexCount() != 0 || g.EdgeCount() != 0 {
		t.Fatalf("AddEdge(1, NaN) mutated graph: V=%d E=%d", g.VertexCount(), g.EdgeCount())
	}
}
