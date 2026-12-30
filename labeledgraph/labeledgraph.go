// Package labeledgraph provides generic directed and undirected graphs with
// typed edge labels.
//
// [LabeledGraph] stores vertices of comparable type V, edges annotated with
// arbitrary label type L, and implements [fmt.Stringer]. Choose labeledgraph
// for weighted graphs, state transition diagrams, or relationship graphs with
// edge metadata. For unlabeled connectivity graphs, use package graph.
//
// # Complexity
//
//   - AddVertex, HasVertex, AddEdge, HasEdge, DeleteEdge, Label, SetLabel,
//     Degree, InDegree, OutDegree: average O(1)
//   - VertexCount, EdgeCount, Directed, Clear: O(1)
//   - DeleteVertex, Neighbors, Successors, Predecessors, IncidentEdges,
//     InEdges, OutEdges, LabeledIncidentEdges, LabeledInEdges,
//     LabeledOutEdges: O(deg(v))
//   - Vertices, Edges, LabeledEdges, Clone, Equal: O(V + E)
//
// # Construction and behavior
//
// Construct an undirected graph with [New], or a directed graph with
// [NewDirected] (or [WithDirected]). Preallocate vertex storage with
// [WithCapacity]. The zero value of [LabeledGraph] is an empty undirected
// graph ready to use and initializes lazily on first mutation.
//
// [LabeledGraph.AddEdge] inserts missing endpoints and overwrites any existing
// label, whereas [LabeledGraph.SetLabel] updates only an existing edge and
// reports whether it existed. [LabeledGraph.LabeledOutEdges] and
// [LabeledGraph.LabeledInEdges] yield (neighbor, label) pairs via
// [iter.Seq2], while [LabeledGraph.LabeledEdges] and
// [LabeledGraph.LabeledIncidentEdges] yield [Edge] values.
//
// [New] and [NewDirected] panic if capacity is negative or an option is nil.
//
// # Concurrency
//
// [LabeledGraph] is not safe for concurrent use without external
// synchronization.
package labeledgraph

import (
	"fmt"
	"iter"
	"maps"
	"strings"
)

var _ fmt.Stringer = (*LabeledGraph[int, string])(nil)

// config holds configuration values for constructing a LabeledGraph.
type config struct {
	directed bool
	capacity int
}

// Option configures a LabeledGraph.
type Option func(c *config)

// WithDirected configures New to return a directed graph.
func WithDirected() Option {
	return func(c *config) {
		c.directed = true
	}
}

// WithCapacity preallocates vertex storage. Constructors panic if capacity is
// negative.
func WithCapacity(capacity int) Option {
	return func(c *config) {
		c.capacity = capacity
	}
}

// Edge represents a labeled edge from From to To carrying Label.
type Edge[V comparable, L any] struct {
	// From is the source vertex (or first endpoint in an undirected graph).
	From V
	// To is the destination vertex (or second endpoint in an undirected
	// graph).
	To V
	// Label is the value associated with the edge.
	Label L
}

type edges[V comparable, L any] struct {
	out map[V]L
	in  map[V]struct{} // nil for undirected graphs
	id  uint64         // unique insertion ID for undirected edge deduplication
}

// LabeledGraph is a graph with vertices of type V and edges labeled with
// type L. The zero value is an empty undirected graph ready to use.
type LabeledGraph[V comparable, L any] struct {
	nodes      map[V]edges[V, L]
	edgeCount  int
	nextID     uint64
	isDirected bool
}

// New returns a new LabeledGraph configured with opts. It panics if capacity
// is negative or an option is nil.
func New[V comparable, L any](opts ...Option) *LabeledGraph[V, L] {
	cfg := &config{}
	for _, opt := range opts {
		if opt == nil {
			panic("labeledgraph: option cannot be nil")
		}
		opt(cfg)
	}
	if cfg.capacity < 0 {
		panic("labeledgraph: capacity cannot be negative")
	}
	return &LabeledGraph[V, L]{
		nodes:      make(map[V]edges[V, L], cfg.capacity),
		isDirected: cfg.directed,
	}
}

// NewDirected returns a new directed LabeledGraph configured with opts. It
// panics if capacity is negative or an option is nil.
func NewDirected[V comparable, L any](opts ...Option) *LabeledGraph[V, L] {
	allOpts := make([]Option, 0, len(opts)+1)
	allOpts = append(allOpts, WithDirected())
	allOpts = append(allOpts, opts...)
	return New[V, L](allOpts...)
}

