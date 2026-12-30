package linkedlist_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/linkedlist"
)

func ExampleLinkedList_undoHistory() {
	// Keep a bounded edit history with O(1) push, undo (PopBack), and oldest
	// drop (PopFront) without shifting slice elements.
	const maxHistory = 3
	history := linkedlist.New[string]()
	for _, edit := range []string{"type a", "type b", "bold", "italic"} {
		if history.Len() == maxHistory {
			_, _ = history.PopFront()
		}
		history.PushBack(edit)
	}
	undone, _ := history.PopBack()
	fmt.Println("undone:", undone, "remaining:", history)
	// Output:
	// undone: italic remaining: [type b bold]
}

func ExampleLinkedList() {
	// LinkedList is a doubly linked list providing O(1) insertions and
	// deletions at the front and back.
	list := linkedlist.New[string]()

	list.PushBack("Middle")
	list.PushFront("Start")
	list.Insert(2, "Extra")
	list.PushBack("End")

	// Replace and remove elements by index.
	list.Set(1, "Second")
	_ = list.RemoveAt(2)

	for val := range list.All() {
		fmt.Println(val)
	}

	// Output:
	// Start
	// Second
	// End
}

func ExampleNew() {
	l := linkedlist.New[int]()
	l.PushBack(1)
	l.PushBack(2)
	fmt.Println(l)
	// Output:
	// [1 2]
}

func ExampleLinkedList_queue() {
	l := linkedlist.New[string]()
	l.PushBack("first")
	l.PushBack("second")
	for l.Len() > 0 {
		v, _ := l.PopFront()
		fmt.Println(v)
	}
	// Output:
	// first
	// second
}

func ExampleLinkedList_stack() {
	l := linkedlist.New[string]()
	l.PushBack("first")
	l.PushBack("second")
	for l.Len() > 0 {
		v, _ := l.PopBack()
		fmt.Println(v)
	}
	// Output:
	// second
	// first
}

func ExampleLinkedList_Get() {
	l := linkedlist.New[string]()
	l.AddAll(slices.Values([]string{"a", "b", "c"}))
	fmt.Println(l.Get(1))
	// Output:
	// b
}

func ExampleLinkedList_Set() {
	l := linkedlist.New[int]()
	l.AddAll(slices.Values([]int{1, 2, 3}))
	l.Set(1, 20)
	fmt.Println(l)
	// Output:
	// [1 20 3]
}

func ExampleLinkedList_Insert() {
	l := linkedlist.New[int]()
	l.AddAll(slices.Values([]int{1, 3}))
	l.Insert(1, 2)
	fmt.Println(l)
	// Output:
	// [1 2 3]
}

func ExampleLinkedList_RemoveAt() {
	l := linkedlist.New[int]()
	l.AddAll(slices.Values([]int{1, 2, 3}))
	v := l.RemoveAt(1)
	fmt.Println(v, l)
	// Output:
	// 2 [1 3]
}

func ExampleLinkedList_PushFront() {
	l := linkedlist.New[int]()
	l.PushFront(1)
	l.PushFront(2)
	fmt.Println(l)
	// Output:
	// [2 1]
}

func ExampleLinkedList_PushBack() {
	l := linkedlist.New[int]()
	l.PushBack(1)
	l.PushBack(2)
	fmt.Println(l)
	// Output:
	// [1 2]
}

func ExampleLinkedList_PopFront() {
	l := linkedlist.New[int]()
	l.AddAll(slices.Values([]int{1, 2}))
	v, ok := l.PopFront()
	fmt.Println(v, ok, l)
	// Output:
	// 1 true [2]
}

func ExampleLinkedList_PopBack() {
	l := linkedlist.New[int]()
	l.AddAll(slices.Values([]int{1, 2}))
	v, ok := l.PopBack()
	fmt.Println(v, ok, l)
	// Output:
	// 2 true [1]
}

func ExampleLinkedList_PeekFront() {
	l := linkedlist.New[int]()
	l.AddAll(slices.Values([]int{10, 20}))
	v, ok := l.PeekFront()
	fmt.Println(v, ok)
	// Output:
	// 10 true
}

func ExampleLinkedList_PeekBack() {
	l := linkedlist.New[int]()
	l.AddAll(slices.Values([]int{10, 20}))
	v, ok := l.PeekBack()
	fmt.Println(v, ok)
	// Output:
	// 20 true
}

func ExampleLinkedList_AddAll() {
	l := linkedlist.New[int]()
	l.AddAll(slices.Values([]int{1, 2, 3}))
	fmt.Println(l)
	// Output:
	// [1 2 3]
}

func ExampleLinkedList_Len() {
	l := linkedlist.New[int]()
	l.PushBack(1)
	fmt.Println(l.Len())
	// Output:
	// 1
}

func ExampleLinkedList_Clear() {
	l := linkedlist.New[int]()
	l.PushBack(1)
	l.Clear()
	fmt.Println(l.Len(), l)
	// Output:
	// 0 []
}

func ExampleLinkedList_All() {
	l := linkedlist.New[int]()
	l.AddAll(slices.Values([]int{1, 2, 3}))
	for v := range l.All() {
		fmt.Println(v)
	}
	// Output:
	// 1
	// 2
	// 3
}

func ExampleLinkedList_Backward() {
	l := linkedlist.New[int]()
	l.AddAll(slices.Values([]int{1, 2, 3}))
	for v := range l.Backward() {
		fmt.Println(v)
	}
	// Output:
	// 3
	// 2
	// 1
}

func ExampleLinkedList_String() {
	l := linkedlist.New[string]()
	l.PushBack("a")
	l.PushBack("b")
	fmt.Println(l.String())
	// Output:
	// [a b]
}
