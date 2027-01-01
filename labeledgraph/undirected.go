package labeledgraph

import (
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"
)

var _ fmt.Stringer = (*Undirected[int, string])(nil)

type undirectedVertex[V comparable] struct {
	key   V
	head  int32 // 1-based incident edge slot; 0 == none
	deg   int32
	alive bool
}

type undirectedEdge[L any] struct {
	u     int32 // canonical: u <= v
	v     int32
	uPrev int32 // 1-based edge slot in u's incidence list
	uNext int32
	vPrev int32 // 1-based edge slot in v's incidence list (unused when u == v)
	vNext int32
	label L // stored once per undirected edge
	alive bool
}

// Undirected is an undirected graph with vertices of type V and edges labeled
// with type L. The zero value is an empty undirected graph ready to use.
type Undirected[V comparable, L any] struct {
	vertexID  map[V]int32
	verts     []undirectedVertex[V]
	freeVerts []int32
	edgeIndex map[uint64]int32 // canonicalEdgeKey(u, v) -> 1-based edge slot
	edges     []undirectedEdge[L]
	freeEdges []int32
	edgeCount int
}

func undirectedEdgeKey(u, v int32) (int32, int32, uint64) {
	if u > v {
		u, v = v, u
	}
	return u, v, edgeKey(u, v)
}

// NewUndirected returns a new Undirected graph configured with opts. It panics
// if capacity is negative or an option is nil.
func NewUndirected[V comparable, L any](opts ...Option) *Undirected[V, L] {
	capacity := parseOptions(opts)
	g := &Undirected[V, L]{}
	if capacity > 0 {
		g.vertexID = make(map[V]int32, capacity)
		g.verts = make([]undirectedVertex[V], 0, capacity)
	}
	return g
}

func (g *Undirected[V, L]) ensureVertex(v V) int32 {
	if isNaN(v) {
		panic("labeledgraph: vertex cannot be NaN")
	}
	if g.vertexID == nil {
		g.vertexID = make(map[V]int32)
	}
	if id, ok := g.vertexID[v]; ok {
		return id
	}
	var id int32
	if n := len(g.freeVerts); n > 0 {
		id = g.freeVerts[n-1]
		g.freeVerts = g.freeVerts[:n-1]
		g.verts[id] = undirectedVertex[V]{key: v, alive: true}
	} else {
		id = int32(len(g.verts))
		g.verts = append(g.verts, undirectedVertex[V]{key: v, alive: true})
	}
	g.vertexID[v] = id
	return id
}

func (g *Undirected[V, L]) linkIncident(vid, eIdx int32, isU bool) {
	h := g.verts[vid].head
	if isU {
		g.edges[eIdx-1].uNext = h
	} else {
		g.edges[eIdx-1].vNext = h
	}
	if h != 0 {
		if g.edges[h-1].u == vid {
			g.edges[h-1].uPrev = eIdx
		} else {
			g.edges[h-1].vPrev = eIdx
		}
	}
	g.verts[vid].head = eIdx
	g.verts[vid].deg++
}

func (g *Undirected[V, L]) unlinkIncident(vid, eIdx int32, isU bool) {
	e := &g.edges[eIdx-1]
	var prev, next int32
	if isU {
		prev, next = e.uPrev, e.uNext
	} else {
		prev, next = e.vPrev, e.vNext
	}
	if prev != 0 {
		if g.edges[prev-1].u == vid {
			g.edges[prev-1].uNext = next
		} else {
			g.edges[prev-1].vNext = next
		}
	} else {
		g.verts[vid].head = next
	}
	if next != 0 {
		if g.edges[next-1].u == vid {
			g.edges[next-1].uPrev = prev
		} else {
			g.edges[next-1].vPrev = prev
		}
	}
	g.verts[vid].deg--
}

func (g *Undirected[V, L]) unlinkUndirectedEdge(eIdx int32) {
	cu, cv := g.edges[eIdx-1].u, g.edges[eIdx-1].v
	g.unlinkIncident(cu, eIdx, true)
	if cu != cv {
		g.unlinkIncident(cv, eIdx, false)
	}
	delete(g.edgeIndex, edgeKey(cu, cv))
	var zero undirectedEdge[L]
	g.edges[eIdx-1] = zero
	g.freeEdges = append(g.freeEdges, eIdx)
	g.edgeCount--
}

// AddVertex adds v to the graph if not already present.
func (g *Undirected[V, L]) AddVertex(v V) {
	_ = g.ensureVertex(v)
}

// DeleteVertex removes v and all incident edges from the graph.
func (g *Undirected[V, L]) DeleteVertex(v V) {
	vid, ok := g.vertexID[v]
	if !ok {
		return
	}
	for g.verts[vid].head != 0 {
		g.unlinkUndirectedEdge(g.verts[vid].head)
	}
	delete(g.vertexID, v)
	var zero undirectedVertex[V]
	g.verts[vid] = zero
	g.freeVerts = append(g.freeVerts, vid)
	if len(g.vertexID) == 0 {
		g.Clear()
		return
	}
	g.maybeCompact()
}

