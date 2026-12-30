package linkedhashset_test

import (
	"fmt"

	"github.com/lock14/collections/linkedhashset"
)

func ExampleNewLRU() {
	s := linkedhashset.NewLRU[string](2)
	s.Add("a")
	s.Add("b")
	s.Add("a")
	s.Add("c")

	for item := range s.All() {
		fmt.Println(item)
	}
	// Output:
	// a
	// c
}
