package bloom_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/bloom"
)

func ExampleFilter() {
	f := bloom.New[string](1000, 0.01)
	f.Add("apple")
	f.Add("banana")

	fmt.Println(f.Has("apple"), f.Has("banana"))
	fmt.Println(f.BitLen() > 0, f.HashCount() > 0)
	// Output:
	// true true
	// true true
}

func ExampleNew() {
	f := bloom.New[int](100, 0.01)
	f.AddAll(slices.Values([]int{10, 20, 30}))

	fmt.Println(f.Has(10), f.Has(20), f.Has(30))
	// Output:
	// true true true
}

func ExampleNewWithParams() {
	f := bloom.NewWithParams[string](256, 4)
	f.Add("go")
	fmt.Println(f.String(), f.Has("go"))
	// Output:
	// bloom[bits=256 hashes=4] true
}

func ExampleFilter_Union() {
	a := bloom.New[string](100, 0.01)
	b := a.Clone()

	a.Add("shard-a")
	b.Add("shard-b")

	a.Union(b)
	fmt.Println(a.Has("shard-a"), a.Has("shard-b"))
	// Output:
	// true true
}