func (g *Undirected[V, L]) maybeCompact() {
	nV := len(g.vertexID)
	nE := g.edgeCount
	totalArena := len(g.verts) + len(g.edges)
	if totalArena < 64 || (nV+nE)*4 > totalArena {
		return
	}
	oldVerts := g.verts
	oldEdges := g.edges
	remap := make(map[int32]int32, nV)
	newVertexID := make(map[V]int32, nV)
	newVerts := make([]undirectedVertex[V], nV)
	newID := int32(0)
	for v, oldID := range g.vertexID {
		remap[oldID] = newID
		newVertexID[v] = newID
		newVerts[newID] = undirectedVertex[V]{key: v, alive: true}
		newID++
	}
	newEdges := make([]undirectedEdge[L], 0, nE)
	newEdgeIndex := make(map[uint64]int32, nE)
	g.vertexID = newVertexID
	g.verts = newVerts
	g.freeVerts = nil
	g.edges = newEdges
	g.edgeIndex = newEdgeIndex
	g.freeEdges = nil
	for oldID, nID := range remap {
		for eIdx := oldVerts[oldID].head; eIdx != 0; {
			e := &oldEdges[eIdx-1]
			var next int32
			if e.u == oldID {
				next = e.uNext
				cu, cv, k := undirectedEdgeKey(nID, remap[e.v])
				neIdx := int32(len(g.edges)) + 1
				g.edges = append(g.edges, undirectedEdge[L]{
					u:     cu,
					v:     cv,
					label: e.label,
					alive: true,
				})
				g.linkIncident(cu, neIdx, true)
				if cu != cv {
					g.linkIncident(cv, neIdx, false)
				}
				g.edgeIndex[k] = neIdx
			} else {
				next = e.vNext
			}
			eIdx = next
		}
	}
}

// AddEdge adds the undirected edge between u and v with label, inserting
// missing vertices if needed and overwriting any existing label.
func (g *Undirected[V, L]) AddEdge(u, v V, label L) {
	if isNaN(v) {
		panic("labeledgraph: vertex cannot be NaN")
	}
	ui := g.ensureVertex(u)
	vi := g.ensureVertex(v)
	if g.edgeIndex == nil {
		g.edgeIndex = make(map[uint64]int32)
	}
	cu, cv, k := undirectedEdgeKey(ui, vi)
	if eIdx, exists := g.edgeIndex[k]; exists {
		g.edges[eIdx-1].label = label
		return
	}

	var eIdx int32
	if n := len(g.freeEdges); n > 0 {
		eIdx = g.freeEdges[n-1]
		g.freeEdges = g.freeEdges[:n-1]
	} else {
		eIdx = int32(len(g.edges)) + 1
		g.edges = append(g.edges, undirectedEdge[L]{})
	}
	g.edges[eIdx-1] = undirectedEdge[L]{
		u:     cu,
		v:     cv,
		label: label,
		alive: true,
	}
	g.linkIncident(cu, eIdx, true)
	if cu != cv {
		g.linkIncident(cv, eIdx, false)
	}
	g.edgeIndex[k] = eIdx
	g.edgeCount++
}

// DeleteEdge removes the undirected edge between u and v if present.
func (g *Undirected[V, L]) DeleteEdge(u, v V) {
	ui, ok := g.vertexID[u]
	if !ok {
		return
	}
	vi, ok := g.vertexID[v]
	if !ok {
		return
	}
	_, _, k := undirectedEdgeKey(ui, vi)
	eIdx, exists := g.edgeIndex[k]
	if !exists {
		return
	}
	g.unlinkUndirectedEdge(eIdx)
	g.maybeCompact()
}

// SetLabel updates the label of existing undirected edge (u, v) and reports
// whether the edge existed.
func (g *Undirected[V, L]) SetLabel(u, v V, label L) bool {
	ui, ok := g.vertexID[u]
	if !ok {
		return false
	}
	vi, ok := g.vertexID[v]
	if !ok {
		return false
	}
	_, _, k := undirectedEdgeKey(ui, vi)
	eIdx, exists := g.edgeIndex[k]
	if !exists {
		return false
	}
	g.edges[eIdx-1].label = label
	return true
}

// Clear removes all vertices and edges from the graph.
func (g *Undirected[V, L]) Clear() {
	g.vertexID = nil
	g.verts = nil
	g.freeVerts = nil
	g.edgeIndex = nil
	g.edges = nil
	g.freeEdges = nil
	g.edgeCount = 0
}

// HasVertex reports whether v is in the graph.
func (g *Undirected[V, L]) HasVertex(v V) bool {
	_, ok := g.vertexID[v]
	return ok
}

