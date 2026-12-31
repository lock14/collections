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
	est := shardA.Count()
	fmt.Println(est > 600 && est < 900)
	// Output:
	// true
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
	fmt.Println(err == nil, dst.Compatible(src))
	// Output:
	// true true
}

func ExampleSketch_MarshalBinary() {
	h := hll.New(hll.WithPrecision(4))
	raw, _ := h.MarshalBinary()
	fmt.Println(len(raw))
	// Output:
	// 24
}

func ExampleSketch_AppendBinary() {
	h := hll.New(hll.WithPrecision(4))
	out, _ := h.AppendBinary([]byte("hdr:"))
	fmt.Println(string(out[:4]), len(out))
	// Output:
	// hdr: 28
}

func ExampleSketch_Add() {
	h := hll.New(hll.WithPrecision(8))
	h.Add([]byte("alpha"))
	fmt.Println(h.Count() > 0)
	// Output:
	// true
}

func ExampleSketch_AddString() {
	h := hll.New(hll.WithPrecision(8))
	h.AddString("alpha")
	fmt.Println(h.Count() > 0)
	// Output:
	// true
}

func ExampleSketch_AddHash() {
	h := hll.New(hll.WithPrecision(8))
	h.AddHash(0x123456789abcdef0)
	fmt.Println(h.Count() > 0)
	// Output:
	// true
}

func ExampleSketch_AddAll() {
	h := hll.New(hll.WithPrecision(8))
	h.AddAll(slices.Values([][]byte{[]byte("a"), []byte("b")}))
	fmt.Println(h.Count() > 0)
	// Output:
	// true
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
	fmt.Println(a.Count() > 0)
	// Output:
	// true
}

func ExampleSketch_Compatible() {
	a := hll.New(hll.WithPrecision(8))
	b := hll.New(hll.WithPrecision(8))
	fmt.Println(a.Compatible(b))
	// Output:
	// true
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
	fmt.Println(a.Compatible(b))
	// Output:
	// true
}

func ExampleSketch_String() {
	h := hll.New(hll.WithPrecision(8))
	fmt.Println(h.String())
	// Output:
	// hll[p=8 count=0]
}
