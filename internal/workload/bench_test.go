package workload_test

import (
	"fmt"
	"runtime"
	"strings"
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
	"github.com/lock14/collections/hashring"
	"github.com/lock14/collections/hashset"
	"github.com/lock14/collections/heap"
	"github.com/lock14/collections/hll"
	"github.com/lock14/collections/intervaltree"
	"github.com/lock14/collections/labeledgraph"
	"github.com/lock14/collections/linkedhashmap"
	"github.com/lock14/collections/multiset"
	"github.com/lock14/collections/prioritymap"
	"github.com/lock14/collections/ringbuffer"
	"github.com/lock14/collections/rope"
	"github.com/lock14/collections/treemap"
	"github.com/lock14/collections/trie"
)

var (
	benchSinkInt    int
	benchSinkBool   bool
	benchSinkFloat  float64
	benchSinkString string
)

func BenchmarkWorkload_Trie_HTTPRouter(b *testing.B) {
	const (
		urlCount = 20000
		traceLen = 65536
	)

	urls := buildRealisticURLs(urlCount, 42)
	trace := buildZipfTrace(urlCount, traceLen, 43)
	prefixes := []string{
		"/api/v1/acme/",
		"/billing/v2/globex/",
		"/catalog/v1/initech/",
		"/search/v3/stark/",
	}

	base := forceGC()
	m := trie.NewMap[int]()
	for i, u := range urls {
		m.Set(u, i)
	}
	after := forceGC()
	livePerKey := float64(heapDelta(after.HeapAlloc, base.HeapAlloc)) / float64(urlCount)

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		idx := trace[i&(traceLen-1)]
		u := urls[idx]
		mod := i % 20
		switch {
		case mod < 17:
			benchSinkString, benchSinkInt, benchSinkBool = m.LongestPrefixOf(u)
		case mod < 19:
			count := 0
			for range m.KeysWithPrefix(prefixes[i&3]) {
				count++
				if count == 5 {
					break
				}
			}
			benchSinkInt = count
		default:
			m.Delete(u)
			m.Set(u, i)
		}
	}
	b.StopTimer()
	b.ReportMetric(livePerKey, "live-B/key")
	runtime.KeepAlive(urls)
}

func BenchmarkWorkload_Trie_SliceRouter(b *testing.B) {
	const (
		urlCount = 10000
		traceLen = 32768
	)

	urls := buildRealisticURLs(urlCount, 52)
	parts := buildRealisticPathSlices(urls)
	trace := buildZipfTrace(urlCount, traceLen, 53)

	base := forceGC()
	m := trie.NewSliceMap[string, int]()
	for i, s := range parts {
		m.Set(s, i)
	}
	after := forceGC()
	livePerKey := float64(heapDelta(after.HeapAlloc, base.HeapAlloc)) / float64(urlCount)

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		s := parts[trace[i&(traceLen-1)]]
		if i%20 < 19 {
			benchSinkInt, benchSinkBool = m.Get(s)
		} else {
			m.Delete(s)
			m.Set(s, i)
		}
	}
	b.StopTimer()
	b.ReportMetric(livePerKey, "live-B/key")
	runtime.KeepAlive(parts)
}

func BenchmarkWorkload_LinkedHashMap_BoundedLRU(b *testing.B) {
	const (
		capLimit = 20000
		keyCount = 40000
		traceLen = 65536
	)

	keys := make([]string, keyCount)
	for i := range keys {
		keys[i] = fmt.Sprintf("session:%06d", i)
	}
	trace := buildZipfTrace(keyCount, traceLen, 71)

	runSub := func(b *testing.B, withMutex bool) {
		base := forceGC()
		m := linkedhashmap.NewLRU[string, sessionPayload](capLimit)
		for i := 0; i < capLimit; i++ {
			m.Set(keys[i], sessionPayload{UserID: keys[i], TenantID: "acme"})
		}
		after := forceGC()
		livePerElem := float64(heapDelta(after.HeapAlloc, base.HeapAlloc)) / float64(capLimit)
		gcScan := measureGCScan(m, 3)

		var mu sync.Mutex
		b.ReportAllocs()
		for i := 0; b.Loop(); i++ {
			k := keys[trace[i&(traceLen-1)]]
			if withMutex {
				mu.Lock()
			}
			v, ok := m.Get(k)
			if !ok {
				m.Set(k, sessionPayload{UserID: k, TenantID: "acme"})
			} else {
				benchSinkInt = int(v.Data[0])
			}
			if withMutex {
				mu.Unlock()
			}
		}
		b.StopTimer()
		b.ReportMetric(livePerElem, "live-B/elem")
		b.ReportMetric(float64(gcScan.Microseconds()), "gc-us/cycle")
		runtime.KeepAlive(m)
	}

	b.Run("no_lock", func(b *testing.B) { runSub(b, false) })
	b.Run("with_mutex", func(b *testing.B) { runSub(b, true) })
}

