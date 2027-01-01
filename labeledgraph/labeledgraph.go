// Package labeledgraph provides generic undirected and directed graphs with
// typed edge labels.
//
// [Undirected] and [Directed] store vertices of comparable type V, edges
// annotated with arbitrary label type L, and implement [fmt.Stringer].
// Encoding directedness in separate types gives algorithms compile-time
// guarantees and keeps each method set focused on operations that make sense
// for that graph kind. For unlabeled connectivity graphs, use package graph.
//
// # Complexity
//
//   - AddVertex, HasVertex, AddEdge, HasEdge, DeleteEdge, Label, SetLabel,
//     Degree, InDegree, OutDegree: average O(1)
//   - VertexCount, EdgeCount, Clear: O(1)
//   - DeleteVertex, Neighbors, Successors, Predecessors: O(deg(v))
//   - Vertices, Edges, Clone, Equal, TopologicalSort, FindCycle,
//     StronglyConnectedComponents, ConnectedComponents, Reachable,
//     Ancestors: O(V + E)
//   - ShortestPathDirected, ShortestPathUndirected: O((V + E) log V)
//
// # Construction and behavior
//
// Construct an undirected graph with [NewUndirected] or a directed graph with
// [NewDirected]. Preallocate vertex storage with [WithCapacity]. The zero
// values of both [Undirected] and [Directed] are empty graphs ready to use
// and initialize lazily on first mutation.
//
// AddEdge inserts missing endpoints and overwrites any existing label, whereas
// SetLabel updates only an existing edge and reports whether it existed.
// [Undirected.Neighbors], [Directed.Successors], and [Directed.Predecessors]
// yield (neighbor, label) pairs via [iter.Seq2], so callers can range over
// either one variable (neighbor) or two (neighbor and label). Edges yields
// [Edge] values.
//
// [NewUndirected] and [NewDirected] panic if capacity is negative or an option
// is nil. Adding a NaN vertex panics.
//
// # Concurrency
//
// [Undirected] and [Directed] are not safe for concurrent use without external
// synchronization.
package labeledgraph

func isNaN[T comparable](v T) bool {
	w := v
	return v != w
}

// config holds configuration values for constructing a graph.
type config struct {
	capacity int
}

// Option configures an Undirected or Directed graph.
type Option func(c *config)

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

func parseOptions(opts []Option) int {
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
	return cfg.capacity
}
