package ringbuffer_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/ringbuffer"
)

func Example() {
	rb := ringbuffer.New[string](3)
	rb.Push("a")
	rb.Push("b")
	rb.Push("c")
	evicted, overwritten := rb.Push("d")

	fmt.Println(evicted, overwritten, rb.String())
	// Output:
	// a true [b c d]
}

func ExampleNew() {
	rb := ringbuffer.New[int](4)
	fmt.Println(rb.Cap(), rb.Len())
	// Output:
	// 4 0
}

func ExampleRingBuffer_Push() {
	rb := ringbuffer.New[int](2)
	_, over1 := rb.Push(10)
	_, over2 := rb.Push(20)
	evicted, over3 := rb.Push(30)

	fmt.Println(over1, over2, evicted, over3)
	// Output:
	// false false 10 true
}

func ExampleRingBuffer_PushAll() {
	rb := ringbuffer.New[int](3)
	rb.PushAll(slices.Values([]int{1, 2, 3, 4}))
	fmt.Println(rb)
	// Output:
	// [2 3 4]
}

func ExampleRingBuffer_PopFront() {
	rb := ringbuffer.New[string](3)
	rb.Push("first")
	rb.Push("second")

	v, ok := rb.PopFront()
	fmt.Println(v, ok, rb.Len())
	// Output:
	// first true 1
}

func ExampleRingBuffer_PopBack() {
	rb := ringbuffer.New[string](3)
	rb.Push("first")
	rb.Push("second")

	v, ok := rb.PopBack()
	fmt.Println(v, ok, rb.Len())
	// Output:
	// second true 1
}

func ExampleRingBuffer_First() {
	rb := ringbuffer.New[int](3)
	rb.PushAll(slices.Values([]int{10, 20}))
	fmt.Println(rb.First())
	// Output:
	// 10 true
}

func ExampleRingBuffer_Last() {
	rb := ringbuffer.New[int](3)
	rb.PushAll(slices.Values([]int{10, 20}))
	fmt.Println(rb.Last())
	// Output:
	// 20 true
}

func ExampleRingBuffer_Get() {
	rb := ringbuffer.New[int](3)
	rb.PushAll(slices.Values([]int{1, 2, 3, 4}))
	fmt.Println(rb.Get(0), rb.Get(1), rb.Get(2))
	// Output:
	// 2 3 4
}

func ExampleRingBuffer_Set() {
	rb := ringbuffer.New[int](3)
	rb.PushAll(slices.Values([]int{1, 2, 3}))
	rb.Set(1, 20)
	fmt.Println(rb)
	// Output:
	// [1 20 3]
}

func ExampleRingBuffer_Len() {
	rb := ringbuffer.New[int](3)
	rb.Push(1)
	fmt.Println(rb.Len())
	// Output:
	// 1
}

func ExampleRingBuffer_Cap() {
	rb := ringbuffer.New[int](5)
	fmt.Println(rb.Cap())
	// Output:
	// 5
}

func ExampleRingBuffer_Clear() {
	rb := ringbuffer.New[int](3)
	rb.PushAll(slices.Values([]int{1, 2}))
	rb.Clear()
	fmt.Println(rb.Len(), rb)
	// Output:
	// 0 []
}

func ExampleRingBuffer_All() {
	rb := ringbuffer.New[int](3)
	rb.PushAll(slices.Values([]int{1, 2, 3}))
	for v := range rb.All() {
		fmt.Println(v)
	}
	// Output:
	// 1
	// 2
	// 3
}

func ExampleRingBuffer_Backward() {
	rb := ringbuffer.New[int](3)
	rb.PushAll(slices.Values([]int{1, 2, 3}))
	for v := range rb.Backward() {
		fmt.Println(v)
	}
	// Output:
	// 3
	// 2
	// 1
}

func ExampleRingBuffer_String() {
	rb := ringbuffer.New[string](3)
	rb.Push("a")
	rb.Push("b")
	fmt.Println(rb.String())
	// Output:
	// [a b]
}
