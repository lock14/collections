package labeledgraph

import (
	"fmt"
	"iter"
	"maps"
	"strings"
)

var _ fmt.Stringer = (*Undirected[int, string])(nil)

type undirectedNode[V comparable, L any] struct {
	adj map[V]L
	id  uint64 // unique insertion ID for undirected edge deduplication
}

// Undirected is an undirected graph with vertices of type V and edges labeled
// with type L. The zero value is an empty undirected graph ready to use.
type Undirected[V comparable, L any] struct {
	nodes     map[V]undirectedNode[V, L]
	edgeCount int
	nextID    uint64
}

// NewUndirected returns a new Undirected graph configured with opts. It panics
// if capacity is negative or an option is nil.
func NewUndirected[V comparable, L any](opts ...Option) *Undirected[V, L] {
	capacity := parseOptions(opts)
	return &Undirected[V, L]{
		nodes: make(map[V]undirectedNode[V, L], capacity),
	}
}

// AddVertex adds v to the graph if not already present.
func (g *Undirected[V, L]) AddVertex(v V) {
	if g.nodes == nil {
		g.nodes = make(map[V]undirectedNode[V, L])
	}
	if _, ok := g.nodes[v]; !ok {
		g.nodes[v] = g.newNode()
	}
}

// DeleteVertex removes v and all incident edges from the graph.
func (g *Undirected[V, L]) DeleteVertex(v V) {
	ev, ok := g.nodes[v]
	if !ok {
		return
	}
	g.edgeCount -= len(ev.adj)
	for u := range ev.adj {
		delete(g.nodes[u].adj, v)
	}
	delete(g.nodes, v)
}

// AddEdge adds the undirected edge between u and v with label, inserting
// missing vertices if needed and overwriting any existing label.
func (g *Undirected[V, L]) AddEdge(u, v V, label L) {
	if g.nodes == nil {
		g.nodes = make(map[V]undirectedNode[V, L])
	}
	eu, ok := g.nodes[u]
	if !ok {
		eu = g.newNode()
	}
	if eu.adj == nil {
		eu.adj = make(map[V]L)
	}
	g.nodes[u] = eu
	if _, exists := eu.adj[v]; !exists {
		g.edgeCount++
	}
	eu.adj[v] = label
	if u == v {
		return
	}
	ev, ok := g.nodes[v]
	if !ok {
		ev = g.newNode()
	}
	if ev.adj == nil {
		ev.adj = make(map[V]L)
	}
	ev.adj[u] = label
	g.nodes[v] = ev
}

// DeleteEdge removes the undirected edge between u and v if present.
func (g *Undirected[V, L]) DeleteEdge(u, v V) {
	eu, ok := g.nodes[u]
	if !ok {
		return
	}
	if _, exists := eu.adj[v]; !exists {
		return
	}
	delete(eu.adj, v)
	if u != v {
		delete(g.nodes[v].adj, u)
	}
	g.edgeCount--
}

// SetLabel updates the label of existing undirected edge (u, v) and reports
// whether the edge existed.
func (g *Undirected[V, L]) SetLabel(u, v V, label L) bool {
	eu, ok := g.nodes[u]
	if !ok {
		return false
	}
	if _, exists := eu.adj[v]; !exists {
		return false
	}
	eu.adj[v] = label
	if u != v {
		g.nodes[v].adj[u] = label
	}
	return true
}

// Clear removes all vertices and edges from the graph.
func (g *Undirected[V, L]) Clear() {
	g.nodes = nil
	g.edgeCount = 0
	g.nextID = 0
}

// HasVertex reports whether v is in the graph.
func (g *Undirected[V, L]) HasVertex(v V) bool {
	_, ok := g.nodes[v]
	return ok
}

// HasEdge reports whether an undirected edge connects u and v.
func (g *Undirected[V, L]) HasEdge(u, v V) bool {
	eu, ok := g.nodes[u]
	if !ok {
		return false
	}
	_, exists := eu.adj[v]
	return exists
}

