package workload_test

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/lock14/collections/arraydeque"
	"github.com/lock14/collections/arraylist"
	"github.com/lock14/collections/bitset"
	"github.com/lock14/collections/hashset"
	"github.com/lock14/collections/heap"
	"github.com/lock14/collections/labeledgraph"
	"github.com/lock14/collections/linkedhashmap"
	"github.com/lock14/collections/linkedlist"
	"github.com/lock14/collections/treemap"
	"github.com/lock14/collections/trie"
)

func TestLinkedHashMap_SpikeAndDrain(t *testing.T) {
	const (
		peakCount = 20000
		keepCount = 200
	)

	base := forceGC()
	m := linkedhashmap.New[int, sessionPayload]()
	for i := 0; i < peakCount; i++ {
		var p sessionPayload
		p.Data[0] = byte(i)
		m.Put(i, p)
	}
	peakMem := forceGC()
	peak := heapDelta(peakMem.HeapAlloc, base.HeapAlloc)

	for i := 0; i < peakCount-keepCount; i++ {
		m.Remove(i)
	}
	afterMem := forceGC()
	retained := heapDelta(afterMem.HeapAlloc, base.HeapAlloc)
	runtime.KeepAlive(m)

	var retainedPct float64
	if peak > 0 {
		retainedPct = float64(retained) * 100 / float64(peak)
	}
	t.Logf("peak_MiB=%.2f retained_MiB=%.2f retained_pct=%.1f%% retained_B_per_live=%.1f",
		float64(peak)/(1024*1024),
		float64(retained)/(1024*1024),
		retainedPct,
		float64(retained)/float64(keepCount),
	)
	if peak > 0 && retained > peak/2 {
		t.Errorf("retained heap %.2f MiB (%.1f%%) exceeds 50%% of peak %.2f MiB after draining 99%% of entries",
			float64(retained)/(1024*1024), retainedPct, float64(peak)/(1024*1024))
	}
}

func TestLinkedHashMap_BoundedLRU_SteadyState(t *testing.T) {
	const (
		capLimit  = 5000
		keyCount  = 10000
		evictRuns = 500
		ops       = 50000
	)

	keys := make([]string, keyCount)
	for i := range keys {
		keys[i] = fmt.Sprintf("session:%06d", i)
	}
	// Prebuild strictly unseen keys so every AllocsPerRun call triggers eviction.
	evictKeys := make([]string, evictRuns*2)
	for i := range evictKeys {
		evictKeys[i] = fmt.Sprintf("evict:%06d", i)
	}
	trace := buildZipfTrace(keyCount, ops, 11)

	m := linkedhashmap.New[string, sessionPayload](
		linkedhashmap.WithMaxElements(capLimit),
		linkedhashmap.WithAccessOrder(),
		linkedhashmap.WithCapacity(capLimit),
	)
	for i := 0; i < capLimit; i++ {
		m.Put(keys[i], sessionPayload{UserID: keys[i], TenantID: "acme"})
	}
	warmup := forceGC()

	for _, idx := range trace {
		k := keys[idx]
		if _, ok := m.Get(k); !ok {
			m.Put(k, sessionPayload{UserID: k, TenantID: "acme"})
		}
	}
	after := forceGC()

	evictIdx := 0
	allocs := testing.AllocsPerRun(evictRuns, func() {
		k := evictKeys[evictIdx]
		evictIdx++
		m.Put(k, sessionPayload{UserID: k, TenantID: "acme"})
	})
	runtime.KeepAlive(m)
	runtime.KeepAlive(keys)
	runtime.KeepAlive(evictKeys)
	runtime.KeepAlive(trace)

	t.Logf("warmup_MiB=%.2f after_MiB=%.2f evict_allocs_per_op=%.2f",
		float64(warmup.HeapAlloc)/(1024*1024),
		float64(after.HeapAlloc)/(1024*1024),
		allocs,
	)
	if allocs > 0.1 {
		t.Errorf("bounded LRU eviction allocated %.2f allocs/op (expected 0)", allocs)
	}
}

