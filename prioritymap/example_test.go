package prioritymap_test

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/lock14/collections/prioritymap"
)

func ExamplePriorityMap_dijkstra() {
	// Compute shortest path distances from node "A" by updating node priorities
	// in place when a shorter path is discovered.
	type edge struct {
		to   string
		cost int
	}
	graph := map[string][]edge{
		"A": {{"B", 4}, {"C", 2}},
		"B": {{"D", 5}},
		"C": {{"B", 1}, {"D", 8}},
		"D": nil,
	}

	pq := prioritymap.New[string, int](prioritymap.WithCapacity(len(graph)))
	pq.Set("A", 0)
	dist := map[string]int{"A": 0}

	for pq.Len() > 0 {
		node, d, _ := pq.Pop()
		for _, e := range graph[node] {
			nd := d + e.cost
			if prev, seen := dist[e.to]; !seen || nd < prev {
				dist[e.to] = nd
				pq.Set(e.to, nd)
			}
		}
	}
	fmt.Printf("dist A=%d B=%d C=%d D=%d\n", dist["A"], dist["B"], dist["C"], dist["D"])
	// Output:
	// dist A=0 B=3 C=2 D=8
}

func ExamplePriorityMap_taskScheduler() {
	// Schedule jobs by ascending deadline, reprioritize an urgent job in place,
	// and cancel another without leaving stale tombstones.
	q := prioritymap.New[string, int]()
	q.SetAll(maps.All(map[string]int{
		"cleanup": 50,
		"report":  30,
		"backup":  20,
	}))

	q.Set("cleanup", 5)
	q.Delete("report")

	due, found := q.Get("cleanup")
	fmt.Printf("has report=%v cleanup due=%d found=%v\n", q.Has("report"), due, found)

	nextJob, nextDue, _ := q.Peek()
	fmt.Printf("next=%s (due=%d)\n", nextJob, nextDue)

	for q.Len() > 0 {
		job, d, _ := q.Pop()
		fmt.Printf("run %s (due=%d)\n", job, d)
	}

	q.Set("audit", 90)
	fmt.Printf("requeued=%s\n", q.String())
	q.Clear()
	fmt.Printf("cleared=%s len=%d\n", q, q.Len())
	// Output:
	// has report=false cleanup due=5 found=true
	// next=cleanup (due=5)
	// run cleanup (due=5)
	// run backup (due=20)
	// requeued=map[audit:90]
	// cleared=map[] len=0
}

func ExamplePriorityMap_inspect() {
	// Inspect active entries, keys, and priorities without removing them.
	bids := prioritymap.NewMax[string, int]()
	bids.Set("alice", 150)
	bids.Set("bob", 220)
	bids.Set("alice", 260)

	leader, amount, _ := bids.Peek()
	keys := slices.Sorted(bids.Keys())
	vals := slices.Sorted(bids.Values())
	fmt.Printf("leader=%s amount=%d keys=%v vals=%v\n", leader, amount, keys, vals)

	for bidder, bid := range bids.All() {
		fmt.Printf("bid %s=%d\n", bidder, bid)
	}
	// Unordered output:
	// leader=alice amount=260 keys=[alice bob] vals=[220 260]
	// bid alice=260
	// bid bob=220
}

func ExamplePriorityMap_customComparator() {
	// Break deadline ties deterministically using a sequence number.
	type deadline struct {
		unix int64
		seq  int
	}
	q := prioritymap.NewFunc[string](func(a, b deadline) int {
		if c := cmp.Compare(a.unix, b.unix); c != 0 {
			return c
		}
		return cmp.Compare(a.seq, b.seq)
	})
	q.Set("job-b", deadline{unix: 20, seq: 1})
	q.Set("job-a", deadline{unix: 20, seq: 0})

	first, dl, _ := q.Pop()
	fmt.Printf("first=%s unix=%d seq=%d\n", first, dl.unix, dl.seq)
	// Output:
	// first=job-a unix=20 seq=0
}
