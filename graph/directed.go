package graph

import (
	"fmt"
	"iter"
	"strings"

	"github.com/lock14/collections/labeledgraph"
)

var _ fmt.Stringer = (*Directed[int])(nil)

// Directed is an unlabeled directed graph with vertices of type V. The zero
// value is an empty directed graph ready to use.
type Directed[V comparable] struct {
	inner labeledgraph.Directed[V, struct{}]
}

// NewDirected returns a new Directed graph configured with opts. It panics if
// capacity is negative or an option is nil.
func NewDirected[V comparable](opts ...Option) *Directed[V] {
	capacity := parseOptions(opts)
	return &Directed[V]{
		inner: *labeledgraph.NewDirected[V, struct{}](labeledgraph.WithCapacity(capacity)),
	}
}

// AddVertex adds v to the graph if not already present.
func (g *Directed[V]) AddVertex(v V) {
	g.inner.AddVertex(v)
}

// DeleteVertex removes v and all incident edges from the graph.
func (g *Directed[V]) DeleteVertex(v V) {
	g.inner.DeleteVertex(v)
}

// AddEdge adds the directed edge from -> to, inserting missing vertices if
// needed.
func (g *Directed[V]) AddEdge(from, to V) {
	g.inner.AddEdge(from, to, struct{}{})
}

// DeleteEdge removes the directed edge from -> to if present.
func (g *Directed[V]) DeleteEdge(from, to V) {
	g.inner.DeleteEdge(from, to)
}

// Clear removes all vertices and edges from the graph.
func (g *Directed[V]) Clear() {
	g.inner.Clear()
}

// HasVertex reports whether v is in the graph.
func (g *Directed[V]) HasVertex(v V) bool {
	return g.inner.HasVertex(v)
}

// HasEdge reports whether directed edge from -> to is in the graph.
func (g *Directed[V]) HasEdge(from, to V) bool {
	return g.inner.HasEdge(from, to)
}

// VertexCount returns the number of vertices in the graph.
func (g *Directed[V]) VertexCount() int {
	return g.inner.VertexCount()
}

// EdgeCount returns the number of edges in the graph.
func (g *Directed[V]) EdgeCount() int {
	return g.inner.EdgeCount()
}

// InDegree returns the number of incoming edges to v and reports whether v
// exists in the graph.
func (g *Directed[V]) InDegree(v V) (int, bool) {
	return g.inner.InDegree(v)
}

// OutDegree returns the number of outgoing edges from v and reports whether v
// exists in the graph.
func (g *Directed[V]) OutDegree(v V) (int, bool) {
	return g.inner.OutDegree(v)
}

// Degree returns the total degree (in-degree plus out-degree) of v and reports
// whether v exists in the graph.
func (g *Directed[V]) Degree(v V) (int, bool) {
	return g.inner.Degree(v)
}

// Clone returns a structural copy of the graph with independent vertex and
// edge storage.
func (g *Directed[V]) Clone() *Directed[V] {
	return &Directed[V]{
		inner: *g.inner.Clone(),
	}
}

// Equal reports whether g and other are structurally identical.
func (g *Directed[V]) Equal(other *Directed[V]) bool {
	if g == nil || other == nil {
		return g == other
	}
	return g.inner.Equal(&other.inner, func(struct{}, struct{}) bool { return true })
}

// Vertices returns an iterator over all vertices in the graph.
func (g *Directed[V]) Vertices() iter.Seq[V] {
	return g.inner.Vertices()
}

// Successors returns an iterator over outgoing neighbors of v.
func (g *Directed[V]) Successors(v V) iter.Seq[V] {
	return func(yield func(V) bool) {
		for w := range g.inner.Successors(v) {
			if !yield(w) {
				return
			}
		}
	}
}

// Predecessors returns an iterator over incoming neighbors of v.
func (g *Directed[V]) Predecessors(v V) iter.Seq[V] {
	return func(yield func(V) bool) {
		for u := range g.inner.Predecessors(v) {
			if !yield(u) {
				return
			}
		}
	}
}

// Edges returns an iterator over all directed edges (from, to) in the graph.
func (g *Directed[V]) Edges() iter.Seq2[V, V] {
	return func(yield func(V, V) bool) {
		for e := range g.inner.Edges() {
			if !yield(e.From, e.To) {
				return
			}
		}
	}
}

// String returns a string representation of the directed graph.
func (g *Directed[V]) String() string {
	if g.VertexCount() == 0 {
		return "digraph[]"
	}
	var sb strings.Builder
	sb.WriteString("digraph[")
	first := true
	for from, to := range g.Edges() {
		if !first {
			sb.WriteString(", ")
		}
		first = false
		fmt.Fprintf(&sb, "%v -> %v", from, to)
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
