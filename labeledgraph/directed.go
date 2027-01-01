package labeledgraph

import (
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"
)

var _ fmt.Stringer = (*Directed[int, string])(nil)

type directedVertex[V comparable] struct {
	key     V
	outHead int32 // 1-based edge slot; 0 == none
	inHead  int32 // 1-based edge slot; 0 == none
	outDeg  int32
	inDeg   int32
	alive   bool
}

type directedEdge[L any] struct {
	from    int32 // 0-based vertex ID
	to      int32 // 0-based vertex ID
	outPrev int32 // 1-based edge slot in from's outgoing list
	outNext int32
	inPrev  int32 // 1-based edge slot in to's incoming list
	inNext  int32
	label   L
	alive   bool
}

// Directed is a directed graph with vertices of type V and edges labeled with
// type L. The zero value is an empty directed graph ready to use.
type Directed[V comparable, L any] struct {
	vertexID  map[V]int32
	verts     []directedVertex[V]
	freeVerts []int32          // 0-based freed vertex IDs
	edgeIndex map[uint64]int32 // (uint64(u)<<32)|uint64(v) -> 1-based edge slot
	edges     []directedEdge[L]
	freeEdges []int32 // 1-based freed edge slots
	edgeCount int
}

func edgeKey(u, v int32) uint64 {
	return (uint64(uint32(u)) << 32) | uint64(uint32(v))
}

// NewDirected returns a new Directed graph configured with opts. It panics if
// capacity is negative or an option is nil.
func NewDirected[V comparable, L any](opts ...Option) *Directed[V, L] {
	capacity := parseOptions(opts)
	g := &Directed[V, L]{}
	if capacity > 0 {
		g.vertexID = make(map[V]int32, capacity)
		g.verts = make([]directedVertex[V], 0, capacity)
	}
	return g
}

func (g *Directed[V, L]) ensureVertex(v V) int32 {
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
		g.verts[id] = directedVertex[V]{key: v, alive: true}
	} else {
		id = int32(len(g.verts))
		g.verts = append(g.verts, directedVertex[V]{key: v, alive: true})
	}
	g.vertexID[v] = id
	return id
}

// AddVertex adds v to the graph if not already present.
func (g *Directed[V, L]) AddVertex(v V) {
	_ = g.ensureVertex(v)
}

func (g *Directed[V, L]) unlinkDirectedEdge(eIdx int32) {
	e := g.edges[eIdx-1]
	u, v := e.from, e.to

	// Unlink from u's outgoing list.
	if e.outPrev != 0 {
		g.edges[e.outPrev-1].outNext = e.outNext
	} else {
		g.verts[u].outHead = e.outNext
	}
	if e.outNext != 0 {
		g.edges[e.outNext-1].outPrev = e.outPrev
	}
	g.verts[u].outDeg--

	// Unlink from v's incoming list.
	if e.inPrev != 0 {
		g.edges[e.inPrev-1].inNext = e.inNext
	} else {
		g.verts[v].inHead = e.inNext
	}
	if e.inNext != 0 {
		g.edges[e.inNext-1].inPrev = e.inPrev
	}
	g.verts[v].inDeg--

	delete(g.edgeIndex, edgeKey(u, v))
	var zero directedEdge[L]
	g.edges[eIdx-1] = zero
	g.freeEdges = append(g.freeEdges, eIdx)
	g.edgeCount--
}

// DeleteVertex removes v and all incident edges from the graph.
func (g *Directed[V, L]) DeleteVertex(v V) {
	vid, ok := g.vertexID[v]
	if !ok {
		return
	}
	for g.verts[vid].outHead != 0 {
		g.unlinkDirectedEdge(g.verts[vid].outHead)
	}
	for g.verts[vid].inHead != 0 {
		g.unlinkDirectedEdge(g.verts[vid].inHead)
	}
	delete(g.vertexID, v)
	var zero directedVertex[V]
	g.verts[vid] = zero
	g.freeVerts = append(g.freeVerts, vid)
	if len(g.vertexID) == 0 {
		g.Clear()
		return
	}
	g.maybeCompact()
}

