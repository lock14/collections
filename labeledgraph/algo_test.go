package labeledgraph

import (
	"math"
	"slices"
	"testing"
)

func TestDirected_Algo(t *testing.T) {
	t.Parallel()

	// Empty graph.
	var empty Directed[string, int]
	if order, ok := empty.TopologicalSort(); !ok || order != nil {
		t.Fatalf("empty TopologicalSort = (%v, %v)", order, ok)
	}
	if cyc, ok := empty.FindCycle(); ok || cyc != nil {
		t.Fatalf("empty FindCycle = (%v, %v)", cyc, ok)
	}
	if sccs := empty.StronglyConnectedComponents(); sccs != nil {
		t.Fatalf("empty SCC = %v", sccs)
	}
	if r := empty.Reachable("a"); r != nil {
		t.Fatalf("empty Reachable = %v", r)
	}
	if a := empty.Ancestors("a"); a != nil {
		t.Fatalf("empty Ancestors = %v", a)
	}

	// DAG: a -> b -> d, a -> c -> d, plus isolated x.
	dag := NewDirected[string, int]()
	dag.AddEdge("a", "b", 1)
	dag.AddEdge("a", "c", 2)
	dag.AddEdge("b", "d", 3)
	dag.AddEdge("c", "d", 1)
	dag.AddVertex("x")

	order, ok := dag.TopologicalSort()
	if !ok || len(order) != 5 {
		t.Fatalf("dag TopologicalSort = (%v, %v)", order, ok)
	}
	pos := make(map[string]int, len(order))
	for i, v := range order {
		pos[v] = i
	}
	for e := range dag.Edges() {
		if pos[e.From] >= pos[e.To] {
			t.Fatalf("invalid topo order %v for edge %s->%s", order, e.From, e.To)
		}
	}
	if cyc, ok := dag.FindCycle(); ok || cyc != nil {
		t.Fatalf("dag FindCycle = (%v, %v)", cyc, ok)
	}
	if sccs := dag.StronglyConnectedComponents(); len(sccs) != 5 {
		t.Fatalf("dag SCC count = %d, want 5", len(sccs))
	}
	reach := dag.Reachable("a")
	slices.Sort(reach)
	if !slices.Equal(reach, []string{"a", "b", "c", "d"}) {
		t.Fatalf("Reachable(a) = %v", reach)
	}
	anc := dag.Ancestors("d")
	slices.Sort(anc)
	if !slices.Equal(anc, []string{"a", "b", "c", "d"}) {
		t.Fatalf("Ancestors(d) = %v", anc)
	}

	// Cyclic graph with self-loop and 3-cycle.
	cyc := NewDirected[int, int]()
	cyc.AddEdge(1, 2, 1)
	cyc.AddEdge(2, 3, 1)
	cyc.AddEdge(3, 1, 1)
	cyc.AddEdge(4, 4, 1)
	cyc.AddEdge(3, 5, 1)
	if order, ok := cyc.TopologicalSort(); ok || order != nil {
		t.Fatalf("expected cycle failure, got (%v, %v)", order, ok)
	}
	path, found := cyc.FindCycle()
	if !found || len(path) < 2 || path[0] != path[len(path)-1] {
		t.Fatalf("FindCycle = (%v, %v)", path, found)
	}
	for i := range len(path) - 1 {
		if !cyc.HasEdge(path[i], path[i+1]) {
			t.Fatalf("invalid cycle edge %d->%d in %v", path[i], path[i+1], path)
		}
	}
	sccs := cyc.StronglyConnectedComponents()
	if len(sccs) != 3 {
		t.Fatalf("expected 3 SCCs, got %v", sccs)
	}
}

func TestDirected_FindCycle_DisconnectedVisited(t *testing.T) {
	t.Parallel()
	// Ensure FindCycle handles unvisited start skips and done-node edges.
	g := NewDirected[int, int]()
	g.AddEdge(1, 2, 1)
	g.AddEdge(1, 3, 1)
	g.AddEdge(2, 3, 1)
	if _, ok := g.FindCycle(); ok {
		t.Fatal("unexpected cycle")
	}
}

func TestUndirected_Algo(t *testing.T) {
	t.Parallel()
	var empty Undirected[string, int]
	if comps := empty.ConnectedComponents(); comps != nil {
		t.Fatalf("empty ConnectedComponents = %v", comps)
	}
	if r := empty.Reachable("a"); r != nil {
		t.Fatalf("empty Reachable = %v", r)
	}

	g := NewUndirected[string, int]()
	g.AddEdge("a", "b", 1)
	g.AddEdge("b", "c", 2)
	g.AddEdge("x", "y", 5)
	g.AddVertex("z")

	comps := g.ConnectedComponents()
	if len(comps) != 3 {
		t.Fatalf("ConnectedComponents count = %d, want 3", len(comps))
	}
	reach := g.Reachable("a")
	slices.Sort(reach)
	if !slices.Equal(reach, []string{"a", "b", "c"}) {
		t.Fatalf("Reachable(a) = %v", reach)
	}
}