func BenchmarkWorkload_LinkedHashMap_SpikySessionStore(b *testing.B) {
	const (
		burstSize = 10000
		keepSize  = 100
	)

	base := forceGC()
	probe := linkedhashmap.New[int, sessionPayload]()
	for i := 0; i < burstSize; i++ {
		var p sessionPayload
		p.Data[0] = byte(i)
		probe.Set(i, p)
	}
	for i := 0; i < burstSize-keepSize; i++ {
		probe.Delete(i)
	}
	after := forceGC()
	retained := float64(heapDelta(after.HeapAlloc, base.HeapAlloc))
	runtime.KeepAlive(probe)

	b.ReportAllocs()
	for b.Loop() {
		m := linkedhashmap.New[int, sessionPayload]()
		for j := 0; j < burstSize; j++ {
			var p sessionPayload
			p.Data[0] = byte(j)
			m.Set(j, p)
		}
		for j := 0; j < burstSize-keepSize; j++ {
			m.Delete(j)
		}
		benchSinkInt = m.Len()
	}
	b.StopTimer()
	b.ReportMetric(retained, "retained-B")
}

func BenchmarkWorkload_TreeMap_SlidingWindow(b *testing.B) {
	const (
		elemCount = 50000
		traceLen  = 65536
	)

	trace := buildZipfTrace(elemCount, traceLen, 81)

	base := forceGC()
	m := treemap.New[int64, recordPayload]()
	for i := int64(0); i < elemCount; i++ {
		m.Set(i, recordPayload{ID: i})
	}
	after := forceGC()
	livePerElem := float64(heapDelta(after.HeapAlloc, base.HeapAlloc)) / float64(elemCount)
	gcScan := measureGCScan(m, 3)

	nextKey := int64(elemCount)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		mod := i % 10
		switch {
		case mod < 6:
			k := nextKey - elemCount + int64(trace[i&(traceLen-1)])
			v, ok := m.Get(k)
			benchSinkBool = ok
			benchSinkInt = int(v.ID)
		case mod < 8:
			start := nextKey - elemCount + int64(trace[i&(traceLen-1)])
			count := 0
			for k := range m.From(start) {
				benchSinkInt = int(k)
				count++
				if count == 10 {
					break
				}
			}
		default:
			m.Set(nextKey, recordPayload{ID: nextKey})
			nextKey++
			k, _, _ := m.PopFirst()
			benchSinkInt = int(k)
		}
	}
	b.StopTimer()
	b.ReportMetric(livePerElem, "live-B/elem")
	b.ReportMetric(float64(gcScan.Microseconds()), "gc-us/cycle")
	runtime.KeepAlive(m)
}

