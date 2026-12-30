package arraylist_test

import (
	"fmt"

	"github.com/lock14/collections/arraylist"
)

func ExampleNew() {
	l := arraylist.New[int]()
	l.PushBack(10)
	l.PushBack(30)
	l.Insert(1, 20)

	for v := range l.All() {
		fmt.Println(v)
	}
	// Output:
	// 10
	// 20
	// 30
}

func ExampleWrap() {
	backing := []string{"a", "b", "c"}
	l := arraylist.Wrap(backing)
	l.Set(1, "B")
	last, ok := l.PopBack()
	fmt.Println(l, last, ok)
	// Output:
	// [a B] c true
}
