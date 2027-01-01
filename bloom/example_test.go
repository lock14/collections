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

	fmt.Printf("apple: %v, banana: %v\n", f.Has("apple"), f.Has("banana"))
	fmt.Printf("bits: %d, hashes: %d\n", f.BitLen(), f.HashCount())
	// Output:
	// apple: true, banana: true
	// bits: 9586, hashes: 7
}

func ExampleNew() {
	f := bloom.New[int](100, 0.01)
	f.AddAll(slices.Values([]int{10, 20, 30}))

	fmt.Printf("10: %v, 20: %v, 30: %v\n", f.Has(10), f.Has(20), f.Has(30))
	// Output:
	// 10: true, 20: true, 30: true
}

func ExampleNewWithParams() {
	f := bloom.NewWithParams[string](256, 4)
	f.Add("go")
	fmt.Printf("%s, go: %v\n", f.String(), f.Has("go"))
	// Output:
	// bloom[bits=256 hashes=4], go: true
}

func ExampleFilter_Add() {
	f := bloom.New[string](100, 0.01)
	f.Add("alpha")
	fmt.Printf("alpha: %v\n", f.Has("alpha"))
	// Output:
	// alpha: true
}

func ExampleFilter_AddAll() {
	f := bloom.New[string](100, 0.01)
	f.AddAll(slices.Values([]string{"a", "b"}))
	fmt.Printf("a: %v, b: %v\n", f.Has("a"), f.Has("b"))
	// Output:
	// a: true, b: true
}

func ExampleFilter_Has() {
	f := bloom.New[string](100, 0.01)
	f.Add("present")
	fmt.Printf("present: %v, absent: %v\n", f.Has("present"), f.Has("absent"))
	// Output:
	// present: true, absent: false
}

func ExampleFilter_Clone() {
	a := bloom.New[string](100, 0.01)
	a.Add("shared")
	b := a.Clone()
	b.Add("only-b")

	fmt.Printf("compatible: %v, b has shared: %v\n", a.Compatible(b), b.Has("shared"))
	// Output:
	// compatible: true, b has shared: true
}

func ExampleFilter_Compatible() {
	a := bloom.New[string](100, 0.01)
	b := a.Clone()
	c := bloom.New[string](100, 0.01)
	fmt.Printf("cloned: %v, separate: %v\n", a.Compatible(b), a.Compatible(c))
	// Output:
	// cloned: true, separate: false
}

func ExampleFilter_Union() {
	a := bloom.New[string](100, 0.01)
	b := a.Clone()

	a.Add("shard-a")
	b.Add("shard-b")

	a.Union(b)
	fmt.Printf("shard-a: %v, shard-b: %v\n", a.Has("shard-a"), a.Has("shard-b"))
	// Output:
	// shard-a: true, shard-b: true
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
	fmt.Printf("empty: %d\n", f.SetBits())
	f.Add(42)
	fmt.Printf("after add >0: %v\n", f.SetBits() > 0)
	// Output:
	// empty: 0
	// after add >0: true
}

func ExampleFilter_EstimatedCount() {
	f := bloom.New[int](1000, 0.01)
	for i := range 100 {
		f.Add(i)
	}
	fmt.Printf("estimated>80: %v\n", f.EstimatedCount() > 80)
	// Output:
	// estimated>80: true
}

func ExampleFilter_EstimatedFalsePositiveRate() {
	f := bloom.New[int](1000, 0.01)
	fmt.Printf("empty fpr: %.1f\n", f.EstimatedFalsePositiveRate())
	f.Add(1)
	fmt.Printf("after add >0: %v\n", f.EstimatedFalsePositiveRate() > 0)
	// Output:
	// empty fpr: 0.0
	// after add >0: true
}

func ExampleFilter_Clear() {
	f := bloom.New[string](100, 0.01)
	f.Add("alpha")
	f.Clear()
	fmt.Printf("set bits: %d, has alpha: %v\n", f.SetBits(), f.Has("alpha"))
	// Output:
	// set bits: 0, has alpha: false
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
	fmt.Printf("aaa: %v, ccc: %v\n",
		consumer.Has([]byte("object/sha256:aaa")),
		consumer.HasString("object/sha256:ccc"))
	// Output:
	// aaa: true, ccc: false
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
	fmt.Printf("err: %v, alpha: %v\n", err, dst.HasString("alpha"))
	// Output:
	// err: <nil>, alpha: true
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
	fmt.Printf("entry: %v\n", f.Has([]byte("entry")))
	// Output:
	// entry: true
}