func TestPointerReclamation_OnDrain(t *testing.T) {
	const (
		peakCount = 20000
		keepCount = 200
	)

	cases := []struct {
		name string
		run  func() (peak, retained uint64)
	}{
		{
			name: "arraydeque",
			run: func() (uint64, uint64) {
				base := forceGC()
				d := arraydeque.New[*sessionPayload]()
				for i := 0; i < peakCount; i++ {
					p := &sessionPayload{}
					p.Data[0] = byte(i)
					d.AddBack(p)
				}
				peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				for i := 0; i < peakCount-keepCount; i++ {
					_ = d.RemoveFront()
				}
				retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				runtime.KeepAlive(d)
				return peak, retained
			},
		},
		{
			name: "arraylist",
			run: func() (uint64, uint64) {
				base := forceGC()
				l := arraylist.New[*sessionPayload]()
				for i := 0; i < peakCount; i++ {
					p := &sessionPayload{}
					p.Data[0] = byte(i)
					l.Add(p)
				}
				peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				for i := 0; i < peakCount-keepCount; i++ {
					_ = l.Remove()
				}
				retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				runtime.KeepAlive(l)
				return peak, retained
			},
		},
		{
			name: "heap",
			run: func() (uint64, uint64) {
				base := forceGC()
				h := heap.New[*sessionPayload](heap.WithComparator(func(a, b *sessionPayload) int {
					return int(a.Data[0]) - int(b.Data[0])
				}))
				for i := 0; i < peakCount; i++ {
					p := &sessionPayload{}
					p.Data[0] = byte(i)
					h.Add(p)
				}
				peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				for i := 0; i < peakCount-keepCount; i++ {
					_ = h.Remove()
				}
				retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				runtime.KeepAlive(h)
				return peak, retained
			},
		},
		{
			name: "linkedlist",
			run: func() (uint64, uint64) {
				base := forceGC()
				l := linkedlist.New[*sessionPayload]()
				for i := 0; i < peakCount; i++ {
					p := &sessionPayload{}
					p.Data[0] = byte(i)
					l.AddBack(p)
				}
				peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				for i := 0; i < peakCount-keepCount; i++ {
					_ = l.RemoveFront()
				}
				retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				runtime.KeepAlive(l)
				return peak, retained
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			peak, retained := tc.run()
			var pct float64
			if peak > 0 {
				pct = float64(retained) * 100 / float64(peak)
			}
			t.Logf("peak_MiB=%.2f retained_MiB=%.2f retained_pct=%.1f%%",
				float64(peak)/(1024*1024),
				float64(retained)/(1024*1024),
				pct,
			)
			if peak > 0 && retained > peak/2 {
				t.Errorf("%s retained %.2f MiB (%.1f%%) of peak %.2f MiB after draining 99%% of pointers",
					tc.name, float64(retained)/(1024*1024), pct, float64(peak)/(1024*1024))
			}
		})
	}
}

func TestTrie_URLMemoryFootprint(t *testing.T) {
	const urlCount = 20000

	urls := buildRealisticURLs(urlCount, 42)
	base := forceGC()

	m := trie.NewMap[int]()
	for i, u := range urls {
		m.Put(u, i)
	}
	after := forceGC()
	liveBytes := heapDelta(after.HeapAlloc, base.HeapAlloc)
	liveObjs := heapDelta(after.HeapObjects, base.HeapObjects)
	gcScan := measureGCScan(m, 5)
	runtime.KeepAlive(urls)

	bytesPerKey := float64(liveBytes) / float64(urlCount)
	objsPerKey := float64(liveObjs) / float64(urlCount)
	t.Logf("live_MiB=%.2f bytes_per_key=%.1f objects_per_key=%.2f gc_ms_per_cycle=%.3f",
		float64(liveBytes)/(1024*1024),
		bytesPerKey,
		objsPerKey,
		float64(gcScan.Microseconds())/1000.0,
	)
	if bytesPerKey > 1024 {
		t.Errorf("URL trie uses %.1f B/key (exceeds 1024 B/key threshold)", bytesPerKey)
	}
}

func TestTrie_SliceMapBoundaryOscillation(t *testing.T) {
	m := trie.NewSliceMap[int, int]()
	for i := 0; i < 8; i++ {
		m.Put([]int{i}, i)
	}
	ninth := []int{8}

	allocs := testing.AllocsPerRun(500, func() {
		m.Put(ninth, 8)
		m.Remove(ninth)
	})
	runtime.KeepAlive(m)

	t.Logf("oscillation_allocs_per_op=%.2f", allocs)
	if allocs > 2.5 {
		t.Errorf("SliceMap 8<->9 boundary oscillation allocates %.2f allocs/op (threshold 2.5)", allocs)
	}
}

func TestTreeMap_ManySmallInstances(t *testing.T) {
	const instanceCount = 5000

	base := forceGC()
	maps := make([]*treemap.TreeMap[int64, recordPayload], instanceCount)
	for i := range maps {
		m := treemap.NewOrdered[int64, recordPayload]()
		for j := int64(0); j < 3; j++ {
			m.Put(j, recordPayload{ID: j})
		}
		maps[i] = m
	}
	after := forceGC()
	liveBytes := heapDelta(after.HeapAlloc, base.HeapAlloc)
	runtime.KeepAlive(maps)

	t.Logf("total_MiB=%.2f bytes_per_map=%.1f bytes_per_entry=%.1f",
		float64(liveBytes)/(1024*1024),
		float64(liveBytes)/float64(instanceCount),
		float64(liveBytes)/float64(instanceCount*3),
	)
}

