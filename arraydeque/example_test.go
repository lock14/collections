package arraydeque_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/arraydeque"
)

func ExampleArrayDeque_workStealingQueue() {
	// A worker pushes and pops local jobs at the back (LIFO) while peers steal
	// older jobs from the front (FIFO) and urgent jobs jump to the front.
	dq := arraydeque.New[string](arraydeque.WithCapacity(8))
	dq.AddAll(slices.Values([]string{"parse", "lint", "compile"}))
	dq.PushFront("hotfix")
	dq.PushBack("test")

	front, _ := dq.PeekFront()
	back, _ := dq.PeekBack()
	fmt.Printf("front=%s back=%s len=%d queue=%s\n", front, back, dq.Len(), dq)

	stolen, _ := dq.PopFront()
	local, _ := dq.PopBack()
	fmt.Printf("stolen=%s local=%s\n", stolen, local)

	fmt.Printf("forward=%v\n", slices.Collect(dq.All()))
	fmt.Printf("backward=%v\n", slices.Collect(dq.Backward()))
	// Output:
	// front=hotfix back=test len=5 queue=[hotfix parse lint compile test]
	// stolen=hotfix local=test
	// forward=[parse lint compile]
	// backward=[compile lint parse]
}

func ExampleArrayDeque_slidingWindowMax() {
	// Compute the maximum value in every contiguous window of size k in O(n)
	// using a monotonic decreasing deque of indices.
	nums := []int{1, 3, -1, -3, 5, 3, 6, 7}
	k := 3
	dq := arraydeque.New[int](arraydeque.WithCapacity(k))

	var out []int
	for i, v := range nums {
		for dq.Len() > 0 {
			front, _ := dq.PeekFront()
			if front <= i-k {
				_, _ = dq.PopFront()
			} else {
				break
			}
		}
		for dq.Len() > 0 {
			back, _ := dq.PeekBack()
			if nums[back] <= v {
				_, _ = dq.PopBack()
			} else {
				break
			}
		}
		dq.PushBack(i)
		if i >= k-1 {
			front, _ := dq.PeekFront()
			out = append(out, nums[front])
		}
	}
	fmt.Printf("windows=%v\n", out)
	// Output:
	// windows=[3 3 5 5 6 7]
}

func ExampleArrayDeque_undoHistory() {
	// Index directly into logical command history, amend the latest entry in
	// place, and clear the buffer when starting a new document.
	history := arraydeque.New[string]()
	history.PushBack("insert-title")
	history.PushBack("add-paragraph")
	history.PushBack("typo-fix")

	history.Set(history.Len()-1, "fix-heading")
	fmt.Printf("first=%s latest=%s all=%s\n",
		history.Get(0), history.Get(history.Len()-1), history.String())

	history.Clear()
	fmt.Printf("after clear: len=%d all=%s\n", history.Len(), history)
	// Output:
	// first=insert-title latest=fix-heading all=[insert-title add-paragraph fix-heading]
	// after clear: len=0 all=[]
}
