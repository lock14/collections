package arraydeque_test

import (
	"fmt"

	"github.com/lock14/collections/arraydeque"
)

func ExampleNew() {
	d := arraydeque.New[int]()
	d.PushBack(2)
	d.PushFront(1)
	d.PushBack(3)

	front, ok := d.PopFront()
	fmt.Println(front, ok, d)
	// Output:
	// 1 true [2 3]
}