func TestTreeMap_GCScanCost(t *testing.T) {
	const elemCount = 50000

	measureVariant := func(name string, build func() any) {
		base := forceGC()
		holder := build()
		after := forceGC()
		liveBytes := heapDelta(after.HeapAlloc, base.HeapAlloc)
		gcScan := measureGCScan(holder, 5)
		runtime.KeepAlive(holder)
		t.Logf("variant=%s live_MiB=%.2f bytes_per_elem=%.1f gc_ms_per_cycle=%.3f",
			name,
			float64(liveBytes)/(1024*1024),
			float64(liveBytes)/float64(elemCount),
			float64(gcScan.Microseconds())/1000.0,
		)
	}

	measureVariant("default_degree", func() any {
		m := treemap.NewOrdered[int, int]()
		for i := 0; i < elemCount; i++ {
			m.Put(i, i)
		}
		return m
	})
	measureVariant("degree_16", func() any {
		m := treemap.NewOrdered[int, int](treemap.WithDegree[int](16))
		for i := 0; i < elemCount; i++ {
			m.Put(i, i)
		}
		return m
	})
	measureVariant("noscan_slice_baseline", func() any {
		type pair struct {
			k int
			v int
		}
		s := make([]pair, elemCount)
		for i := range s {
			s[i] = pair{k: i, v: i}
		}
		return s
	})
}

func TestBitSet_DenseMemoryFootprint(t *testing.T) {
	const (
		elemCount = 50000
		domain    = 100000
	)

	base := forceGC()
	bs := bitset.New()
	for i := 0; i < domain; i += 2 {
		bs.Add(i)
	}
	bsAfter := forceGC()
	bsBytes := heapDelta(bsAfter.HeapAlloc, base.HeapAlloc)
	bsGC := measureGCScan(bs, 5)
	bsPerElem := float64(bsBytes) / float64(elemCount)
	t.Logf("variant=bitset live_MiB=%.4f bytes_per_elem=%.2f gc_ms_per_cycle=%.3f",
		float64(bsBytes)/(1024*1024),
		bsPerElem,
		float64(bsGC.Microseconds())/1000.0,
	)

	base = forceGC()
	hs := hashset.New[int]()
	for i := 0; i < domain; i += 2 {
		hs.Add(i)
	}
	hsAfter := forceGC()
	hsBytes := heapDelta(hsAfter.HeapAlloc, base.HeapAlloc)
	hsGC := measureGCScan(hs, 5)
	runtime.KeepAlive(hs)
	t.Logf("variant=hashset live_MiB=%.4f bytes_per_elem=%.2f gc_ms_per_cycle=%.3f",
		float64(hsBytes)/(1024*1024),
		float64(hsBytes)/float64(elemCount),
		float64(hsGC.Microseconds())/1000.0,
	)

	if bsPerElem > 4.0 {
		t.Errorf("BitSet uses %.2f B/elem on dense IDs (exceeds 4.0 B/elem threshold)", bsPerElem)
	}
}

func TestLabeledGraph_DAGMemoryFootprint(t *testing.T) {
	const (
		numNodes = 20000
		numEdges = 40000
	)

	edges := buildPowerLawDAG(numNodes, numEdges, 99)
	base := forceGC()

	g := labeledgraph.New[int, float64](
		labeledgraph.WithDirected(),
		labeledgraph.WithCapacity(numNodes),
	)
	for i := 0; i < numNodes; i++ {
		g.AddVertex(i)
	}
	for _, e := range edges {
		g.AddEdge(e[0], e[1], 1.0)
	}
	after := forceGC()
	liveBytes := heapDelta(after.HeapAlloc, base.HeapAlloc)
	liveObjs := heapDelta(after.HeapObjects, base.HeapObjects)
	gcScan := measureGCScan(g, 5)
	runtime.KeepAlive(edges)

	objsPerNode := float64(liveObjs) / float64(numNodes)
	t.Logf("live_MiB=%.2f bytes_per_node=%.1f objects_per_node=%.2f gc_ms_per_cycle=%.3f",
		float64(liveBytes)/(1024*1024),
		float64(liveBytes)/float64(numNodes),
		objsPerNode,
		float64(gcScan.Microseconds())/1000.0,
	)
	if objsPerNode > 2.5 {
		t.Errorf("DAG uses %.2f objects/node (exceeds 2.5; check lazy adjacency maps)", objsPerNode)
	}
}