func (g *Directed[V, L]) maybeCompact() {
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
	newVerts := make([]directedVertex[V], nV)
	newID := int32(0)
	for v, oldID := range g.vertexID {
		remap[oldID] = newID
		newVertexID[v] = newID
		newVerts[newID] = directedVertex[V]{key: v, alive: true}
		newID++
	}
	newEdges := make([]directedEdge[L], 0, nE)
	newEdgeIndex := make(map[uint64]int32, nE)
	for oldID, nu := range remap {
		for eIdx := oldVerts[oldID].outHead; eIdx != 0; {
			e := &oldEdges[eIdx-1]
			nv := remap[e.to]
			neIdx := int32(len(newEdges)) + 1
			outH := newVerts[nu].outHead
			inH := newVerts[nv].inHead
			newEdges = append(newEdges, directedEdge[L]{
				from:    nu,
				to:      nv,
				outNext: outH,
				inNext:  inH,
				label:   e.label,
				alive:   true,
			})
			if outH != 0 {
				newEdges[outH-1].outPrev = neIdx
			}
			newVerts[nu].outHead = neIdx
			newVerts[nu].outDeg++
			if inH != 0 {
				newEdges[inH-1].inPrev = neIdx
			}
			newVerts[nv].inHead = neIdx
			newVerts[nv].inDeg++
			newEdgeIndex[edgeKey(nu, nv)] = neIdx
			eIdx = e.outNext
		}
	}
	g.vertexID = newVertexID
	g.verts = newVerts
	g.freeVerts = nil
	g.edges = newEdges
	g.edgeIndex = newEdgeIndex
	g.freeEdges = nil
}

// AddEdge adds the directed edge from -> to with label, inserting missing
// vertices if needed and overwriting any existing label.
func (g *Directed[V, L]) AddEdge(from, to V, label L) {
	if isNaN(to) {
		panic("labeledgraph: vertex cannot be NaN")
	}
	u := g.ensureVertex(from)
	v := g.ensureVertex(to)
	if g.edgeIndex == nil {
		g.edgeIndex = make(map[uint64]int32)
	}
	k := edgeKey(u, v)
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
		g.edges = append(g.edges, directedEdge[L]{})
	}

	outH := g.verts[u].outHead
	inH := g.verts[v].inHead
	g.edges[eIdx-1] = directedEdge[L]{
		from:    u,
		to:      v,
		outNext: outH,
		inNext:  inH,
		label:   label,
		alive:   true,
	}
	if outH != 0 {
		g.edges[outH-1].outPrev = eIdx
	}
	g.verts[u].outHead = eIdx
	g.verts[u].outDeg++

	if inH != 0 {
		g.edges[inH-1].inPrev = eIdx
	}
	g.verts[v].inHead = eIdx
	g.verts[v].inDeg++

	g.edgeIndex[k] = eIdx
	g.edgeCount++
}

// DeleteEdge removes the directed edge from -> to if present.
func (g *Directed[V, L]) DeleteEdge(from, to V) {
	u, ok := g.vertexID[from]
	if !ok {
		return
	}
	v, ok := g.vertexID[to]
	if !ok {
		return
	}
	eIdx, exists := g.edgeIndex[edgeKey(u, v)]
	if !exists {
		return
	}
	g.unlinkDirectedEdge(eIdx)
	g.maybeCompact()
}

// SetLabel updates the label of existing directed edge from -> to and reports
// whether the edge existed.
func (g *Directed[V, L]) SetLabel(from, to V, label L) bool {
	u, ok := g.vertexID[from]
	if !ok {
		return false
	}
	v, ok := g.vertexID[to]
	if !ok {
		return false
	}
	eIdx, exists := g.edgeIndex[edgeKey(u, v)]
	if !exists {
		return false
	}
	g.edges[eIdx-1].label = label
	return true
}

// Clear removes all vertices and edges from the graph.
func (g *Directed[V, L]) Clear() {
	g.vertexID = nil
	g.verts = nil
	g.freeVerts = nil
	g.edgeIndex = nil
	g.edges = nil
	g.freeEdges = nil
	g.edgeCount = 0
}

// HasVertex reports whether v is in the graph.
func (g *Directed[V, L]) HasVertex(v V) bool {
	_, ok := g.vertexID[v]
	return ok
}

// HasEdge reports whether directed edge from -> to is in the graph.
func (g *Directed[V, L]) HasEdge(from, to V) bool {
	u, ok := g.vertexID[from]
	if !ok {
		return false
	}
	v, ok := g.vertexID[to]
	if !ok {
		return false
	}
	_, exists := g.edgeIndex[edgeKey(u, v)]
	return exists
}

