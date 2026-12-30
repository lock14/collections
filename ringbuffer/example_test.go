package ringbuffer_test

import (
	"fmt"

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

func ExampleRingBuffer_Push() {
	rb := ringbuffer.New[int](2)
	_, over1 := rb.Push(10)
	_, over2 := rb.Push(20)
	evicted, over3 := rb.Push(30)

	fmt.Println(over1, over2, evicted, over3)
	// Output:
	// false false 10 true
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

func ExampleRingBuffer_Get() {
	rb := ringbuffer.New[int](3)
	rb.Push(1)
	rb.Push(2)
	rb.Push(3)
	rb.Push(4)
	rb.Set(0, 20)

	fmt.Println(rb.Get(0), rb.Get(1), rb.Get(2))
	// Output:
	// 20 3 4
}

func ExampleRingBuffer_Backward() {
	rb := ringbuffer.New[int](3)
	rb.Push(1)
	rb.Push(2)
	rb.Push(3)

	for v := range rb.Backward() {
		fmt.Println(v)
	}
	// Output:
	// 3
	// 2
	// 1
}
