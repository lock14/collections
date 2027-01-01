package workload_test

import (
	"runtime"
	"testing"
	"weak"

	"github.com/lock14/collections/arraydeque"
	"github.com/lock14/collections/bimap"
	"github.com/lock14/collections/disjointset"
	"github.com/lock14/collections/graph"
	"github.com/lock14/collections/hashset"
	"github.com/lock14/collections/heap"
	"github.com/lock14/collections/intervaltree"
	"github.com/lock14/collections/labeledgraph"
	"github.com/lock14/collections/linkedhashmap"
	"github.com/lock14/collections/linkedhashset"
	"github.com/lock14/collections/multiset"
	"github.com/lock14/collections/prioritymap"
	"github.com/lock14/collections/ringbuffer"
	"github.com/lock14/collections/treemap"
	"github.com/lock14/collections/treeset"
	"github.com/lock14/collections/trie"
)

//go:noinline
func newTrackedPayload(tag byte) (*sessionPayload, weak.Pointer[sessionPayload]) {
	p := &sessionPayload{}
	p.Data[0] = tag
	return p, weak.Make(p)
}

func assertCollected[T any](t *testing.T, label string, wp weak.Pointer[T], keepAlive any) {
	t.Helper()
	for range 6 {
		runtime.GC()
		runtime.Gosched()
		if wp.Value() == nil {
			runtime.KeepAlive(keepAlive)
			return
		}
	}
	runtime.KeepAlive(keepAlive)
	t.Fatalf("%s: pointer remained reachable after GC", label)
}

