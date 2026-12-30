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
			if b.Has(elem) {
				shared++
			}
		}
		return shared
	}

	fastLookup := hashset.New[string]()
	fastLookup.Add("go")
	fastLookup.Add("generics")
	fastLookup.Add("iterators")

	sorted := treeset.New[string]()
	sorted.Add("generics")
	sorted.Add("iterators")
	sorted.Add("btree")

	fmt.Println("Shared elements:", countShared(sorted, fastLookup))
	// Output:
	// Shared elements: 2
}

func ExampleList() {
	normalize := func(list collections.List[int]) {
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
		front, _ := d.PeekFront()
		back, _ := d.PeekBack()
		fmt.Println("Front:", front, "Back:", back)
		for v := range d.Backward() {
			fmt.Println(v)
		}
	}

	deque := arraydeque.New[int]()
	deque.PushBack(10)
	deque.PushBack(20)
	deque.PushBack(30)

	printEndsAndReverse(deque)
	// Output:
	// Front: 10 Back: 30
	// 30
	// 20
	// 10
}

func ExampleMap() {
	applyOverrides := func(dst collections.Map[string, int]) {
		overrides := map[string]int{"retries": 3, "timeout": 30}
		dst.SetAll(maps.All(overrides))
	}

	cfg := treemap.New[string, int]()
	cfg.Set("timeout", 10)
	applyOverrides(cfg)

	for k, v := range cfg.All() {
		fmt.Printf("%s=%d\n", k, v)
	}
	// Output:
	// retries=3
	// timeout=30
}