// AddVertex adds v to the graph if not already present.
func (g *LabeledGraph[V, L]) AddVertex(v V) {
	if g.nodes == nil {
		g.nodes = make(map[V]edges[V, L])
	}
	if _, ok := g.nodes[v]; !ok {
		g.nodes[v] = g.newEdges()
	}
}

// DeleteVertex removes v and all incident edges from the graph.
func (g *LabeledGraph[V, L]) DeleteVertex(v V) {
	ev, ok := g.nodes[v]
	if !ok {
		return
	}
	if g.isDirected {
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
	} else {
		g.edgeCount -= len(ev.out)
		for u := range ev.out {
			delete(g.nodes[u].out, v)
		}
	}
	delete(g.nodes, v)
}

// AddEdge adds the edge (u, v) with label, inserting missing vertices if
// needed.
func (g *LabeledGraph[V, L]) AddEdge(u, v V, label L) {
	if g.nodes == nil {
		g.nodes = make(map[V]edges[V, L])
	}
	eu, ok := g.nodes[u]
	if !ok {
		eu = g.newEdges()
		g.nodes[u] = eu
	}
	if eu.out == nil {
		eu.out = make(map[V]L)
		g.nodes[u] = eu
	}
	ev, ok := g.nodes[v]
	if !ok {
		ev = g.newEdges()
		g.nodes[v] = ev
	}
	if _, exists := eu.out[v]; !exists {
		g.edgeCount++
	}
	eu.out[v] = label
	if g.isDirected {
		if ev.in == nil {
			ev.in = make(map[V]struct{})
			g.nodes[v] = ev
		}
		ev.in[u] = struct{}{}
	} else {
		if ev.out == nil {
			ev.out = make(map[V]L)
			g.nodes[v] = ev
		}
		ev.out[u] = label
	}
}

// DeleteEdge removes the edge (u, v) if present.
func (g *LabeledGraph[V, L]) DeleteEdge(u, v V) {
	eu, ok := g.nodes[u]
	if !ok {
		return
	}
	if _, exists := eu.out[v]; !exists {
		return
	}
	delete(eu.out, v)
	if g.isDirected {
		delete(g.nodes[v].in, u)
	} else {
		delete(g.nodes[v].out, u)
	}
	g.edgeCount--
}

// SetLabel updates the label of existing edge (u, v) and reports whether the
// edge existed.
func (g *LabeledGraph[V, L]) SetLabel(u, v V, label L) bool {
	eu, ok := g.nodes[u]
	if !ok {
		return false
	}
	if _, exists := eu.out[v]; !exists {
		return false
	}
	eu.out[v] = label
	if !g.isDirected {
		g.nodes[v].out[u] = label
	}
	return true
}

// Clear removes all vertices and edges from the graph.
func (g *LabeledGraph[V, L]) Clear() {
	g.nodes = make(map[V]edges[V, L])
	g.edgeCount = 0
	g.nextID = 0
}

// HasVertex reports whether v is in the graph.
func (g *LabeledGraph[V, L]) HasVertex(v V) bool {
	_, ok := g.nodes[v]
	return ok
}

// HasEdge reports whether edge (u, v) is in the graph.
func (g *LabeledGraph[V, L]) HasEdge(u, v V) bool {
	eu, ok := g.nodes[u]
	if !ok {
		return false
	}
	_, exists := eu.out[v]
	return exists
}

// Label returns the label for edge (u, v) and reports whether it exists.
func (g *LabeledGraph[V, L]) Label(u, v V) (L, bool) {
	eu, ok := g.nodes[u]
	if !ok {
		var zero L
		return zero, false
	}
	l, exists := eu.out[v]
	return l, exists
}

// Directed reports whether this graph is directed.
func (g *LabeledGraph[V, L]) Directed() bool {
	return g.isDirected
}

// VertexCount returns the number of vertices in the graph.
func (g *LabeledGraph[V, L]) VertexCount() int {
	return len(g.nodes)
}

// EdgeCount returns the number of edges in the graph.
func (g *LabeledGraph[V, L]) EdgeCount() int {
	return g.edgeCount
}

