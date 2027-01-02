package linkedhashmap_test

import (
	"fmt"
	"maps"

	"github.com/lock14/collections/linkedhashmap"
)

func Example() {
	// Insertion order preserves first-seen position even when values are
	// overwritten or keys are read.
	cfg := linkedhashmap.New[string, int](
		linkedhashmap.WithCapacity(8),
		linkedhashmap.WithInsertionOrder(),
	)
	cfg.Set("timeout", 10)
	cfg.Set("retries", 3)
	cfg.Set("timeout", 30) // Overwrites value without reordering.
	_, _ = cfg.Get("timeout")

	extra := map[string]int{"pool": 8}
	cfg.SetAll(maps.All(extra))
	cfg.Delete("missing") // Absent delete is a silent no-op.

	fmt.Printf("len=%d has-retries=%v order=%s\n",
		cfg.Len(), cfg.Has("retries"), cfg)

	cfg.Clear()
	fmt.Printf("after clear=%s (len=%d)\n", cfg.String(), cfg.Len())
	// Output:
	// len=3 has-retries=true order=map[timeout:30 retries:3 pool:8]
	// after clear=map[] (len=0)
}

func ExampleLinkedHashMap_lruCache() {
	// NewLRU configures access ordering with a bounded capacity.
	cache := linkedhashmap.NewLRU[string, string](3)
	cache.Set("a", "alpha")
	cache.Set("b", "beta")
	cache.Set("c", "gamma")

	// Get promotes "a" to the back (most recently used).
	_, _ = cache.Get("a")

	// Peek reads "b" without changing its eviction priority.
	peeked, _ := cache.Peek("b")
	firstKey, _, _ := cache.First()
	fmt.Printf("peeked b=%s, eldest=%s\n", peeked, firstKey)

	// SetEvict reports the evicted eldest entry when capacity is exceeded.
	ek, ev, evicted := cache.SetEvict("d", "delta")
	fmt.Printf("evicted=%v (%s=%s)\n", evicted, ek, ev)
	fmt.Printf("cache=%s\n", cache)

	// Equivalent configuration using explicit options.
	explicit := linkedhashmap.New[string, int](
		linkedhashmap.WithAccessOrder(),
		linkedhashmap.WithMaxElements(2),
	)
	explicit.Set("x", 1)
	explicit.Set("y", 2)
	_, _ = explicit.Get("x")
	explicit.Set("z", 3)
	fmt.Printf("explicit=%s\n", explicit)
	// Output:
	// peeked b=beta, eldest=b
	// evicted=true (b=beta)
	// cache=map[c:gamma a:alpha d:delta]
	// explicit=map[x:1 z:3]
}

func ExampleLinkedHashMap_ends() {
	stages := linkedhashmap.New[string, int]()
	stages.SetLast("build", 1)
	stages.SetLast("test", 2)
	stages.SetFirst("lint", 0)

	fk, fv, _ := stages.First()
	lk, lv, _ := stages.Last()
	fmt.Printf("first=%s:%d last=%s:%d\n", fk, fv, lk, lv)

	pk, pv, _ := stages.PopFirst()
	fmt.Printf("popFirst=%s:%d remaining=%s\n", pk, pv, stages)

	ek, ev, _ := stages.PopLast()
	fmt.Printf("popLast=%s:%d remaining=%s\n", ek, ev, stages)

	_, _, empty := stages.PopFirst()
	_, _, emptyAfter := stages.PopFirst()
	fmt.Printf("popped=%v empty=%v\n", empty, !emptyAfter)
	// Output:
	// first=lint:0 last=test:2
	// popFirst=lint:0 remaining=map[build:1 test:2]
	// popLast=test:2 remaining=map[build:1]
	// popped=true empty=true
}

func ExampleLinkedHashMap_All() {
	m := linkedhashmap.New[string, int]()
	m.Set("first", 1)
	m.Set("second", 2)
	m.Set("third", 3)

	fmt.Print("forward:")
	for k, v := range m.All() {
		fmt.Printf(" %s=%d", k, v)
	}
	fmt.Println()

	fmt.Print("keys:")
	for k := range m.Keys() {
		fmt.Printf(" %s", k)
	}
	fmt.Println()

	fmt.Print("values:")
	for v := range m.Values() {
		fmt.Printf(" %d", v)
	}
	fmt.Println()

	fmt.Print("backward:")
	for k, v := range m.Backward() {
		fmt.Printf(" %s=%d", k, v)
	}
	fmt.Println()

	fmt.Print("backwardKeys:")
	for k := range m.BackwardKeys() {
		fmt.Printf(" %s", k)
	}
	fmt.Println()

	fmt.Print("backwardValues:")
	for v := range m.BackwardValues() {
		fmt.Printf(" %d", v)
	}
	fmt.Println()
	// Output:
	// forward: first=1 second=2 third=3
	// keys: first second third
	// values: 1 2 3
	// backward: third=3 second=2 first=1
	// backwardKeys: third second first
	// backwardValues: 3 2 1
}
