package linkedlist_test

import (
	"fmt"

	"github.com/lock14/collections/linkedlist"
)

func ExampleNew() {
	l := linkedlist.New[string]()
	l.PushBack("b")
	l.PushFront("a")
	l.PushBack("c")

	front, ok := l.PopFront()
	fmt.Println(front, ok, l)
	// Output:
	// a true [b c]
}
