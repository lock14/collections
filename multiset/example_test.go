package multiset_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/multiset"
)

func Example() {
	// Track token occurrences with total multiplicity (Len) and distinct
	// count (UniqueLen).
	tokens := multiset.New[string](multiset.WithCapacity(16))
	tokens.Add("go")
	tokens.AddAll(slices.Values([]string{"rust", "go", "go", "zig"}))

	fmt.Printf("total=%d unique=%d\n", tokens.Len(), tokens.UniqueLen())
	fmt.Printf("go=%d missing=%d has-zig=%v\n",
		tokens.Count("go"), tokens.Count("c"), tokens.Has("zig"))
	// Output:
	// total=5 unique=3
	// go=3 missing=0 has-zig=true
}

func ExampleMultiSet_DeleteN() {
	inv := multiset.New[string]()
	inv.AddN("retry", 5)
	inv.Delete("retry")
	fmt.Printf("after Delete: retry=%d\n", inv.Count("retry"))

	// DeleteN decrements up to the current count and removes the entry at 0.
	inv.DeleteN("retry", 2)
	fmt.Printf("after DeleteN(2): retry=%d\n", inv.Count("retry"))

	inv.DeleteN("retry", 10)
	fmt.Printf("after DeleteN(10): has=%v total=%d\n", inv.Has("retry"), inv.Len())

	// SetCount assigns an exact count; 0 deletes the element.
	inv.SetCount("burst", 4)
	fmt.Printf("after SetCount(4): burst=%d\n", inv.Count("burst"))
	inv.SetCount("burst", 0)
	fmt.Printf("after SetCount(0): has=%v\n", inv.Has("burst"))

	// DeleteAll removes every copy; absent deletes are silent no-ops.
	inv.AddN("dup", 3)
	inv.DeleteAll("absent")
	inv.DeleteAll("dup")
	fmt.Printf("after DeleteAll: unique=%d\n", inv.UniqueLen())

	inv.AddN("item", 2)
	inv.Clear()
	fmt.Printf("after Clear: %s (len=%d)\n", inv.String(), inv.Len())
	// Output:
	// after Delete: retry=4
	// after DeleteN(2): retry=2
	// after DeleteN(10): has=false total=0
	// after SetCount(4): burst=4
	// after SetCount(0): has=false
	// after DeleteAll: unique=0
	// after Clear: [] (len=0)
}

func ExampleMultiSet_Counts() {
	status := multiset.New[string]()
	status.AddN("ok", 2)
	status.Add("err")

	for code, count := range status.Counts() {
		fmt.Printf("%s:%d\n", code, count)
	}
	// Unordered output:
	// ok:2
	// err:1
}

func ExampleMultiSet_All() {
	bag := multiset.New[string]()
	bag.AddN("a", 2)
	bag.Add("b")

	for item := range bag.All() {
		fmt.Println("item:", item)
	}
	// Unordered output:
	// item: a
	// item: a
	// item: b
}
