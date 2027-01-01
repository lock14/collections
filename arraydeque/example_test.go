package arraydeque_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/arraydeque"
)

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
	fmt.Println(out)
	// Output:
	// [3 3 5 5 6 7]
}

func ExampleArrayDeque_queue() {
	// ArrayDeque operates as an O(1) FIFO queue when pushing at the back and
	// popping from the front.
	d := arraydeque.New[string]()
	d.PushBack("first")
	d.PushBack("second")
	d.PushBack("third")

	for d.Len() > 0 {
		v, _ := d.PopFront()
		fmt.Println(v)
	}
	// Output:
	// first
	// second
	// third
}

func ExampleArrayDeque_stack() {
	// ArrayDeque operates as an O(1) LIFO stack when pushing and popping at
	// the back.
	d := arraydeque.New[string]()
	d.PushBack("first")
	d.PushBack("second")
	d.PushBack("third")

	for d.Len() > 0 {
		v, _ := d.PopBack()
		fmt.Println(v)
	}
	// Output:
	// third
	// second
	// first
}

func ExampleNew() {
	d := arraydeque.New[int]()
	d.PushBack(1)
	d.PushBack(2)
	fmt.Println(d)
	// Output:
	// [1 2]
}

func ExampleWithCapacity() {
	d := arraydeque.New[int](arraydeque.WithCapacity(16))
	d.PushBack(1)
	d.PushBack(2)
	fmt.Println(d)
	// Output:
	// [1 2]
}

func ExampleArrayDeque_PushFront() {
	d := arraydeque.New[int]()
	d.PushFront(1)
	d.PushFront(2)
	fmt.Println(d)
	// Output:
	// [2 1]
}

func ExampleArrayDeque_PushBack() {
	d := arraydeque.New[int]()
	d.PushBack(1)
	d.PushBack(2)
	fmt.Println(d)
	// Output:
	// [1 2]
}

func ExampleArrayDeque_PopFront() {
	d := arraydeque.New[int]()
	d.PushBack(1)
	d.PushBack(2)
	v, ok := d.PopFront()
	fmt.Println(v, ok, d)
	// Output:
	// 1 true [2]
}

func ExampleArrayDeque_PopBack() {
	d := arraydeque.New[int]()
	d.PushBack(1)
	d.PushBack(2)
	v, ok := d.PopBack()
	fmt.Println(v, ok, d)
	// Output:
	// 2 true [1]
}

func ExampleArrayDeque_PeekFront() {
	d := arraydeque.New[int]()
	d.PushBack(10)
	d.PushBack(20)
	v, ok := d.PeekFront()
	fmt.Println(v, ok)
	// Output:
	// 10 true
}

func ExampleArrayDeque_PeekBack() {
	d := arraydeque.New[int]()
	d.PushBack(10)
	d.PushBack(20)
	v, ok := d.PeekBack()
	fmt.Println(v, ok)
	// Output:
	// 20 true
}

func ExampleArrayDeque_AddAll() {
	d := arraydeque.New[int]()
	d.AddAll(slices.Values([]int{1, 2, 3}))
	fmt.Println(d)
	// Output:
	// [1 2 3]
}

func ExampleArrayDeque_Len() {
	d := arraydeque.New[int]()
	fmt.Println(d.Len())
	d.PushBack(1)
	fmt.Println(d.Len())
	// Output:
	// 0
	// 1
}

func ExampleArrayDeque_Clear() {
	d := arraydeque.New[int]()
	d.PushBack(1)
	d.PushBack(2)
	d.Clear()
	fmt.Println(d.Len(), d)
	// Output:
	// 0 []
}

func ExampleArrayDeque_All() {
	d := arraydeque.New[int]()
	d.AddAll(slices.Values([]int{1, 2, 3}))
	for v := range d.All() {
		fmt.Println(v)
	}
	// Output:
	// 1
	// 2
	// 3
}

func ExampleArrayDeque_Backward() {
	d := arraydeque.New[int]()
	d.AddAll(slices.Values([]int{1, 2, 3}))
	for v := range d.Backward() {
		fmt.Println(v)
	}
	// Output:
	// 3
	// 2
	// 1
}

func ExampleArrayDeque_String() {
	d := arraydeque.New[string]()
	d.PushBack("a")
	d.PushBack("b")
	fmt.Println(d.String())
	// Output:
	// [a b]
}

func ExampleArrayDeque_Get() {
	d := arraydeque.New[string]()
	d.PushBack("alpha")
	d.PushBack("beta")
	d.PushFront("zero")
	fmt.Println(d.Get(0), d.Get(2))
	// Output:
	// zero beta
}

func ExampleArrayDeque_Set() {
	d := arraydeque.New[string]()
	d.PushBack("alpha")
	d.PushBack("beta")
	d.Set(1, "gamma")
	fmt.Println(d.String())
	// Output:
	// [alpha gamma]
}
