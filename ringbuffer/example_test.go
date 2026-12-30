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
