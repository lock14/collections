package hashset_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/hashset"
)

func ExampleHashSet_setAlgebra() {
	// Compute shared (Intersect) and missing (Difference) permissions.
	alice := hashset.New[string]()
	alice.AddAll(slices.Values([]string{"read", "write", "deploy"}))
	required := hashset.New[string]()
	required.AddAll(slices.Values([]string{"read", "audit"}))

	shared := hashset.New[string]()
	shared.AddAll(alice.All())
	shared.Intersect(required)

	missing := hashset.New[string]()
	missing.AddAll(required.All())
	missing.Difference(alice)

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
	fmt.Printf("has go: %v, len: %d\n", s.Has("go"), s.Len())
	// Output:
	// has go: true, len: 1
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
	s.DeleteAll(slices.Values([]int{2}))
	fmt.Println(s.Has(2), s.Len())
	// Output:
	// false 2
}

func ExampleHashSet_DeleteFunc() {
	s := hashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3, 4}))
	s.DeleteFunc(func(v int) bool { return v%2 == 0 })
	fmt.Printf("len=%d has1=%v has2=%v\n", s.Len(), s.Has(1), s.Has(2))
	// Output:
	// len=2 has1=true has2=false
}

func ExampleHashSet_RetainFunc() {
	s := hashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3, 4}))
	s.RetainFunc(func(v int) bool { return v >= 3 })
	fmt.Printf("len=%d has3=%v has1=%v\n", s.Len(), s.Has(3), s.Has(1))
	// Output:
	// len=2 has3=true has1=false
}

func ExampleHashSet_Union() {
	s := hashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2}))
	other := hashset.New[int]()
	other.AddAll(slices.Values([]int{2, 3}))
	s.Union(other)
	fmt.Println(s.Len(), s.Has(3))
	// Output:
	// 3 true
}

func ExampleHashSet_Intersect() {
	s := hashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	other := hashset.New[int]()
	other.Add(2)
	s.Intersect(other)
	fmt.Println(s.Has(2), s.Len())
	// Output:
	// true 1
}

func ExampleHashSet_Difference() {
	s := hashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	other := hashset.New[int]()
	other.Add(2)
	s.Difference(other)
	fmt.Println(s.Has(2), s.Len())
	// Output:
	// false 2
}

func ExampleHashSet_Equal() {
	a := hashset.New[int]()
	a.AddAll(slices.Values([]int{1, 2}))
	b := hashset.New[int]()
	b.AddAll(slices.Values([]int{2, 1}))
	fmt.Printf("equal: %v, len: %d\n", a.Equal(b), a.Len())
	// Output:
	// equal: true, len: 2
}

func ExampleHashSet_Has() {
	s := hashset.New[string]()
	s.Add("x")
	fmt.Printf("x: %v, y: %v\n", s.Has("x"), s.Has("y"))
	// Output:
	// x: true, y: false
}

func ExampleHashSet_HasAll() {
	s := hashset.New[int]()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	fmt.Printf("has [1 3]: %v\n", s.HasAll(slices.Values([]int{1, 3})))
	// Output:
	// has [1 3]: true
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
