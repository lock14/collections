//go:build !race

package workload_test

import (
	"slices"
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

var (
	allocSinkInt     int
	allocSinkUint64  uint64
	allocSinkBool    bool
	allocSinkByte    byte
	allocSinkFloat64 float64
	allocSinkString  string
	allocSinkState   ahocorasick.State
)

func assertZeroAllocs(t *testing.T, name string, fn func()) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		if a := testing.AllocsPerRun(100, fn); a != 0 {
			t.Fatalf("%s allocated %.2f allocs/op, want 0", name, a)
		}
	})
}

// TestZeroAlloc_ReadPaths enforces zero heap allocations across read methods
// and steady-state bounded updates for all 24 public packages.
func TestZeroAlloc_ReadPaths(t *testing.T) {
	ac := ahocorasick.New([]string{"alpha", "beta", "gamma"})
	acBytes := []byte("xxalphayy")
	assertZeroAllocs(t, "ahocorasick/Contains", func() { allocSinkBool = ac.Contains(acBytes) })
	assertZeroAllocs(t, "ahocorasick/ContainsString", func() { allocSinkBool = ac.ContainsString("xxalphayy") })
	assertZeroAllocs(t, "ahocorasick/Count", func() { allocSinkInt = ac.Count(acBytes) })
	assertZeroAllocs(t, "ahocorasick/CountString", func() { allocSinkInt = ac.CountString("xxalphayy") })
	assertZeroAllocs(t, "ahocorasick/PatternCount", func() { allocSinkInt = ac.PatternCount() })
	assertZeroAllocs(t, "ahocorasick/FindAll", func() {
		for m := range ac.FindAll(acBytes) {
			allocSinkInt = m.Pattern
		}
	})
	assertZeroAllocs(t, "ahocorasick/FindAllString", func() {
		for m := range ac.FindAllString("xxalphayy") {
			allocSinkInt = m.Pattern
		}
	})
	acStart := ac.StartState()
	acHit := acStart
	for i := range len("alpha") {
		acHit = ac.Step(acHit, "alpha"[i])
	}
	assertZeroAllocs(t, "ahocorasick/StartState", func() { allocSinkState = ac.StartState() })
	assertZeroAllocs(t, "ahocorasick/Step", func() { allocSinkState = ac.Step(acHit, 'y') })
	assertZeroAllocs(t, "ahocorasick/HasMatch", func() { allocSinkBool = ac.HasMatch(acHit) })
	assertZeroAllocs(t, "ahocorasick/MatchCount", func() { allocSinkInt = ac.MatchCount(acHit) })
	assertZeroAllocs(t, "ahocorasick/PatternLen", func() { allocSinkInt = ac.PatternLen(0) })
	assertZeroAllocs(t, "ahocorasick/MatchesAt", func() {
		for m := range ac.MatchesAt(acHit, 5) {
			allocSinkInt = m.Pattern
		}
	})

	dq := arraydeque.New[int]()
	dq.PushBack(1)
	dq.PushBack(2)
	assertZeroAllocs(t, "arraydeque/PeekFront", func() { allocSinkInt, allocSinkBool = dq.PeekFront() })
	assertZeroAllocs(t, "arraydeque/PeekBack", func() { allocSinkInt, allocSinkBool = dq.PeekBack() })
	assertZeroAllocs(t, "arraydeque/Get", func() { allocSinkInt = dq.Get(0) })
	assertZeroAllocs(t, "arraydeque/Set", func() { dq.Set(0, 1) })
	assertZeroAllocs(t, "arraydeque/Len", func() { allocSinkInt = dq.Len() })
	assertZeroAllocs(t, "arraydeque/PushPop", func() {
		dq.PushBack(3)
		allocSinkInt, allocSinkBool = dq.PopFront()
	})

	bm := bimap.New[string, int]()
	bm.Set("a", 1)
	bm.Set("b", 2)
	assertZeroAllocs(t, "bimap/Get", func() { allocSinkInt, allocSinkBool = bm.Get("a") })
	assertZeroAllocs(t, "bimap/GetKey", func() { allocSinkString, allocSinkBool = bm.GetKey(1) })
	assertZeroAllocs(t, "bimap/Has", func() { allocSinkBool = bm.Has("a") })
	assertZeroAllocs(t, "bimap/HasValue", func() { allocSinkBool = bm.HasValue(1) })
	assertZeroAllocs(t, "bimap/Len", func() { allocSinkInt = bm.Len() })

	bs := bitset.New()
	bs.SetBit(5)
	bs.SetBit(70)
	assertZeroAllocs(t, "bitset/Has", func() { allocSinkBool = bs.Has(70) })
	assertZeroAllocs(t, "bitset/GetBit", func() { allocSinkBool = bs.GetBit(70) })
	assertZeroAllocs(t, "bitset/Len", func() { allocSinkInt = bs.Len() })
	assertZeroAllocs(t, "bitset/BitLen", func() { allocSinkInt = bs.BitLen() })
	assertZeroAllocs(t, "bitset/First", func() { allocSinkInt, allocSinkBool = bs.First() })
	assertZeroAllocs(t, "bitset/Last", func() { allocSinkInt, allocSinkBool = bs.Last() })
	assertZeroAllocs(t, "bitset/Floor", func() { allocSinkInt, allocSinkBool = bs.Floor(60) })
	assertZeroAllocs(t, "bitset/Ceiling", func() { allocSinkInt, allocSinkBool = bs.Ceiling(60) })
	assertZeroAllocs(t, "bitset/Lower", func() { allocSinkInt, allocSinkBool = bs.Lower(70) })
	assertZeroAllocs(t, "bitset/Higher", func() { allocSinkInt, allocSinkBool = bs.Higher(5) })

	bf := bloom.New[string](128, 0.01)
	bf.Add("alpha")
	bbf := bloom.NewBytes(128, 0.01)
	bbf.AddString("alpha")
	bloomKey := []byte("alpha")
	assertZeroAllocs(t, "bloom/Filter.Has", func() { allocSinkBool = bf.Has("alpha") })
	assertZeroAllocs(t, "bloom/BytesFilter.Has", func() { allocSinkBool = bbf.Has(bloomKey) })
	assertZeroAllocs(t, "bloom/BytesFilter.HasString", func() { allocSinkBool = bbf.HasString("alpha") })

	cm := countmin.NewWithParams(64, 4)
	cm.AddString("alpha", 3)
	cmKey := []byte("alpha")
	assertZeroAllocs(t, "countmin/Estimate", func() { allocSinkUint64 = cm.Estimate(cmKey) })
	assertZeroAllocs(t, "countmin/EstimateString", func() { allocSinkUint64 = cm.EstimateString("alpha") })

	dds := ddsketch.New()
	for i := 1; i <= 64; i++ {
		dds.Add(float64(i))
	}
	ddsOther := dds.Clone()
	assertZeroAllocs(t, "ddsketch/Add", func() { dds.Add(32.0) })
	assertZeroAllocs(t, "ddsketch/AddN", func() { dds.AddN(32.0, 2) })
	assertZeroAllocs(t, "ddsketch/Quantile", func() { allocSinkFloat64, allocSinkBool = dds.Quantile(0.95) })
	assertZeroAllocs(t, "ddsketch/Min", func() { allocSinkFloat64, allocSinkBool = dds.Min() })
	assertZeroAllocs(t, "ddsketch/Max", func() { allocSinkFloat64, allocSinkBool = dds.Max() })
	assertZeroAllocs(t, "ddsketch/Count", func() { allocSinkUint64 = dds.Count() })
	assertZeroAllocs(t, "ddsketch/RelativeAccuracy", func() { allocSinkFloat64 = dds.RelativeAccuracy() })
	assertZeroAllocs(t, "ddsketch/MaxBins", func() { allocSinkInt = dds.MaxBins() })
	assertZeroAllocs(t, "ddsketch/Compatible", func() { allocSinkBool = dds.Compatible(ddsOther) })

	ds := disjointset.New[int]()
	ds.Union(1, 2)
	ds.Add(3)
	assertZeroAllocs(t, "disjointset/Has", func() { allocSinkBool = ds.Has(1) })
	assertZeroAllocs(t, "disjointset/Find", func() { allocSinkInt, allocSinkBool = ds.Find(1) })
	assertZeroAllocs(t, "disjointset/Connected", func() { allocSinkBool = ds.Connected(1, 2) })
	assertZeroAllocs(t, "disjointset/SetSize", func() { allocSinkInt, allocSinkBool = ds.SetSize(1) })
	assertZeroAllocs(t, "disjointset/Len", func() { allocSinkInt = ds.Len() })
	assertZeroAllocs(t, "disjointset/SetCount", func() { allocSinkInt = ds.SetCount() })

	ug := graph.NewUndirected[int]()
	ug.AddEdge(1, 2)
	dg := graph.NewDirected[int]()
	dg.AddEdge(1, 2)
	assertZeroAllocs(t, "graph/HasVertex", func() { allocSinkBool = ug.HasVertex(1) })
	assertZeroAllocs(t, "graph/HasEdge", func() { allocSinkBool = ug.HasEdge(1, 2) })
	assertZeroAllocs(t, "graph/Degree", func() { allocSinkInt, allocSinkBool = ug.Degree(1) })
	assertZeroAllocs(t, "graph/OutDegree", func() { allocSinkInt, allocSinkBool = dg.OutDegree(1) })
	assertZeroAllocs(t, "graph/InDegree", func() { allocSinkInt, allocSinkBool = dg.InDegree(2) })
	assertZeroAllocs(t, "graph/VertexCount", func() { allocSinkInt = ug.VertexCount() })
	assertZeroAllocs(t, "graph/EdgeCount", func() { allocSinkInt = ug.EdgeCount() })

	hr := hashring.New()
	hr.Add("node-a")
	hr.Add("node-b")
	hrKey := []byte("key")
	assertZeroAllocs(t, "hashring/Get", func() { allocSinkString, allocSinkBool = hr.Get("key") })
	assertZeroAllocs(t, "hashring/GetBytes", func() { allocSinkString, allocSinkBool = hr.GetBytes(hrKey) })
	assertZeroAllocs(t, "hashring/Weight", func() { allocSinkInt, allocSinkBool = hr.Weight("node-a") })
	assertZeroAllocs(t, "hashring/Has", func() { allocSinkBool = hr.Has("node-a") })
	assertZeroAllocs(t, "hashring/Len", func() { allocSinkInt = hr.Len() })

	hs := hashset.New[string]()
	hs.AddAll(slices.Values([]string{"a", "b"}))
	assertZeroAllocs(t, "hashset/Has", func() { allocSinkBool = hs.Has("a") })
	assertZeroAllocs(t, "hashset/Len", func() { allocSinkInt = hs.Len() })

	hp := heap.New[int]()
	hp.Push(3)
	hp.Push(1)
	assertZeroAllocs(t, "heap/Peek", func() { allocSinkInt, allocSinkBool = hp.Peek() })
	assertZeroAllocs(t, "heap/Len", func() { allocSinkInt = hp.Len() })

	hl := hll.New(hll.WithPrecision(10))
	hl.AddString("alpha")
	assertZeroAllocs(t, "hll/Count", func() { allocSinkUint64 = hl.Count() })
	assertZeroAllocs(t, "hll/Precision", func() { allocSinkInt = hl.Precision() })

	it := intervaltree.New[int, int]()
	it.Set(1, 10, 42)
	it.Set(20, 30, 7)
	assertZeroAllocs(t, "intervaltree/Get", func() { allocSinkInt, allocSinkBool = it.Get(1, 10) })
	assertZeroAllocs(t, "intervaltree/Has", func() { allocSinkBool = it.Has(1, 10) })
	assertZeroAllocs(t, "intervaltree/HasOverlap", func() { allocSinkBool = it.HasOverlap(5, 12) })
	assertZeroAllocs(t, "intervaltree/Len", func() { allocSinkInt = it.Len() })

	lg := labeledgraph.NewDirected[string, int]()
	lg.AddEdge("a", "b", 5)
	assertZeroAllocs(t, "labeledgraph/HasVertex", func() { allocSinkBool = lg.HasVertex("a") })
	assertZeroAllocs(t, "labeledgraph/HasEdge", func() { allocSinkBool = lg.HasEdge("a", "b") })
	assertZeroAllocs(t, "labeledgraph/Label", func() { allocSinkInt, allocSinkBool = lg.Label("a", "b") })
	assertZeroAllocs(t, "labeledgraph/Directed.Degree", func() { allocSinkInt, allocSinkBool = lg.Degree("a") })
	assertZeroAllocs(t, "labeledgraph/Directed.OutDegree", func() { allocSinkInt, allocSinkBool = lg.OutDegree("a") })
	assertZeroAllocs(t, "labeledgraph/Directed.InDegree", func() { allocSinkInt, allocSinkBool = lg.InDegree("b") })
	assertZeroAllocs(t, "labeledgraph/VertexCount", func() { allocSinkInt = lg.VertexCount() })
	assertZeroAllocs(t, "labeledgraph/EdgeCount", func() { allocSinkInt = lg.EdgeCount() })
	lug := labeledgraph.NewUndirected[string, int]()
	lug.AddEdge("a", "b", 5)
	assertZeroAllocs(t, "labeledgraph/Undirected.HasVertex", func() { allocSinkBool = lug.HasVertex("a") })
	assertZeroAllocs(t, "labeledgraph/Undirected.HasEdge", func() { allocSinkBool = lug.HasEdge("a", "b") })
	assertZeroAllocs(t, "labeledgraph/Undirected.Label", func() { allocSinkInt, allocSinkBool = lug.Label("a", "b") })
	assertZeroAllocs(t, "labeledgraph/Undirected.Degree", func() { allocSinkInt, allocSinkBool = lug.Degree("a") })
	assertZeroAllocs(t, "labeledgraph/Undirected.VertexCount", func() { allocSinkInt = lug.VertexCount() })
	assertZeroAllocs(t, "labeledgraph/Undirected.EdgeCount", func() { allocSinkInt = lug.EdgeCount() })

	lhm := linkedhashmap.NewLRU[int, int](4)
	lhm.Set(1, 10)
	lhm.Set(2, 20)
	lhm.Set(3, 30)
	lhm.Set(4, 40)
	assertZeroAllocs(t, "linkedhashmap/Get", func() { allocSinkInt, allocSinkBool = lhm.Get(1) })
	assertZeroAllocs(t, "linkedhashmap/Peek", func() { allocSinkInt, allocSinkBool = lhm.Peek(1) })
	assertZeroAllocs(t, "linkedhashmap/Has", func() { allocSinkBool = lhm.Has(1) })
	assertZeroAllocs(t, "linkedhashmap/First", func() { allocSinkInt, allocSinkInt, allocSinkBool = lhm.First() })
	assertZeroAllocs(t, "linkedhashmap/Last", func() { allocSinkInt, allocSinkInt, allocSinkBool = lhm.Last() })
	assertZeroAllocs(t, "linkedhashmap/Len", func() { allocSinkInt = lhm.Len() })
	lhmSeq := 100
	assertZeroAllocs(t, "linkedhashmap/SetEvict", func() {
		lhmSeq++
		_, _, allocSinkBool = lhm.SetEvict(lhmSeq, lhmSeq)
	})
	lhmIns := linkedhashmap.New[int, int]()
	lhmIns.Set(1, 10)
	assertZeroAllocs(t, "linkedhashmap/SetDelete", func() {
		lhmIns.Set(2, 20)
		lhmIns.Delete(2)
	})

	lhs := linkedhashset.NewLRU[int](4)
	lhs.Add(1)
	lhs.Add(2)
	lhs.Add(3)
	lhs.Add(4)
	assertZeroAllocs(t, "linkedhashset/Has", func() { allocSinkBool = lhs.Has(1) })
	assertZeroAllocs(t, "linkedhashset/First", func() { allocSinkInt, allocSinkBool = lhs.First() })
	assertZeroAllocs(t, "linkedhashset/Last", func() { allocSinkInt, allocSinkBool = lhs.Last() })
	assertZeroAllocs(t, "linkedhashset/Len", func() { allocSinkInt = lhs.Len() })
	lhsSeq := 100
	assertZeroAllocs(t, "linkedhashset/AddEvict", func() {
		lhsSeq++
		_, allocSinkBool = lhs.AddEvict(lhsSeq)
	})
	lhsIns := linkedhashset.New[int]()
	lhsIns.Add(1)
	assertZeroAllocs(t, "linkedhashset/AddDelete", func() {
		lhsIns.Add(2)
		lhsIns.Delete(2)
	})

	ms := multiset.New[string]()
	ms.AddN("a", 3)
	assertZeroAllocs(t, "multiset/Count", func() { allocSinkInt = ms.Count("a") })
	assertZeroAllocs(t, "multiset/Has", func() { allocSinkBool = ms.Has("a") })
	assertZeroAllocs(t, "multiset/Len", func() { allocSinkInt = ms.Len() })
	assertZeroAllocs(t, "multiset/UniqueLen", func() { allocSinkInt = ms.UniqueLen() })

	pm := prioritymap.New[string, int]()
	pm.Set("a", 1)
	pm.Set("b", 2)
	assertZeroAllocs(t, "prioritymap/Get", func() { allocSinkInt, allocSinkBool = pm.Get("a") })
	assertZeroAllocs(t, "prioritymap/Has", func() { allocSinkBool = pm.Has("a") })
	assertZeroAllocs(t, "prioritymap/Peek", func() { allocSinkString, allocSinkInt, allocSinkBool = pm.Peek() })
	assertZeroAllocs(t, "prioritymap/Len", func() { allocSinkInt = pm.Len() })

	rb := ringbuffer.New[int](4)
	rb.Push(1)
	rb.Push(2)
	rb.Push(3)
	rb.Push(4)
	assertZeroAllocs(t, "ringbuffer/First", func() { allocSinkInt, allocSinkBool = rb.First() })
	assertZeroAllocs(t, "ringbuffer/Last", func() { allocSinkInt, allocSinkBool = rb.Last() })
	assertZeroAllocs(t, "ringbuffer/Get", func() { allocSinkInt = rb.Get(1) })
	assertZeroAllocs(t, "ringbuffer/Len", func() { allocSinkInt = rb.Len() })
	assertZeroAllocs(t, "ringbuffer/Cap", func() { allocSinkInt = rb.Cap() })
	assertZeroAllocs(t, "ringbuffer/PushOverwrite", func() { rb.Push(5) })

	rp := rope.New("hello\nworld\n")
	rpReadBuf := make([]byte, 5)
	assertZeroAllocs(t, "rope/Len", func() { allocSinkInt = rp.Len() })
	assertZeroAllocs(t, "rope/LineCount", func() { allocSinkInt = rp.LineCount() })
	assertZeroAllocs(t, "rope/ByteAt", func() { allocSinkByte = rp.ByteAt(1) })
	assertZeroAllocs(t, "rope/LineStart", func() { allocSinkInt = rp.LineStart(1) })
	assertZeroAllocs(t, "rope/OffsetToLineCol", func() { allocSinkInt, allocSinkInt = rp.OffsetToLineCol(6) })
	assertZeroAllocs(t, "rope/LineColToOffset", func() { allocSinkInt = rp.LineColToOffset(1, 2) })
	assertZeroAllocs(t, "rope/ReadAt", func() { allocSinkInt, _ = rp.ReadAt(rpReadBuf, 3) })
	assertZeroAllocs(t, "rope/SliceSingleLeaf", func() { allocSinkString = rp.Slice(0, 5) })

	tm := treemap.New[string, int]()
	tm.Set("a", 1)
	tm.Set("b", 2)
	assertZeroAllocs(t, "treemap/Get", func() { allocSinkInt, allocSinkBool = tm.Get("a") })
	assertZeroAllocs(t, "treemap/Has", func() { allocSinkBool = tm.Has("a") })
	assertZeroAllocs(t, "treemap/First", func() { allocSinkString, allocSinkInt, allocSinkBool = tm.First() })
	assertZeroAllocs(t, "treemap/Last", func() { allocSinkString, allocSinkInt, allocSinkBool = tm.Last() })
	assertZeroAllocs(t, "treemap/Len", func() { allocSinkInt = tm.Len() })
	assertZeroAllocs(t, "treemap/Floor", func() { allocSinkString, allocSinkInt, allocSinkBool = tm.Floor("b") })
	assertZeroAllocs(t, "treemap/Ceiling", func() { allocSinkString, allocSinkInt, allocSinkBool = tm.Ceiling("a") })
	assertZeroAllocs(t, "treemap/Lower", func() { allocSinkString, allocSinkInt, allocSinkBool = tm.Lower("b") })
	assertZeroAllocs(t, "treemap/Higher", func() { allocSinkString, allocSinkInt, allocSinkBool = tm.Higher("a") })

	ts := treeset.New[string]()
	ts.Add("a")
	ts.Add("b")
	assertZeroAllocs(t, "treeset/Has", func() { allocSinkBool = ts.Has("a") })
	assertZeroAllocs(t, "treeset/First", func() { allocSinkString, allocSinkBool = ts.First() })
	assertZeroAllocs(t, "treeset/Last", func() { allocSinkString, allocSinkBool = ts.Last() })
	assertZeroAllocs(t, "treeset/Len", func() { allocSinkInt = ts.Len() })
	assertZeroAllocs(t, "treeset/Floor", func() { allocSinkString, allocSinkBool = ts.Floor("b") })
	assertZeroAllocs(t, "treeset/Ceiling", func() { allocSinkString, allocSinkBool = ts.Ceiling("a") })
	assertZeroAllocs(t, "treeset/Lower", func() { allocSinkString, allocSinkBool = ts.Lower("b") })
	assertZeroAllocs(t, "treeset/Higher", func() { allocSinkString, allocSinkBool = ts.Higher("a") })

	sm := trie.NewMap[int]()
	sm.Set("alpha", 1)
	ss := trie.NewSet()
	ss.Add("alpha")
	slm := trie.NewSliceMap[byte, int]()
	trieKey := []byte("alpha")
	slm.Set(trieKey, 1)
	sls := trie.NewSliceSet[byte]()
	sls.Add(trieKey)
	assertZeroAllocs(t, "trie/StringMap.Get", func() { allocSinkInt, allocSinkBool = sm.Get("alpha") })
	assertZeroAllocs(t, "trie/StringMap.Has", func() { allocSinkBool = sm.Has("alpha") })
	assertZeroAllocs(t, "trie/StringMap.HasPrefix", func() { allocSinkBool = sm.HasPrefix("al") })
	assertZeroAllocs(t, "trie/StringMap.Len", func() { allocSinkInt = sm.Len() })
	assertZeroAllocs(t, "trie/StringSet.Has", func() { allocSinkBool = ss.Has("alpha") })
	assertZeroAllocs(t, "trie/StringSet.HasPrefix", func() { allocSinkBool = ss.HasPrefix("al") })
	assertZeroAllocs(t, "trie/StringSet.Len", func() { allocSinkInt = ss.Len() })
	assertZeroAllocs(t, "trie/SliceMap.Get", func() { allocSinkInt, allocSinkBool = slm.Get(trieKey) })
	assertZeroAllocs(t, "trie/SliceMap.Has", func() { allocSinkBool = slm.Has(trieKey) })
	assertZeroAllocs(t, "trie/SliceMap.HasPrefix", func() { allocSinkBool = slm.HasPrefix(trieKey[:2]) })
	assertZeroAllocs(t, "trie/SliceMap.Len", func() { allocSinkInt = slm.Len() })
	assertZeroAllocs(t, "trie/SliceSet.Has", func() { allocSinkBool = sls.Has(trieKey) })
	assertZeroAllocs(t, "trie/SliceSet.HasPrefix", func() { allocSinkBool = sls.HasPrefix(trieKey[:2]) })
	assertZeroAllocs(t, "trie/SliceSet.Len", func() { allocSinkInt = sls.Len() })
	assertZeroAllocs(t, "trie/StringMap.LongestPrefixOf", func() { allocSinkString, allocSinkInt, allocSinkBool = sm.LongestPrefixOf("alphabet") })
	assertZeroAllocs(t, "trie/StringSet.LongestPrefixOf", func() { allocSinkString, allocSinkBool = ss.LongestPrefixOf("alphabet") })
	trieQuery := []byte("alphabet")
	assertZeroAllocs(t, "trie/StringMap.GetBytes", func() { allocSinkInt, allocSinkBool = sm.GetBytes(trieKey) })
	assertZeroAllocs(t, "trie/StringMap.HasBytes", func() { allocSinkBool = sm.HasBytes(trieKey) })
	assertZeroAllocs(t, "trie/StringMap.HasPrefixBytes", func() { allocSinkBool = sm.HasPrefixBytes(trieKey[:2]) })
	assertZeroAllocs(t, "trie/StringMap.LongestPrefixOfBytes", func() { _, allocSinkInt, allocSinkBool = sm.LongestPrefixOfBytes(trieQuery) })
	assertZeroAllocs(t, "trie/StringMap.ShortestPrefixOfBytes", func() { _, allocSinkInt, allocSinkBool = sm.ShortestPrefixOfBytes(trieQuery) })
	assertZeroAllocs(t, "trie/StringSet.HasBytes", func() { allocSinkBool = ss.HasBytes(trieKey) })
	assertZeroAllocs(t, "trie/StringSet.HasPrefixBytes", func() { allocSinkBool = ss.HasPrefixBytes(trieKey[:2]) })
	assertZeroAllocs(t, "trie/StringSet.LongestPrefixOfBytes", func() { _, allocSinkBool = ss.LongestPrefixOfBytes(trieQuery) })
	assertZeroAllocs(t, "trie/StringSet.ShortestPrefixOfBytes", func() { _, allocSinkBool = ss.ShortestPrefixOfBytes(trieQuery) })
	// SliceMap.LongestPrefixOf and SliceSet.LongestPrefixOf intentionally allocate
	// a defensive copy of the matched prefix slice so callers cannot alias query.
}
