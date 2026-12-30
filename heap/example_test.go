package heap_test

import (
	"fmt"

	"github.com/lock14/collections/heap"
)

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
