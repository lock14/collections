package treeset_test

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/lock14/collections/treeset"
)

func ExampleTreeSet() {
	// Maintain a sorted leaderboard of unique player scores.
	scores := treeset.New[int]()
	scores.Add(120)
	scores.AddAll(slices.Values([]int{350, 210, 480, 290}))

	fmt.Printf("scores: %s (len=%d)\n", scores.String(), scores.Len())
	fmt.Printf("has 210: %t, has all {120,350}: %t\n",
		scores.Has(210),
		scores.HasAll(slices.Values([]int{120, 350})))

	first, _ := scores.First()
	last, _ := scores.Last()
	fmt.Printf("lowest: %d, highest: %d\n", first, last)

	fmt.Print("top 3:")
	count := 0
	for s := range scores.Backward() {
		fmt.Printf(" %d", s)
		count++
		if count == 3 {
			break
		}
	}
	fmt.Println()

	popLo, _ := scores.PopFirst()
	popHi, _ := scores.PopLast()
	fmt.Printf("popped: low=%d high=%d\n", popLo, popHi)
	fmt.Printf("remaining: %s\n", scores)
	// Output:
	// scores: [120 210 290 350 480] (len=5)
	// has 210: true, has all {120,350}: true
	// lowest: 120, highest: 480
	// top 3: 480 350 290
	// popped: low=120 high=480
	// remaining: [210 290 350]
}

func ExampleNewFunc() {
	// Order release tags by length first, then lexicographically.
	tags := treeset.NewFunc[string](func(a, b string) int {
		if c := cmp.Compare(len(a), len(b)); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	tags.Add("stable")
	tags.Add("rc")
	tags.Add("beta")
	tags.Add("v1")

	fmt.Print("ordered:")
	for tag := range tags.All() {
		fmt.Printf(" %s", tag)
	}
	fmt.Println()

	tags.Delete("rc")
	fmt.Printf("after delete rc: %s\n", tags)

	tags.Clear()
	fmt.Printf("after clear len: %d\n", tags.Len())
	// Output:
	// ordered: rc v1 beta stable
	// after delete rc: [v1 beta stable]
	// after clear len: 0
}

func ExampleTreeSet_Between() {
	// Query score brackets and half-open [from, to) percentile bands.
	scores := treeset.New[int]()
	scores.AddAll(slices.Values([]int{100, 200, 300, 400, 500}))

	lo, _ := scores.Lower(300)
	fl, _ := scores.Floor(250)
	ce, _ := scores.Ceiling(250)
	hi, _ := scores.Higher(300)
	fmt.Printf("lower(300)=%d floor(250)=%d ceiling(250)=%d higher(300)=%d\n",
		lo, fl, ce, hi)

	fmt.Printf("to(300): %v\n", slices.Collect(scores.To(300)))
	fmt.Printf("between(200,500): %v\n", slices.Collect(scores.Between(200, 500)))
	fmt.Printf("from(400): %v\n", slices.Collect(scores.From(400)))
	// Output:
	// lower(300)=200 floor(250)=200 ceiling(250)=300 higher(300)=400
	// to(300): [100 200]
	// between(200,500): [200 300 400]
	// from(400): [400 500]
}

func ExampleTreeSet_Union() {
	// Combine and compare sorted role-permission sets.
	base := treeset.New[string]()
	base.AddAll(slices.Values([]string{"read", "list"}))

	editor := treeset.New[string]()
	editor.AddAll(slices.Values([]string{"read", "write"}))

	effective := treeset.New[string]()
	effective.Union(base)
	effective.Union(editor)
	fmt.Printf("union: %s\n", effective)

	common := treeset.New[string]()
	common.Union(base)
	common.Intersect(editor)
	fmt.Printf("intersect: %s\n", common)

	writeOnly := treeset.New[string]()
	writeOnly.Union(effective)
	writeOnly.Difference(base)
	fmt.Printf("difference: %s\n", writeOnly)

	expected := treeset.New[string]()
	expected.Add("write")
	fmt.Printf("equal expected: %t\n", writeOnly.Equal(expected))
	// Output:
	// union: [list read write]
	// intersect: [read]
	// difference: [write]
	// equal expected: true
}

func ExampleTreeSet_DeleteFunc() {
	// Prune obsolete or out-of-range shard IDs in place.
	shards := treeset.New[int]()
	shards.AddAll(slices.Values([]int{1, 2, 3, 4, 5, 6}))

	shards.DeleteAll(slices.Values([]int{2, 5}))
	fmt.Printf("after DeleteAll: %s\n", shards)

	shards.DeleteFunc(func(id int) bool { return id%2 == 0 })
	fmt.Printf("after DeleteFunc (even): %s\n", shards)

	shards.RetainFunc(func(id int) bool { return id >= 3 })
	fmt.Printf("after RetainFunc (>=3): %s\n", shards)
	// Output:
	// after DeleteAll: [1 3 4 6]
	// after DeleteFunc (even): [1 3]
	// after RetainFunc (>=3): [3]
}
