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

func ExampleFilter_Clone() {
	a := bloom.New[string](100, 0.01)
	a.Add("shared")
	b := a.Clone()
	b.Add("only-b")

	fmt.Println(a.Compatible(b), b.Has("shared"))
	// Output:
	// true true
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

func ExampleFilter_EstimatedCount() {
	f := bloom.New[int](1000, 0.01)
	for i := range 100 {
		f.Add(i)
	}
	fmt.Println(f.EstimatedCount() > 80)
	// Output:
	// true
}

func ExampleFilter_Clear() {
	f := bloom.New[string](100, 0.01)
	f.Add("alpha")
	f.Clear()
	fmt.Println(f.SetBits(), f.Has("alpha"))
	// Output:
	// 0 false
}
