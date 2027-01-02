package heap_test

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/lock14/collections/heap"
)

func ExampleHeap_retrySchedule() {
	// Schedule retry backoffs (in seconds) with a min-heap, using AddAll for
	// Floyd heapification of the initial batch.
	retries := heap.New[int](heap.WithCapacity(8))
	retries.AddAll(slices.Values([]int{30, 5, 15, 10}))
	retries.Push(2)

	next, _ := retries.Peek()
	fmt.Printf("next=%ds len=%d\n", next, retries.Len())

	var drained []int
	for retries.Len() > 0 {
		delay, _ := retries.Pop()
		drained = append(drained, delay)
	}
	fmt.Printf("drained=%v\n", drained)

	retries.Push(60)
	fmt.Printf("requeued=%s\n", retries.String())
	retries.Clear()
	fmt.Printf("cleared=%s len=%d\n", retries, retries.Len())
	// Output:
	// next=2s len=5
	// drained=[2 5 10 15 30]
	// requeued=[60]
	// cleared=[] len=0
}

func ExampleHeap_allElements() {
	// All yields elements in internal heap-slice order without draining.
	scores := heap.NewMax[int]()
	scores.AddAll(slices.Values([]int{120, 450, 310}))

	top, _ := scores.Peek()
	fmt.Printf("top=%d\n", top)
	for s := range scores.All() {
		fmt.Printf("score=%d\n", s)
	}
	// Unordered output:
	// top=450
	// score=120
	// score=310
	// score=450
}

func ExampleHeap_priorityQueue() {
	// Order incidents with a custom comparator so higher severity runs first.
	type incident struct {
		name     string
		severity int
	}

	pq := heap.NewFunc[incident](func(a, b incident) int {
		return cmp.Compare(b.severity, a.severity)
	})

	pq.Push(incident{name: "fix typo", severity: 1})
	pq.Push(incident{name: "database outage", severity: 100})
	pq.Push(incident{name: "update deps", severity: 5})

	for pq.Len() > 0 {
		item, _ := pq.Pop()
		fmt.Printf("%s (severity=%d)\n", item.name, item.severity)
	}
	// Output:
	// database outage (severity=100)
	// update deps (severity=5)
	// fix typo (severity=1)
}

func ExampleHeap_mergeKSorted() {
	// Merge K sorted slices into a single sorted stream in O(N log K).
	streams := [][]int{
		{1, 4, 7},
		{2, 5, 8},
		{3, 6, 9},
	}
	type cursor struct {
		val, stream, idx int
	}
	h := heap.NewFunc[cursor](func(a, b cursor) int {
		return cmp.Compare(a.val, b.val)
	})
	for s, list := range streams {
		if len(list) > 0 {
			h.Push(cursor{val: list[0], stream: s, idx: 0})
		}
	}

	var merged []int
	for h.Len() > 0 {
		c, _ := h.Pop()
		merged = append(merged, c.val)
		if next := c.idx + 1; next < len(streams[c.stream]) {
			h.Push(cursor{val: streams[c.stream][next], stream: c.stream, idx: next})
		}
	}
	fmt.Printf("merged=%v\n", merged)
	// Output:
	// merged=[1 2 3 4 5 6 7 8 9]
}