func TestShortestPath(t *testing.T) {
	t.Parallel()
	w := func(x float64) float64 { return x }

	d := NewDirected[string, float64]()
	d.AddEdge("a", "b", 10)
	d.AddEdge("a", "c", 2)
	d.AddEdge("c", "b", 3)
	d.AddVertex("isolated")

	if p, dist, ok := ShortestPathDirected(nil, "a", "b", w); ok || p != nil || dist != 0 {
		t.Fatalf("nil graph = (%v, %v, %v)", p, dist, ok)
	}
	if p, dist, ok := ShortestPathDirected(d, "a", "a", w); !ok || dist != 0 || !slices.Equal(p, []string{"a"}) {
		t.Fatalf("self path = (%v, %v, %v)", p, dist, ok)
	}
	if p, dist, ok := ShortestPathDirected(d, "a", "isolated", w); ok || p != nil || dist != 0 {
		t.Fatalf("unreachable = (%v, %v, %v)", p, dist, ok)
	}
	if p, dist, ok := ShortestPathDirected(d, "a", "b", w); !ok || dist != 5 || !slices.Equal(p, []string{"a", "c", "b"}) {
		t.Fatalf("directed shortest = (%v, %v, %v)", p, dist, ok)
	}

	u := NewUndirected[string, float64]()
	u.AddEdge("a", "b", 10)
	u.AddEdge("a", "c", 2)
	u.AddEdge("c", "b", 3)
	u.AddVertex("isolated")

	if p, dist, ok := ShortestPathUndirected(nil, "a", "b", w); ok || p != nil || dist != 0 {
		t.Fatalf("nil undirected = (%v, %v, %v)", p, dist, ok)
	}
	if p, dist, ok := ShortestPathUndirected(u, "a", "b", w); !ok || dist != 5 || !slices.Equal(p, []string{"a", "c", "b"}) {
		t.Fatalf("undirected shortest = (%v, %v, %v)", p, dist, ok)
	}
	if p, dist, ok := ShortestPathUndirected(u, "a", "isolated", w); ok || p != nil || dist != 0 {
		t.Fatalf("undirected unreachable = (%v, %v, %v)", p, dist, ok)
	}

	// Zero-weight edge must be accepted without panicking.
	uz := NewUndirected[string, float64]()
	uz.AddEdge("a", "b", 0)
	if p, dist, ok := ShortestPathUndirected(uz, "a", "b", w); !ok || dist != 0 || !slices.Equal(p, []string{"a", "b"}) {
		t.Fatalf("undirected zero-weight = (%v, %v, %v)", p, dist, ok)
	}

	// Equal-cost alternative path must not replace the first-discovered optimal path.
	ut := NewUndirected[string, float64]()
	ut.AddEdge("s", "a", 1)
	ut.AddEdge("s", "b", 1)
	ut.AddEdge("a", "t", 2)
	ut.AddEdge("b", "t", 2)
	if p, dist, ok := ShortestPathUndirected(ut, "s", "t", w); !ok || dist != 3 || !slices.Equal(p, []string{"s", "b", "t"}) {
		t.Fatalf("undirected equal-cost = (%v, %v, %v)", p, dist, ok)
	}

	// Panic cases.
	panics := []struct {
		name string
		fn   func()
	}{
		{name: "directed_nil_weight", fn: func() { ShortestPathDirected[string, float64, float64](d, "a", "b", nil) }},
		{name: "undirected_nil_weight", fn: func() { ShortestPathUndirected[string, float64, float64](u, "a", "b", nil) }},
		{
			name: "negative_weight",
			fn: func() {
				g := NewDirected[string, float64]()
				g.AddEdge("a", "b", -1)
				ShortestPathDirected(g, "a", "b", w)
			},
		},
		{
			name: "nan_weight",
			fn: func() {
				g := NewDirected[string, float64]()
				g.AddEdge("a", "b", math.NaN())
				ShortestPathDirected(g, "a", "b", w)
			},
		},
		{
			name: "int8_overflow",
			fn: func() {
				g := NewDirected[string, int8]()
				g.AddEdge("a", "b", 100)
				g.AddEdge("b", "c", 50)
				g.AddEdge("a", "c", 120)
				ShortestPathDirected(g, "a", "c", func(x int8) int8 { return x })
			},
		},
		{
			name: "uint8_overflow",
			fn: func() {
				g := NewDirected[string, uint8]()
				g.AddEdge("a", "b", 200)
				g.AddEdge("b", "c", 100)
				g.AddEdge("a", "c", 250)
				ShortestPathDirected(g, "a", "c", func(x uint8) uint8 { return x })
			},
		},
		{
			name: "int_overflow",
			fn: func() {
				g := NewDirected[string, int]()
				g.AddEdge("a", "b", math.MaxInt)
				g.AddEdge("b", "c", 1)
				ShortestPathDirected(g, "a", "c", func(x int) int { return x })
			},
		},
		{
			name: "float64_inf_weight",
			fn: func() {
				g := NewDirected[string, float64]()
				g.AddEdge("a", "b", math.Inf(1))
				ShortestPathDirected(g, "a", "b", func(x float64) float64 { return x })
			},
		},
		{
			name: "float64_overflow_to_inf",
			fn: func() {
				g := NewDirected[string, float64]()
				g.AddEdge("a", "b", math.MaxFloat64)
				g.AddEdge("b", "c", math.MaxFloat64)
				ShortestPathDirected(g, "a", "c", func(x float64) float64 { return x })
			},
		},
		{
			name: "float32_inf_weight",
			fn: func() {
				g := NewDirected[string, float32]()
				g.AddEdge("a", "b", float32(math.Inf(1)))
				ShortestPathDirected(g, "a", "b", func(x float32) float32 { return x })
			},
		},
		{
			name: "float32_overflow_to_inf",
			fn: func() {
				g := NewDirected[string, float32]()
				g.AddEdge("a", "b", math.MaxFloat32)
				g.AddEdge("b", "c", math.MaxFloat32)
				ShortestPathDirected(g, "a", "c", func(x float32) float32 { return x })
			},
		},
		{
			name: "undirected_negative_weight",
			fn: func() {
				g := NewUndirected[string, float64]()
				g.AddEdge("a", "b", -1)
				ShortestPathUndirected(g, "a", "b", w)
			},
		},
		{
			name: "undirected_nan_weight",
			fn: func() {
				g := NewUndirected[string, float64]()
				g.AddEdge("a", "b", math.NaN())
				ShortestPathUndirected(g, "a", "b", w)
			},
		},
		{
			name: "undirected_int_overflow",
			fn: func() {
				g := NewUndirected[string, int]()
				g.AddEdge("a", "b", math.MaxInt)
				g.AddEdge("b", "c", 1)
				ShortestPathUndirected(g, "a", "c", func(x int) int { return x })
			},
		},
		{
			name: "undirected_float64_inf_weight",
			fn: func() {
				g := NewUndirected[string, float64]()
				g.AddEdge("a", "b", math.Inf(1))
				ShortestPathUndirected(g, "a", "b", w)
			},
		},
		{
			name: "undirected_float64_overflow_to_inf",
			fn: func() {
				g := NewUndirected[string, float64]()
				g.AddEdge("a", "b", math.MaxFloat64)
				g.AddEdge("b", "c", math.MaxFloat64)
				ShortestPathUndirected(g, "a", "c", w)
			},
		},
	}
	for _, tc := range panics {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				if r := recover(); r == nil {
					t.Fatalf("expected panic for %s", tc.name)
				}
			}()
			tc.fn()
		})
	}
}

