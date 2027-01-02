package workload_test

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"testing"

	"github.com/lock14/collections/arraydeque"
	"github.com/lock14/collections/bimap"
	"github.com/lock14/collections/bitset"
	"github.com/lock14/collections/bloom"
	"github.com/lock14/collections/countmin"
	"github.com/lock14/collections/ddsketch"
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
		m.Set(i, p)
	}
	peakMem := forceGC()
	peak := heapDelta(peakMem.HeapAlloc, base.HeapAlloc)

	for i := 0; i < peakCount-keepCount; i++ {
		m.Delete(i)
	}
	afterMem := forceGC()
	retained := heapDelta(afterMem.HeapAlloc, base.HeapAlloc)
	runtime.KeepAlive(m)

	t.Logf("retained_B_per_live=%.1f", float64(retained)/float64(keepCount))
	assertMemoryReclaimed(t, peak, retained, 50.0)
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
	// Prebuild strictly unseen keys so every AllocsPerRun call triggers
	// eviction.
	evictKeys := make([]string, evictRuns*2)
	for i := range evictKeys {
		evictKeys[i] = fmt.Sprintf("evict:%06d", i)
	}
	trace := buildZipfTrace(keyCount, ops, 11)

	m := linkedhashmap.NewLRU[string, sessionPayload](
		capLimit,
		linkedhashmap.WithCapacity(capLimit),
	)
	for i := 0; i < capLimit; i++ {
		m.Set(keys[i], sessionPayload{UserID: keys[i], TenantID: "acme"})
	}
	warmup := forceGC()

	for _, idx := range trace {
		k := keys[idx]
		if _, ok := m.Get(k); !ok {
			m.Set(k, sessionPayload{UserID: k, TenantID: "acme"})
		}
	}
	after := forceGC()

	evictIdx := 0
	allocs := testing.AllocsPerRun(evictRuns, func() {
		k := evictKeys[evictIdx]
		evictIdx++
		m.Set(k, sessionPayload{UserID: k, TenantID: "acme"})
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
					d.PushBack(p)
				}
				peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				for i := 0; i < peakCount-keepCount; i++ {
					_, _ = d.PopFront()
				}
				retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				runtime.KeepAlive(d)
				return peak, retained
			},
		},
		{
			name: "heap",
			run: func() (uint64, uint64) {
				base := forceGC()
				h := heap.NewFunc[*sessionPayload](func(a, b *sessionPayload) int {
					return int(a.Data[0]) - int(b.Data[0])
				})
				for i := 0; i < peakCount; i++ {
					p := &sessionPayload{}
					p.Data[0] = byte(i)
					h.Push(p)
				}
				peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				for i := 0; i < peakCount-keepCount; i++ {
					_, _ = h.Pop()
				}
				retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				runtime.KeepAlive(h)
				return peak, retained
			},
		},
		{
			name: "prioritymap",
			run: func() (uint64, uint64) {
				base := forceGC()
				p := prioritymap.New[*sessionPayload, int]()
				for i := 0; i < peakCount; i++ {
					v := &sessionPayload{}
					v.Data[0] = byte(i)
					p.Set(v, i)
				}
				peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				for i := 0; i < peakCount-keepCount; i++ {
					_, _, _ = p.Pop()
				}
				retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				runtime.KeepAlive(p)
				return peak, retained
			},
		},
		{
			name: "ringbuffer",
			run: func() (uint64, uint64) {
				base := forceGC()
				r := ringbuffer.New[*sessionPayload](peakCount)
				for i := 0; i < peakCount; i++ {
					v := &sessionPayload{}
					v.Data[0] = byte(i)
					_, _ = r.Push(v)
				}
				peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				for i := 0; i < peakCount-keepCount; i++ {
					_, _ = r.PopFront()
				}
				retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				runtime.KeepAlive(r)
				return peak, retained
			},
		},
		{
			name: "treemap",
			run: func() (uint64, uint64) {
				base := forceGC()
				m := treemap.New[int, *sessionPayload]()
				for i := 0; i < peakCount; i++ {
					v := &sessionPayload{}
					v.Data[0] = byte(i)
					m.Set(i, v)
				}
				peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				for i := 0; i < peakCount-keepCount; i++ {
					m.Delete(i)
				}
				retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				runtime.KeepAlive(m)
				return peak, retained
			},
		},
		{
			name: "treeset",
			run: func() (uint64, uint64) {
				base := forceGC()
				ptrs := make([]*sessionPayload, peakCount)
				for i := 0; i < peakCount; i++ {
					v := &sessionPayload{UserID: fmt.Sprintf("u%06d", i)}
					v.Data[0] = byte(i)
					ptrs[i] = v
				}
				s := treeset.NewFunc[*sessionPayload](func(a, b *sessionPayload) int {
					return strings.Compare(a.UserID, b.UserID)
				})
				for i := 0; i < peakCount; i++ {
					s.Add(ptrs[i])
				}
				peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				for i := 0; i < peakCount-keepCount; i++ {
					s.Delete(ptrs[i])
					ptrs[i] = nil
				}
				retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				runtime.KeepAlive(s)
				runtime.KeepAlive(ptrs)
				return peak, retained
			},
		},
		{
			name: "intervaltree",
			run: func() (uint64, uint64) {
				base := forceGC()
				tr := intervaltree.New[int, *sessionPayload]()
				for i := 0; i < peakCount; i++ {
					v := &sessionPayload{}
					v.Data[0] = byte(i)
					tr.Set(i*2, i*2+1, v)
				}
				peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				for i := 0; i < peakCount-keepCount; i++ {
					tr.Delete(i*2, i*2+1)
				}
				retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				runtime.KeepAlive(tr)
				return peak, retained
			},
		},
		{
			name: "trie",
			run: func() (uint64, uint64) {
				base := forceGC()
				m := trie.NewMap[*sessionPayload]()
				for i := 0; i < peakCount; i++ {
					v := &sessionPayload{}
					v.Data[0] = byte(i)
					m.Set(fmt.Sprintf("k/%06d", i), v)
				}
				peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				for i := 0; i < peakCount-keepCount; i++ {
					m.Delete(fmt.Sprintf("k/%06d", i))
				}
				retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				runtime.KeepAlive(m)
				return peak, retained
			},
		},
		{
			name: "hashset",
			run: func() (uint64, uint64) {
				base := forceGC()
				s := hashset.New[*sessionPayload]()
				ptrs := make([]*sessionPayload, peakCount)
				for i := 0; i < peakCount; i++ {
					v := &sessionPayload{}
					v.Data[0] = byte(i)
					ptrs[i] = v
					s.Add(v)
				}
				peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				for i := 0; i < peakCount-keepCount; i++ {
					s.Delete(ptrs[i])
					ptrs[i] = nil
				}
				retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				runtime.KeepAlive(s)
				runtime.KeepAlive(ptrs)
				return peak, retained
			},
		},
		{
			name: "bimap",
			run: func() (uint64, uint64) {
				base := forceGC()
				m := bimap.New[int, *sessionPayload]()
				for i := 0; i < peakCount; i++ {
					v := &sessionPayload{}
					v.Data[0] = byte(i)
					m.Set(i, v)
				}
				peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				for i := 0; i < peakCount-keepCount; i++ {
					m.Delete(i)
				}
				retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				runtime.KeepAlive(m)
				return peak, retained
			},
		},
		{
			name: "multiset",
			run: func() (uint64, uint64) {
				base := forceGC()
				s := multiset.New[*sessionPayload]()
				ptrs := make([]*sessionPayload, peakCount)
				for i := 0; i < peakCount; i++ {
					v := &sessionPayload{}
					v.Data[0] = byte(i)
					ptrs[i] = v
					s.Add(v)
				}
				peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				for i := 0; i < peakCount-keepCount; i++ {
					s.Delete(ptrs[i])
					ptrs[i] = nil
				}
				retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
				runtime.KeepAlive(s)
				runtime.KeepAlive(ptrs)
				return peak, retained
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			peak, retained := tc.run()
			assertMemoryReclaimed(t, peak, retained, 33.4)
		})
	}
}