// Label returns the label for directed edge from -> to and reports whether it
// exists.
func (g *Directed[V, L]) Label(from, to V) (L, bool) {
	u, ok := g.vertexID[from]
	if !ok {
		var zero L
		return zero, false
	}
	v, ok := g.vertexID[to]
	if !ok {
		var zero L
		return zero, false
	}
	eIdx, exists := g.edgeIndex[edgeKey(u, v)]
	if !exists {
		var zero L
		return zero, false
	}
	return g.edges[eIdx-1].label, true
}

// VertexCount returns the number of vertices in the graph.
func (g *Directed[V, L]) VertexCount() int {
	return len(g.vertexID)
}

// EdgeCount returns the number of edges in the graph.
func (g *Directed[V, L]) EdgeCount() int {
	return g.edgeCount
}

// InDegree returns the number of incoming edges to v and reports whether v
// exists in the graph.
func (g *Directed[V, L]) InDegree(v V) (int, bool) {
	vid, ok := g.vertexID[v]
	if !ok {
		return 0, false
	}
	return int(g.verts[vid].inDeg), true
}

// OutDegree returns the number of outgoing edges from v and reports whether v
// exists in the graph.
func (g *Directed[V, L]) OutDegree(v V) (int, bool) {
	vid, ok := g.vertexID[v]
	if !ok {
		return 0, false
	}
	return int(g.verts[vid].outDeg), true
}

// Degree returns the total degree (in-degree plus out-degree) of v and reports
// whether v exists in the graph.
func (g *Directed[V, L]) Degree(v V) (int, bool) {
	vid, ok := g.vertexID[v]
	if !ok {
		return 0, false
	}
	vt := &g.verts[vid]
	return int(vt.inDeg) + int(vt.outDeg), true
}

// Clone returns a structural copy of the graph with independent vertex and
// edge storage. Edge labels of type L are copied shallowly.
func (g *Directed[V, L]) Clone() *Directed[V, L] {
	return &Directed[V, L]{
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
func (g *Directed[V, L]) Equal(other *Directed[V, L], labelEq func(L, L) bool) bool {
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
		if !ok || other.verts[otherID].outDeg != vt.outDeg {
			return false
		}
		for eIdx := vt.outHead; eIdx != 0; {
			e := &g.edges[eIdx-1]
			otherLabel, exists := other.Label(vt.key, g.verts[e.to].key)
			if !exists || !labelEq(e.label, otherLabel) {
				return false
			}
			eIdx = e.outNext
		}
	}
	return true
}

// Vertices returns an iterator over all vertices in the graph.
func (g *Directed[V, L]) Vertices() iter.Seq[V] {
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

// Successors returns an iterator over outgoing (to, label) pairs originating
// at v.
func (g *Directed[V, L]) Successors(v V) iter.Seq2[V, L] {
	return func(yield func(V, L) bool) {
		vid, ok := g.vertexID[v]
		if !ok {
			return
		}
		for eIdx := g.verts[vid].outHead; eIdx != 0; {
			e := &g.edges[eIdx-1]
			next := e.outNext
			if !yield(g.verts[e.to].key, e.label) {
				return
			}
			eIdx = next
		}
	}
}

// Predecessors returns an iterator over incoming (from, label) pairs
// terminating at v.
func (g *Directed[V, L]) Predecessors(v V) iter.Seq2[V, L] {
	return func(yield func(V, L) bool) {
		vid, ok := g.vertexID[v]
		if !ok {
			return
		}
		for eIdx := g.verts[vid].inHead; eIdx != 0; {
			e := &g.edges[eIdx-1]
			next := e.inNext
			if !yield(g.verts[e.from].key, e.label) {
				return
			}
			eIdx = next
		}
	}
}

// Edges returns an iterator over all directed edges in the graph.
func (g *Directed[V, L]) Edges() iter.Seq[Edge[V, L]] {
	return func(yield func(Edge[V, L]) bool) {
		for i := range g.edges {
			e := &g.edges[i]
			if !e.alive {
				continue
			}
			if !yield(Edge[V, L]{
				From:  g.verts[e.from].key,
				To:    g.verts[e.to].key,
				Label: e.label,
			}) {
				return
			}
		}
	}
}

// String returns a string representation of the directed graph.
func (g *Directed[V, L]) String() string {
	if len(g.vertexID) == 0 {
		return "digraph[]"
	}
	var sb strings.Builder
	sb.WriteString("digraph[")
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
		fmt.Fprintf(&sb, "%v -> %v: %v", g.verts[e.from].key, g.verts[e.to].key, e.label)
	}
	for i := range g.verts {
		vt := &g.verts[i]
		if vt.alive && vt.outDeg == 0 && vt.inDeg == 0 {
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