func TestShortestPath_DecreaseKeyAndUnreachable(t *testing.T) {
	t.Parallel()
	dg := NewDirected[string, int]()
	dg.AddEdge("s", "a", 10)
	dg.AddEdge("s", "b", 1)
	dg.AddEdge("b", "a", 2)
	dg.AddEdge("a", "t", 3)
	dg.AddVertex("iso")
	path, dist, ok := ShortestPathDirected(dg, "s", "t", func(x int) int { return x })
	if !ok || dist != 6 || !slices.Equal(path, []string{"s", "b", "a", "t"}) {
		t.Fatalf("directed decrease-key: path=%v dist=%d ok=%v", path, dist, ok)
	}
	if _, _, ok := ShortestPathDirected(dg, "s", "iso", func(x int) int { return x }); ok {
		t.Fatal("expected unreachable directed path")
	}

	ug := NewUndirected[string, int]()
	ug.AddEdge("s", "a", 10)
	ug.AddEdge("s", "b", 1)
	ug.AddEdge("b", "a", 2)
	ug.AddEdge("a", "t", 3)
	ug.AddVertex("iso")
	path, dist, ok = ShortestPathUndirected(ug, "s", "t", func(x int) int { return x })
	if !ok || dist != 6 || !slices.Equal(path, []string{"s", "b", "a", "t"}) {
		t.Fatalf("undirected decrease-key: path=%v dist=%d ok=%v", path, dist, ok)
	}
	if _, _, ok := ShortestPathUndirected(ug, "s", "iso", func(x int) int { return x }); ok {
		t.Fatal("expected unreachable undirected path")
	}

	// Direct idMinHeap unit test verifying siftUp, decrease-key, and both
	// left/right siftDown child comparisons.
	h := newIDMinHeap[int](8)
	for id, d := range []int{50, 20, 40, 10, 30, 5, 60} {
		h.set(int32(id), d)
	}
	h.set(6, 1) // decrease-key from 60 to 1
	var popped []int
	for len(h.ids) > 0 {
		_, d := h.pop()
		popped = append(popped, d)
	}
	want := []int{1, 5, 10, 20, 30, 40, 50}
	if !slices.Equal(popped, want) {
		t.Fatalf("idMinHeap popped=%v, want %v", popped, want)
	}
}
