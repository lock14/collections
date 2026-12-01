package arraylist_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/arraylist"
)

func ExampleArrayList() {
	// ArrayList provides a dynamically resizing list with O(1) indexed access.
	list := arraylist.New[string]()

	list.Add("Apple")
	list.Add("Cherry")
	list.Insert(1, "Banana")
	list.Add("Date")

	// Replace and remove elements by index.
	list.Set(1, "Blueberry")
	removed := list.RemoveAt(3)

	fmt.Println("Removed:", removed)
	fmt.Println("Element at index 1:", list.Get(1))
	fmt.Println("Remaining fruits:")
	for val := range list.All() {
		fmt.Println("-", val)
	}

	// Output:
	// Removed: Date
	// Element at index 1: Blueberry
	// Remaining fruits:
	// - Apple
	// - Blueberry
	// - Cherry
}

func ExampleNew() {
	list := arraylist.New[int](arraylist.WithCapacity(10))
	list.Add(1)
	list.Add(2)
	fmt.Println(list.String())
	// Output:
	// [1 2]
}

func ExampleWrap() {
	list := arraylist.Wrap([]int{1, 2, 3})
	list.Add(4)
	fmt.Println(list.String())
	// Output:
	// [1 2 3 4]
}

func ExampleArrayList_Add() {
	list := arraylist.New[int]()
	list.Add(1)
	list.Add(2)
	fmt.Println(list.String())
	// Output:
	// [1 2]
}

func ExampleArrayList_Remove() {
	list := arraylist.Wrap([]int{1, 2, 3})
	val := list.Remove()
	fmt.Println(val)
	fmt.Println(list.String())
	// Output:
	// 3
	// [1 2]
}

func ExampleArrayList_Push() {
	stack := arraylist.New[int]()
	stack.Push(10)
	stack.Push(20)
	fmt.Println(stack.String())
	// Output:
	// [10 20]
}

func ExampleArrayList_Pop() {
	stack := arraylist.Wrap([]int{10, 20})
	val := stack.Pop()
	fmt.Println(val)
	fmt.Println(stack.String())
	// Output:
	// 20
	// [10]
}

func ExampleArrayList_Peek() {
	stack := arraylist.Wrap([]int{10, 20})
	val := stack.Peek()
	fmt.Println(val)
	fmt.Println(stack.String())
	// Output:
	// 20
	// [10 20]
}

func ExampleArrayList_Clear() {
	list := arraylist.Wrap([]int{1, 2, 3})
	list.Clear()
	fmt.Println(list.Size())
	fmt.Println(list.String())
	// Output:
	// 0
	// []
}

func ExampleArrayList_AddAll() {
	list := arraylist.Wrap([]int{1, 2})
	list.AddAll(slices.Values([]int{3, 4}))
	fmt.Println(list.String())
	// Output:
	// [1 2 3 4]
}

func ExampleArrayList_Size() {
	list := arraylist.Wrap([]int{1, 2, 3})
	fmt.Println(list.Size())
	list.Remove()
	fmt.Println(list.Size())
	// Output:
	// 3
	// 2
}

func ExampleArrayList_Empty() {
	list := arraylist.New[int]()
	fmt.Println(list.Empty())
	list.Add(1)
	fmt.Println(list.Empty())
	// Output:
	// true
	// false
}

func ExampleArrayList_Get() {
	list := arraylist.Wrap([]int{10, 20, 30})
	fmt.Println(list.Get(1))
	// Output:
	// 20
}

func ExampleArrayList_Set() {
	list := arraylist.Wrap([]int{10, 20, 30})
	list.Set(1, 99)
	fmt.Println(list.String())
	// Output:
	// [10 99 30]
}

func ExampleArrayList_Insert() {
	list := arraylist.Wrap([]int{10, 30})
	list.Insert(1, 20)
	fmt.Println(list.String())
	// Output:
	// [10 20 30]
}

func ExampleArrayList_RemoveAt() {
	list := arraylist.Wrap([]int{10, 20, 30})
	removed := list.RemoveAt(1)
	fmt.Println(removed)
	fmt.Println(list.String())
	// Output:
	// 20
	// [10 30]
}

func ExampleArrayList_String() {
	list := arraylist.Wrap([]string{"A", "B", "C"})
	fmt.Println(list.String())
	// Output:
	// [A B C]
}

func ExampleArrayList_All() {
	list := arraylist.Wrap([]int{10, 20, 30})
	for val := range list.All() {
		fmt.Println(val)
	}
	// Output:
	// 10
	// 20
	// 30
}

func ExampleArrayList_Backward() {
	list := arraylist.Wrap([]int{10, 20, 30})
	for val := range list.Backward() {
		fmt.Println(val)
	}
	// Output:
	// 30
	// 20
	// 10
}
