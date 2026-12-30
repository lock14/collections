package heap_test

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/lock14/collections/heap"
)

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
	fmt.Println(merged)
	// Output:
	// [1 2 3 4 5 6 7 8 9]
}

func ExampleHeap_priorityQueue() {
	// A custom Priority Queue using a struct and a custom comparator.
	type Task struct {
		Name     string
		Priority int // Higher is more important.
	}

	// Order higher priorities first (max-heap by Priority).
	pq := heap.NewFunc[Task](func(a, b Task) int {
		return cmp.Compare(b.Priority, a.Priority)
	})

	pq.Push(Task{Name: "Fix typo", Priority: 1})
	pq.Push(Task{Name: "Database outage", Priority: 100})
	pq.Push(Task{Name: "Update dependencies", Priority: 5})

	fmt.Println("Tasks processed by priority:")
	for pq.Len() > 0 {
		task, _ := pq.Pop()
		fmt.Printf("- %s (Priority: %d)\n", task.Name, task.Priority)
	}

	// Output:
	// Tasks processed by priority:
	// - Database outage (Priority: 100)
	// - Update dependencies (Priority: 5)
	// - Fix typo (Priority: 1)
}

func ExampleNew() {
	h := heap.New[int]()
	h.Push(30)
	h.Push(10)
	h.Push(20)

	for h.Len() > 0 {
		v, _ := h.Pop()
		fmt.Println(v)
	}
	// Output:
	// 10
	// 20
	// 30
}

func ExampleNewMax() {
	h := heap.NewMax[int]()
	h.Push(10)
	h.Push(30)
	h.Push(20)

	top, ok := h.Peek()
	fmt.Println(top, ok)
	// Output:
	// 30 true
}

func ExampleNewFunc() {
	type task struct {
		priority int
		name     string
	}
	h := heap.NewFunc[task](func(a, b task) int {
		return cmp.Compare(a.priority, b.priority)
	})
	h.Push(task{priority: 2, name: "later"})
	h.Push(task{priority: 1, name: "now"})

	next, ok := h.Pop()
	fmt.Println(next.name, ok)
	// Output:
	// now true
}

func ExampleWithCapacity() {
	h := heap.New[int](heap.WithCapacity(16))
	h.Push(5)
	fmt.Println(h)
	// Output:
	// [5]
}

func ExampleHeap_Push() {
	h := heap.New[int]()
	h.Push(3)
	h.Push(1)
	h.Push(2)
	top, _ := h.Peek()
	fmt.Println(top)
	// Output:
	// 1
}

func ExampleHeap_Pop() {
	h := heap.New[int]()
	h.AddAll(slices.Values([]int{3, 1, 2}))
	v, ok := h.Pop()
	fmt.Println(v, ok, h.Len())
	// Output:
	// 1 true 2
}

func ExampleHeap_Peek() {
	h := heap.New[int]()
	h.AddAll(slices.Values([]int{3, 1, 2}))
	v, ok := h.Peek()
	fmt.Println(v, ok)
	// Output:
	// 1 true
}

func ExampleHeap_AddAll() {
	h := heap.New[int]()
	h.AddAll(slices.Values([]int{40, 10, 30, 20}))
	top, _ := h.Peek()
	fmt.Println(top, h.Len())
	// Output:
	// 10 4
}

func ExampleHeap_Len() {
	h := heap.New[int]()
	fmt.Println(h.Len())
	h.Push(1)
	fmt.Println(h.Len())
	// Output:
	// 0
	// 1
}

func ExampleHeap_Clear() {
	h := heap.New[int]()
	h.Push(1)
	h.Clear()
	fmt.Println(h.Len(), h)
	// Output:
	// 0 []
}

func ExampleHeap_All() {
	h := heap.New[int]()
	h.AddAll(slices.Values([]int{2, 1}))
	for v := range h.All() {
		fmt.Println(v)
	}
	// Unordered output:
	// 1
	// 2
}

func ExampleHeap_String() {
	h := heap.New[int]()
	h.Push(1)
	fmt.Println(h.String())
	// Output:
	// [1]
}
