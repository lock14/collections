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