// Label returns the label for undirected edge (u, v) and reports whether it
// exists.
func (g *Undirected[V, L]) Label(u, v V) (L, bool) {
	eu, ok := g.nodes[u]
	if !ok {
		var zero L
		return zero, false
	}
	l, exists := eu.adj[v]
	return l, exists
}

// VertexCount returns the number of vertices in the graph.
func (g *Undirected[V, L]) VertexCount() int {
	return len(g.nodes)
}

// EdgeCount returns the number of edges in the graph.
func (g *Undirected[V, L]) EdgeCount() int {
	return g.edgeCount
}

// Degree returns the number of edges incident to v and reports whether v
// exists in the graph.
func (g *Undirected[V, L]) Degree(v V) (int, bool) {
	ev, ok := g.nodes[v]
	if !ok {
		return 0, false
	}
	return len(ev.adj), true
}

// Clone returns a structural copy of the graph with independent vertex and
// adjacency maps. Edge labels of type L are copied shallowly.
func (g *Undirected[V, L]) Clone() *Undirected[V, L] {
	cloned := &Undirected[V, L]{
		nodes:     make(map[V]undirectedNode[V, L], len(g.nodes)),
		edgeCount: g.edgeCount,
		nextID:    g.nextID,
	}
	for v, n := range g.nodes {
		cloned.nodes[v] = undirectedNode[V, L]{
			adj: maps.Clone(n.adj),
			id:  n.id,
		}
	}
	return cloned
}

// Equal reports whether g and other are structurally identical with equal edge
// labels according to labelEq. It panics if labelEq is nil.
func (g *Undirected[V, L]) Equal(other *Undirected[V, L], labelEq func(L, L) bool) bool {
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
		if !ok || len(eu.adj) != len(otherEu.adj) {
			return false
		}
		for v, l1 := range eu.adj {
			l2, exists := otherEu.adj[v]
			if !exists {
				return false
			}
			if eu.id > g.nodes[v].id {
				continue
			}
			if !labelEq(l1, l2) {
				return false
			}
		}
	}
	return true
}

// Vertices returns an iterator over all vertices in the graph.
func (g *Undirected[V, L]) Vertices() iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range g.nodes {
			if !yield(v) {
				return
			}
		}
	}
}

// Neighbors returns an iterator over (neighbor, label) pairs for all edges
// incident to v.
func (g *Undirected[V, L]) Neighbors(v V) iter.Seq2[V, L] {
	return func(yield func(V, L) bool) {
		ev, ok := g.nodes[v]
		if !ok {
			return
		}
		for w, label := range ev.adj {
			if !yield(w, label) {
				return
			}
		}
	}
}

// Edges returns an iterator yielding each undirected edge in the graph once.
func (g *Undirected[V, L]) Edges() iter.Seq[Edge[V, L]] {
	return func(yield func(Edge[V, L]) bool) {
		for u, eu := range g.nodes {
			for v, label := range eu.adj {
				if eu.id <= g.nodes[v].id {
					if !yield(Edge[V, L]{From: u, To: v, Label: label}) {
						return
					}
				}
			}
		}
	}
}

// String returns a string representation of the undirected graph.
func (g *Undirected[V, L]) String() string {
	if len(g.nodes) == 0 {
		return "graph[]"
	}
	var sb strings.Builder
	sb.WriteString("graph[")
	first := true
	for u, eu := range g.nodes {
		for v, l := range eu.adj {
			if eu.id > g.nodes[v].id {
				continue
			}
			if !first {
				sb.WriteString(", ")
			}
			first = false
			fmt.Fprintf(&sb, "%v - %v: %v", u, v, l)
		}
	}
	for v, e := range g.nodes {
		if len(e.adj) == 0 {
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

func (g *Undirected[V, L]) newNode() undirectedNode[V, L] {
	id := g.nextID
	g.nextID++
	return undirectedNode[V, L]{id: id}
}
