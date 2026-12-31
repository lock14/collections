package workload_test

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"strings"
	"testing"
	"time"
)

// sessionPayload models a realistic pointer-bearing cache or session value.
type sessionPayload struct {
	UserID   string
	TenantID string
	Data     [512]byte
}

// recordPayload models a realistic pointer-free time-series or index record.
type recordPayload struct {
	ID    int64
	Score float64
	Flags uint64
	Meta  [128]byte
}

// scheduledTask models a timer-queue entry holding a pointer to task state.
type scheduledTask struct {
	RunAt   int64
	ID      int64
	Payload *sessionPayload
}

func forceGC() runtime.MemStats {
	runtime.GC()
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats
}

func heapDelta(after, before uint64) uint64 {
	if after > before {
		return after - before
	}
	return 0
}

func assertMemoryReclaimed(t *testing.T, peak, retained uint64, maxPct float64) {
	t.Helper()
	if peak == 0 {
		t.Fatalf("expected non-zero peak heap allocation (peak=0, retained=%d)", retained)
	}
	pct := float64(retained) * 100 / float64(peak)
	t.Logf("peak_MiB=%.2f retained_MiB=%.2f retained_pct=%.1f%%",
		float64(peak)/(1024*1024),
		float64(retained)/(1024*1024),
		pct,
	)
	if pct >= maxPct {
		t.Errorf("retained heap %.2f MiB (%.1f%%) exceeds %.1f%% of peak %.2f MiB",
			float64(retained)/(1024*1024), pct, maxPct, float64(peak)/(1024*1024))
	}
}

func measureRetention[T any](t *testing.T, build func() T, drain func(T), maxPct float64) {
	t.Helper()
	base := forceGC()
	v := build()
	peak := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
	drain(v)
	retained := heapDelta(forceGC().HeapAlloc, base.HeapAlloc)
	runtime.KeepAlive(v)
	assertMemoryReclaimed(t, peak, retained, maxPct)
}

func measureGCScan(keep any, cycles int) time.Duration {
	runtime.GC()
	runtime.GC()
	start := time.Now()
	for i := 0; i < cycles; i++ {
		runtime.GC()
	}
	elapsed := time.Since(start)
	runtime.KeepAlive(keep)
	return elapsed / time.Duration(cycles)
}

func buildRealisticURLs(n int, seed uint64) []string {
	services := []string{"api", "auth", "billing", "catalog", "events", "search", "users", "webhooks"}
	versions := []string{"v1", "v2", "v3"}
	tenants := []string{"acme", "globex", "initech", "umbrella", "stark", "wayne", "soylent", "hooli"}
	resources := []string{"orders", "invoices", "items", "sessions", "metrics", "profiles", "keys", "jobs"}
	actions := []string{"", "/detail", "/history", "/export", "/status", "/members"}

	rng := rand.New(rand.NewPCG(seed, seed^0x517cc1b7))
	urls := make([]string, n)
	for i := range urls {
		svc := services[rng.IntN(len(services))]
		ver := versions[rng.IntN(len(versions))]
		tenant := tenants[rng.IntN(len(tenants))]
		res := resources[rng.IntN(len(resources))]
		act := actions[rng.IntN(len(actions))]
		id := i % 5000
		urls[i] = fmt.Sprintf("/%s/%s/%s/%s/%05d%s", svc, ver, tenant, res, id, act)
	}
	return urls
}

func buildRealisticPathSlices(urls []string) [][]string {
	out := make([][]string, len(urls))
	for i, u := range urls {
		trimmed := strings.TrimPrefix(u, "/")
		out[i] = strings.Split(trimmed, "/")
	}
	return out
}

func buildZipfTrace(n, length int, seed uint64) []int {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b9))
	zipf := rand.NewZipf(rng, 1.08, 1.0, uint64(n-1))
	trace := make([]int, length)
	for i := range trace {
		trace[i] = int(zipf.Uint64())
	}
	return trace
}

func buildPowerLawDAG(numNodes, numEdges int, seed uint64) [][2]int {
	if numNodes < 2 || numEdges <= 0 {
		return nil
	}
	rng := rand.New(rand.NewPCG(seed, seed^0x2545f491))
	activeSources := numNodes * 6 / 10
	if activeSources < 2 {
		activeSources = 2
	}
	zipf := rand.NewZipf(rng, 1.15, 1.0, uint64(activeSources-1))
	edges := make([][2]int, numEdges)
	for i := range edges {
		u := int(zipf.Uint64())
		if u >= numNodes-1 {
			u = numNodes - 2
		}
		v := u + 1 + rng.IntN(numNodes-u-1)
		edges[i] = [2]int{u, v}
	}
	return edges
}