func BenchmarkWorkload_LabeledGraph_PowerLawDAG(b *testing.B) {
	const (
		numNodes = 20000
		numEdges = 40000
		traceLen = 65536
	)

	edges := buildPowerLawDAG(numNodes, numEdges, 99)
	trace := buildZipfTrace(numNodes, traceLen, 101)

	b.Run("build", func(b *testing.B) {
		base := forceGC()
		probe := labeledgraph.NewDirected[int, float64](
			labeledgraph.WithCapacity(numNodes),
		)
		for i := 0; i < numNodes; i++ {
			probe.AddVertex(i)
		}
		for _, e := range edges {
			probe.AddEdge(e[0], e[1], 1.0)
		}
		after := forceGC()
		livePerNode := float64(heapDelta(after.HeapAlloc, base.HeapAlloc)) / float64(numNodes)
		runtime.KeepAlive(probe)

		b.ReportAllocs()
		for b.Loop() {
			g := labeledgraph.NewDirected[int, float64](
				labeledgraph.WithCapacity(numNodes),
			)
			for n := 0; n < numNodes; n++ {
				g.AddVertex(n)
			}
			for _, e := range edges {
				g.AddEdge(e[0], e[1], 1.0)
			}
			benchSinkInt = g.EdgeCount()
		}
		b.StopTimer()
		b.ReportMetric(livePerNode, "live-B/node")
	})

	b.Run("traverse_and_churn", func(b *testing.B) {
		g := labeledgraph.NewDirected[int, float64](
			labeledgraph.WithCapacity(numNodes),
		)
		for i := 0; i < numNodes; i++ {
			g.AddVertex(i)
		}
		for _, e := range edges {
			g.AddEdge(e[0], e[1], 1.0)
		}

		b.ReportAllocs()
		for i := 0; b.Loop(); i++ {
			mod := i % 10
			switch {
			case mod < 6:
				u := trace[i&(traceLen-1)]
				count := 0
				for _, w := range g.Successors(u) {
					benchSinkFloat += w
					count++
					if count == 8 {
						break
					}
				}
			case mod < 9:
				e := edges[i%numEdges]
				benchSinkFloat, benchSinkBool = g.Label(e[0], e[1])
			default:
				e := edges[i%numEdges]
				g.DeleteEdge(e[0], e[1])
				g.AddEdge(e[0], e[1], float64(i))
			}
		}
	})
	runtime.KeepAlive(edges)
}

func BenchmarkWorkload_WorkQueue_FIFO(b *testing.B) {
	const (
		queueDepth = 4096
		batchSize  = 16
	)

	payload := &sessionPayload{UserID: "worker", TenantID: "acme"}

	b.Run("arraydeque", func(b *testing.B) {
		base := forceGC()
		q := arraydeque.New[*sessionPayload](arraydeque.WithCapacity(queueDepth))
		for i := 0; i < queueDepth; i++ {
			q.PushBack(payload)
		}
		livePerElem := float64(heapDelta(forceGC().HeapAlloc, base.HeapAlloc)) / float64(queueDepth)

		b.ReportAllocs()
		for b.Loop() {
			for j := 0; j < batchSize; j++ {
				q.PushBack(payload)
			}
			for j := 0; j < batchSize; j++ {
				p, _ := q.PopFront()
				benchSinkInt = int(p.Data[0])
			}
		}
		b.StopTimer()
		b.ReportMetric(livePerElem, "live-B/elem")
		runtime.KeepAlive(q)
	})
}

func BenchmarkWorkload_Heap_EventScheduler(b *testing.B) {
	const taskCount = 10000

	cmpTask := func(a, bTask scheduledTask) int {
		if a.RunAt < bTask.RunAt {
			return -1
		}
		if a.RunAt > bTask.RunAt {
			return 1
		}
		return 0
	}

	payload := &sessionPayload{UserID: "sched", TenantID: "acme"}
	base := forceGC()
	h := heap.NewFunc[scheduledTask](
		cmpTask,
		heap.WithCapacity(taskCount),
	)
	for i := 0; i < taskCount; i++ {
		h.Push(scheduledTask{RunAt: int64(i * 10), ID: int64(i), Payload: payload})
	}
	after := forceGC()
	livePerElem := float64(heapDelta(after.HeapAlloc, base.HeapAlloc)) / float64(taskCount)
	gcScan := measureGCScan(h, 3)

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		task, _ := h.Pop()
		task.RunAt += int64(1000 + (i & 255))
		h.Push(task)
		benchSinkInt = int(task.ID)
	}
	b.StopTimer()
	b.ReportMetric(livePerElem, "live-B/elem")
	b.ReportMetric(float64(gcScan.Microseconds()), "gc-us/cycle")
	runtime.KeepAlive(h)
}

