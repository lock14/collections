package collections_test

import (
	"cmp"
	"fmt"
	"maps"

	"github.com/lock14/collections/arraydeque"
	"github.com/lock14/collections/hashset"
	"github.com/lock14/collections/treemap"
	"github.com/lock14/collections/treeset"
)

func Example_setInterop() {
	fastLookup := hashset.New[string]()
	fastLookup.Add("go")
	fastLookup.Add("generics")
	fastLookup.Add("iterators")

	sorted := treeset.New[string]()
	sorted.Add("generics")
	sorted.Add("iterators")
	sorted.Add("btree")

	// Filter across distinct concrete set types using RetainFunc and Has.
	sorted.RetainFunc(fastLookup.Has)

	fmt.Println("Shared elements:", sorted.Len())
	// Output:
	// Shared elements: 2
}

func Example_deque() {
	deque := arraydeque.New[int]()
	deque.PushBack(10)
	deque.PushBack(20)
	deque.PushBack(30)

	front, _ := deque.PeekFront()
	back, _ := deque.PeekBack()
	fmt.Println("Front:", front, "Back:", back)
	for v := range deque.Backward() {
		fmt.Println(v)
	}
	// Output:
	// Front: 10 Back: 30
	// 30
	// 20
	// 10
}

func Example_sortedMap() {
	overrides := map[string]int{"retries": 3, "timeout": 30}

	cfg := treemap.NewFunc[string, int](cmp.Compare[string])
	cfg.Set("timeout", 10)
	cfg.SetAll(maps.All(overrides))

	for k, v := range cfg.All() {
		fmt.Printf("%s=%d\n", k, v)
	}
	// Output:
	// retries=3
	// timeout=30
}
