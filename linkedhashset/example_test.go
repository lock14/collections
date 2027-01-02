package linkedhashset_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/linkedhashset"
)

func Example() {
	// Insertion order preserves first-seen position across duplicate adds.
	pipeline := linkedhashset.New[string](
		linkedhashset.WithCapacity(8),
		linkedhashset.WithInsertionOrder(),
	)
	pipeline.Add("lint")
	pipeline.AddAll(slices.Values([]string{"build", "test", "lint"}))
	pipeline.Delete("absent") // Absent delete is a silent no-op.

	fmt.Printf("len=%d order=%s\n", pipeline.Len(), pipeline)
	fmt.Printf("has build=%v hasAll=%v\n",
		pipeline.Has("build"),
		pipeline.HasAll(slices.Values([]string{"lint", "test"})))

	fmt.Print("forward:")
	for stage := range pipeline.All() {
		fmt.Printf(" %s", stage)
	}
	fmt.Println()

	fmt.Print("backward:")
	for stage := range pipeline.Backward() {
		fmt.Printf(" %s", stage)
	}
	fmt.Println()

	pipeline.Clear()
	fmt.Printf("after clear=%s (len=%d)\n", pipeline.String(), pipeline.Len())
	// Output:
	// len=3 order=[lint build test]
	// has build=true hasAll=true
	// forward: lint build test
	// backward: test build lint
	// after clear=[] (len=0)
}

func ExampleLinkedHashSet_lruCache() {
	// NewLRU tracks recent items in access order and evicts the eldest.
	recent := linkedhashset.NewLRU[string](3)
	recent.Add("main.go")
	recent.Add("util.go")
	recent.Add("api.go")

	// Re-adding "main.go" promotes it to the back (most recently used).
	recent.Add("main.go")
	ev, evicted := recent.AddEvict("test.go")
	fmt.Printf("evicted=%v (%s) recent=%s\n", evicted, ev, recent)

	// Re-inserting an existing element does not evict anything.
	_, evictedExisting := recent.AddEvict("api.go")
	fmt.Printf("evicted existing=%v recent=%s\n", evictedExisting, recent)

	// Equivalent configuration using explicit options.
	explicit := linkedhashset.New[string](
		linkedhashset.WithAccessOrder(),
		linkedhashset.WithMaxElements(2),
	)
	explicit.Add("a")
	explicit.Add("b")
	explicit.Add("a")
	explicit.Add("c")
	fmt.Printf("explicit=%s\n", explicit)
	// Output:
	// evicted=true (util.go) recent=[api.go main.go test.go]
	// evicted existing=false recent=[main.go test.go api.go]
	// explicit=[a c]
}

func ExampleLinkedHashSet_ends() {
	focus := linkedhashset.New[string]()
	focus.AddLast("docs")
	focus.AddLast("release")
	focus.AddFirst("hotfix")

	first, _ := focus.First()
	last, _ := focus.Last()
	fmt.Printf("first=%s last=%s\n", first, last)

	pf, _ := focus.PopFirst()
	pl, _ := focus.PopLast()
	fmt.Printf("popFirst=%s popLast=%s remaining=%s\n", pf, pl, focus)

	// Popping the final element succeeds; the next pop returns empty.
	_, ok1 := focus.PopFirst()
	_, ok2 := focus.PopFirst()
	fmt.Printf("popped=%v empty=%v\n", ok1, !ok2)
	// Output:
	// first=hotfix last=release
	// popFirst=hotfix popLast=release remaining=[docs]
	// popped=true empty=true
}

func ExampleLinkedHashSet_setAlgebra() {
	s := linkedhashset.New[int]()
	s.AddAll(slices.Values([]int{3, 1, 2}))

	extra := linkedhashset.New[int]()
	extra.AddAll(slices.Values([]int{2, 4, 5}))
	s.Union(extra)
	fmt.Printf("union=%s\n", s)

	s.DeleteAll(slices.Values([]int{1}))
	s.DeleteFunc(func(v int) bool { return v == 5 })
	s.RetainFunc(func(v int) bool { return v >= 2 })
	fmt.Printf("filtered=%s\n", s)

	keep := linkedhashset.New[int]()
	keep.AddAll(slices.Values([]int{3, 4}))
	s.Intersect(keep)
	fmt.Printf("intersect=%s\n", s)

	rem := linkedhashset.New[int]()
	rem.Add(4)
	s.Difference(rem)

	expected := linkedhashset.New[int]()
	expected.Add(3)
	fmt.Printf("difference=%s equal=%v\n", s, s.Equal(expected))
	// Output:
	// union=[3 1 2 4 5]
	// filtered=[3 2 4]
	// intersect=[3 4]
	// difference=[3] equal=true
}