func BenchmarkWorkload_DenseIDFilter(b *testing.B) {
	const (
		elemCount = 50000
		domain    = 100000
	)

	b.Run("bitset", func(b *testing.B) {
		base := forceGC()
		primary := bitset.New(bitset.WithCapacity(domain))
		filter := bitset.New(bitset.WithCapacity(domain))
		for i := 0; i < domain; i += 2 {
			primary.Add(i)
		}
		for i := 0; i < domain; i += 4 {
			filter.Add(i)
		}
		livePerElem := float64(heapDelta(forceGC().HeapAlloc, base.HeapAlloc)) / float64(elemCount)
		scratch := bitset.New(bitset.WithCapacity(domain))

		b.ReportAllocs()
		for i := 0; b.Loop(); i++ {
			id := (i * 3) % domain
			benchSinkBool = primary.Has(id)
			if i&1023 == 0 {
				scratch.Clear()
				scratch.AddAll(primary.All())
				scratch.Intersect(filter)
				benchSinkInt = scratch.Len()
			}
		}
		b.StopTimer()
		b.ReportMetric(livePerElem, "live-B/elem")
		runtime.KeepAlive(primary)
		runtime.KeepAlive(filter)
	})

	b.Run("hashset", func(b *testing.B) {
		base := forceGC()
		primary := hashset.New[int](hashset.WithCapacity(elemCount))
		filter := hashset.New[int](hashset.WithCapacity(elemCount / 2))
		for i := 0; i < domain; i += 2 {
			primary.Add(i)
		}
		for i := 0; i < domain; i += 4 {
			filter.Add(i)
		}
		livePerElem := float64(heapDelta(forceGC().HeapAlloc, base.HeapAlloc)) / float64(elemCount)
		scratch := hashset.New[int](hashset.WithCapacity(elemCount))

		b.ReportAllocs()
		for i := 0; b.Loop(); i++ {
			id := (i * 3) % domain
			benchSinkBool = primary.Has(id)
			if i&1023 == 0 {
				scratch.Clear()
				scratch.AddAll(primary.All())
				scratch.Intersect(filter)
				benchSinkInt = scratch.Len()
			}
		}
		b.StopTimer()
		b.ReportMetric(livePerElem, "live-B/elem")
		runtime.KeepAlive(primary)
		runtime.KeepAlive(filter)
	})
}

func BenchmarkWorkload_Bloom_URLPrefilter(b *testing.B) {
	const (
		urlCount = 20000
		traceLen = 65536
	)

	urls := buildRealisticURLs(urlCount, 42)
	misses := make([]string, urlCount)
	for i := range misses {
		misses[i] = fmt.Sprintf("/unseen/path/%06d", i)
	}
	trace := buildZipfTrace(urlCount, traceLen, 43)

	base := forceGC()
	f := bloom.New[string](urlCount, 0.01)
	for _, u := range urls {
		f.Add(u)
	}
	after := forceGC()
	livePerKey := float64(heapDelta(after.HeapAlloc, base.HeapAlloc)) / float64(urlCount)
	gcScan := measureGCScan(f, 3)

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		idx := trace[i&(traceLen-1)]
		if i&1 == 0 {
			benchSinkBool = f.Has(urls[idx])
		} else {
			benchSinkBool = f.Has(misses[idx])
		}
	}
	b.ReportMetric(livePerKey, "live-B/key")
	b.ReportMetric(float64(gcScan.Microseconds()), "gc-us/cycle")
	runtime.KeepAlive(urls)
	runtime.KeepAlive(misses)
}

func BenchmarkWorkload_PriorityMap_ReprioritizeScheduler(b *testing.B) {
	const (
		jobCount = 10000
		traceLen = 65536
	)
	trace := buildZipfTrace(jobCount, traceLen, 71)
	p := prioritymap.New[int, int](prioritymap.WithCapacity(jobCount))
	for i := range jobCount {
		p.Set(i, i)
	}

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		if i&3 == 0 {
			k, pr, _ := p.Pop()
			p.Set(k, pr+jobCount)
			benchSinkInt = k
		} else {
			k := trace[i&(traceLen-1)]
			p.Set(k, i&0xffff)
		}
	}
}

func BenchmarkWorkload_DisjointSet_Components(b *testing.B) {
	const (
		nodeCount = 20000
		traceLen  = 65536
	)
	trace := buildZipfTrace(nodeCount, traceLen, 73)
	d := disjointset.New[int](disjointset.WithCapacity(nodeCount))
	for i := range nodeCount {
		d.Add(i)
	}
	for i := 0; i < nodeCount/2; i++ {
		d.Union(i*2, i*2+1)
	}

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		a := trace[i&(traceLen-1)]
		c := trace[(i+17)&(traceLen-1)]
		benchSinkBool = d.Connected(a, c)
	}
}

func BenchmarkWorkload_RingBuffer_SlidingMetrics(b *testing.B) {
	const window = 1024
	r := ringbuffer.New[float64](window)
	for i := range window {
		_, _ = r.Push(float64(i))
	}

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		evicted, _ := r.Push(float64(i))
		benchSinkFloat = evicted
	}
}

