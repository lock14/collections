package labeledgraph

import (
	"fmt"
	"iter"
	"maps"
	"strings"
)

var _ fmt.Stringer = (*Directed[int, string])(nil)

type directedNode[V comparable, L any] struct {
	out map[V]L
	in  map[V]struct{}
}

// Directed is a directed graph with vertices of type V and edges labeled with
// type L. The zero value is an empty directed graph ready to use.
type Directed[V comparable, L any] struct {
	nodes     map[V]directedNode[V, L]
	edgeCount int
}

// NewDirected returns a new Directed graph configured with opts. It panics if
// capacity is negative or an option is nil.
func NewDirected[V comparable, L any](opts ...Option) *Directed[V, L] {
	capacity := parseOptions(opts)
	return &Directed[V, L]{
		nodes: make(map[V]directedNode[V, L], capacity),
	}
}

// AddVertex adds v to the graph if not already present.
func (g *Directed[V, L]) AddVertex(v V) {
	if g.nodes == nil {
		g.nodes = make(map[V]directedNode[V, L])
	}
	if _, ok := g.nodes[v]; !ok {
		g.nodes[v] = directedNode[V, L]{}
	}
}

// DeleteVertex removes v and all incident edges from the graph.
func (g *Directed[V, L]) DeleteVertex(v V) {
	ev, ok := g.nodes[v]
	if !ok {
		return
	}
	g.edgeCount -= len(ev.out) + len(ev.in)
	if _, selfLoop := ev.out[v]; selfLoop {
		g.edgeCount++
	}
	for u := range ev.in {
		delete(g.nodes[u].out, v)
	}
	for w := range ev.out {
		delete(g.nodes[w].in, v)
	}
	delete(g.nodes, v)
}

// AddEdge adds the directed edge from -> to with label, inserting missing
// vertices if needed and overwriting any existing label.
func (g *Directed[V, L]) AddEdge(from, to V, label L) {
	if g.nodes == nil {
		g.nodes = make(map[V]directedNode[V, L])
	}
	ef := g.nodes[from]
	if ef.out == nil {
		ef.out = make(map[V]L)
		g.nodes[from] = ef
	}
	if _, exists := ef.out[to]; !exists {
		g.edgeCount++
	}
	ef.out[to] = label

	et := g.nodes[to]
	if et.in == nil {
		et.in = make(map[V]struct{})
		g.nodes[to] = et
	}
	et.in[from] = struct{}{}
}

// DeleteEdge removes the directed edge from -> to if present.
func (g *Directed[V, L]) DeleteEdge(from, to V) {
	ef, ok := g.nodes[from]
	if !ok {
		return
	}
	if _, exists := ef.out[to]; !exists {
		return
	}
	delete(ef.out, to)
	delete(g.nodes[to].in, from)
	g.edgeCount--
}

// SetLabel updates the label of existing directed edge from -> to and reports
// whether the edge existed.
func (g *Directed[V, L]) SetLabel(from, to V, label L) bool {
	ef, ok := g.nodes[from]
	if !ok {
		return false
	}
	if _, exists := ef.out[to]; !exists {
		return false
	}
	ef.out[to] = label
	return true
}

// Clear removes all vertices and edges from the graph.
func (g *Directed[V, L]) Clear() {
	g.nodes = nil
	g.edgeCount = 0
}

// HasVertex reports whether v is in the graph.
func (g *Directed[V, L]) HasVertex(v V) bool {
	_, ok := g.nodes[v]
	return ok
}

// HasEdge reports whether directed edge from -> to is in the graph.
func (g *Directed[V, L]) HasEdge(from, to V) bool {
	ef, ok := g.nodes[from]
	if !ok {
		return false
	}
	_, exists := ef.out[to]
	return exists
}

// Label returns the label for directed edge from -> to and reports whether it
// exists.
func (g *Directed[V, L]) Label(from, to V) (L, bool) {
	ef, ok := g.nodes[from]
	if !ok {
		var zero L
		return zero, false
	}
	l, exists := ef.out[to]
	return l, exists
}

// VertexCount returns the number of vertices in the graph.
func (g *Directed[V, L]) VertexCount() int {
	return len(g.nodes)
}

// EdgeCount returns the number of edges in the graph.
func (g *Directed[V, L]) EdgeCount() int {
	return g.edgeCount
}

