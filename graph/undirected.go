package graph

import (
	"fmt"
	"iter"
	"strings"

	"github.com/lock14/collections/labeledgraph"
)

var _ fmt.Stringer = (*Undirected[int])(nil)

// Undirected is an unlabeled undirected graph with vertices of type V. The zero
// value is an empty undirected graph ready to use.
type Undirected[V comparable] struct {
	inner labeledgraph.Undirected[V, struct{}]
}

// NewUndirected returns a new Undirected graph configured with opts. It panics
// if capacity is negative or an option is nil.
func NewUndirected[V comparable](opts ...Option) *Undirected[V] {
	capacity := parseOptions(opts)
	return &Undirected[V]{
		inner: *labeledgraph.NewUndirected[V, struct{}](labeledgraph.WithCapacity(capacity)),
	}
}

// AddVertex adds v to the graph if not already present.
func (g *Undirected[V]) AddVertex(v V) {
	g.inner.AddVertex(v)
}

// DeleteVertex removes v and all incident edges from the graph.
func (g *Undirected[V]) DeleteVertex(v V) {
	g.inner.DeleteVertex(v)
}

// AddEdge adds the undirected edge between u and v, inserting missing vertices
// if needed.
func (g *Undirected[V]) AddEdge(u, v V) {
	g.inner.AddEdge(u, v, struct{}{})
}

// DeleteEdge removes the undirected edge between u and v if present.
func (g *Undirected[V]) DeleteEdge(u, v V) {
	g.inner.DeleteEdge(u, v)
}

// Clear removes all vertices and edges from the graph.
func (g *Undirected[V]) Clear() {
	g.inner.Clear()
}

// HasVertex reports whether v is in the graph.
func (g *Undirected[V]) HasVertex(v V) bool {
	return g.inner.HasVertex(v)
}

// HasEdge reports whether an undirected edge connects u and v.
func (g *Undirected[V]) HasEdge(u, v V) bool {
	return g.inner.HasEdge(u, v)
}

// VertexCount returns the number of vertices in the graph.
func (g *Undirected[V]) VertexCount() int {
	return g.inner.VertexCount()
}

// EdgeCount returns the number of edges in the graph.
func (g *Undirected[V]) EdgeCount() int {
	return g.inner.EdgeCount()
}

// Degree returns the number of edges incident to v and reports whether v
// exists in the graph.
func (g *Undirected[V]) Degree(v V) (int, bool) {
	return g.inner.Degree(v)
}

// Clone returns a structural copy of the graph with independent vertex and
// edge storage.
func (g *Undirected[V]) Clone() *Undirected[V] {
	return &Undirected[V]{
		inner: *g.inner.Clone(),
	}
}

// Equal reports whether g and other are structurally identical.
func (g *Undirected[V]) Equal(other *Undirected[V]) bool {
	if g == nil || other == nil {
		return g == other
	}
	return g.inner.Equal(&other.inner, func(struct{}, struct{}) bool { return true })
}

// Vertices returns an iterator over all vertices in the graph.
func (g *Undirected[V]) Vertices() iter.Seq[V] {
	return g.inner.Vertices()
}

// Neighbors returns an iterator over all vertices adjacent to v.
func (g *Undirected[V]) Neighbors(v V) iter.Seq[V] {
	return func(yield func(V) bool) {
		for w := range g.inner.Neighbors(v) {
			if !yield(w) {
				return
			}
		}
	}
}

// Edges returns an iterator yielding each undirected edge (u, v) once.
func (g *Undirected[V]) Edges() iter.Seq2[V, V] {
	return func(yield func(V, V) bool) {
		for e := range g.inner.Edges() {
			if !yield(e.From, e.To) {
				return
			}
		}
	}
}

// String returns a string representation of the undirected graph.
func (g *Undirected[V]) String() string {
	if g.VertexCount() == 0 {
		return "graph[]"
	}
	var sb strings.Builder
	sb.WriteString("graph[")
	first := true
	for u, v := range g.Edges() {
		if !first {
			sb.WriteString(", ")
		}
		first = false
		fmt.Fprintf(&sb, "%v - %v", u, v)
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