// TestGC_SlotRetention verifies that removed, popped, evicted, and cleared
// pointer values are released so the garbage collector can reclaim them while
// the container remains alive.
func TestGC_SlotRetention(t *testing.T) {
	t.Run("arraydeque", func(t *testing.T) {
		d := arraydeque.New[*sessionPayload]()
		p1, wp1 := newTrackedPayload(1)
		p2, wp2 := newTrackedPayload(2)
		p3, _ := newTrackedPayload(3)
		d.PushBack(p1)
		d.PushBack(p3)
		d.PushBack(p2)

		_, _ = d.PopFront()
		assertCollected(t, "PopFront", wp1, d)
		_, _ = d.PopBack()
		assertCollected(t, "PopBack", wp2, d)

		pc, wpc := newTrackedPayload(4)
		d.PushBack(pc)
		d.Clear()
		assertCollected(t, "Clear", wpc, d)

		pOld, wpOld := newTrackedPayload(5)
		pNew, _ := newTrackedPayload(6)
		d.PushBack(pOld)
		d.Set(0, pNew)
		assertCollected(t, "SetOverwrite", wpOld, d)
	})

	t.Run("bimap", func(t *testing.T) {
		m := bimap.New[string, *sessionPayload]()
		p1, wp1 := newTrackedPayload(1)
		p2, wp2 := newTrackedPayload(2)
		pk, _ := newTrackedPayload(3)
		m.Set("k1", p1)
		m.Set("k2", p2)
		m.Set("keep", pk)

		m.Delete("k1")
		assertCollected(t, "Delete", wp1, m)
		m.DeleteValue(p2)
		assertCollected(t, "DeleteValue", wp2, m)

		pc, wpc := newTrackedPayload(4)
		m.Set("kc", pc)
		m.Clear()
		assertCollected(t, "Clear", wpc, m)
	})

	t.Run("disjointset", func(t *testing.T) {
		ds := disjointset.New[*sessionPayload]()
		p1, wp1 := newTrackedPayload(1)
		p2, _ := newTrackedPayload(2)
		ds.Union(p1, p2)
		ds.Clear()
		assertCollected(t, "Clear", wp1, ds)
	})

	t.Run("graph", func(t *testing.T) {
		dg := graph.NewDirected[*sessionPayload]()
		p1, wp1 := newTrackedPayload(1)
		p2, _ := newTrackedPayload(2)
		dg.AddEdge(p1, p2)
		dg.DeleteVertex(p1)
		assertCollected(t, "Directed.DeleteVertex", wp1, dg)

		pc, wpc := newTrackedPayload(3)
		dg.AddVertex(pc)
		dg.Clear()
		assertCollected(t, "Directed.Clear", wpc, dg)

		ug := graph.NewUndirected[*sessionPayload]()
		u1, wpu1 := newTrackedPayload(4)
		u2, _ := newTrackedPayload(5)
		ug.AddEdge(u1, u2)
		ug.DeleteVertex(u1)
		assertCollected(t, "Undirected.DeleteVertex", wpu1, ug)

		uc, wpuc := newTrackedPayload(6)
		ug.AddVertex(uc)
		ug.Clear()
		assertCollected(t, "Undirected.Clear", wpuc, ug)
	})

	t.Run("hashset", func(t *testing.T) {
		s := hashset.New[*sessionPayload]()
		p1, wp1 := newTrackedPayload(1)
		p2, wp2 := newTrackedPayload(2)
		pk, _ := newTrackedPayload(3)
		s.Add(p1)
		s.Add(p2)
		s.Add(pk)
		s.Delete(p1)
		assertCollected(t, "Delete", wp1, s)

		s.DeleteFunc(func(p *sessionPayload) bool { return p == p2 })
		assertCollected(t, "DeleteFunc", wp2, s)

		pc, wpc := newTrackedPayload(4)
		s.Add(pc)
		s.Clear()
		assertCollected(t, "Clear", wpc, s)
	})

	t.Run("heap", func(t *testing.T) {
		h := heap.NewFunc(func(a, b *sessionPayload) int {
			return int(a.Data[0]) - int(b.Data[0])
		})
		p1, wp1 := newTrackedPayload(1)
		p2, _ := newTrackedPayload(2)
		h.Push(p1)
		h.Push(p2)
		_, _ = h.Pop()
		assertCollected(t, "Pop", wp1, h)

		pc, wpc := newTrackedPayload(3)
		h.Push(pc)
		h.Clear()
		assertCollected(t, "Clear", wpc, h)
	})

	t.Run("intervaltree", func(t *testing.T) {
		tr := intervaltree.New[int, *sessionPayload]()
		p1, wp1 := newTrackedPayload(1)
		pk, _ := newTrackedPayload(2)
		tr.Set(1, 5, p1)
		tr.Set(10, 15, pk)
		tr.Delete(1, 5)
		assertCollected(t, "Delete", wp1, tr)

		pc, wpc := newTrackedPayload(3)
		tr.Set(20, 25, pc)
		tr.Clear()
		assertCollected(t, "Clear", wpc, tr)
	})

	t.Run("labeledgraph", func(t *testing.T) {
		dg := labeledgraph.NewDirected[string, *sessionPayload]()
		l1, wpl1 := newTrackedPayload(1)
		lk, _ := newTrackedPayload(2)
		dg.AddEdge("a", "b", l1)
		dg.AddEdge("b", "c", lk)
		dg.DeleteEdge("a", "b")
		assertCollected(t, "Directed.DeleteEdge", wpl1, dg)

		l2, wpl2 := newTrackedPayload(3)
		dg.AddEdge("c", "d", l2)
		dg.DeleteVertex("d")
		assertCollected(t, "Directed.DeleteVertex", wpl2, dg)

		lc, wplc := newTrackedPayload(4)
		dg.AddEdge("a", "c", lc)
		dg.Clear()
		assertCollected(t, "Directed.Clear", wplc, dg)

		ug := labeledgraph.NewUndirected[string, *sessionPayload]()
		u1, wpu1 := newTrackedPayload(5)
		uk, _ := newTrackedPayload(6)
		ug.AddEdge("a", "b", u1)
		ug.AddEdge("b", "c", uk)
		ug.DeleteEdge("a", "b")
		assertCollected(t, "Undirected.DeleteEdge", wpu1, ug)

		u2, wpu2 := newTrackedPayload(7)
		ug.AddEdge("c", "d", u2)
		ug.DeleteVertex("d")
		assertCollected(t, "Undirected.DeleteVertex", wpu2, ug)

		uc, wpuc := newTrackedPayload(8)
		ug.AddEdge("a", "c", uc)
		ug.Clear()
		assertCollected(t, "Undirected.Clear", wpuc, ug)

		dOld, wpDOld := newTrackedPayload(9)
		dNew, _ := newTrackedPayload(10)
		dg.AddEdge("x", "y", dOld)
		dg.AddEdge("x", "y", dNew)
		assertCollected(t, "Directed.OverwriteEdgeLabel", wpDOld, dg)

		uOld, wpUOld := newTrackedPayload(11)
		uNew, _ := newTrackedPayload(12)
		ug.AddEdge("x", "y", uOld)
		ug.AddEdge("x", "y", uNew)
		assertCollected(t, "Undirected.OverwriteEdgeLabel", wpUOld, ug)

		dgv := labeledgraph.NewDirected[*sessionPayload, int]()
		dv1, wpDV1 := newTrackedPayload(13)
		dv2, _ := newTrackedPayload(14)
		dgv.AddEdge(dv1, dv2, 1)
		dgv.DeleteVertex(dv1)
		assertCollected(t, "Directed.DeletePointerVertex", wpDV1, dgv)

		ugv := labeledgraph.NewUndirected[*sessionPayload, int]()
		uv1, wpUV1 := newTrackedPayload(15)
		uv2, _ := newTrackedPayload(16)
		ugv.AddEdge(uv1, uv2, 1)
		ugv.DeleteVertex(uv1)
		assertCollected(t, "Undirected.DeletePointerVertex", wpUV1, ugv)
	})

	t.Run("linkedhashmap", func(t *testing.T) {
		m := linkedhashmap.NewLRU[string, *sessionPayload](2)
		p1, wp1 := newTrackedPayload(1)
		p2, wp2 := newTrackedPayload(2)
		m.Set("a", p1)
		m.Set("b", p2)
		p3, _ := newTrackedPayload(3)
		_, _, _ = m.SetEvict("c", p3)
		assertCollected(t, "SetEvict", wp1, m)

		m.Delete("b")
		assertCollected(t, "Delete", wp2, m)

		p4, wp4 := newTrackedPayload(4)
		p5, wp5 := newTrackedPayload(5)
		m.Set("d", p4)
		m.Set("e", p5)
		_, _, _ = m.PopFirst()
		assertCollected(t, "PopFirst", wp4, m)
		_, _, _ = m.PopLast()
		assertCollected(t, "PopLast", wp5, m)

		pc, wpc := newTrackedPayload(6)
		m.Set("f", pc)
		m.Clear()
		assertCollected(t, "Clear", wpc, m)
	})

	t.Run("linkedhashset", func(t *testing.T) {
		s := linkedhashset.NewLRU[*sessionPayload](2)
		p1, wp1 := newTrackedPayload(1)
		p2, wp2 := newTrackedPayload(2)
		s.Add(p1)
		s.Add(p2)
		p3, _ := newTrackedPayload(3)
		_, _ = s.AddEvict(p3)
		assertCollected(t, "AddEvict", wp1, s)

		s.Delete(p2)
		assertCollected(t, "Delete", wp2, s)

		p4, wp4 := newTrackedPayload(4)
		p5, wp5 := newTrackedPayload(5)
		s.Add(p4)
		s.Add(p5)
		_, _ = s.PopFirst()
		assertCollected(t, "PopFirst", wp4, s)
		_, _ = s.PopLast()
		assertCollected(t, "PopLast", wp5, s)

		pc, wpc := newTrackedPayload(6)
		s.Add(pc)
		s.Clear()
		assertCollected(t, "Clear", wpc, s)
	})

	t.Run("multiset", func(t *testing.T) {
		ms := multiset.New[*sessionPayload]()
		p1, wp1 := newTrackedPayload(1)
		pk, _ := newTrackedPayload(2)
		ms.Add(p1)
		ms.Add(pk)
		ms.Delete(p1)
		assertCollected(t, "Delete", wp1, ms)

		pc, wpc := newTrackedPayload(3)
		ms.Add(pc)
		ms.Clear()
		assertCollected(t, "Clear", wpc, ms)
	})

	t.Run("prioritymap", func(t *testing.T) {
		pm := prioritymap.New[*sessionPayload, int]()
		p1, wp1 := newTrackedPayload(1)
		p2, wp2 := newTrackedPayload(2)
		pk, _ := newTrackedPayload(3)
		pm.Set(p1, 1)
		pm.Set(p2, 2)
		pm.Set(pk, 3)
		_, _, _ = pm.Pop()
		assertCollected(t, "Pop", wp1, pm)

		pm.Delete(p2)
		assertCollected(t, "Delete", wp2, pm)

		pc, wpc := newTrackedPayload(4)
		pm.Set(pc, 4)
		pm.Clear()
		assertCollected(t, "Clear", wpc, pm)

		pmp := prioritymap.NewFunc[string, *sessionPayload](func(a, b *sessionPayload) int {
			return int(a.Data[0]) - int(b.Data[0])
		})
		prOld, wpPrOld := newTrackedPayload(5)
		prNew, _ := newTrackedPayload(6)
		pmp.Set("k", prOld)
		pmp.Set("k", prNew)
		assertCollected(t, "PriorityOverwrite", wpPrOld, pmp)
		_, _, _ = pmp.Pop()
		assertCollected(t, "PriorityPop", weak.Make(prNew), pmp)
	})

	t.Run("ringbuffer", func(t *testing.T) {
		rb := ringbuffer.New[*sessionPayload](2)
		p1, wp1 := newTrackedPayload(1)
		p2, wp2 := newTrackedPayload(2)
		rb.Push(p1)
		rb.Push(p2)
		p3, _ := newTrackedPayload(3)
		rb.Push(p3)
		assertCollected(t, "PushOverwrite", wp1, rb)

		_, _ = rb.PopFront()
		assertCollected(t, "PopFront", wp2, rb)

		pc, wpc := newTrackedPayload(4)
		rb.Push(pc)
		rb.Clear()
		assertCollected(t, "Clear", wpc, rb)
	})

	t.Run("treemap", func(t *testing.T) {
		m := treemap.New[int, *sessionPayload]()
		p1, wp1 := newTrackedPayload(1)
		p2, wp2 := newTrackedPayload(2)
		pk, _ := newTrackedPayload(3)
		p3, wp3 := newTrackedPayload(4)
		m.Set(1, p1)
		m.Set(2, p2)
		m.Set(3, pk)
		m.Set(4, p3)

		m.Delete(2)
		assertCollected(t, "Delete", wp2, m)
		_, _, _ = m.PopFirst()
		assertCollected(t, "PopFirst", wp1, m)
		_, _, _ = m.PopLast()
		assertCollected(t, "PopLast", wp3, m)

		pc, wpc := newTrackedPayload(5)
		m.Set(5, pc)
		m.Clear()
		assertCollected(t, "Clear", wpc, m)

		owOld, wpOwOld := newTrackedPayload(6)
		owNew, _ := newTrackedPayload(7)
		m.Set(10, owOld)
		m.Set(10, owNew)
		assertCollected(t, "ValueOverwrite", wpOwOld, m)

		mk := treemap.NewFunc[*sessionPayload, int](func(a, b *sessionPayload) int {
			return int(a.Data[0]) - int(b.Data[0])
		})
		kp1, wpKp1 := newTrackedPayload(8)
		kp2, _ := newTrackedPayload(9)
		mk.Set(kp1, 1)
		mk.Set(kp2, 2)
		mk.Delete(kp1)
		assertCollected(t, "PointerKeyDelete", wpKp1, mk)
	})

	t.Run("treeset", func(t *testing.T) {
		s := treeset.NewFunc(func(a, b *sessionPayload) int {
			return int(a.Data[0]) - int(b.Data[0])
		})
		p1, wp1 := newTrackedPayload(1)
		p2, wp2 := newTrackedPayload(2)
		pk, _ := newTrackedPayload(3)
		p3, wp3 := newTrackedPayload(4)
		s.Add(p1)
		s.Add(p2)
		s.Add(pk)
		s.Add(p3)
		s.Delete(p2)
		assertCollected(t, "Delete", wp2, s)

		_, _ = s.PopFirst()
		assertCollected(t, "PopFirst", wp1, s)
		_, _ = s.PopLast()
		assertCollected(t, "PopLast", wp3, s)

		pc, wpc := newTrackedPayload(5)
		s.Add(pc)
		s.Clear()
		assertCollected(t, "Clear", wpc, s)
	})

	t.Run("trie", func(t *testing.T) {
		sm := trie.NewMap[*sessionPayload]()
		p1, wp1 := newTrackedPayload(1)
		pk, _ := newTrackedPayload(2)
		sm.Set("alpha", p1)
		sm.Set("beta", pk)
		sm.Delete("alpha")
		assertCollected(t, "StringMap.Delete", wp1, sm)

		pc, wpc := newTrackedPayload(3)
		sm.Set("gamma", pc)
		sm.Clear()
		assertCollected(t, "StringMap.Clear", wpc, sm)

		slm := trie.NewSliceMap[byte, *sessionPayload]()
		sp1, swp1 := newTrackedPayload(4)
		spk, _ := newTrackedPayload(5)
		slm.Set([]byte("alpha"), sp1)
		slm.Set([]byte("beta"), spk)
		slm.Delete([]byte("alpha"))
		assertCollected(t, "SliceMap.Delete", swp1, slm)

		spc, swpc := newTrackedPayload(6)
		slm.Set([]byte("gamma"), spc)
		slm.Clear()
		assertCollected(t, "SliceMap.Clear", swpc, slm)

		dp1, wpDP1 := newTrackedPayload(7)
		sm.Set("pref/one", dp1)
		sm.DeletePrefix("pref/")
		assertCollected(t, "StringMap.DeletePrefix", wpDP1, sm)

		sdp1, wpSDP1 := newTrackedPayload(8)
		slm.Set([]byte("pref/one"), sdp1)
		slm.DeletePrefix([]byte("pref/"))
		assertCollected(t, "SliceMap.DeletePrefix", wpSDP1, slm)
	})
}