func BenchmarkWorkload_BiMap_StringInterning(b *testing.B) {
	const (
		vocab    = 10000
		traceLen = 65536
	)
	names := make([]string, vocab)
	m := bimap.New[int, string](bimap.WithCapacity(vocab))
	for i := range vocab {
		s := fmt.Sprintf("symbol_%05d", i)
		names[i] = s
		m.Set(i, s)
	}
	trace := buildZipfTrace(vocab, traceLen, 89)

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		idx := trace[i&(traceLen-1)]
		if i&1 == 0 {
			benchSinkString, benchSinkBool = m.Get(idx)
		} else {
			benchSinkInt, benchSinkBool = m.GetKey(names[idx])
		}
	}
}

func BenchmarkWorkload_MultiSet_TokenHistogram(b *testing.B) {
	const (
		vocab    = 4096
		traceLen = 65536
	)
	trace := buildZipfTrace(vocab, traceLen, 97)
	s := multiset.New[int](multiset.WithCapacity(vocab))
	for i := range vocab {
		s.Add(i)
	}

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		tok := trace[i&(traceLen-1)]
		s.Add(tok)
		if i&1 == 0 {
			s.Delete(tok)
		} else {
			benchSinkInt = s.Count(tok)
		}
	}
}

func BenchmarkWorkload_IntervalTree_ScheduleOverlaps(b *testing.B) {
	const (
		count    = 10000
		traceLen = 65536
	)
	tr := intervaltree.New[int, int]()
	for i := range count {
		tr.Set(i*15, i*15+10, i)
		if i%5 == 0 {
			// Add overlapping and nested intervals.
			tr.Set(i*15+4, i*15+22, i+count)
		}
	}
	// Long spanning window.
	tr.Set(0, count*15, -1)
	trace := buildZipfTrace(count, traceLen, 103)

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		s := trace[i&(traceLen-1)] * 15
		switch i & 3 {
		case 0:
			benchSinkBool = tr.HasOverlap(s+10, s+15)
		case 1:
			for e := range tr.Overlapping(s, s+20) {
				benchSinkInt = e.Value
			}
		case 2:
			for e := range tr.Containing(s + 6) {
				benchSinkInt = e.Value
			}
		default:
			start := s + 11
			tr.Set(start, start+3, i)
			tr.Delete(start, start+3)
		}
	}
}

func BenchmarkWorkload_Bloom_BytesFilter_Serialization(b *testing.B) {
	const count = 20000
	keys := make([]string, count)
	for i := range keys {
		keys[i] = fmt.Sprintf("object/%06d/meta.json", i)
	}
	f := bloom.NewBytes(count, 0.01)
	for _, k := range keys {
		f.AddString(k)
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		var decoded bloom.BytesFilter
		if err := decoded.UnmarshalBinary(raw); err != nil {
			b.Fatal(err)
		}
		benchSinkBool = decoded.HasString(keys[0])
		out, err := decoded.MarshalBinary()
		if err != nil {
			b.Fatal(err)
		}
		benchSinkInt = len(out)
	}
}

func BenchmarkWorkload_AhoCorasick_LogScan(b *testing.B) {
	patterns := []string{
		"ERROR", "FATAL", "PANIC", "TIMEOUT", "REFUSED", "CORRUPT",
		"SEGFAULT", "OOM", "DEADLOCK", "UNREACHABLE", "BROKEN PIPE", "RETRY",
	}
	m := ahocorasick.New(patterns)
	logBatch := strings.Repeat(
		"INFO request completed status=200 latency=4ms\n"+
			"WARN upstream slow latency=320ms\n"+
			"ERROR connection refused retrying\n",
		64,
	)
	b.ReportAllocs()
	for b.Loop() {
		benchSinkInt = m.CountString(logBatch)
	}
}

func BenchmarkWorkload_HashRing_ShardRouting(b *testing.B) {
	const (
		shards   = 32
		keyCount = 4096
		traceLen = 65536
	)
	r := hashring.New(hashring.WithReplicas(64))
	for i := range shards {
		r.Add(fmt.Sprintf("shard-%02d", i))
	}
	keys := make([]string, keyCount)
	for i := range keys {
		keys[i] = fmt.Sprintf("item:%06d", i)
	}
	trace := buildZipfTrace(keyCount, traceLen, 149)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		benchSinkString, benchSinkBool = r.Get(keys[trace[i&(traceLen-1)]])
	}
}