// InDegree returns the number of incoming edges to v and reports whether v
// exists in the graph.
func (g *Directed[V, L]) InDegree(v V) (int, bool) {
	ev, ok := g.nodes[v]
	if !ok {
		return 0, false
	}
	return len(ev.in), true
}

// OutDegree returns the number of outgoing edges from v and reports whether v
// exists in the graph.
func (g *Directed[V, L]) OutDegree(v V) (int, bool) {
	ev, ok := g.nodes[v]
	if !ok {
		return 0, false
	}
	return len(ev.out), true
}

// Degree returns the total degree (in-degree plus out-degree) of v and reports
// whether v exists in the graph.
func (g *Directed[V, L]) Degree(v V) (int, bool) {
	ev, ok := g.nodes[v]
	if !ok {
		return 0, false
	}
	return len(ev.in) + len(ev.out), true
}

// Clone returns a structural copy of the graph with independent vertex and
// adjacency maps. Edge labels of type L are copied shallowly.
func (g *Directed[V, L]) Clone() *Directed[V, L] {
	cloned := &Directed[V, L]{
		nodes:     make(map[V]directedNode[V, L], len(g.nodes)),
		edgeCount: g.edgeCount,
	}
	for v, n := range g.nodes {
		cloned.nodes[v] = directedNode[V, L]{
			out: maps.Clone(n.out),
			in:  maps.Clone(n.in),
		}
	}
	return cloned
}

// Equal reports whether g and other are structurally identical with equal edge
// labels according to labelEq. It panics if labelEq is nil.
func (g *Directed[V, L]) Equal(other *Directed[V, L], labelEq func(L, L) bool) bool {
	if labelEq == nil {
		panic("labeledgraph: labelEq cannot be nil")
	}
	if g == nil || other == nil {
		return g == other
	}
	if len(g.nodes) != len(other.nodes) || g.edgeCount != other.edgeCount {
		return false
	}
	for u, eu := range g.nodes {
		otherEu, ok := other.nodes[u]
		if !ok || len(eu.out) != len(otherEu.out) {
			return false
		}
		for v, l1 := range eu.out {
			l2, exists := otherEu.out[v]
			if !exists || !labelEq(l1, l2) {
				return false
			}
		}
	}
	return true
}

// Vertices returns an iterator over all vertices in the graph.
func (g *Directed[V, L]) Vertices() iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range g.nodes {
			if !yield(v) {
				return
			}
		}
	}
}

// Successors returns an iterator over outgoing (to, label) pairs originating
// at v.
func (g *Directed[V, L]) Successors(v V) iter.Seq2[V, L] {
	return func(yield func(V, L) bool) {
		ev, ok := g.nodes[v]
		if !ok {
			return
		}
		for w, label := range ev.out {
			if !yield(w, label) {
				return
			}
		}
	}
}

// Predecessors returns an iterator over incoming (from, label) pairs
// terminating at v.
func (g *Directed[V, L]) Predecessors(v V) iter.Seq2[V, L] {
	return func(yield func(V, L) bool) {
		ev, ok := g.nodes[v]
		if !ok {
			return
		}
		for u := range ev.in {
			if !yield(u, g.nodes[u].out[v]) {
				return
			}
		}
	}
}

// Edges returns an iterator over all directed edges in the graph.
func (g *Directed[V, L]) Edges() iter.Seq[Edge[V, L]] {
	return func(yield func(Edge[V, L]) bool) {
		for u, e := range g.nodes {
			for v, label := range e.out {
				if !yield(Edge[V, L]{From: u, To: v, Label: label}) {
					return
				}
			}
		}
	}
}

// String returns a string representation of the directed graph.
func (g *Directed[V, L]) String() string {
	if len(g.nodes) == 0 {
		return "digraph[]"
	}
	var sb strings.Builder
	sb.WriteString("digraph[")
	first := true
	for u, e := range g.nodes {
		for v, l := range e.out {
			if !first {
				sb.WriteString(", ")
			}
			first = false
			fmt.Fprintf(&sb, "%v -> %v: %v", u, v, l)
		}
	}
	for v, e := range g.nodes {
		if len(e.out) == 0 && len(e.in) == 0 {
			if !first {
				sb.WriteString(", ")
			}
			first = false
			fmt.Fprint(&sb, v)
		}
	}
	sb.WriteByte(']')
	return sb.String()
}
