package hll_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/hll"
)

func ExampleNew() {
	// Merge distinct-element sketches collected across separate shards.
	shardA := hll.New(hll.WithPrecision(12))
	shardB := hll.New(hll.WithPrecision(12))
	for i := range 500 {
		shardA.AddString(fmt.Sprintf("user-%d", i))
	}
	for i := 250; i < 750; i++ {
		shardB.AddString(fmt.Sprintf("user-%d", i))
	}
	shardA.Union(shardB)
	fmt.Printf("estimated distinct: %d\n", shardA.Count())
	// Output:
	// estimated distinct: 740
}

func ExampleWithPrecision() {
	h := hll.New(hll.WithPrecision(10))
	fmt.Println(h.Precision())
	// Output:
	// 10
}

func ExampleSketch_UnmarshalBinary() {
	src := hll.New(hll.WithPrecision(8))
	src.AddString("a")
	raw, _ := src.MarshalBinary()
	var dst hll.Sketch
	err := dst.UnmarshalBinary(raw)
	fmt.Printf("err: %v, precision: %d, compatible: %v\n",
		err, dst.Precision(), dst.Compatible(src))
	// Output:
	// err: <nil>, precision: 8, compatible: true
}

func ExampleSketch_MarshalBinary() {
	h := hll.New(hll.WithPrecision(4))
	raw, _ := h.MarshalBinary()
	fmt.Println(len(raw))
	// Output:
	// 8
}

func ExampleSketch_AppendBinary() {
	h := hll.New(hll.WithPrecision(4))
	out, _ := h.AppendBinary([]byte("hdr:"))
	fmt.Println(string(out[:4]), len(out))
	// Output:
	// hdr: 12
}

func ExampleSketch_Add() {
	h := hll.New(hll.WithPrecision(8))
	h.Add([]byte("alpha"))
	fmt.Printf("count: %d\n", h.Count())
	// Output:
	// count: 1
}

func ExampleSketch_AddString() {
	h := hll.New(hll.WithPrecision(8))
	h.AddString("alpha")
	fmt.Printf("count: %d\n", h.Count())
	// Output:
	// count: 1
}

func ExampleSketch_AddHash() {
	h := hll.New(hll.WithPrecision(8))
	h.AddHash(0x123456789abcdef0)
	fmt.Printf("count: %d\n", h.Count())
	// Output:
	// count: 1
}

func ExampleSketch_AddAll() {
	h := hll.New(hll.WithPrecision(8))
	h.AddAll(slices.Values([][]byte{[]byte("a"), []byte("b")}))
	fmt.Printf("count: %d\n", h.Count())
	// Output:
	// count: 2
}

func ExampleSketch_Count() {
	h := hll.New(hll.WithPrecision(8))
	fmt.Println(h.Count())
	// Output:
	// 0
}

func ExampleSketch_Union() {
	a := hll.New(hll.WithPrecision(8))
	b := hll.New(hll.WithPrecision(8))
	a.AddString("a")
	b.AddString("b")
	a.Union(b)
	fmt.Printf("count: %d\n", a.Count())
	// Output:
	// count: 2
}

func ExampleSketch_Compatible() {
	a := hll.New(hll.WithPrecision(8))
	b := hll.New(hll.WithPrecision(8))
	c := hll.New(hll.WithPrecision(10))
	fmt.Printf("same p: %v, diff p: %v\n", a.Compatible(b), a.Compatible(c))
	// Output:
	// same p: true, diff p: false
}

func ExampleSketch_Precision() {
	h := hll.New(hll.WithPrecision(12))
	fmt.Println(h.Precision())
	// Output:
	// 12
}

func ExampleSketch_Clear() {
	h := hll.New(hll.WithPrecision(8))
	h.AddString("x")
	h.Clear()
	fmt.Println(h.Count())
	// Output:
	// 0
}

func ExampleSketch_Clone() {
	a := hll.New(hll.WithPrecision(8))
	a.AddString("x")
	b := a.Clone()
	fmt.Printf("compatible: %v, precision: %d\n", a.Compatible(b), b.Precision())
	// Output:
	// compatible: true, precision: 8
}

func ExampleSketch_String() {
	h := hll.New(hll.WithPrecision(8))
	fmt.Println(h.String())
	// Output:
	// hll[p=8 count=0]
}
