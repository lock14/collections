package bloom_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/bloom"
)

func ExampleFilter_urlPrefilter() {
	// Partition URL ingestion across two compatible shards derived via Clone,
	// then merge them into a single prefilter with Union.
	primary := bloom.New[string](1000, 0.01)
	shard := primary.Clone()

	primary.Add("/api/v1/users")
	shard.Add("/api/v1/orders")
	primary.Union(shard)

	// Inserted keys are guaranteed to return true (zero false negatives).
	fmt.Println("users:", primary.Has("/api/v1/users"))
	fmt.Println("orders:", primary.Has("/api/v1/orders"))
	fmt.Println("estimated >= 2:", primary.EstimatedCount() >= 2)
	// Output:
	// users: true
	// orders: true
	// estimated >= 2: true
}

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

func ExampleFilter_Add() {
	f := bloom.New[string](100, 0.01)
	f.Add("alpha")
	fmt.Println(f.Has("alpha"))
	// Output:
	// true
}

func ExampleFilter_AddAll() {
	f := bloom.New[string](100, 0.01)
	f.AddAll(slices.Values([]string{"a", "b"}))
	fmt.Println(f.Has("a"), f.Has("b"))
	// Output:
	// true true
}

func ExampleFilter_Has() {
	f := bloom.New[string](100, 0.01)
	f.Add("present")
	fmt.Println(f.Has("present"), f.Has("absent"))
	// Output:
	// true false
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

func ExampleFilter_Compatible() {
	a := bloom.New[string](100, 0.01)
	b := a.Clone()
	c := bloom.New[string](100, 0.01)
	fmt.Println(a.Compatible(b), a.Compatible(c))
	// Output:
	// true false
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

func ExampleFilter_BitLen() {
	f := bloom.NewWithParams[int](128, 3)
	fmt.Println(f.BitLen())
	// Output:
	// 128
}

func ExampleFilter_HashCount() {
	f := bloom.NewWithParams[int](128, 3)
	fmt.Println(f.HashCount())
	// Output:
	// 3
}

func ExampleFilter_SetBits() {
	f := bloom.NewWithParams[int](128, 3)
	fmt.Println(f.SetBits())
	f.Add(42)
	fmt.Println(f.SetBits() > 0)
	// Output:
	// 0
	// true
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

func ExampleFilter_EstimatedFalsePositiveRate() {
	f := bloom.New[int](1000, 0.01)
	fmt.Println(f.EstimatedFalsePositiveRate() == 0)
	f.Add(1)
	fmt.Println(f.EstimatedFalsePositiveRate() > 0)
	// Output:
	// true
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

func ExampleFilter_String() {
	f := bloom.NewWithParams[int](64, 3)
	fmt.Println(f.String())
	// Output:
	// bloom[bits=64 hashes=3]
}

func ExampleNewBytes() {
	f := bloom.NewBytes(1000, 0.01)
	f.AddString("item-1")
	raw := f.ToBytes()
	loaded, err := bloom.FromBytes(raw)
	if err != nil {
		panic(err)
	}
	fmt.Println(loaded.Has([]byte("item-1")), loaded.HasString("item-2"))
	// Output:
	// true false
}
