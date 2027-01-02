package workload_test

import (
	"bytes"
	"slices"
	"sync"
	"testing"

	"github.com/lock14/collections/ahocorasick"
	"github.com/lock14/collections/arraydeque"
	"github.com/lock14/collections/bimap"
	"github.com/lock14/collections/bitset"
	"github.com/lock14/collections/bloom"
	"github.com/lock14/collections/countmin"
	"github.com/lock14/collections/ddsketch"
	"github.com/lock14/collections/disjointset"
	"github.com/lock14/collections/graph"
	"github.com/lock14/collections/hashring"
	"github.com/lock14/collections/hashset"
	"github.com/lock14/collections/heap"
	"github.com/lock14/collections/hll"
	"github.com/lock14/collections/intervaltree"
	"github.com/lock14/collections/labeledgraph"
	"github.com/lock14/collections/linkedhashmap"
	"github.com/lock14/collections/linkedhashset"
	"github.com/lock14/collections/multiset"
	"github.com/lock14/collections/prioritymap"
	"github.com/lock14/collections/ringbuffer"
	"github.com/lock14/collections/rope"
	"github.com/lock14/collections/treemap"
	"github.com/lock14/collections/treeset"
	"github.com/lock14/collections/trie"
)

// TestConcurrentFrozenReads verifies that read-only methods on populated
// instances across all 24 public packages are safe for concurrent reads under
// -race. Mutating-on-read APIs (access-order LinkedHashMap.Get and
// path-halving DisjointSet.Find / Connected / SetSize) are intentionally
// excluded; their non-mutating counterparts (Peek, Has, Len, SetCount, All)
// are exercised instead.
func TestConcurrentFrozenReads(t *testing.T) {
	t.Parallel()

	ac := ahocorasick.New([]string{"alpha", "beta", "gamma"})

	dq := arraydeque.New[int]()
	dq.PushBack(1)
	dq.PushBack(2)

	bm := bimap.New[string, int]()
	bm.Set("a", 1)
	bm.Set("b", 2)

	bs := bitset.New()
	bs.SetBit(1)
	bs.SetBit(70)
	bsOther := bitset.New()
	bsOther.SetBit(70)
	bsOther.SetBit(130)
	bs.Union(bsOther)
	bs.FlipRange(0, 8)
	bs.Intersect(bs)
	bs.Difference(bitset.New())

	bf := bloom.New[string](128, 0.01)
	bf.Add("alpha")
	bbf := bloom.NewBytes(128, 0.01)
	bbf.AddString("alpha")

	cm := countmin.NewWithParams(64, 4)
	cm.AddString("alpha", 3)

	dds := ddsketch.New()
	dds.Add(-10)
	dds.Add(0)
	dds.Add(42)
	var ddsZero ddsketch.Sketch

	ds := disjointset.New[int]()
	ds.Union(1, 2)
	ds.Add(3)

	ug := graph.NewUndirected[int]()
	ug.AddEdge(1, 2)
	ug.AddEdge(2, 3)
	dg := graph.NewDirected[int]()
	dg.AddEdge(1, 2)
	dg.AddEdge(2, 3)

	hr := hashring.New()
	hr.Add("node-a")
	hr.Add("node-b")

	hs := hashset.New[string]()
	hs.AddAll(slices.Values([]string{"a", "b"}))

	hp := heap.New[int]()
	hp.Push(3)
	hp.Push(1)

	hl := hll.New(hll.WithPrecision(10))
	hl.AddString("alpha")

	it := intervaltree.New[int, string]()
	it.Set(1, 10, "a")
	it.Set(5, 15, "b")

	lug := labeledgraph.NewUndirected[string, int]()
	lug.AddEdge("a", "b", 2)
	ldg := labeledgraph.NewDirected[string, int]()
	ldg.AddEdge("a", "b", 2)
	ldg.AddEdge("b", "c", 3)

	lhmIns := linkedhashmap.New[string, int]()
	lhmIns.Set("a", 1)
	lhmLRU := linkedhashmap.NewLRU[string, int](4)
	lhmLRU.Set("a", 1)

	lhs := linkedhashset.New[string]()
	lhs.Add("a")
	lhs.Add("b")

	ms := multiset.New[string]()
	ms.AddN("a", 2)

	pm := prioritymap.New[string, int]()
	pm.Set("a", 1)
	pm.Set("b", 2)

	rb := ringbuffer.New[int](4)
	rb.Push(1)
	rb.Push(2)

	rp := rope.New("hello\nworld\n")

	tm := treemap.New[string, int]()
	tm.Set("a", 1)
	tm.Set("b", 2)

	ts := treeset.New[string]()
	ts.Add("a")
	ts.Add("b")

	sm := trie.NewMap[int]()
	sm.Set("alpha", 1)
	ss := trie.NewSet()
	ss.Add("alpha")
	slm := trie.NewSliceMap[byte, int]()
	slm.Set([]byte("alpha"), 1)
	sls := trie.NewSliceSet[byte]()
	sls.Add([]byte("alpha"))

	const workers = 4
	const iters = 32
	errs := make(chan string, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			var buf bytes.Buffer
			for range iters {
				if !ac.ContainsString("xalphay") || ac.CountString("alpha beta") != 2 {
					errs <- "ahocorasick mismatch"
					return
				}
				acSt := ac.StartState()
				acHits := 0
				for i := range len("xalphay") {
					acSt = ac.Step(acSt, "xalphay"[i])
					if ac.HasMatch(acSt) {
						acHits += ac.MatchCount(acSt)
						for hit := range ac.MatchesAt(acSt, i+1) {
							if hit.End-hit.Start != ac.PatternLen(hit.Pattern) {
								errs <- "ahocorasick PatternLen mismatch"
								return
							}
						}
					}
				}
				if acHits != 1 {
					errs <- "ahocorasick stateful step mismatch"
					return
				}
				if dq.Len() != 2 || len(dq.String()) == 0 {
					errs <- "arraydeque mismatch"
					return
				}
				if v, ok := bm.Get("a"); !ok || v != 1 || bm.Len() != 2 {
					errs <- "bimap mismatch"
					return
				}
				if bs.Len() != 9 || !bs.Has(70) || len(bs.String()) == 0 {
					errs <- "bitset mismatch"
					return
				}
				if _, err := bs.MarshalBinary(); err != nil {
					errs <- "bitset MarshalBinary error"
					return
				}
				if !bf.Has("alpha") || !bbf.HasString("alpha") {
					errs <- "bloom mismatch"
					return
				}
				if _, err := bbf.MarshalBinary(); err != nil {
					errs <- "bloom MarshalBinary error"
					return
				}
				if cm.EstimateString("alpha") < 3 {
					errs <- "countmin mismatch"
					return
				}
				if _, err := cm.MarshalBinary(); err != nil {
					errs <- "countmin MarshalBinary error"
					return
				}
				if q, ok := dds.Quantile(0.5); !ok || q != 0 {
					errs <- "ddsketch Quantile mismatch"
					return
				}
				if minV, ok := dds.Min(); !ok || minV != -10 {
					errs <- "ddsketch Min mismatch"
					return
				}
				if maxV, ok := dds.Max(); !ok || maxV != 42 {
					errs <- "ddsketch Max mismatch"
					return
				}
				if _, err := dds.MarshalBinary(); err != nil {
					errs <- "ddsketch MarshalBinary error"
					return
				}
				if ddsZero.Count() != 0 || ddsZero.RelativeAccuracy() != ddsketch.DefaultRelativeAccuracy || ddsZero.MaxBins() != ddsketch.DefaultMaxBins || len(ddsZero.String()) == 0 {
					errs <- "ddsketch zero-value read mismatch"
					return
				}
				if _, ok := ddsZero.Quantile(0.5); ok {
					errs <- "ddsketch zero-value Quantile mismatch"
					return
				}
				if _, ok := ddsZero.Min(); ok {
					errs <- "ddsketch zero-value Min mismatch"
					return
				}
				if _, ok := ddsZero.Max(); ok {
					errs <- "ddsketch zero-value Max mismatch"
					return
				}
				if !ddsZero.Compatible(dds) {
					errs <- "ddsketch zero-value Compatible mismatch"
					return
				}
				if _, err := ddsZero.MarshalBinary(); err != nil {
					errs <- "ddsketch zero-value MarshalBinary error"
					return
				}
				if !ds.Has(1) || ds.Len() != 3 || ds.SetCount() != 2 || len(slices.Collect(ds.All())) != 3 {
					errs <- "disjointset mismatch"
					return
				}
				if !ug.HasEdge(1, 2) || !dg.HasEdge(1, 2) || len(ug.String()) == 0 {
					errs <- "graph mismatch"
					return
				}
				if _, ok := hr.Get("k"); !ok || hr.Len() != 2 {
					errs <- "hashring mismatch"
					return
				}
				if !hs.Has("a") || hs.Len() != 2 {
					errs <- "hashset mismatch"
					return
				}
				if v, ok := hp.Peek(); !ok || v != 1 {
					errs <- "heap mismatch"
					return
				}
				if hl.Count() == 0 {
					errs <- "hll mismatch"
					return
				}
				if _, err := hl.MarshalBinary(); err != nil {
					errs <- "hll MarshalBinary error"
					return
				}
				if !it.HasOverlap(2, 4) || it.Len() != 2 {
					errs <- "intervaltree mismatch"
					return
				}
				if _, w, ok := labeledgraph.ShortestPathDirected(ldg, "a", "c", func(x int) int { return x }); !ok || w != 5 {
					errs <- "labeledgraph directed mismatch"
					return
				}
				if _, w, ok := labeledgraph.ShortestPathUndirected(lug, "a", "b", func(x int) int { return x }); !ok || w != 2 {
					errs <- "labeledgraph undirected mismatch"
					return
				}
				if v, ok := lhmIns.Get("a"); !ok || v != 1 {
					errs <- "linkedhashmap insertion mismatch"
					return
				}
				if v, ok := lhmLRU.Peek("a"); !ok || v != 1 {
					errs <- "linkedhashmap LRU peek mismatch"
					return
				}
				if lhs.Len() != 2 || len(lhs.String()) == 0 {
					errs <- "linkedhashset mismatch"
					return
				}
				if ms.Count("a") != 2 || ms.Len() != 2 {
					errs <- "multiset mismatch"
					return
				}
				if k, p, ok := pm.Peek(); !ok || k != "a" || p != 1 {
					errs <- "prioritymap mismatch"
					return
				}
				if rb.Len() != 2 || len(rb.String()) == 0 {
					errs <- "ringbuffer mismatch"
					return
				}
				buf.Reset()
				var readAtBuf [5]byte
				if _, err := rp.WriteTo(&buf); err != nil || rp.Line(0) != "hello" || rp.Slice(0, 5) != "hello" {
					errs <- "rope mismatch"
					return
				}
				if n, err := rp.ReadAt(readAtBuf[:], 0); err != nil || n != 5 || string(readAtBuf[:]) != "hello" {
					errs <- "rope ReadAt mismatch"
					return
				}
				if v, ok := tm.Get("a"); !ok || v != 1 || ts.Len() != 2 || !ts.Has("a") {
					errs <- "tree mismatch"
					return
				}
				if v, ok := sm.Get("alpha"); !ok || v != 1 || !ss.Has("alpha") {
					errs <- "string trie mismatch"
					return
				}
				if v, ok := slm.Get([]byte("alpha")); !ok || v != 1 || !sls.Has([]byte("alpha")) {
					errs <- "slice trie mismatch"
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Fatal(msg)
	}
}
