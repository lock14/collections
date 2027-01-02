package treemap_test

import (
	"cmp"
	"fmt"
	"maps"

	"github.com/lock14/collections/treemap"
)

func ExampleTreeMap() {
	// Track timestamped service health states in sorted order.
	status := treemap.New[int, string]()
	status.Set(10, "ok")
	status.Set(30, "ok")
	status.SetAll(maps.All(map[int]string{
		20: "warn",
		40: "crit",
	}))

	state, ok := status.Get(20)
	fmt.Printf("t=20: %s (found=%t)\n", state, ok)
	fmt.Printf("has t=25: %t, count: %d\n", status.Has(25), status.Len())
	fmt.Printf("all: %s\n", status.String())

	status.Delete(40)
	fmt.Printf("after delete t=40: %s\n", status)

	status.Clear()
	fmt.Printf("after clear len: %d\n", status.Len())
	// Output:
	// t=20: warn (found=true)
	// has t=25: false, count: 4
	// all: map[10:ok 20:warn 30:ok 40:crit]
	// after delete t=40: map[10:ok 20:warn 30:ok]
	// after clear len: 0
}

func ExampleNewFunc() {
	// Order task priorities from highest to lowest using a custom comparator.
	queue := treemap.NewFunc[int, string](func(a, b int) int {
		return cmp.Compare(b, a)
	})
	queue.Set(1, "cleanup")
	queue.Set(3, "page-oncall")
	queue.Set(2, "retry-webhook")

	firstK, firstV, _ := queue.First()
	lastK, lastV, _ := queue.Last()
	fmt.Printf("highest: %d=%s, lowest: %d=%s\n", firstK, firstV, lastK, lastV)

	popFirstK, popFirstV, _ := queue.PopFirst()
	popLastK, popLastV, _ := queue.PopLast()
	fmt.Printf("popped highest: %d=%s\n", popFirstK, popFirstV)
	fmt.Printf("popped lowest: %d=%s\n", popLastK, popLastV)
	fmt.Printf("remaining: %s\n", queue)
	// Output:
	// highest: 3=page-oncall, lowest: 1=cleanup
	// popped highest: 3=page-oncall
	// popped lowest: 1=cleanup
	// remaining: map[2:retry-webhook]
}

func ExampleTreeMap_Floor() {
	// Map request-volume thresholds to pricing tiers with proximity lookups.
	tiers := treemap.New[int, string]()
	tiers.Set(0, "free")
	tiers.Set(1000, "starter")
	tiers.Set(10000, "pro")
	tiers.Set(50000, "enterprise")

	loK, loV, _ := tiers.Lower(1000)
	flK, flV, _ := tiers.Floor(2500)
	ceK, ceV, _ := tiers.Ceiling(2500)
	hiK, hiV, _ := tiers.Higher(1000)

	fmt.Printf("lower(1000): %d=%s\n", loK, loV)
	fmt.Printf("floor(2500): %d=%s\n", flK, flV)
	fmt.Printf("ceiling(2500): %d=%s\n", ceK, ceV)
	fmt.Printf("higher(1000): %d=%s\n", hiK, hiV)
	// Output:
	// lower(1000): 0=free
	// floor(2500): 1000=starter
	// ceiling(2500): 10000=pro
	// higher(1000): 10000=pro
}

func ExampleTreeMap_Between() {
	// Scan half-open [from, to) time windows over recorded latency samples.
	latencyMs := treemap.New[int, int]()
	latencyMs.Set(10, 42)
	latencyMs.Set(20, 85)
	latencyMs.Set(30, 51)
	latencyMs.Set(40, 120)

	fmt.Print("to(30):")
	for ts, ms := range latencyMs.To(30) {
		fmt.Printf(" %d=%dms", ts, ms)
	}
	fmt.Println()

	fmt.Print("between(20,40):")
	for ts, ms := range latencyMs.Between(20, 40) {
		fmt.Printf(" %d=%dms", ts, ms)
	}
	fmt.Println()

	fmt.Print("from(30):")
	for ts, ms := range latencyMs.From(30) {
		fmt.Printf(" %d=%dms", ts, ms)
	}
	fmt.Println()
	// Output:
	// to(30): 10=42ms 20=85ms
	// between(20,40): 20=85ms 30=51ms
	// from(30): 30=51ms 40=120ms
}

func ExampleTreeMap_Backward() {
	// Iterate over versioned feature flags in ascending and descending order.
	versions := treemap.New[int, string]()
	versions.Set(1, "alpha")
	versions.Set(2, "beta")
	versions.Set(3, "ga")

	fmt.Print("all:")
	for k, v := range versions.All() {
		fmt.Printf(" %d:%s", k, v)
	}
	fmt.Println()

	fmt.Print("keys:")
	for k := range versions.Keys() {
		fmt.Printf(" %d", k)
	}
	fmt.Println()

	fmt.Print("values:")
	for v := range versions.Values() {
		fmt.Printf(" %s", v)
	}
	fmt.Println()

	fmt.Print("backward:")
	for k, v := range versions.Backward() {
		fmt.Printf(" %d:%s", k, v)
	}
	fmt.Println()

	fmt.Print("backwardKeys:")
	for k := range versions.BackwardKeys() {
		fmt.Printf(" %d", k)
	}
	fmt.Println()

	fmt.Print("backwardValues:")
	for v := range versions.BackwardValues() {
		fmt.Printf(" %s", v)
	}
	fmt.Println()
	// Output:
	// all: 1:alpha 2:beta 3:ga
	// keys: 1 2 3
	// values: alpha beta ga
	// backward: 3:ga 2:beta 1:alpha
	// backwardKeys: 3 2 1
	// backwardValues: ga beta alpha
}