// Degree returns the number of edges incident to u and reports whether u
// exists in the graph.
func (g *LabeledGraph[V, L]) Degree(u V) (int, bool) {
	eu, ok := g.nodes[u]
	if !ok {
		return 0, false
	}
	if g.isDirected {
		return len(eu.in) + len(eu.out), true
	}
	return len(eu.out), true
}

// InDegree returns the number of incoming edges to u and reports whether u
// exists in the graph.
func (g *LabeledGraph[V, L]) InDegree(u V) (int, bool) {
	eu, ok := g.nodes[u]
	if !ok {
		return 0, false
	}
	if g.isDirected {
		return len(eu.in), true
	}
	return len(eu.out), true
}

// OutDegree returns the number of outgoing edges from u and reports whether u
// exists in the graph.
func (g *LabeledGraph[V, L]) OutDegree(u V) (int, bool) {
	eu, ok := g.nodes[u]
	if !ok {
		return 0, false
	}
	return len(eu.out), true
}

// Clone returns a structural copy of the graph with independent vertex and
// adjacency maps. Edge labels of type L are copied shallowly.
func (g *LabeledGraph[V, L]) Clone() *LabeledGraph[V, L] {
	cloned := &LabeledGraph[V, L]{
		nodes:      make(map[V]edges[V, L], len(g.nodes)),
		edgeCount:  g.edgeCount,
		nextID:     g.nextID,
		isDirected: g.isDirected,
	}
	for v, e := range g.nodes {
		cloned.nodes[v] = edges[V, L]{
			out: maps.Clone(e.out),
			in:  maps.Clone(e.in),
			id:  e.id,
		}
	}
	return cloned
}

