package multiset_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/multiset"
)

func ExampleMultiSet_wordFrequency() {
	// Count token occurrences with AddAll, query multiplicities with Count,
	// and consume tokens in batches with DeleteN.
	tokens := multiset.New[string]()
	tokens.AddAll(slices.Values([]string{"go", "rust", "go", "go", "zig"}))
	fmt.Println("total:", tokens.Len(), "unique:", tokens.UniqueLen())
	fmt.Println("go before:", tokens.Count("go"))

	// Decrement "go" by 2; 1 occurrence remains.
	tokens.DeleteN("go", 2)
	fmt.Println("go after:", tokens.Count("go"), "total:", tokens.Len())
	// Output:
	// total: 5 unique: 3
	// go before: 3
	// go after: 1 total: 3
}

func Example() {
	s := multiset.New[string]()
	s.Add("go")
	s.Add("go")
	s.Add("rust")

	fmt.Println(s.Count("go"), s.Len(), s.UniqueLen())
	// Output:
	// 2 3 2
}

func ExampleNew() {
	s := multiset.New[int]()
	s.Add(1)
	s.Add(1)
	fmt.Println(s)
	// Output:
	// [1 1]
}

func ExampleWithCapacity() {
	s := multiset.New[string](multiset.WithCapacity(32))
	s.Add("tok")
	fmt.Println(s.Len())
	// Output:
	// 1
}

func ExampleMultiSet_Add() {
	s := multiset.New[string]()
	s.Add("a")
	s.Add("a")
	fmt.Println(s.Count("a"))
	// Output:
	// 2
}

func ExampleMultiSet_AddN() {
	s := multiset.New[string]()
	s.AddN("retry", 3)
	fmt.Println(s.Count("retry"), s.Len())
	// Output:
	// 3 3
}

func ExampleMultiSet_AddAll() {
	s := multiset.New[string]()
	s.AddAll(slices.Values([]string{"a", "b", "a"}))
	fmt.Println(s.Count("a"), s.Count("b"))
	// Output:
	// 2 1
}

func ExampleMultiSet_Delete() {
	s := multiset.New[string]()
	s.AddN("a", 2)
	s.Delete("a")
	fmt.Println(s.Count("a"))
	// Output:
	// 1
}

func ExampleMultiSet_DeleteN() {
	s := multiset.New[string]()
	s.AddN("tok", 5)
	s.DeleteN("tok", 2)
	fmt.Println("after delete 2:", s.Count("tok"))
	s.DeleteN("tok", 10)
	fmt.Println("has tok:", s.Has("tok"))
	// Output:
	// after delete 2: 3
	// has tok: false
}

func ExampleMultiSet_DeleteAll() {
	s := multiset.New[string]()
	s.AddN("dup", 4)
	s.DeleteAll("dup")
	fmt.Println(s.Len(), s.UniqueLen())
	// Output:
	// 0 0
}

func ExampleMultiSet_SetCount() {
	s := multiset.New[string]()
	s.SetCount("item", 4)
	fmt.Println("count:", s.Count("item"))
	s.SetCount("item", 0)
	fmt.Println("has item:", s.Has("item"))
	// Output:
	// count: 4
	// has item: false
}

func ExampleMultiSet_Count() {
	s := multiset.New[string]()
	s.AddN("x", 3)
	fmt.Println(s.Count("x"), s.Count("y"))
	// Output:
	// 3 0
}

func ExampleMultiSet_Has() {
	s := multiset.New[string]()
	s.Add("x")
	fmt.Printf("x: %v, y: %v\n", s.Has("x"), s.Has("y"))
	// Output:
	// x: true, y: false
}

func ExampleMultiSet_Len() {
	s := multiset.New[string]()
	s.AddN("x", 3)
	s.Add("y")
	fmt.Println(s.Len())
	// Output:
	// 4
}

func ExampleMultiSet_UniqueLen() {
	s := multiset.New[string]()
	s.AddN("x", 3)
	s.Add("y")
	fmt.Println(s.UniqueLen())
	// Output:
	// 2
}

func ExampleMultiSet_Clear() {
	s := multiset.New[string]()
	s.AddN("x", 2)
	s.Clear()
	fmt.Println(s.Len(), s)
	// Output:
	// 0 []
}

func ExampleMultiSet_All() {
	s := multiset.New[string]()
	s.AddN("a", 2)
	s.Add("b")

	for item := range s.All() {
		fmt.Println(item)
	}
	// Unordered output:
	// a
	// a
	// b
}

func ExampleMultiSet_Counts() {
	s := multiset.New[string]()
	s.AddN("ok", 2)
	s.Add("err")

	for item, count := range s.Counts() {
		fmt.Printf("%s:%d\n", item, count)
	}
	// Unordered output:
	// ok:2
	// err:1
}

func ExampleMultiSet_String() {
	s := multiset.New[string]()
	s.AddN("a", 2)
	fmt.Println(s.String())
	// Output:
	// [a a]
}
