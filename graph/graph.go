// Package graph provides generic unlabeled directed and undirected graphs.
//
// [Graph] implements [fmt.Stringer] and embeds [labeledgraph.LabeledGraph]
// storage by value with zero-sized edge labels. Choose graph when edges
// represent connectivity without weights or metadata. When edges carry weights
// or labels, use package labeledgraph.
//
// # Complexity
//
//   - AddVertex, HasVertex, AddEdge, HasEdge, DeleteEdge, Degree, InDegree,
//     OutDegree: average O(1)
//   - VertexCount, EdgeCount, Directed, Clear: O(1)
//   - DeleteVertex, Neighbors, Successors, Predecessors, IncidentEdges,
//     InEdges, OutEdges: O(deg(v))
//   - Vertices, Edges, Clone, Equal: O(V + E)
//
// # Construction and behavior
//
// Construct an undirected graph with [New], or a directed graph with
// [NewDirected] (or [WithDirected]). Preallocate vertex storage with
// [WithCapacity]. The zero value of [Graph] is an empty undirected graph ready
// to use. [New] and [NewDirected] panic if capacity is negative or an option
// is nil.
//
// # Concurrency
//
// [Graph] is not safe for concurrent use without external synchronization.
package graph

import (
	"fmt"
	"iter"
	"strings"

	"github.com/lock14/collections/labeledgraph"
)

var _ fmt.Stringer = (*Graph[int])(nil)

// config holds configuration values for constructing a Graph.
type config struct {
	directed bool
	capacity int
}

// Option configures a Graph.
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

// Graph is an unlabeled graph with vertices of type V. The zero value is an
// empty undirected graph ready to use.
type Graph[V comparable] struct {
	inner labeledgraph.LabeledGraph[V, struct{}]
}

// New returns a new Graph configured with opts. It panics if capacity is
// negative or an option is nil.
func New[V comparable](opts ...Option) *Graph[V] {
	cfg := &config{}
	for _, opt := range opts {
		if opt == nil {
			panic("graph: option cannot be nil")
		}
		opt(cfg)
	}
	if cfg.capacity < 0 {
		panic("graph: capacity cannot be negative")
	}
	innerOpts := []labeledgraph.Option{labeledgraph.WithCapacity(cfg.capacity)}
	if cfg.directed {
		innerOpts = append(innerOpts, labeledgraph.WithDirected())
	}
	return &Graph[V]{
		inner: *labeledgraph.New[V, struct{}](innerOpts...),
	}
}

// NewDirected returns a new directed Graph configured with opts. It panics if
// capacity is negative or an option is nil.
func NewDirected[V comparable](opts ...Option) *Graph[V] {
	allOpts := make([]Option, 0, len(opts)+1)
	allOpts = append(allOpts, WithDirected())
	allOpts = append(allOpts, opts...)
	return New[V](allOpts...)
}

// AddVertex adds v to the graph if not already present.
func (g *Graph[V]) AddVertex(v V) {
	g.inner.AddVertex(v)
}

// DeleteVertex removes v and all incident edges from the graph.
func (g *Graph[V]) DeleteVertex(v V) {
	g.inner.DeleteVertex(v)
}

// AddEdge adds edge (u, v), inserting missing vertices if needed.
func (g *Graph[V]) AddEdge(u, v V) {
	g.inner.AddEdge(u, v, struct{}{})
}

// DeleteEdge removes edge (u, v) if present.
func (g *Graph[V]) DeleteEdge(u, v V) {
	g.inner.DeleteEdge(u, v)
}

// Clear removes all vertices and edges from the graph.
func (g *Graph[V]) Clear() {
	g.inner.Clear()
}

// HasVertex reports whether v is in the graph.
func (g *Graph[V]) HasVertex(v V) bool {
	return g.inner.HasVertex(v)
}

// HasEdge reports whether edge (u, v) is in the graph.
func (g *Graph[V]) HasEdge(u, v V) bool {
	return g.inner.HasEdge(u, v)
}

// Directed reports whether this graph is directed.
func (g *Graph[V]) Directed() bool {
	return g.inner.Directed()
}

// VertexCount returns the number of vertices in the graph.
func (g *Graph[V]) VertexCount() int {
	return g.inner.VertexCount()
}

// EdgeCount returns the number of edges in the graph.
func (g *Graph[V]) EdgeCount() int {
	return g.inner.EdgeCount()
}

// Degree returns the number of edges incident to u and reports whether u
// exists in the graph.
func (g *Graph[V]) Degree(u V) (int, bool) {
	return g.inner.Degree(u)
}

// InDegree returns the number of incoming edges to u and reports whether u
// exists in the graph.
func (g *Graph[V]) InDegree(u V) (int, bool) {
	return g.inner.InDegree(u)
}

// OutDegree returns the number of outgoing edges from u and reports whether u
// exists in the graph.
func (g *Graph[V]) OutDegree(u V) (int, bool) {
	return g.inner.OutDegree(u)
}

// Clone returns a deep copy of the graph.
func (g *Graph[V]) Clone() *Graph[V] {
	return &Graph[V]{
		inner: *g.inner.Clone(),
	}
}

// Equal reports whether g and other are structurally identical.
func (g *Graph[V]) Equal(other *Graph[V]) bool {
	if g == nil || other == nil {
		return g == other
	}
	return g.inner.Equal(&other.inner, func(struct{}, struct{}) bool { return true })
}

// Vertices returns an iterator over all vertices in the graph.
func (g *Graph[V]) Vertices() iter.Seq[V] {
	return g.inner.Vertices()
}

// Neighbors is an alias for Successors.
func (g *Graph[V]) Neighbors(v V) iter.Seq[V] {
	return g.inner.Neighbors(v)
}

// Successors returns an iterator over successors of u.
func (g *Graph[V]) Successors(u V) iter.Seq[V] {
	return g.inner.Successors(u)
}

// Predecessors returns an iterator over predecessors of v.
func (g *Graph[V]) Predecessors(v V) iter.Seq[V] {
	return g.inner.Predecessors(v)
}

// Edges returns an iterator over all edges in the graph.
func (g *Graph[V]) Edges() iter.Seq2[V, V] {
	return g.inner.Edges()
}

// IncidentEdges returns an iterator over all edges incident to v.
func (g *Graph[V]) IncidentEdges(v V) iter.Seq2[V, V] {
	return g.inner.IncidentEdges(v)
}

// InEdges returns an iterator over incoming edges terminating at v.
func (g *Graph[V]) InEdges(v V) iter.Seq2[V, V] {
	return g.inner.InEdges(v)
}

// OutEdges returns an iterator over outgoing edges originating at u.
func (g *Graph[V]) OutEdges(u V) iter.Seq2[V, V] {
	return g.inner.OutEdges(u)
}

// String returns a string representation of the graph.
func (g *Graph[V]) String() string {
	prefix, sep := "graph[", " - "
	if g.Directed() {
		prefix, sep = "digraph[", " -> "
	}
	if g.VertexCount() == 0 {
		return prefix + "]"
	}
	var sb strings.Builder
	sb.WriteString(prefix)
	first := true
	for u, v := range g.Edges() {
		if !first {
			sb.WriteString(", ")
		}
		first = false
		fmt.Fprintf(&sb, "%v%s%v", u, sep, v)
	}
	for v := range g.Vertices() {
		if deg, _ := g.Degree(v); deg == 0 {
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