func ExampleBytesFilter_AddString() {
	f := bloom.NewBytes(100, 0.01)
	f.AddString("entry")
	fmt.Printf("entry: %v\n", f.HasString("entry"))
	// Output:
	// entry: true
}

func ExampleBytesFilter_AddAll() {
	f := bloom.NewBytes(100, 0.01)
	f.AddAll(slices.Values([][]byte{[]byte("a"), []byte("b")}))
	fmt.Printf("a: %v, b: %v\n", f.HasString("a"), f.HasString("b"))
	// Output:
	// a: true, b: true
}

func ExampleBytesFilter_Has() {
	f := bloom.NewBytes(100, 0.01)
	f.Add([]byte("present"))
	fmt.Printf("present: %v, absent: %v\n", f.Has([]byte("present")), f.Has([]byte("absent")))
	// Output:
	// present: true, absent: false
}

func ExampleBytesFilter_HasString() {
	f := bloom.NewBytes(100, 0.01)
	f.AddString("present")
	fmt.Printf("present: %v, absent: %v\n", f.HasString("present"), f.HasString("absent"))
	// Output:
	// present: true, absent: false
}

func ExampleBytesFilter_Union() {
	a := bloom.NewBytes(100, 0.01)
	b := bloom.NewBytes(100, 0.01)
	a.AddString("left")
	b.AddString("right")
	a.Union(b)
	fmt.Printf("left: %v, right: %v\n", a.HasString("left"), a.HasString("right"))
	// Output:
	// left: true, right: true
}

func ExampleBytesFilter_Clear() {
	f := bloom.NewBytes(100, 0.01)
	f.AddString("alpha")
	f.Clear()
	fmt.Printf("set bits: %d, has alpha: %v\n", f.SetBits(), f.HasString("alpha"))
	// Output:
	// set bits: 0, has alpha: false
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
	fmt.Printf("set bits: %d\n", f.SetBits())
	// Output:
	// set bits: 3
}

func ExampleBytesFilter_EstimatedCount() {
	f := bloom.NewBytes(1000, 0.01)
	for i := range 100 {
		f.AddString(fmt.Sprintf("k-%d", i))
	}
	fmt.Printf("estimated: %d\n", f.EstimatedCount())
	// Output:
	// estimated: 101
}

func ExampleBytesFilter_EstimatedFalsePositiveRate() {
	f := bloom.NewBytes(1000, 0.01)
	emptyFPR := f.EstimatedFalsePositiveRate()
	for i := range 1000 {
		f.AddString(fmt.Sprintf("k-%d", i))
	}
	fmt.Printf("empty fpr: %.2f, at 1000 items: %.2f\n", emptyFPR, f.EstimatedFalsePositiveRate())
	// Output:
	// empty fpr: 0.00, at 1000 items: 0.01
}

func ExampleBytesFilter_Compatible() {
	a := bloom.NewBytesWithParams(128, 3)
	b := bloom.NewBytesWithParams(128, 3)
	c := bloom.NewBytesWithParams(256, 3)
	fmt.Printf("same dims: %v, diff bits: %v\n", a.Compatible(b), a.Compatible(c))
	// Output:
	// same dims: true, diff bits: false
}

func ExampleBytesFilter_Clone() {
	a := bloom.NewBytes(100, 0.01)
	a.AddString("orig")
	b := a.Clone()
	b.AddString("copy")
	fmt.Printf("a has orig: %v, b has copy: %v\n", a.HasString("orig"), b.HasString("copy"))
	// Output:
	// a has orig: true, b has copy: true
}

func ExampleBytesFilter_String() {
	f := bloom.NewBytesWithParams(64, 3)
	fmt.Println(f.String())
	// Output:
	// bloom[bits=64 hashes=3]
}
