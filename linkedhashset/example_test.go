package linkedhashset_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/linkedhashset"
)

func ExampleLinkedHashSet() {
	// LinkedHashSet provides an ordered collection of unique elements.
	// It guarantees that iteration strictly follows insertion order by
	// default.
	set := linkedhashset.New[string]()

	set.Add("First")
	set.Add("Second")
	set.Add("Third")

	// Adding an existing element does not change its position in insertion
	// order.
	set.Add("First")

	fmt.Println("Iterating over LinkedHashSet:")
	for e := range set.All() {
		fmt.Println("-", e)
	}

	// Output:
	// Iterating over LinkedHashSet:
	// - First
	// - Second
	// - Third
}

func ExampleLinkedHashSet_lruCache() {
	// A LinkedHashSet configured with access order and a max element bound
	// acts as an LRU set, evicting the least recently accessed item on insert.
	s := linkedhashset.NewLRU[string](2)
	s.Add("a")
	s.Add("b")
	s.Add("a") // Moves "a" to the back (most recently used).
	s.Add("c") // Evicts "b" (least recently used).
	fmt.Println(s)
	// Output:
	// [a c]
}

func ExampleNew() {
	s := linkedhashset.New[string]()
	s.Add("first")
	s.Add("second")
	fmt.Println(s)
	// Output:
	// [first second]
}

func ExampleNewLRU() {
	s := linkedhashset.NewLRU[int](2)
	s.Add(1)
	s.Add(2)
	s.Add(3)
	fmt.Println(s)
	// Output:
	// [2 3]
}

func ExampleWithCapacity() {
	s := linkedhashset.New[int](linkedhashset.WithCapacity(16))
	s.Add(1)
	fmt.Println(s)
	// Output:
	// [1]
}

func ExampleWithInsertionOrder() {
	s := linkedhashset.New[string](linkedhashset.WithInsertionOrder())
	s.Add("a")
	s.Add("b")
	s.Has("a")
	fmt.Println(s)
	// Output:
	// [a b]
}

func ExampleWithAccessOrder() {
	s := linkedhashset.New[string](linkedhashset.WithAccessOrder())
	s.Add("a")
	s.Add("b")
	s.Add("a") // promotes "a" to the back
	fmt.Println(s)
	// Output:
	// [b a]
}

func ExampleWithMaxElements() {
	s := linkedhashset.New[string](linkedhashset.WithMaxElements(2))
	s.Add("a")
	s.Add("b")
	s.Add("c")
	fmt.Println(s)
	// Output:
	// [b c]
}

func ExampleLinkedHashSet_Add() {
	s := linkedhashset.New[int]()
	s.Add(2)
	s.Add(1)
	fmt.Println(s)
	// Output:
	// [2 1]
}

func ExampleLinkedHashSet_AddAll() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{3, 1, 2}))
	fmt.Println(s)
	// Output:
	// [3 1 2]
}

func ExampleLinkedHashSet_AddFirst() {
	s := linkedhashset.New[int]()
	s.Add(2)
	s.AddFirst(1)
	fmt.Println(s)
	// Output:
	// [1 2]
}

func ExampleLinkedHashSet_AddLast() {
	s := linkedhashset.New[int]()
	s.Add(1)
	s.AddLast(2)
	fmt.Println(s)
	// Output:
	// [1 2]
}

func ExampleLinkedHashSet_Delete() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	s.Delete(2)
	fmt.Println(s)
	// Output:
	// [1 3]
}

func ExampleLinkedHashSet_DeleteAll() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	s.DeleteAll(slices.Values([]int{2}))
	fmt.Println(s)
	// Output:
	// [1 3]
}

func ExampleLinkedHashSet_DeleteFunc() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3, 4}))
	s.DeleteFunc(func(v int) bool { return v%2 == 0 })
	fmt.Println(s)
	// Output:
	// [1 3]
}

func ExampleLinkedHashSet_RetainFunc() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3, 4}))
	s.RetainFunc(func(v int) bool { return v >= 3 })
	fmt.Println(s)
	// Output:
	// [3 4]
}

func ExampleLinkedHashSet_Union() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2}))
	other := linkedhashset.New[int]()
	other.AddAll(slices.Values([]int{2, 3}))
	s.Union(other)
	fmt.Println(s)
	// Output:
	// [1 2 3]
}

func ExampleLinkedHashSet_Intersect() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	keep := linkedhashset.New[int]()
	keep.Add(2)
	s.Intersect(keep)
	fmt.Println(s)
	// Output:
	// [2]
}

func ExampleLinkedHashSet_Difference() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	rem := linkedhashset.New[int]()
	rem.Add(2)
	s.Difference(rem)
	fmt.Println(s)
	// Output:
	// [1 3]
}

func ExampleLinkedHashSet_Equal() {
	a := linkedhashset.New[int]()
	a.AddAll(slices.Values([]int{1, 2}))
	b := linkedhashset.New[int]()
	b.AddAll(slices.Values([]int{2, 1}))
	fmt.Printf("%v == %v: %v\n", a, b, a.Equal(b))
	// Output:
	// [1 2] == [2 1]: true
}

func ExampleLinkedHashSet_Has() {
	s := linkedhashset.New[string]()
	s.Add("a")
	fmt.Printf("a: %v, b: %v\n", s.Has("a"), s.Has("b"))
	// Output:
	// a: true, b: false
}

func ExampleLinkedHashSet_HasAll() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	fmt.Printf("has [1 3]: %v\n", s.HasAll(slices.Values([]int{1, 3})))
	// Output:
	// has [1 3]: true
}

func ExampleLinkedHashSet_First() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	fmt.Println(s.First())
	// Output:
	// 1 true
}

func ExampleLinkedHashSet_Last() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	fmt.Println(s.Last())
	// Output:
	// 3 true
}

func ExampleLinkedHashSet_PopFirst() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	v, ok := s.PopFirst()
	fmt.Println(v, ok, s)
	// Output:
	// 1 true [2 3]
}

func ExampleLinkedHashSet_PopLast() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	v, ok := s.PopLast()
	fmt.Println(v, ok, s)
	// Output:
	// 3 true [1 2]
}

func ExampleLinkedHashSet_Len() {
	s := linkedhashset.New[int]()
	s.Add(1)
	fmt.Println(s.Len())
	// Output:
	// 1
}

func ExampleLinkedHashSet_Clear() {
	s := linkedhashset.New[int]()
	s.Add(1)
	s.Clear()
	fmt.Println(s.Len(), s)
	// Output:
	// 0 []
}

func ExampleLinkedHashSet_All() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2}))
	for v := range s.All() {
		fmt.Println(v)
	}
	// Output:
	// 1
	// 2
}

func ExampleLinkedHashSet_Backward() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2}))
	for v := range s.Backward() {
		fmt.Println(v)
	}
	// Output:
	// 2
	// 1
}

func ExampleLinkedHashSet_String() {
	s := linkedhashset.New[string]()
	s.Add("a")
	s.Add("b")
	fmt.Println(s.String())
	// Output:
	// [a b]
}

func ExampleLinkedHashSet_AddEvict() {
	s := linkedhashset.NewLRU[string](2)
	s.Add("a")
	s.Add("b")
	ev, evicted := s.AddEvict("c")
	fmt.Println(ev, evicted)
	// Output:
	// a true
}
