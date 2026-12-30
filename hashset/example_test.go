package hashset_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/hashset"
)

func ExampleHashSet_setAlgebra() {
	// Compute shared (RetainAll) and missing (DeleteAll) permissions.
	alice := hashset.New[string]()
	alice.AddAll(slices.Values([]string{"read", "write", "deploy"}))
	required := hashset.New[string]()
	required.AddAll(slices.Values([]string{"read", "audit"}))

	shared := hashset.New[string]()
	shared.AddAll(alice.All())
	shared.RetainAll(required)

	missing := hashset.New[string]()
	missing.AddAll(required.All())
	missing.DeleteAll(alice)

	fmt.Println("shared:", shared, "missing:", missing)
	// Output:
	// shared: [read] missing: [audit]
}

func ExampleHashSet() {
	// HashSet provides an unordered collection of unique elements with O(1)
	// average time complexity for Add, Delete, and Has.
	set := hashset.New[string]()

	set.Add("Apple")
	set.Add("Banana")
	set.Add("Cherry")
	set.Add("Apple") // Ignored, already exists.

	fmt.Println("Has Apple:", set.Has("Apple"))
	fmt.Println("Len:", set.Len())

	for e := range set.All() {
		fmt.Println("Element:", e)
	}

	// Unordered output:
	// Has Apple: true
	// Len: 3
	// Element: Apple
	// Element: Banana
	// Element: Cherry
}

func ExampleNew() {
	s := hashset.New[int]()
	s.Add(1)
	s.Add(2)
	s.Add(1)
	fmt.Println(s.Len())
	// Output:
	// 2
}

func ExampleWithCapacity() {
	s := hashset.New[string](hashset.WithCapacity(16))
	s.Add("go")
	fmt.Println(s.Has("go"))
	// Output:
	// true
}

func ExampleHashSet_Add() {
	s := hashset.New[string]()
	s.Add("a")
	s.Add("a")
	fmt.Println(s.Len())
	// Output:
	// 1
}

func ExampleHashSet_AddAll() {
	s := hashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 2, 3}))
	fmt.Println(s.Len())
	// Output:
	// 3
}

func ExampleHashSet_Delete() {
	s := hashset.New[int]()
	s.Add(1)
	s.Delete(1)
	s.Delete(99)
	fmt.Println(s.Len())
	// Output:
	// 0
}

func ExampleHashSet_DeleteAll() {
	s := hashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	other := hashset.New[int]()
	other.Add(2)
	s.DeleteAll(other)
	fmt.Println(s.Has(2), s.Len())
	// Output:
	// false 2
}

func ExampleHashSet_RetainAll() {
	s := hashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	other := hashset.New[int]()
	other.Add(2)
	s.RetainAll(other)
	fmt.Println(s.Has(2), s.Len())
	// Output:
	// true 1
}

func ExampleHashSet_Has() {
	s := hashset.New[string]()
	s.Add("x")
	fmt.Println(s.Has("x"), s.Has("y"))
	// Output:
	// true false
}

func ExampleHashSet_HasAll() {
	s := hashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	sub := hashset.New[int]()
	sub.AddAll(slices.Values([]int{1, 3}))
	fmt.Println(s.HasAll(sub))
	// Output:
	// true
}

func ExampleHashSet_Len() {
	s := hashset.New[int]()
	s.Add(1)
	fmt.Println(s.Len())
	// Output:
	// 1
}

func ExampleHashSet_Clear() {
	s := hashset.New[int]()
	s.Add(1)
	s.Clear()
	fmt.Println(s.Len(), s)
	// Output:
	// 0 []
}

func ExampleHashSet_All() {
	s := hashset.New[string]()
	s.Add("a")
	s.Add("b")
	for v := range s.All() {
		fmt.Println(v)
	}
	// Unordered output:
	// a
	// b
}

func ExampleHashSet_String() {
	s := hashset.New[int]()
	s.Add(1)
	fmt.Println(s.String())
	// Output:
	// [1]
}
