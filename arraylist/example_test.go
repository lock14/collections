package arraylist_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/arraylist"
)

func ExampleArrayList_filterInPlace() {
	// Compact a slice in place using Wrap without allocating a second slice.
	raw := []int{3, -1, 4, -5, 9, 0}
	l := arraylist.Wrap(raw)
	write := 0
	for i := range l.Len() {
		if v := l.Get(i); v >= 0 {
			l.Set(write, v)
			write++
		}
	}
	for l.Len() > write {
		_, _ = l.PopBack()
	}
	fmt.Println(l)
	// Output:
	// [3 4 9 0]
}

func ExampleArrayList() {
	// ArrayList provides a dynamically resizing list with O(1) indexed access.
	list := arraylist.New[string]()

	list.PushBack("Apple")
	list.PushBack("Cherry")
	list.Insert(1, "Banana")
	list.PushBack("Date")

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
	l := arraylist.New[int]()
	l.PushBack(1)
	l.PushBack(2)
	l.PushBack(3)
	fmt.Println(l)
	// Output:
	// [1 2 3]
}

func ExampleWrap() {
	backing := []string{"a", "b", "c"}
	l := arraylist.Wrap(backing)
	l.Set(1, "B")
	fmt.Println(l, backing)
	// Output:
	// [a B c] [a B c]
}

func ExampleWithCapacity() {
	l := arraylist.New[int](arraylist.WithCapacity(16))
	l.PushBack(10)
	fmt.Println(l)
	// Output:
	// [10]
}

func ExampleArrayList_Get() {
	l := arraylist.Wrap([]string{"x", "y", "z"})
	fmt.Println(l.Get(1))
	// Output:
	// y
}

func ExampleArrayList_Set() {
	l := arraylist.Wrap([]int{1, 2, 3})
	l.Set(1, 20)
	fmt.Println(l)
	// Output:
	// [1 20 3]
}

func ExampleArrayList_Insert() {
	l := arraylist.Wrap([]int{1, 3})
	l.Insert(1, 2)
	fmt.Println(l)
	// Output:
	// [1 2 3]
}

func ExampleArrayList_RemoveAt() {
	l := arraylist.Wrap([]int{1, 2, 3})
	removed := l.RemoveAt(1)
	fmt.Println(removed, l)
	// Output:
	// 2 [1 3]
}

func ExampleArrayList_PushBack() {
	l := arraylist.New[int]()
	l.PushBack(1)
	l.PushBack(2)
	fmt.Println(l)
	// Output:
	// [1 2]
}

func ExampleArrayList_PopBack() {
	l := arraylist.Wrap([]int{1, 2, 3})
	v, ok := l.PopBack()
	fmt.Println(v, ok, l)
	// Output:
	// 3 true [1 2]
}

func ExampleArrayList_PeekBack() {
	l := arraylist.Wrap([]int{1, 2, 3})
	v, ok := l.PeekBack()
	fmt.Println(v, ok)
	// Output:
	// 3 true
}

func ExampleArrayList_AddAll() {
	l := arraylist.New[int]()
	l.AddAll(slices.Values([]int{1, 2, 3}))
	fmt.Println(l)
	// Output:
	// [1 2 3]
}

func ExampleArrayList_Len() {
	l := arraylist.New[int]()
	l.PushBack(1)
	fmt.Println(l.Len())
	// Output:
	// 1
}

func ExampleArrayList_Clear() {
	l := arraylist.Wrap([]int{1, 2, 3})
	l.Clear()
	fmt.Println(l.Len(), l)
	// Output:
	// 0 []
}

func ExampleArrayList_All() {
	l := arraylist.Wrap([]int{1, 2, 3})
	for v := range l.All() {
		fmt.Println(v)
	}
	// Output:
	// 1
	// 2
	// 3
}

func ExampleArrayList_Backward() {
	l := arraylist.Wrap([]int{1, 2, 3})
	for v := range l.Backward() {
		fmt.Println(v)
	}
	// Output:
	// 3
	// 2
	// 1
}

func ExampleArrayList_String() {
	l := arraylist.Wrap([]string{"go", "1.24"})
	fmt.Println(l.String())
	// Output:
	// [go 1.24]
}
