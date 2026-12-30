package multiset_test

import (
	"fmt"

	"github.com/lock14/collections/multiset"
)

func Example() {
	s := multiset.New[string]()
	s.Add("go")
	s.Add("go")
	s.Add("rust")

	fmt.Println(s.Count("go"), s.Len(), s.UniqueLen())
	// Output:
	// 2 3 2
}

func ExampleMultiSet_AddN() {
	s := multiset.New[string]()
	s.AddN("retry", 3)
	fmt.Println(s.Count("retry"), s.Len())
	// Output:
	// 3 3
}

func ExampleMultiSet_DeleteN() {
	s := multiset.New[string]()
	s.AddN("tok", 5)
	s.DeleteN("tok", 2)
	fmt.Println(s.Count("tok"))
	s.DeleteN("tok", 10)
	fmt.Println(s.Has("tok"))
	// Output:
	// 3
	// false
}

func ExampleMultiSet_SetCount() {
	s := multiset.New[string]()
	s.SetCount("item", 4)
	fmt.Println(s.Count("item"))
	s.SetCount("item", 0)
	fmt.Println(s.Has("item"))
	// Output:
	// 4
	// false
}

func ExampleMultiSet_DeleteAll() {
	s := multiset.New[string]()
	s.AddN("dup", 4)
	s.DeleteAll("dup")
	fmt.Println(s.Len(), s.UniqueLen())
	// Output:
	// 0 0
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
