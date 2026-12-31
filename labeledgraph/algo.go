package labeledgraph

import (
	"math"
	"slices"

	"github.com/lock14/collections/prioritymap"
)

// Weight constrains numeric edge weights supported by Dijkstra shortest-path
// queries.
type Weight interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// TopologicalSort returns a topological ordering of g's vertices using Kahn's
// algorithm and reports whether g is acyclic. For an empty graph it returns
// (nil, true). If g contains a cycle it returns (nil, false).
func (g *Directed[V, L]) TopologicalSort() ([]V, bool) {
	n := g.VertexCount()
	if n == 0 {
		return nil, true
	}
	indeg := make(map[V]int, n)
	queue := make([]V, 0, n)
	for v, node := range g.nodes {
		d := len(node.in)
		indeg[v] = d
		if d == 0 {
			queue = append(queue, v)
		}
	}
	order := make([]V, 0, n)
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		order = append(order, u)
		for w := range g.nodes[u].out {
			indeg[w]--
			if indeg[w] == 0 {
				queue = append(queue, w)
			}
		}
	}
	if len(order) != n {
		return nil, false
	}
	return order, true
}

// FindCycle detects a directed cycle in g using an iterative three-color DFS
// and returns it as a closed path [v0, v1, ..., vk, v0] with true. If g is
// acyclic it returns (nil, false).
func (g *Directed[V, L]) FindCycle() ([]V, bool) {
	if g.VertexCount() == 0 {
		return nil, false
	}
	const (
		unvisited uint8 = 0
		visiting  uint8 = 1
		done      uint8 = 2
	)
	type frame struct {
		v    V
		next []V
		idx  int
	}
	color := make(map[V]uint8, g.VertexCount())
	pathIdx := make(map[V]int)
	var path []V
	var stack []frame

	push := func(v V) {
		color[v] = visiting
		pathIdx[v] = len(path)
		path = append(path, v)
		out := g.nodes[v].out
		neighbors := make([]V, 0, len(out))
		for w := range out {
			neighbors = append(neighbors, w)
		}
		stack = append(stack, frame{v: v, next: neighbors})
	}

	for start := range g.nodes {
		if color[start] != unvisited {
			continue
		}
		push(start)
		for len(stack) > 0 {
			top := &stack[len(stack)-1]
			if top.idx >= len(top.next) {
				color[top.v] = done
				delete(pathIdx, top.v)
				path = path[:len(path)-1]
				stack = stack[:len(stack)-1]
				continue
			}
			w := top.next[top.idx]
			top.idx++
			switch color[w] {
			case visiting:
				cycleStart := pathIdx[w]
				cycle := make([]V, len(path)-cycleStart+1)
				copy(cycle, path[cycleStart:])
				cycle[len(cycle)-1] = w
				return cycle, true
			case unvisited:
				push(w)
			}
		}
	}
	return nil, false
}

// StronglyConnectedComponents computes the strongly connected components of g
// using iterative Tarjan's algorithm in reverse topological order of the
// condensation DAG. It returns nil for an empty graph.
func (g *Directed[V, L]) StronglyConnectedComponents() [][]V {
	n := g.VertexCount()
	if n == 0 {
		return nil
	}
	type frame struct {
		v      V
		next   []V
		idx    int
		parent V
		hasPar bool
	}
	index := 0
	indices := make(map[V]int, n)
	lowlink := make(map[V]int, n)
	onStack := make(map[V]bool, n)
	var tarjanStack []V
	var callStack []frame
	var sccs [][]V

	visit := func(v, parent V, hasPar bool) {
		indices[v] = index
		lowlink[v] = index
		index++
		tarjanStack = append(tarjanStack, v)
		onStack[v] = true
		out := g.nodes[v].out
		neighbors := make([]V, 0, len(out))
		for w := range out {
			neighbors = append(neighbors, w)
		}
		callStack = append(callStack, frame{v: v, next: neighbors, parent: parent, hasPar: hasPar})
	}

	for start := range g.nodes {
		if _, seen := indices[start]; seen {
			continue
		}
		var zero V
		visit(start, zero, false)
		for len(callStack) > 0 {
			top := &callStack[len(callStack)-1]
			if top.idx < len(top.next) {
				w := top.next[top.idx]
				top.idx++
				if _, seen := indices[w]; !seen {
					visit(w, top.v, true)
				} else if onStack[w] && indices[w] < lowlink[top.v] {
					lowlink[top.v] = indices[w]
				}
				continue
			}
			v := top.v
			par := top.parent
			hasPar := top.hasPar
			callStack = callStack[:len(callStack)-1]
			if hasPar && lowlink[v] < lowlink[par] {
				lowlink[par] = lowlink[v]
			}
			if lowlink[v] == indices[v] {
				var comp []V
				for {
					w := tarjanStack[len(tarjanStack)-1]
					tarjanStack = tarjanStack[:len(tarjanStack)-1]
					onStack[w] = false
					comp = append(comp, w)
					if w == v {
						break
					}
				}
				sccs = append(sccs, comp)
			}
		}
	}
	return sccs
}

