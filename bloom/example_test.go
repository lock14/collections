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
	// Cross-process prefilter workflow: producer serializes, consumer loads.
	producer := bloom.NewBytes(1000, 0.01)
	producer.AddString("object/sha256:aaa")
	producer.Add([]byte("object/sha256:bbb"))
	wire, err := producer.MarshalBinary()
	if err != nil {
		panic(err)
	}

	var consumer bloom.BytesFilter
	if err := consumer.UnmarshalBinary(wire); err != nil {
		panic(err)
	}
	fmt.Println(consumer.Has([]byte("object/sha256:aaa")), consumer.HasString("object/sha256:ccc"))
	// Output:
	// true false
}

func ExampleNewBytesWithParams() {
	f := bloom.NewBytesWithParams(256, 4)
	fmt.Println(f.BitLen(), f.HashCount())
	// Output:
	// 256 4
}

func ExampleBytesFilter_UnmarshalBinary() {
	src := bloom.NewBytesWithParams(128, 3)
	src.AddString("alpha")
	raw, _ := src.MarshalBinary()
	var dst bloom.BytesFilter
	err := dst.UnmarshalBinary(raw)
	fmt.Println(err == nil, dst.HasString("alpha"))
	// Output:
	// true true
}

func ExampleBytesFilter_MarshalBinary() {
	f := bloom.NewBytesWithParams(64, 3)
	f.AddString("key")
	raw, _ := f.MarshalBinary()
	fmt.Println(len(raw))
	// Output:
	// 32
}

func ExampleBytesFilter_AppendBinary() {
	f := bloom.NewBytesWithParams(64, 3)
	f.AddString("key")
	out, _ := f.AppendBinary([]byte("hdr:"))
	fmt.Println(string(out[:4]), len(out))
	// Output:
	// hdr: 36
}

func ExampleBytesFilter_Add() {
	f := bloom.NewBytes(100, 0.01)
	f.Add([]byte("entry"))
	fmt.Println(f.Has([]byte("entry")))
	// Output:
	// true
}

func ExampleBytesFilter_AddString() {
	f := bloom.NewBytes(100, 0.01)
	f.AddString("entry")
	fmt.Println(f.HasString("entry"))
	// Output:
	// true
}

func ExampleBytesFilter_AddAll() {
	f := bloom.NewBytes(100, 0.01)
	f.AddAll(slices.Values([][]byte{[]byte("a"), []byte("b")}))
	fmt.Println(f.HasString("a"), f.HasString("b"))
	// Output:
	// true true
}

func ExampleBytesFilter_Has() {
	f := bloom.NewBytes(100, 0.01)
	f.Add([]byte("present"))
	fmt.Println(f.Has([]byte("present")), f.Has([]byte("absent")))
	// Output:
	// true false
}

func ExampleBytesFilter_HasString() {
	f := bloom.NewBytes(100, 0.01)
	f.AddString("present")
	fmt.Println(f.HasString("present"), f.HasString("absent"))
	// Output:
	// true false
}

func ExampleBytesFilter_Union() {
	a := bloom.NewBytes(100, 0.01)
	b := bloom.NewBytes(100, 0.01)
	a.AddString("left")
	b.AddString("right")
	a.Union(b)
	fmt.Println(a.HasString("left"), a.HasString("right"))
	// Output:
	// true true
}

func ExampleBytesFilter_Clear() {
	f := bloom.NewBytes(100, 0.01)
	f.AddString("alpha")
	f.Clear()
	fmt.Println(f.SetBits(), f.HasString("alpha"))
	// Output:
	// 0 false
}

func ExampleBytesFilter_BitLen() {
	f := bloom.NewBytesWithParams(128, 3)
	fmt.Println(f.BitLen())
	// Output:
	// 128
}

func ExampleBytesFilter_HashCount() {
	f := bloom.NewBytesWithParams(128, 5)
	fmt.Println(f.HashCount())
	// Output:
	// 5
}

func ExampleBytesFilter_SetBits() {
	f := bloom.NewBytesWithParams(128, 3)
	f.AddString("item")
	fmt.Println(f.SetBits() > 0)
	// Output:
	// true
}

func ExampleBytesFilter_EstimatedCount() {
	f := bloom.NewBytes(1000, 0.01)
	for i := range 100 {
		f.AddString(fmt.Sprintf("k-%d", i))
	}
	fmt.Println(f.EstimatedCount() > 80)
	// Output:
	// true
}

func ExampleBytesFilter_EstimatedFalsePositiveRate() {
	f := bloom.NewBytes(1000, 0.01)
	fmt.Println(f.EstimatedFalsePositiveRate() == 0)
	f.AddString("k")
	fmt.Println(f.EstimatedFalsePositiveRate() > 0)
	// Output:
	// true
	// true
}

func ExampleBytesFilter_Compatible() {
	a := bloom.NewBytesWithParams(128, 3)
	b := bloom.NewBytesWithParams(128, 3)
	c := bloom.NewBytesWithParams(256, 3)
	fmt.Println(a.Compatible(b), a.Compatible(c))
	// Output:
	// true false
}

func ExampleBytesFilter_Clone() {
	a := bloom.NewBytes(100, 0.01)
	a.AddString("orig")
	b := a.Clone()
	b.AddString("copy")
	fmt.Println(a.HasString("orig"), b.HasString("copy"))
	// Output:
	// true true
}

func ExampleBytesFilter_String() {
	f := bloom.NewBytesWithParams(64, 3)
	fmt.Println(f.String())
	// Output:
	// bloom[bits=64 hashes=3]
}
