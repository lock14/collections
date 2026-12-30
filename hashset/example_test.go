package hashset_test

import (
	"fmt"

	"github.com/lock14/collections/hashset"
)

func ExampleNew() {
	s := hashset.New[string]()
	s.Add("go")
	s.Add("generics")
	s.Add("go")

	for item := range s.All() {
		fmt.Println(item)
	}
	// Unordered output:
	// generics
	// go
}
