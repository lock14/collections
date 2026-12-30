package graph

import (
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
					NewUndirected[int](tc.opts...)
				})
				return
			}
			g := NewUndirected[int](tc.opts...)
			if g.VertexCount() != 0 || g.EdgeCount() != 0 {
				t.Fatalf("got v=%d e=%d, want 0, 0", g.VertexCount(), g.EdgeCount())
			}
		})
	}
}

func TestUndirected_ZeroValueAndMutations(t *testing.T) {
	t.Parallel()

	var g Undirected[int]
	if g.VertexCount() != 0 || g.EdgeCount() != 0 || g.String() != "graph[]" {
		t.Fatalf("unexpected zero state")
	}
	if g.HasVertex(1) || g.HasEdge(1, 2) {
		t.Fatalf("expected absent vertex and edge")
	}
	if _, ok := g.Degree(1); ok {
		t.Fatalf("expected Degree false")
	}

	g.AddVertex(1)
	g.AddEdge(1, 2)
	g.AddEdge(2, 3)
	if g.VertexCount() != 3 || g.EdgeCount() != 2 || !g.HasEdge(2, 1) {
		t.Fatalf("unexpected state: v=%d e=%d", g.VertexCount(), g.EdgeCount())
	}
	if deg, ok := g.Degree(2); !ok || deg != 2 {
		t.Fatalf("Degree(2) = (%d, %v), want (2, true)", deg, ok)
	}

	g.DeleteEdge(1, 3) // missing no-op
	g.DeleteEdge(2, 1)
	if g.EdgeCount() != 1 || g.HasEdge(1, 2) {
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

func TestUndirected_CloneEqualAndIterators(t *testing.T) {
	t.Parallel()

	var nilG *Undirected[int]
	if !nilG.Equal(nil) || nilG.Equal(NewUndirected[int]()) || NewUndirected[int]().Equal(nil) {
		t.Fatalf("nil Equal check failed")
	}

	g1 := NewUndirected[int]()
	g1.AddEdge(1, 2)
	g1.AddEdge(2, 3)
	g1.AddVertex(10)

	g2 := g1.Clone()
	if !g1.Equal(g2) {
		t.Fatalf("cloned graphs should be equal")
	}
	g2.AddEdge(1, 10)
	if g1.Equal(g2) {
		t.Fatalf("mutated clone should not equal original")
	}

	verts := slices.Collect(g1.Vertices())
	slices.Sort(verts)
	if !slices.Equal(verts, []int{1, 2, 3, 10}) {
		t.Fatalf("Vertices() = %v", verts)
	}
	neighbors := slices.Collect(g1.Neighbors(2))
	slices.Sort(neighbors)
	if !slices.Equal(neighbors, []int{1, 3}) {
		t.Fatalf("Neighbors(2) = %v", neighbors)
	}
	count := 0
	for range g1.Neighbors(2) {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("Neighbors early break = %d", count)
	}
	count = 0
	for range g1.Edges() {
		count++
	}
	if count != 2 {
		t.Fatalf("Edges count = %d, want 2", count)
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
	if !strings.HasPrefix(s, "graph[") || !strings.HasSuffix(s, "]") {
		t.Fatalf("String() = %q", s)
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(s, "graph["), "]")
	tokens := strings.Split(inner, ", ")
	if len(tokens) != 4 || !slices.Contains(tokens, "10") || !slices.Contains(tokens, "20") {
		t.Fatalf("unexpected String() tokens: %v", tokens)
	}
}
