package labeledgraph

import (
	"math"
	"slices"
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
	n := len(g.vertexID)
	if n == 0 {
		return nil, true
	}
	indeg := make([]int32, len(g.verts))
	queue := make([]int32, 0, n)
	for i := range g.verts {
		vt := &g.verts[i]
		if !vt.alive {
			continue
		}
		indeg[i] = vt.inDeg
		if vt.inDeg == 0 {
			queue = append(queue, int32(i))
		}
	}
	order := make([]V, 0, n)
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		order = append(order, g.verts[u].key)
		for eIdx := g.verts[u].outHead; eIdx != 0; {
			e := &g.edges[eIdx-1]
			w := e.to
			indeg[w]--
			if indeg[w] == 0 {
				queue = append(queue, w)
			}
			eIdx = e.outNext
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
	if len(g.vertexID) == 0 {
		return nil, false
	}
	const (
		unvisited uint8 = 0
		visiting  uint8 = 1
		done      uint8 = 2
	)
	type cycleFrame struct {
		v    int32
		edge int32
	}
	numSlots := len(g.verts)
	color := make([]uint8, numSlots)
	pathPos := make([]int32, numSlots)
	path := make([]int32, 0, 16)
	stack := make([]cycleFrame, 0, 16)

	for start := range g.verts {
		if !g.verts[start].alive || color[start] != unvisited {
			continue
		}
		color[start] = visiting
		pathPos[start] = int32(len(path))
		path = append(path, int32(start))
		stack = append(stack, cycleFrame{v: int32(start), edge: g.verts[start].outHead})

		for len(stack) > 0 {
			top := &stack[len(stack)-1]
			if top.edge == 0 {
				color[top.v] = done
				path = path[:len(path)-1]
				stack = stack[:len(stack)-1]
				continue
			}
			e := &g.edges[top.edge-1]
			w := e.to
			top.edge = e.outNext
			switch color[w] {
			case visiting:
				cs := pathPos[w]
				cycle := make([]V, len(path)-int(cs)+1)
				for i := int(cs); i < len(path); i++ {
					cycle[i-int(cs)] = g.verts[path[i]].key
				}
				cycle[len(cycle)-1] = g.verts[w].key
				return cycle, true
			case unvisited:
				color[w] = visiting
				pathPos[w] = int32(len(path))
				path = append(path, w)
				stack = append(stack, cycleFrame{v: w, edge: g.verts[w].outHead})
			}
		}
	}
	return nil, false
}

// StronglyConnectedComponents computes the strongly connected components of g
// using iterative Tarjan's algorithm in reverse topological order of the
// condensation DAG. It returns nil for an empty graph.
func (g *Directed[V, L]) StronglyConnectedComponents() [][]V {
	n := len(g.vertexID)
	if n == 0 {
		return nil
	}
	type sccFrame struct {
		v      int32
		edge   int32
		parent int32 // -1 for root
	}
	numSlots := len(g.verts)
	indices := make([]int32, numSlots) // 1-based discovery index; 0 == unvisited
	lowlink := make([]int32, numSlots)
	onStack := make([]bool, numSlots)
	tarjanStack := make([]int32, 0, n)
	callStack := make([]sccFrame, 0, 16)
	var nextIdx int32 = 1
	var sccs [][]V

	for start := range g.verts {
		if !g.verts[start].alive || indices[start] != 0 {
			continue
		}
		indices[start] = nextIdx
		lowlink[start] = nextIdx
		nextIdx++
		tarjanStack = append(tarjanStack, int32(start))
		onStack[start] = true
		callStack = append(callStack, sccFrame{v: int32(start), edge: g.verts[start].outHead, parent: -1})

		for len(callStack) > 0 {
			top := &callStack[len(callStack)-1]
			if top.edge != 0 {
				e := &g.edges[top.edge-1]
				w := e.to
				top.edge = e.outNext
				if indices[w] == 0 {
					indices[w] = nextIdx
					lowlink[w] = nextIdx
					nextIdx++
					tarjanStack = append(tarjanStack, w)
					onStack[w] = true
					callStack = append(callStack, sccFrame{v: w, edge: g.verts[w].outHead, parent: top.v})
				} else if onStack[w] && indices[w] < lowlink[top.v] {
					lowlink[top.v] = indices[w]
				}
				continue
			}
			v := top.v
			par := top.parent
			callStack = callStack[:len(callStack)-1]
			if par >= 0 && lowlink[v] < lowlink[par] {
				lowlink[par] = lowlink[v]
			}
			if lowlink[v] == indices[v] {
				var comp []V
				for {
					w := tarjanStack[len(tarjanStack)-1]
					tarjanStack = tarjanStack[:len(tarjanStack)-1]
					onStack[w] = false
					comp = append(comp, g.verts[w].key)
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
	sid, ok := g.vertexID[start]
	if !ok {
		return nil
	}
	visited := make([]bool, len(g.verts))
	visited[sid] = true
	queue := []int32{sid}
	order := make([]V, 0, 16)
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		order = append(order, g.verts[u].key)
		for eIdx := g.verts[u].outHead; eIdx != 0; {
			e := &g.edges[eIdx-1]
			w := e.to
			if !visited[w] {
				visited[w] = true
				queue = append(queue, w)
			}
			eIdx = e.outNext
		}
	}
	return order
}

// Ancestors returns all vertices that can reach target by following outgoing
// edges (including target itself). It returns nil if target is not in g.
func (g *Directed[V, L]) Ancestors(target V) []V {
	tid, ok := g.vertexID[target]
	if !ok {
		return nil
	}
	visited := make([]bool, len(g.verts))
	visited[tid] = true
	queue := []int32{tid}
	order := make([]V, 0, 16)
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		order = append(order, g.verts[u].key)
		for eIdx := g.verts[u].inHead; eIdx != 0; {
			e := &g.edges[eIdx-1]
			w := e.from
			if !visited[w] {
				visited[w] = true
				queue = append(queue, w)
			}
			eIdx = e.inNext
		}
	}
	return order
}

// ConnectedComponents returns the connected components of g. It returns nil
// for an empty graph.
func (g *Undirected[V, L]) ConnectedComponents() [][]V {
	if len(g.vertexID) == 0 {
		return nil
	}
	visited := make([]bool, len(g.verts))
	queue := make([]int32, 0, 16)
	var comps [][]V
	for start := range g.verts {
		if !g.verts[start].alive || visited[start] {
			continue
		}
		visited[start] = true
		queue = append(queue[:0], int32(start))
		comp := []V{g.verts[start].key}
		for head := 0; head < len(queue); head++ {
			u := queue[head]
			for eIdx := g.verts[u].head; eIdx != 0; {
				e := &g.edges[eIdx-1]
				var w, next int32
				if e.u == u {
					w, next = e.v, e.uNext
				} else {
					w, next = e.u, e.vNext
				}
				if !visited[w] {
					visited[w] = true
					queue = append(queue, w)
					comp = append(comp, g.verts[w].key)
				}
				eIdx = next
			}
		}
		comps = append(comps, comp)
	}
	return comps
}

// Reachable returns all vertices reachable from start (including start
// itself). It returns nil if start is not in g.
func (g *Undirected[V, L]) Reachable(start V) []V {
	sid, ok := g.vertexID[start]
	if !ok {
		return nil
	}
	visited := make([]bool, len(g.verts))
	visited[sid] = true
	queue := []int32{sid}
	order := make([]V, 0, 16)
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		order = append(order, g.verts[u].key)
		for eIdx := g.verts[u].head; eIdx != 0; {
			e := &g.edges[eIdx-1]
			var w, next int32
			if e.u == u {
				w, next = e.v, e.uNext
			} else {
				w, next = e.u, e.vNext
			}
			if !visited[w] {
				visited[w] = true
				queue = append(queue, w)
			}
			eIdx = next
		}
	}
	return order
}

type idMinHeap[W Weight] struct {
	ids  []int32
	dist []W
	pos  []int32 // 1-based heap position; 0 == not in heap
}

func newIDMinHeap[W Weight](numVerts int) idMinHeap[W] {
	return idMinHeap[W]{
		pos: make([]int32, numVerts),
	}
}

func (h *idMinHeap[W]) swap(i, j int) {
	h.ids[i], h.ids[j] = h.ids[j], h.ids[i]
	h.dist[i], h.dist[j] = h.dist[j], h.dist[i]
	h.pos[h.ids[i]] = int32(i + 1)
	h.pos[h.ids[j]] = int32(j + 1)
}

func (h *idMinHeap[W]) siftUp(i int) {
	for i > 0 {
		parent := (i - 1) >> 1
		if h.dist[i] >= h.dist[parent] {
			break
		}
		h.swap(i, parent)
		i = parent
	}
}

func (h *idMinHeap[W]) siftDown(i int) {
	n := len(h.ids)
	for {
		smallest := i
		left := 2*i + 1
		right := left + 1
		if left < n && h.dist[left] < h.dist[smallest] {
			smallest = left
		}
		if right < n && h.dist[right] < h.dist[smallest] {
			smallest = right
		}
		if smallest == i {
			break
		}
		h.swap(i, smallest)
		i = smallest
	}
}

func (h *idMinHeap[W]) set(id int32, d W) {
	if p := h.pos[id]; p != 0 {
		idx := int(p - 1)
		h.dist[idx] = d
		h.siftUp(idx)
		return
	}
	idx := len(h.ids)
	h.ids = append(h.ids, id)
	h.dist = append(h.dist, d)
	h.pos[id] = int32(idx + 1)
	h.siftUp(idx)
}

func (h *idMinHeap[W]) pop() (int32, W) {
	id := h.ids[0]
	d := h.dist[0]
	h.pos[id] = 0
	last := len(h.ids) - 1
	if last == 0 {
		h.ids = h.ids[:0]
		h.dist = h.dist[:0]
		return id, d
	}
	h.ids[0] = h.ids[last]
	h.dist[0] = h.dist[last]
	h.pos[h.ids[0]] = 1
	h.ids = h.ids[:last]
	h.dist = h.dist[:last]
	h.siftDown(0)
	return id, d
}

// ShortestPathDirected computes a shortest path from start to goal in g using
// Dijkstra's algorithm with non-negative edge weights extracted by weight.
// It returns (nil, 0, false) if g is nil, either endpoint is absent, or goal
// is unreachable. It panics if weight is nil, returns a negative, NaN, or
// infinite weight for any traversed edge, or if a candidate path weight
// overflows W.
func ShortestPathDirected[V comparable, L any, W Weight](g *Directed[V, L], start, goal V, weight func(L) W) ([]V, W, bool) {
	if weight == nil {
		panic("labeledgraph: weight function cannot be nil")
	}
	var zero W
	if g == nil {
		return nil, zero, false
	}
	sid, ok := g.vertexID[start]
	if !ok {
		return nil, zero, false
	}
	gid, ok := g.vertexID[goal]
	if !ok {
		return nil, zero, false
	}
	if sid == gid {
		return []V{start}, zero, true
	}

	numSlots := len(g.verts)
	dist := make([]W, numSlots)
	seen := make([]bool, numSlots)
	prev := make([]int32, numSlots)
	seen[sid] = true
	pq := newIDMinHeap[W](numSlots)
	pq.set(sid, zero)

	for len(pq.ids) > 0 {
		u, d := pq.pop()
		if u == gid {
			path := []V{goal}
			for cur := gid; cur != sid; {
				cur = prev[cur]
				path = append(path, g.verts[cur].key)
			}
			slices.Reverse(path)
			return path, d, true
		}
		for eIdx := g.verts[u].outHead; eIdx != 0; {
			e := &g.edges[eIdx-1]
			ew := weight(e.label)
			if ew < 0 || math.IsNaN(float64(ew)) || math.IsInf(float64(ew), 0) {
				panic("labeledgraph: negative, NaN, or infinite edge weight")
			}
			nd := d + ew
			if nd < d || math.IsInf(float64(nd), 0) {
				panic("labeledgraph: path weight overflow")
			}
			w := e.to
			if !seen[w] || nd < dist[w] {
				seen[w] = true
				dist[w] = nd
				prev[w] = u
				pq.set(w, nd)
			}
			eIdx = e.outNext
		}
	}
	return nil, zero, false
}

// ShortestPathUndirected computes a shortest path from start to goal in g
// using Dijkstra's algorithm with non-negative edge weights extracted by
// weight. It returns (nil, 0, false) if g is nil, either endpoint is absent,
// or goal is unreachable. It panics if weight is nil, returns a negative, NaN,
// or infinite weight for any traversed edge, or if a candidate path weight
// overflows W.
func ShortestPathUndirected[V comparable, L any, W Weight](g *Undirected[V, L], start, goal V, weight func(L) W) ([]V, W, bool) {
	if weight == nil {
		panic("labeledgraph: weight function cannot be nil")
	}
	var zero W
	if g == nil {
		return nil, zero, false
	}
	sid, ok := g.vertexID[start]
	if !ok {
		return nil, zero, false
	}
	gid, ok := g.vertexID[goal]
	if !ok {
		return nil, zero, false
	}
	if sid == gid {
		return []V{start}, zero, true
	}

	numSlots := len(g.verts)
	dist := make([]W, numSlots)
	seen := make([]bool, numSlots)
	prev := make([]int32, numSlots)
	seen[sid] = true
	pq := newIDMinHeap[W](numSlots)
	pq.set(sid, zero)

	for len(pq.ids) > 0 {
		u, d := pq.pop()
		if u == gid {
			path := []V{goal}
			for cur := gid; cur != sid; {
				cur = prev[cur]
				path = append(path, g.verts[cur].key)
			}
			slices.Reverse(path)
			return path, d, true
		}
		for eIdx := g.verts[u].head; eIdx != 0; {
			e := &g.edges[eIdx-1]
			var w, next int32
			if e.u == u {
				w, next = e.v, e.uNext
			} else {
				w, next = e.u, e.vNext
			}
			ew := weight(e.label)
			if ew < 0 || math.IsNaN(float64(ew)) || math.IsInf(float64(ew), 0) {
				panic("labeledgraph: negative, NaN, or infinite edge weight")
			}
			nd := d + ew
			if nd < d || math.IsInf(float64(nd), 0) {
				panic("labeledgraph: path weight overflow")
			}
			if !seen[w] || nd < dist[w] {
				seen[w] = true
				dist[w] = nd
				prev[w] = u
				pq.set(w, nd)
			}
			eIdx = next
		}
	}
	return nil, zero, false
}
