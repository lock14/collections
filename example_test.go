package collections_test

import (
	"fmt"
	"maps"

	"github.com/lock14/collections"
	"github.com/lock14/collections/arraydeque"
	"github.com/lock14/collections/arraylist"
	"github.com/lock14/collections/hashset"
	"github.com/lock14/collections/treemap"
	"github.com/lock14/collections/treeset"
)

func ExampleSet() {
	countShared := func(a, b collections.Set[string]) int {
		shared := 0
		for elem := range a.All() {
			if b.Contains(elem) {
				shared++
			}
		}
		return shared
	}

	fastLookup := hashset.New[string]()
	fastLookup.Add("go")
	fastLookup.Add("generics")
	fastLookup.Add("iterators")

	sorted := treeset.NewOrdered[string]()
	sorted.Add("generics")
	sorted.Add("iterators")
	sorted.Add("btree")

	fmt.Println("Shared elements:", countShared(sorted, fastLookup))
	// Output:
	// Shared elements: 2
}

func ExampleMutableList() {
	normalize := func(list collections.MutableList[int]) {
		list.Insert(0, 100)
		_ = list.RemoveAt(2)
	}

	nums := arraylist.Wrap([]int{10, 999, 20})
	normalize(nums)

	for v := range nums.Backward() {
		fmt.Println(v)
	}
	// Output:
	// 20
	// 10
	// 100
}

func ExampleDeque() {
	printEndsAndReverse := func(d collections.Deque[int]) {
		fmt.Println("Front:", d.PeekFront(), "Back:", d.PeekBack())
		for v := range d.Backward() {
			fmt.Println(v)
		}
	}

	deque := arraydeque.New[int]()
	deque.AddBack(10)
	deque.AddBack(20)
	deque.AddBack(30)

	printEndsAndReverse(deque)
	// Output:
	// Front: 10 Back: 30
	// 30
	// 20
	// 10
}

func ExampleMutableMap() {
	applyOverrides := func(dst collections.MutableMap[string, int]) {
		overrides := map[string]int{"retries": 3, "timeout": 30}
		dst.PutAll(maps.All(overrides))
	}

	cfg := treemap.NewOrdered[string, int]()
	cfg.Put("timeout", 10)
	applyOverrides(cfg)

	for k, v := range cfg.All() {
		fmt.Printf("%s=%d\n", k, v)
	}
	// Output:
	// retries=3
	// timeout=30
}