// Equal reports whether g and other are structurally identical with equal edge
// labels according to labelEq. It panics if labelEq is nil.
func (g *LabeledGraph[V, L]) Equal(other *LabeledGraph[V, L], labelEq func(L, L) bool) bool {
	if labelEq == nil {
		panic("labeledgraph: labelEq cannot be nil")
	}
	if g == nil || other == nil {
		return g == other
	}
	if g.isDirected != other.isDirected || len(g.nodes) != len(other.nodes) || g.edgeCount != other.edgeCount {
		return false
	}
	for u, eu := range g.nodes {
		otherEu, ok := other.nodes[u]
		if !ok || len(eu.out) != len(otherEu.out) {
			return false
		}
		for v, l1 := range eu.out {
			l2, exists := otherEu.out[v]
			if !exists {
				return false
			}
			if !g.isDirected && eu.id > g.nodes[v].id {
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
func (g *LabeledGraph[V, L]) Vertices() iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range g.nodes {
			if !yield(v) {
				return
			}
		}
	}
}

// Neighbors is an alias for Successors.
func (g *LabeledGraph[V, L]) Neighbors(v V) iter.Seq[V] {
	return g.Successors(v)
}

// Successors returns an iterator over successors of u.
func (g *LabeledGraph[V, L]) Successors(u V) iter.Seq[V] {
	return func(yield func(V) bool) {
		eu, ok := g.nodes[u]
		if !ok {
			return
		}
		for v := range eu.out {
			if !yield(v) {
				return
			}
		}
	}
}

// Predecessors returns an iterator over predecessors of v.
func (g *LabeledGraph[V, L]) Predecessors(v V) iter.Seq[V] {
	return func(yield func(V) bool) {
		ev, ok := g.nodes[v]
		if !ok {
			return
		}
		if g.isDirected {
			for u := range ev.in {
				if !yield(u) {
					return
				}
			}
			return
		}
		for u := range ev.out {
			if !yield(u) {
				return
			}
		}
	}
}

// Edges returns an iterator over all edges in the graph.
func (g *LabeledGraph[V, L]) Edges() iter.Seq2[V, V] {
	return func(yield func(V, V) bool) {
		if g.isDirected {
			for u, e := range g.nodes {
				for v := range e.out {
					if !yield(u, v) {
						return
					}
				}
			}
			return
		}
		for u, eu := range g.nodes {
			for v := range eu.out {
				if eu.id <= g.nodes[v].id {
					if !yield(u, v) {
						return
					}
				}
			}
		}
	}
}

// IncidentEdges returns an iterator over all edges incident to v.
func (g *LabeledGraph[V, L]) IncidentEdges(v V) iter.Seq2[V, V] {
	return func(yield func(V, V) bool) {
		ev, ok := g.nodes[v]
		if !ok {
			return
		}
		if g.isDirected {
			for u := range ev.in {
				if !yield(u, v) {
					return
				}
			}
			for w := range ev.out {
				if w == v {
					continue
				}
				if !yield(v, w) {
					return
				}
			}
			return
		}
		for w := range ev.out {
			if !yield(v, w) {
				return
			}
		}
	}
}

// InEdges returns an iterator over incoming edges terminating at v.
func (g *LabeledGraph[V, L]) InEdges(v V) iter.Seq2[V, V] {
	return func(yield func(V, V) bool) {
		ev, ok := g.nodes[v]
		if !ok {
			return
		}
		if g.isDirected {
			for u := range ev.in {
				if !yield(u, v) {
					return
				}
			}
			return
		}
		for u := range ev.out {
			if !yield(u, v) {
				return
			}
		}
	}
}

// OutEdges returns an iterator over outgoing edges originating at u.
func (g *LabeledGraph[V, L]) OutEdges(u V) iter.Seq2[V, V] {
	return func(yield func(V, V) bool) {
		eu, ok := g.nodes[u]
		if !ok {
			return
		}
		for v := range eu.out {
			if !yield(u, v) {
				return
			}
		}
	}
}

// LabeledEdges returns an iterator over all labeled edges in the graph.
func (g *LabeledGraph[V, L]) LabeledEdges() iter.Seq[Edge[V, L]] {
	return func(yield func(Edge[V, L]) bool) {
		if g.isDirected {
			for u, e := range g.nodes {
				for v, label := range e.out {
					if !yield(Edge[V, L]{From: u, To: v, Label: label}) {
						return
					}
				}
			}
			return
		}
		for u, eu := range g.nodes {
			for v, label := range eu.out {
				if eu.id <= g.nodes[v].id {
					if !yield(Edge[V, L]{From: u, To: v, Label: label}) {
						return
					}
				}
			}
		}
	}
}

// LabeledIncidentEdges returns an iterator over all labeled edges incident to
// v.
func (g *LabeledGraph[V, L]) LabeledIncidentEdges(v V) iter.Seq[Edge[V, L]] {
	return func(yield func(Edge[V, L]) bool) {
		ev, ok := g.nodes[v]
		if !ok {
			return
		}
		if g.isDirected {
			for u := range ev.in {
				if !yield(Edge[V, L]{From: u, To: v, Label: g.nodes[u].out[v]}) {
					return
				}
			}
			for w, label := range ev.out {
				if w == v {
					continue
				}
				if !yield(Edge[V, L]{From: v, To: w, Label: label}) {
					return
				}
			}
			return
		}
		for w, label := range ev.out {
			if !yield(Edge[V, L]{From: v, To: w, Label: label}) {
				return
			}
		}
	}
}

// LabeledInEdges returns an iterator over incoming (source, label) pairs for
// edges terminating at v.
func (g *LabeledGraph[V, L]) LabeledInEdges(v V) iter.Seq2[V, L] {
	return func(yield func(V, L) bool) {
		ev, ok := g.nodes[v]
		if !ok {
			return
		}
		if g.isDirected {
			for u := range ev.in {
				if !yield(u, g.nodes[u].out[v]) {
					return
				}
			}
			return
		}
		for u, label := range ev.out {
			if !yield(u, label) {
				return
			}
		}
	}
}

// LabeledOutEdges returns an iterator over outgoing (destination, label) pairs
// for edges originating at u.
func (g *LabeledGraph[V, L]) LabeledOutEdges(u V) iter.Seq2[V, L] {
	return func(yield func(V, L) bool) {
		eu, ok := g.nodes[u]
		if !ok {
			return
		}
		for v, label := range eu.out {
			if !yield(v, label) {
				return
			}
		}
	}
}

// String returns a string representation of the graph.
func (g *LabeledGraph[V, L]) String() string {
	if len(g.nodes) == 0 {
		if g.isDirected {
			return "digraph[]"
		}
		return "graph[]"
	}
	var sb strings.Builder
	if g.isDirected {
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

	sb.WriteString("graph[")
	first := true
	for u, eu := range g.nodes {
		for v, l := range eu.out {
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
		if len(e.out) == 0 {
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

func (g *LabeledGraph[V, L]) newEdges() edges[V, L] {
	id := g.nextID
	g.nextID++
	return edges[V, L]{id: id}
}