// Reachable returns all vertices reachable from start by following outgoing
// edges (including start itself). It returns nil if start is not in g.
func (g *Directed[V, L]) Reachable(start V) []V {
	if _, ok := g.nodes[start]; !ok {
		return nil
	}
	return bfsWalk(start, func(u V, fn func(V)) {
		for w := range g.nodes[u].out {
			fn(w)
		}
	})
}

// Ancestors returns all vertices that can reach target by following outgoing
// edges (including target itself). It returns nil if target is not in g.
func (g *Directed[V, L]) Ancestors(target V) []V {
	if _, ok := g.nodes[target]; !ok {
		return nil
	}
	return bfsWalk(target, func(u V, fn func(V)) {
		for w := range g.nodes[u].in {
			fn(w)
		}
	})
}

// ConnectedComponents returns the connected components of g. It returns nil
// for an empty graph.
func (g *Undirected[V, L]) ConnectedComponents() [][]V {
	if g.VertexCount() == 0 {
		return nil
	}
	visited := make(map[V]bool, g.VertexCount())
	var comps [][]V
	for start := range g.nodes {
		if visited[start] {
			continue
		}
		visited[start] = true
		comp := []V{start}
		for head := 0; head < len(comp); head++ {
			u := comp[head]
			for w := range g.nodes[u].adj {
				if !visited[w] {
					visited[w] = true
					comp = append(comp, w)
				}
			}
		}
		comps = append(comps, comp)
	}
	return comps
}

// Reachable returns all vertices reachable from start (including start
// itself). It returns nil if start is not in g.
func (g *Undirected[V, L]) Reachable(start V) []V {
	if _, ok := g.nodes[start]; !ok {
		return nil
	}
	return bfsWalk(start, func(u V, fn func(V)) {
		for w := range g.nodes[u].adj {
			fn(w)
		}
	})
}

// ShortestPathDirected computes a shortest path from start to goal in g using
// Dijkstra's algorithm with non-negative edge weights extracted by weight.
// It returns (nil, 0, false) if g is nil, either endpoint is absent, or goal
// is unreachable. It panics if weight is nil or returns a negative, NaN, or
// infinite weight for any traversed edge.
func ShortestPathDirected[V comparable, L any, W Weight](g *Directed[V, L], start, goal V, weight func(L) W) ([]V, W, bool) {
	if weight == nil {
		panic("labeledgraph: weight function cannot be nil")
	}
	if g == nil || !g.HasVertex(start) || !g.HasVertex(goal) {
		var zero W
		return nil, zero, false
	}
	return dijkstra(start, goal, func(u V, relax func(V, L)) {
		for w, label := range g.nodes[u].out {
			relax(w, label)
		}
	}, weight)
}

// ShortestPathUndirected computes a shortest path from start to goal in g
// using Dijkstra's algorithm with non-negative edge weights extracted by
// weight. It returns (nil, 0, false) if g is nil, either endpoint is absent,
// or goal is unreachable. It panics if weight is nil or returns a negative,
// NaN, or infinite weight for any traversed edge.
func ShortestPathUndirected[V comparable, L any, W Weight](g *Undirected[V, L], start, goal V, weight func(L) W) ([]V, W, bool) {
	if weight == nil {
		panic("labeledgraph: weight function cannot be nil")
	}
	if g == nil || !g.HasVertex(start) || !g.HasVertex(goal) {
		var zero W
		return nil, zero, false
	}
	return dijkstra(start, goal, func(u V, relax func(V, L)) {
		for w, label := range g.nodes[u].adj {
			relax(w, label)
		}
	}, weight)
}

func bfsWalk[V comparable](start V, visit func(u V, fn func(V))) []V {
	visited := map[V]bool{start: true}
	order := []V{start}
	for head := 0; head < len(order); head++ {
		u := order[head]
		visit(u, func(w V) {
			if !visited[w] {
				visited[w] = true
				order = append(order, w)
			}
		})
	}
	return order
}

func dijkstra[V comparable, L any, W Weight](start, goal V, neighbors func(V, func(V, L)), weight func(L) W) ([]V, W, bool) {
	var zero W
	if start == goal {
		return []V{start}, zero, true
	}
	dist := map[V]W{start: zero}
	prev := make(map[V]V)
	pq := prioritymap.New[V, W]()
	pq.Set(start, zero)

	for pq.Len() > 0 {
		u, d, _ := pq.Pop()
		if u == goal {
			path := []V{goal}
			for cur := goal; cur != start; {
				cur = prev[cur]
				path = append(path, cur)
			}
			slices.Reverse(path)
			return path, d, true
		}
		neighbors(u, func(w V, label L) {
			ew := weight(label)
			if ew < 0 || math.IsNaN(float64(ew)) || math.IsInf(float64(ew), 0) {
				panic("labeledgraph: negative, NaN, or infinite edge weight")
			}
			nd := d + ew
			if nd < d || math.IsInf(float64(nd), 0) {
				panic("labeledgraph: path weight overflow")
			}
			if old, seen := dist[w]; !seen || nd < old {
				dist[w] = nd
				prev[w] = u
				pq.Set(w, nd)
			}
		})
	}
	return nil, zero, false
}
