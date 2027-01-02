package hashset_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/hashset"
)

func Example() {
	flags := hashset.New[string](hashset.WithCapacity(8))
	flags.Add("dark-mode")
	flags.Add("beta-api")
	flags.Add("dark-mode") // Duplicate insert is ignored.

	// Absent deletes are silent no-ops.
	flags.Delete("unknown")

	fmt.Printf("count=%d dark-mode=%v\n", flags.Len(), flags.Has("dark-mode"))
	fmt.Printf("required present=%v\n",
		flags.HasAll(slices.Values([]string{"dark-mode", "beta-api"})))

	flags.Clear()
	fmt.Printf("after clear=%s (len=%d)\n", flags.String(), flags.Len())
	// Output:
	// count=2 dark-mode=true
	// required present=true
	// after clear=[] (len=0)
}

func ExampleHashSet_setAlgebra() {
	alice := hashset.New[string]()
	alice.AddAll(slices.Values([]string{"read", "write", "deploy"}))

	required := hashset.New[string]()
	required.AddAll(slices.Values([]string{"read", "audit"}))

	// Union combines all permissions.
	combined := hashset.New[string]()
	combined.Union(alice)
	combined.Union(required)

	// Intersect keeps only permissions held by both sets.
	shared := hashset.New[string]()
	shared.AddAll(alice.All())
	shared.Intersect(required)

	// Difference removes already-held permissions.
	missing := hashset.New[string]()
	missing.AddAll(required.All())
	missing.Difference(alice)

	// DeleteAll removes a batch of permissions.
	combined.DeleteAll(slices.Values([]string{"write", "deploy"}))
	fmt.Printf("shared=%v\n", slices.Sorted(shared.All()))
	fmt.Printf("missing=%v\n", slices.Sorted(missing.All()))
	fmt.Printf("combined=%v equal=%v\n",
		slices.Sorted(combined.All()), combined.Equal(required))
	// Output:
	// shared=[read]
	// missing=[audit]
	// combined=[audit read] equal=true
}

func ExampleHashSet_DeleteFunc() {
	ports := hashset.New[int]()
	ports.AddAll(slices.Values([]int{22, 80, 443, 8080, 8443}))

	// Remove privileged ports below 100.
	ports.DeleteFunc(func(p int) bool { return p < 100 })
	fmt.Printf("after DeleteFunc=%v\n", slices.Sorted(ports.All()))

	// Retain only TLS-friendly ports above 400.
	ports.RetainFunc(func(p int) bool { return p == 443 || p == 8443 })
	fmt.Printf("after RetainFunc=%v\n", slices.Sorted(ports.All()))
	// Output:
	// after DeleteFunc=[443 8080 8443]
	// after RetainFunc=[443 8443]
}

func ExampleHashSet_All() {
	tags := hashset.New[string]()
	tags.AddAll(slices.Values([]string{"go", "generics", "iterators"}))

	for tag := range tags.All() {
		fmt.Println("tag:", tag)
	}
	// Unordered output:
	// tag: go
	// tag: generics
	// tag: iterators
}