// HasEdge reports whether an undirected edge connects u and v.
func (g *Undirected[V, L]) HasEdge(u, v V) bool {
	ui, ok := g.vertexID[u]
	if !ok {
		return false
	}
	vi, ok := g.vertexID[v]
	if !ok {
		return false
	}
	_, _, k := undirectedEdgeKey(ui, vi)
	_, exists := g.edgeIndex[k]
	return exists
}

// Label returns the label for undirected edge (u, v) and reports whether it
// exists.
func (g *Undirected[V, L]) Label(u, v V) (L, bool) {
	ui, ok := g.vertexID[u]
	if !ok {
		var zero L
		return zero, false
	}
	vi, ok := g.vertexID[v]
	if !ok {
		var zero L
		return zero, false
	}
	_, _, k := undirectedEdgeKey(ui, vi)
	eIdx, exists := g.edgeIndex[k]
	if !exists {
		var zero L
		return zero, false
	}
	return g.edges[eIdx-1].label, true
}

// VertexCount returns the number of vertices in the graph.
func (g *Undirected[V, L]) VertexCount() int {
	return len(g.vertexID)
}

// EdgeCount returns the number of edges in the graph.
func (g *Undirected[V, L]) EdgeCount() int {
	return g.edgeCount
}

// Degree returns the number of edges incident to v and reports whether v
// exists in the graph.
func (g *Undirected[V, L]) Degree(v V) (int, bool) {
	vid, ok := g.vertexID[v]
	if !ok {
		return 0, false
	}
	return int(g.verts[vid].deg), true
}

// Clone returns a structural copy of the graph with independent vertex and
// edge storage. Edge labels of type L are copied shallowly.
func (g *Undirected[V, L]) Clone() *Undirected[V, L] {
	return &Undirected[V, L]{
		vertexID:  maps.Clone(g.vertexID),
		verts:     slices.Clone(g.verts),
		freeVerts: slices.Clone(g.freeVerts),
		edgeIndex: maps.Clone(g.edgeIndex),
		edges:     slices.Clone(g.edges),
		freeEdges: slices.Clone(g.freeEdges),
		edgeCount: g.edgeCount,
	}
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
	if len(g.vertexID) != len(other.vertexID) || g.edgeCount != other.edgeCount {
		return false
	}
	for i := range g.verts {
		vt := &g.verts[i]
		if !vt.alive {
			continue
		}
		otherID, ok := other.vertexID[vt.key]
		if !ok || other.verts[otherID].deg != vt.deg {
			return false
		}
	}
	for i := range g.edges {
		e := &g.edges[i]
		if !e.alive {
			continue
		}
		otherLabel, exists := other.Label(g.verts[e.u].key, g.verts[e.v].key)
		if !exists || !labelEq(e.label, otherLabel) {
			return false
		}
	}
	return true
}

// Vertices returns an iterator over all vertices in the graph.
func (g *Undirected[V, L]) Vertices() iter.Seq[V] {
	return func(yield func(V) bool) {
		for i := range g.verts {
			if g.verts[i].alive {
				if !yield(g.verts[i].key) {
					return
				}
			}
		}
	}
}

// Neighbors returns an iterator over (neighbor, label) pairs for all edges
// incident to v.
func (g *Undirected[V, L]) Neighbors(v V) iter.Seq2[V, L] {
	return func(yield func(V, L) bool) {
		vid, ok := g.vertexID[v]
		if !ok {
			return
		}
		for eIdx := g.verts[vid].head; eIdx != 0; {
			e := &g.edges[eIdx-1]
			var nbr, next int32
			if e.u == vid {
				nbr, next = e.v, e.uNext
			} else {
				nbr, next = e.u, e.vNext
			}
			if !yield(g.verts[nbr].key, e.label) {
				return
			}
			eIdx = next
		}
	}
}

// Edges returns an iterator yielding each undirected edge in the graph once.
func (g *Undirected[V, L]) Edges() iter.Seq[Edge[V, L]] {
	return func(yield func(Edge[V, L]) bool) {
		for i := range g.edges {
			e := &g.edges[i]
			if !e.alive {
				continue
			}
			if !yield(Edge[V, L]{
				From:  g.verts[e.u].key,
				To:    g.verts[e.v].key,
				Label: e.label,
			}) {
				return
			}
		}
	}
}

// String returns a string representation of the undirected graph.
func (g *Undirected[V, L]) String() string {
	if len(g.vertexID) == 0 {
		return "graph[]"
	}
	var sb strings.Builder
	sb.WriteString("graph[")
	first := true
	for i := range g.edges {
		e := &g.edges[i]
		if !e.alive {
			continue
		}
		if !first {
			sb.WriteString(", ")
		}
		first = false
		fmt.Fprintf(&sb, "%v - %v: %v", g.verts[e.u].key, g.verts[e.v].key, e.label)
	}
	for i := range g.verts {
		vt := &g.verts[i]
		if vt.alive && vt.deg == 0 {
			if !first {
				sb.WriteString(", ")
			}
			first = false
			fmt.Fprint(&sb, vt.key)
		}
	}
	sb.WriteByte(']')
	return sb.String()
}