func BenchmarkWorkload_Rope_MultiEdit(b *testing.B) {
	base := strings.Repeat("package main\nfunc handler() { return }\n", 2048)
	b.ReportAllocs()
	for b.Loop() {
		r := rope.New(base)
		for j := range 20 {
			off := (j * 97) % r.Len()
			r.Insert(off, "// patch\n")
		}
		benchSinkInt = r.LineCount()
	}
}

func BenchmarkWorkload_Rope_LargeDocumentEditor(b *testing.B) {
	const traceLen = 65536
	doc := strings.Repeat("package main\nfunc handler(id int) int { return id * 2 }\n", 18000)
	base := forceGC()
	r := rope.New(doc)
	after := forceGC()
	liveBytes := heapDelta(after.HeapAlloc, base.HeapAlloc)
	gcScan := measureGCScan(r, 3)

	lines := r.LineCount() - 1
	trace := buildZipfTrace(lines, traceLen, 179)
	patch := "// edited"
	multiNew := "func updated(id int) int {\n\t// comment line one\n\t// comment line two\n\treturn id + 1\n}\nfunc helper() int { return 0 }\n"
	const multiLen = 120
	if len(multiNew) < multiLen {
		multiNew += strings.Repeat(" ", multiLen-len(multiNew))
	} else {
		multiNew = multiNew[:multiLen]
	}

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		line := trace[i&(traceLen-1)]
		mod := i % 10
		switch {
		case mod < 2:
			off := r.LineStart(line)
			benchSinkInt = off
		case mod < 4:
			off := r.LineColToOffset(line, 4)
			l, c := r.OffsetToLineCol(off)
			benchSinkInt = l + c
		case mod < 5:
			off := r.LineStart(line)
			l, c := r.OffsetToLineCol(off + 10)
			benchSinkInt = l + c
		case mod < 6:
			off := r.LineStart(line)
			benchSinkString = r.Slice(off, off+24)
		case mod < 7:
			benchSinkString = r.Line(line)
		case mod < 8:
			off := r.LineStart(line)
			r.Insert(off, patch)
			r.Delete(off, off+len(patch))
			benchSinkInt = r.Len()
		case mod < 9:
			off := r.LineStart(line)
			r.Replace(off, off+len(patch), "/* edit */")
			r.Replace(off, off+len("/* edit */"), patch)
			benchSinkInt = r.Len()
		default:
			off := r.LineStart(line)
			if off+multiLen <= r.Len() {
				orig := r.Slice(off, off+multiLen)
				r.Replace(off, off+multiLen, multiNew)
				r.Replace(off, off+len(multiNew), orig)
				benchSinkInt = r.Len()
			}
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(liveBytes)/(float64(len(doc))/1024.0), "live-B/KiB")
	b.ReportMetric(float64(gcScan.Microseconds()), "gc-us/cycle")
	runtime.KeepAlive(r)
}

func BenchmarkWorkload_HLL_DistinctUsers(b *testing.B) {
	const (
		vocab    = 10000
		traceLen = 65536
	)
	keys := make([]string, vocab)
	for i := range keys {
		keys[i] = fmt.Sprintf("user:%06d", i)
	}
	trace := buildZipfTrace(vocab, traceLen, 163)
	h := hll.New(hll.WithPrecision(14))
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		h.AddString(keys[trace[i&(traceLen-1)]])
	}
	benchSinkInt = int(h.Count())
}

func BenchmarkWorkload_CountMin_HotKeys(b *testing.B) {
	const (
		vocab    = 10000
		traceLen = 65536
	)
	keys := make([]string, vocab)
	for i := range keys {
		keys[i] = fmt.Sprintf("key:%06d", i)
	}
	trace := buildZipfTrace(vocab, traceLen, 173)
	s := countmin.New(0.005, 0.01)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		k := keys[trace[i&(traceLen-1)]]
		s.AddString(k, 1)
		if i&15 == 0 {
			benchSinkInt = int(s.EstimateString(k))
		}
	}
}

func BenchmarkWorkload_DDSketch_Latencies(b *testing.B) {
	const traceLen = 65536
	latencies := make([]float64, traceLen)
	for i := range latencies {
		latencies[i] = 0.5 + float64((i*7919)%5000)*0.1
	}
	s := ddsketch.New()
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		s.Add(latencies[i&(traceLen-1)])
	}
	q, _ := s.Quantile(0.99)
	benchSinkInt = int(q)
}
