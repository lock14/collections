package graph

import (
	"slices"
	"strings"
	"testing"
)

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
			wantPanic: "graph: capacity cannot be negative",
		},
		{
			name:      "nil_option_panics",
			opts:      []Option{nil},
			wantPanic: "graph: option cannot be nil",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.wantPanic != "" {
				assertPanicsWithValue(t, tc.wantPanic, func() {
					NewDirected[int](tc.opts...)
				})
				return
			}
			g := NewDirected[int](tc.opts...)
			if g.VertexCount() != 0 || g.EdgeCount() != 0 {
				t.Fatalf("got v=%d e=%d, want 0, 0", g.VertexCount(), g.EdgeCount())
			}
		})
	}
}

func TestDirected_ZeroValueAndMutations(t *testing.T) {
	t.Parallel()

	var g Directed[int]
	if g.VertexCount() != 0 || g.EdgeCount() != 0 || g.String() != "digraph[]" {
		t.Fatalf("unexpected zero state")
	}
	if g.HasVertex(1) || g.HasEdge(1, 2) {
		t.Fatalf("expected absent vertex and edge")
	}
	if _, ok := g.InDegree(1); ok {
		t.Fatalf("expected InDegree false")
	}
	if _, ok := g.OutDegree(1); ok {
		t.Fatalf("expected OutDegree false")
	}
	if _, ok := g.Degree(1); ok {
		t.Fatalf("expected Degree false")
	}

	g.AddVertex(1)
	g.AddEdge(1, 2)
	g.AddEdge(2, 3)
	g.AddEdge(2, 2)
	if g.VertexCount() != 3 || g.EdgeCount() != 3 || !g.HasEdge(1, 2) || g.HasEdge(2, 1) {
		t.Fatalf("unexpected state: v=%d e=%d", g.VertexCount(), g.EdgeCount())
	}
	if inD, ok := g.InDegree(2); !ok || inD != 2 {
		t.Fatalf("InDegree(2) = (%d, %v), want (2, true)", inD, ok)
	}
	if outD, ok := g.OutDegree(2); !ok || outD != 2 {
		t.Fatalf("OutDegree(2) = (%d, %v), want (2, true)", outD, ok)
	}
	if deg, ok := g.Degree(2); !ok || deg != 4 {
		t.Fatalf("Degree(2) = (%d, %v), want (4, true)", deg, ok)
	}

	g.DeleteEdge(2, 1) // missing no-op
	g.DeleteEdge(2, 2)
	if g.EdgeCount() != 2 || g.HasEdge(2, 2) {
		t.Fatalf("DeleteEdge failed")
	}
	g.DeleteVertex(2)
	if g.VertexCount() != 2 || g.EdgeCount() != 0 || g.HasVertex(2) {
		t.Fatalf("DeleteVertex failed")
	}
	g.Clear()
	if g.VertexCount() != 0 || g.EdgeCount() != 0 {
		t.Fatalf("Clear failed")
	}
}

func TestDirected_CloneEqualAndIterators(t *testing.T) {
	t.Parallel()

	var nilG *Directed[int]
	if !nilG.Equal(nil) || nilG.Equal(NewDirected[int]()) || NewDirected[int]().Equal(nil) {
		t.Fatalf("nil Equal check failed")
	}

	g1 := NewDirected[int]()
	g1.AddEdge(1, 2)
	g1.AddEdge(3, 2)
	g1.AddEdge(2, 4)
	g1.AddEdge(2, 5)
	g1.AddVertex(10)

	g2 := g1.Clone()
	if !g1.Equal(g2) {
		t.Fatalf("cloned graphs should be equal")
	}
	g2.AddEdge(4, 1)
	if g1.Equal(g2) {
		t.Fatalf("mutated clone should not equal original")
	}

	verts := slices.Collect(g1.Vertices())
	slices.Sort(verts)
	if !slices.Equal(verts, []int{1, 2, 3, 4, 5, 10}) {
		t.Fatalf("Vertices() = %v", verts)
	}
	succs := slices.Collect(g1.Successors(2))
	slices.Sort(succs)
	if !slices.Equal(succs, []int{4, 5}) {
		t.Fatalf("Successors(2) = %v", succs)
	}
	preds := slices.Collect(g1.Predecessors(2))
	slices.Sort(preds)
	if !slices.Equal(preds, []int{1, 3}) {
		t.Fatalf("Predecessors(2) = %v", preds)
	}

	count := 0
	for range g1.Successors(2) {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("Successors early break = %d", count)
	}
	count = 0
	for range g1.Predecessors(2) {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("Predecessors early break = %d", count)
	}
	count = 0
	for range g1.Edges() {
		count++
	}
	if count != 4 {
		t.Fatalf("Edges count = %d, want 4", count)
	}
	count = 0
	for range g1.Edges() {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("Edges early break = %d", count)
	}

	g1.AddVertex(20)
	s := g1.String()
	if !strings.HasPrefix(s, "digraph[") || !strings.HasSuffix(s, "]") {
		t.Fatalf("String() = %q", s)
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(s, "digraph["), "]")
	tokens := strings.Split(inner, ", ")
	if len(tokens) != 6 || !slices.Contains(tokens, "1 -> 2") || !slices.Contains(tokens, "10") || !slices.Contains(tokens, "20") {
		t.Fatalf("unexpected String() tokens: %v", tokens)
	}
}
