package graph

import "slices"

// TopologicalSort returns a topological ordering of g's vertices using Kahn's
// algorithm and reports whether g is acyclic. For an empty graph it returns
// (nil, true). If g contains a cycle it returns (nil, false).
func (g *Directed[V]) TopologicalSort() ([]V, bool) {
	return g.inner.TopologicalSort()
}

// FindCycle detects a directed cycle in g and returns it as a closed path
// [v0, v1, ..., vk, v0] with true. If g is acyclic it returns (nil, false).
func (g *Directed[V]) FindCycle() ([]V, bool) {
	return g.inner.FindCycle()
}

// StronglyConnectedComponents returns the strongly connected components of g
// in reverse topological order of the condensation DAG, or nil if g is empty.
func (g *Directed[V]) StronglyConnectedComponents() [][]V {
	return g.inner.StronglyConnectedComponents()
}

// Reachable returns all vertices reachable from start by following outgoing
// edges (including start itself), or nil if start is not in g.
func (g *Directed[V]) Reachable(start V) []V {
	return g.inner.Reachable(start)
}

// Ancestors returns all vertices that can reach target by following outgoing
// edges (including target itself), or nil if target is not in g.
func (g *Directed[V]) Ancestors(target V) []V {
	return g.inner.Ancestors(target)
}

// ShortestPath returns a shortest unweighted path from start to goal using BFS,
// or (nil, false) if either vertex is absent or goal is unreachable.
func (g *Directed[V]) ShortestPath(start, goal V) ([]V, bool) {
	if !g.HasVertex(start) || !g.HasVertex(goal) {
		return nil, false
	}
	if start == goal {
		return []V{start}, true
	}
	visited := map[V]bool{start: true}
	prev := make(map[V]V)
	queue := []V{start}
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		for w := range g.inner.Successors(u) {
			if visited[w] {
				continue
			}
			visited[w] = true
			prev[w] = u
			if w == goal {
				path := []V{goal}
				for cur := goal; cur != start; {
					cur = prev[cur]
					path = append(path, cur)
				}
				slices.Reverse(path)
				return path, true
			}
			queue = append(queue, w)
		}
	}
	return nil, false
}

// ConnectedComponents returns the connected components of g, or nil if g is
// empty.
func (g *Undirected[V]) ConnectedComponents() [][]V {
	return g.inner.ConnectedComponents()
}

// Reachable returns all vertices reachable from start (including start
// itself), or nil if start is not in g.
func (g *Undirected[V]) Reachable(start V) []V {
	return g.inner.Reachable(start)
}

// ShortestPath returns a shortest unweighted path from start to goal using BFS,
// or (nil, false) if either vertex is absent or goal is unreachable.
func (g *Undirected[V]) ShortestPath(start, goal V) ([]V, bool) {
	if !g.HasVertex(start) || !g.HasVertex(goal) {
		return nil, false
	}
	if start == goal {
		return []V{start}, true
	}
	visited := map[V]bool{start: true}
	prev := make(map[V]V)
	queue := []V{start}
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		for w := range g.inner.Neighbors(u) {
			if visited[w] {
				continue
			}
			visited[w] = true
			prev[w] = u
			if w == goal {
				path := []V{goal}
				for cur := goal; cur != start; {
					cur = prev[cur]
					path = append(path, cur)
				}
				slices.Reverse(path)
				return path, true
			}
			queue = append(queue, w)
		}
	}
	return nil, false
}
