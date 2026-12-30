package graph

import (
	"slices"
	"testing"
)

func TestDirected_Algo(t *testing.T) {
	t.Parallel()
	d := NewDirected[string]()
	d.AddEdge("a", "b")
	d.AddEdge("b", "c")
	d.AddEdge("a", "d")
	d.AddVertex("x")

	order, ok := d.TopologicalSort()
	if !ok || len(order) != 5 {
		t.Fatalf("TopologicalSort = (%v, %v)", order, ok)
	}
	if cyc, ok := d.FindCycle(); ok || cyc != nil {
		t.Fatalf("FindCycle = (%v, %v)", cyc, ok)
	}
	if sccs := d.StronglyConnectedComponents(); len(sccs) != 5 {
		t.Fatalf("SCC len = %d, want 5", len(sccs))
	}
	reach := d.Reachable("a")
	slices.Sort(reach)
	if !slices.Equal(reach, []string{"a", "b", "c", "d"}) {
		t.Fatalf("Reachable(a) = %v", reach)
	}
	anc := d.Ancestors("c")
	slices.Sort(anc)
	if !slices.Equal(anc, []string{"a", "b", "c"}) {
		t.Fatalf("Ancestors(c) = %v", anc)
	}
	if p, ok := d.ShortestPath("a", "missing"); ok || p != nil {
		t.Fatalf("missing goal = (%v, %v)", p, ok)
	}
	if p, ok := d.ShortestPath("a", "a"); !ok || !slices.Equal(p, []string{"a"}) {
		t.Fatalf("self path = (%v, %v)", p, ok)
	}
	if p, ok := d.ShortestPath("a", "c"); !ok || !slices.Equal(p, []string{"a", "b", "c"}) {
		t.Fatalf("shortest path = (%v, %v)", p, ok)
	}
	if p, ok := d.ShortestPath("a", "x"); ok || p != nil {
		t.Fatalf("unreachable = (%v, %v)", p, ok)
	}
}

func TestUndirected_Algo(t *testing.T) {
	t.Parallel()
	u := NewUndirected[string]()
	u.AddEdge("a", "b")
	u.AddEdge("b", "c")
	u.AddEdge("a", "c")
	u.AddVertex("x")

	if comps := u.ConnectedComponents(); len(comps) != 2 {
		t.Fatalf("ConnectedComponents len = %d, want 2", len(comps))
	}
	reach := u.Reachable("a")
	slices.Sort(reach)
	if !slices.Equal(reach, []string{"a", "b", "c"}) {
		t.Fatalf("Reachable(a) = %v", reach)
	}
	if p, ok := u.ShortestPath("a", "missing"); ok || p != nil {
		t.Fatalf("missing goal = (%v, %v)", p, ok)
	}
	if p, ok := u.ShortestPath("a", "c"); !ok || !slices.Equal(p, []string{"a", "c"}) {
		t.Fatalf("shortest path = (%v, %v)", p, ok)
	}
	if p, ok := u.ShortestPath("a", "x"); ok || p != nil {
		t.Fatalf("unreachable = (%v, %v)", p, ok)
	}
}