func TestTrie_URLMemoryFootprint(t *testing.T) {
	const urlCount = 20000

	urls := buildRealisticURLs(urlCount, 42)
	base := forceGC()

	m := trie.NewMap[int]()
	for i, u := range urls {
		m.Set(u, i)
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
		m.Set([]int{i}, i)
	}
	ninth := []int{8}

	allocs := testing.AllocsPerRun(500, func() {
		m.Set(ninth, 8)
		m.Delete(ninth)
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
		m := treemap.New[int64, recordPayload]()
		for j := int64(0); j < 3; j++ {
			m.Set(j, recordPayload{ID: j})
		}
		maps[i] = m
	}
	after := forceGC()
	liveBytes := heapDelta(after.HeapAlloc, base.HeapAlloc)
	runtime.KeepAlive(maps)

	bytesPerMap := float64(liveBytes) / float64(instanceCount)
	t.Logf("total_MiB=%.2f bytes_per_map=%.1f bytes_per_entry=%.1f",
		float64(liveBytes)/(1024*1024),
		bytesPerMap,
		float64(liveBytes)/float64(instanceCount*3),
	)
	if maps[0].Len() != 3 {
		t.Fatalf("expected 3 entries per map, got %d", maps[0].Len())
	}
	if liveBytes == 0 {
		t.Fatal("expected non-zero live heap allocation")
	}
	if bytesPerMap > 16384 {
		t.Errorf("TreeMap uses %.1f B/map (exceeds 16384 B/map threshold)", bytesPerMap)
	}
}

func TestTreeMap_GCScanCost(t *testing.T) {
	const elemCount = 50000

	measureVariant := func(name string, maxBytesPerElem float64, build func() any) {
		base := forceGC()
		holder := build()
		after := forceGC()
		liveBytes := heapDelta(after.HeapAlloc, base.HeapAlloc)
		gcScan := measureGCScan(holder, 5)
		runtime.KeepAlive(holder)
		bytesPerElem := float64(liveBytes) / float64(elemCount)
		t.Logf("variant=%s live_MiB=%.2f bytes_per_elem=%.1f gc_ms_per_cycle=%.3f",
			name,
			float64(liveBytes)/(1024*1024),
			bytesPerElem,
			float64(gcScan.Microseconds())/1000.0,
		)
		if liveBytes == 0 {
			t.Fatalf("variant %s allocated 0 live bytes", name)
		}
		if maxBytesPerElem > 0 && bytesPerElem > maxBytesPerElem {
			t.Errorf("variant %s uses %.1f B/elem (exceeds %.1f B/elem threshold)", name, bytesPerElem, maxBytesPerElem)
		}
	}

	measureVariant("default_degree", 96, func() any {
		m := treemap.New[int, int]()
		for i := 0; i < elemCount; i++ {
			m.Set(i, i)
		}
		return m
	})
	measureVariant("noscan_slice_baseline", 0, func() any {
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

	g := labeledgraph.NewDirected[int, float64](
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

func TestBloom_URLMemoryFootprint(t *testing.T) {
	const (
		urlCount   = 20000
		probeCount = 10000
	)

	urls := buildRealisticURLs(urlCount, 42)
	base := forceGC()
	f := bloom.New[string](urlCount, 0.01)
	for _, u := range urls {
		f.Add(u)
	}
	after := forceGC()
	liveBytes := heapDelta(after.HeapAlloc, base.HeapAlloc)
	gcScan := measureGCScan(f, 5)
	bytesPerKey := float64(liveBytes) / float64(urlCount)

	for _, u := range urls {
		if !f.Has(u) {
			t.Fatalf("false negative for %q", u)
		}
	}

	fps := 0
	for i := range probeCount {
		if f.Has(fmt.Sprintf("/unseen/path/%06d", i)) {
			fps++
		}
	}
	fpr := float64(fps) / float64(probeCount)
	runtime.KeepAlive(urls)
	runtime.KeepAlive(f)

	t.Logf("live_MiB=%.4f bytes_per_key=%.2f gc_ms_per_cycle=%.3f empirical_fpr=%.4f",
		float64(liveBytes)/(1024*1024),
		bytesPerKey,
		float64(gcScan.Microseconds())/1000.0,
		fpr,
	)
	if bytesPerKey >= 2.0 {
		t.Errorf("Bloom filter uses %.2f B/key (exceeds 2.0 B/key threshold)", bytesPerKey)
	}
	if fpr >= 0.025 {
		t.Errorf("Bloom empirical FPR %.4f exceeds 0.025 threshold", fpr)
	}
}

func TestBloom_BytesFilterMemoryAndRoundTrip(t *testing.T) {
	const (
		urlCount   = 20000
		probeCount = 10000
	)
	urls := buildRealisticURLs(urlCount, 77)
	f := bloom.NewBytes(urlCount, 0.01)
	for _, u := range urls {
		f.AddString(u)
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary failed: %v", err)
	}
	var decoded bloom.BytesFilter
	if err := decoded.UnmarshalBinary(raw); err != nil {
		t.Fatalf("UnmarshalBinary failed: %v", err)
	}
	for _, u := range urls {
		if !decoded.HasString(u) {
			t.Fatalf("false negative after roundtrip for %q", u)
		}
	}
	fps := 0
	for i := range probeCount {
		if decoded.HasString(fmt.Sprintf("/unseen/bytes/%06d", i)) {
			fps++
		}
	}
	fpr := float64(fps) / float64(probeCount)
	bytesPerKey := float64(len(raw)) / float64(urlCount)
	t.Logf("wire_bytes=%d bytes_per_key=%.2f empirical_fpr=%.4f", len(raw), bytesPerKey, fpr)
	if bytesPerKey >= 2.0 {
		t.Errorf("BytesFilter wire size %.2f B/key exceeds 2.0 threshold", bytesPerKey)
	}
	if fpr >= 0.025 {
		t.Errorf("BytesFilter empirical FPR %.4f exceeds 0.025 threshold", fpr)
	}
}

func TestRope_LargeDeleteReclamation(t *testing.T) {
	const chunks = 4000
	measureRetention(t, func() *rope.Rope {
		r := rope.New("")
		chunk := strings.Repeat("abcdefghij", 20) + "\n"
		for range chunks {
			r.Insert(r.Len(), chunk)
		}
		return r
	}, func(r *rope.Rope) {
		r.Delete(0, r.Len()-200)
	}, 15.0)
}

func TestRope_LargeDeleteFromSingleBigString(t *testing.T) {
	measureRetention(t, func() *rope.Rope {
		baseStr := strings.Repeat("0123456789abcdef\n", 65536) // ~1.1 MiB
		r := rope.New(baseStr)
		baseStr = ""
		_ = baseStr
		return r
	}, func(r *rope.Rope) {
		r.Delete(0, r.Len()-128)
	}, 15.0)
}

func TestRope_LargeDocMemoryAndGCScan(t *testing.T) {
	doc := strings.Repeat("package main\nfunc handler(id int) int { return id * 2 }\n", 18000)
	base := forceGC()
	r := rope.New(doc)
	after := forceGC()
	liveBytes := heapDelta(after.HeapAlloc, base.HeapAlloc)
	liveObjs := heapDelta(after.HeapObjects, base.HeapObjects)
	gcScan := measureGCScan(r, 5)
	runtime.KeepAlive(doc)

	overhead := float64(liveBytes) / float64(len(doc))
	objsPerKiB := float64(liveObjs) / (float64(len(doc)) / 1024.0)
	t.Logf("live_MiB=%.2f overhead_ratio=%.2f objs_per_kib=%.2f gc_ms_per_cycle=%.3f",
		float64(liveBytes)/(1024*1024),
		overhead,
		objsPerKiB,
		float64(gcScan.Microseconds())/1000.0,
	)
	if liveBytes == 0 {
		t.Fatal("expected non-zero live heap allocation")
	}
	if overhead >= 1.35 {
		t.Errorf("Rope overhead ratio %.2f exceeds 1.35 threshold", overhead)
	}
}

func TestRope_ManySmallInstances(t *testing.T) {
	const instanceCount = 5000
	sample := "0123456789abcdef0123456789abcdef" // 32 bytes

	base := forceGC()
	ropes := make([]*rope.Rope, instanceCount)
	for i := range ropes {
		ropes[i] = rope.New(sample)
	}
	after := forceGC()
	liveBytes := heapDelta(after.HeapAlloc, base.HeapAlloc)
	runtime.KeepAlive(ropes)

	bytesPerRope := float64(liveBytes) / float64(instanceCount)
	t.Logf("total_MiB=%.2f bytes_per_rope=%.1f",
		float64(liveBytes)/(1024*1024),
		bytesPerRope,
	)
	if liveBytes == 0 {
		t.Fatal("expected non-zero live heap allocation")
	}
	if bytesPerRope >= 512 {
		t.Errorf("small Rope uses %.1f B/rope (exceeds 512 B/rope threshold)", bytesPerRope)
	}
}

func TestHLL_And_CountMin_Accuracy(t *testing.T) {
	const distinct = 10000
	h := hll.New(hll.WithPrecision(14))
	cm := countmin.New(0.005, 0.01)
	for i := range distinct {
		k := fmt.Sprintf("event-%06d", i)
		h.AddString(k)
		cm.AddString(k, 1)
	}
	cm.AddString("hot-event", 250)
	h.AddString("hot-event")

	gotCard := float64(h.Count())
	relErr := math.Abs(gotCard-float64(distinct+1)) / float64(distinct+1)
	t.Logf("hll_count=%d expected=%d rel_err=%.4f", h.Count(), distinct+1, relErr)
	if relErr >= 0.05 {
		t.Errorf("HLL relative error %.4f exceeds 0.05 threshold", relErr)
	}
	wantTotal := uint64(distinct + 250)
	if cm.Total() != wantTotal {
		t.Errorf("CountMin Total() = %d, want %d", cm.Total(), wantTotal)
	}
	maxOverEst := uint64(math.Ceil(0.005 * float64(cm.Total())))
	hotEst := cm.EstimateString("hot-event")
	coldEst := cm.EstimateString("cold-unseen-event")
	t.Logf("countmin_hot_est=%d cold_est=%d max_over_est=%d total=%d", hotEst, coldEst, maxOverEst, cm.Total())
	if hotEst < 250 {
		t.Errorf("CountMin undercounted hot-event: got %d, want >= 250", hotEst)
	}
	if hotEst > 250+maxOverEst {
		t.Errorf("CountMin overestimated hot-event: got %d, want <= %d", hotEst, 250+maxOverEst)
	}
	if coldEst > maxOverEst {
		t.Errorf("CountMin overestimated unseen key: got %d, want <= %d", coldEst, maxOverEst)
	}
}

func TestDDSketch_AccuracyAndBounds(t *testing.T) {
	const samples = 20000
	s := ddsketch.New(ddsketch.WithRelativeAccuracy(0.01), ddsketch.WithMaxBins(2048))
	for i := 1; i <= samples; i++ {
		s.Add(float64(i))
	}
	if s.Count() != samples {
		t.Fatalf("ddsketch Count = %d, want %d", s.Count(), samples)
	}
	p99, ok := s.Quantile(0.99)
	if !ok {
		t.Fatal("ddsketch Quantile(0.99) returned ok=false")
	}
	want := math.Floor(0.99*float64(samples-1)) + 1
	relErr := math.Abs(p99-want) / want
	t.Logf("ddsketch_p99=%.2f want=%.2f rel_err=%.5f", p99, want, relErr)
	if relErr > 0.011 {
		t.Errorf("ddsketch p99 relative error %.5f exceeds 0.011", relErr)
	}
}

func TestLinkedHashSet_SpikeAndDrain(t *testing.T) {
	const (
		peakCount = 20000
		keepCount = 200
	)
	measureRetention(t, func() *linkedhashset.LinkedHashSet[int] {
		s := linkedhashset.New[int]()
		for i := range peakCount {
			s.Add(i)
		}
		return s
	}, func(s *linkedhashset.LinkedHashSet[int]) {
		for range peakCount - keepCount {
			_, _ = s.PopFirst()
		}
	}, 15.0)
}

func TestLabeledGraph_CompactionReclamation(t *testing.T) {
	const (
		peakVerts = 10000
		keepVerts = 100
	)
	t.Run("Directed", func(t *testing.T) {
		measureRetention(t, func() *labeledgraph.Directed[int, int] {
			g := labeledgraph.NewDirected[int, int]()
			for i := range peakVerts {
				g.AddEdge(i, (i+1)%peakVerts, i)
			}
			return g
		}, func(g *labeledgraph.Directed[int, int]) {
			for i := keepVerts; i < peakVerts; i++ {
				g.DeleteVertex(i)
			}
		}, 15.0)
	})
	t.Run("Undirected", func(t *testing.T) {
		measureRetention(t, func() *labeledgraph.Undirected[int, int] {
			g := labeledgraph.NewUndirected[int, int]()
			for i := range peakVerts {
				g.AddEdge(i, (i+1)%peakVerts, i)
			}
			return g
		}, func(g *labeledgraph.Undirected[int, int]) {
			for i := keepVerts; i < peakVerts; i++ {
				g.DeleteVertex(i)
			}
		}, 15.0)
	})
}
