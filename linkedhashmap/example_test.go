package linkedhashmap_test

import (
	"fmt"

	"github.com/lock14/collections/linkedhashmap"
)

func ExampleNewLRU() {
	cache := linkedhashmap.NewLRU[string, int](2)
	cache.Set("a", 1)
	cache.Set("b", 2)
	_, _ = cache.Get("a")
	cache.Set("c", 3)

	for k, v := range cache.All() {
		fmt.Printf("%s=%d\n", k, v)
	}
	// Output:
	// a=1
	// c=3
}
