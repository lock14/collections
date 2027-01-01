// Package graph provides generic unlabeled undirected and directed graphs.
//
// [Undirected] and [Directed] implement [fmt.Stringer] and embed
// [labeledgraph.Undirected] and [labeledgraph.Directed] storage by value with
// zero-sized edge labels. Encoding directedness in separate types gives
// algorithms compile-time guarantees and keeps each method set focused. When
// edges carry weights or labels, use package labeledgraph.
//
// # Complexity
//
//   - AddVertex, HasVertex, AddEdge, HasEdge, DeleteEdge, Degree, InDegree,
//     OutDegree: average O(1)
//   - VertexCount, EdgeCount, Clear: O(1)
//   - DeleteVertex, Neighbors, Successors, Predecessors: O(deg(v))
//   - Vertices, Edges, Clone, Equal, TopologicalSort, FindCycle,
//     StronglyConnectedComponents, ConnectedComponents, Reachable, Ancestors,
//     ShortestPath: O(V + E)
//
// # Construction and behavior
//
// Construct an undirected graph with [NewUndirected] or a directed graph with
// [NewDirected]. Preallocate vertex storage with [WithCapacity]. The zero
// values of both [Undirected] and [Directed] are empty graphs ready to use.
// [NewUndirected] and [NewDirected] panic if capacity is negative or an option
// is nil. Adding a NaN vertex panics.
//
// # Concurrency
//
// [Undirected] and [Directed] are not safe for concurrent use without external
// synchronization.
package graph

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

func parseOptions(opts []Option) int {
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
	return cfg.capacity
}
