package countmin_test

import (
	"fmt"

	"github.com/lock14/collections/countmin"
)

func ExampleNew() {
	// Track approximate frequencies across a stream in fixed memory.
	s := countmin.New(0.01, 0.01)
	s.AddString("hot-key", 100)
	s.AddString("cold-key", 2)
	fmt.Println(s.EstimateString("hot-key") >= 100, s.EstimateString("cold-key") >= 2)
	// Output:
	// true true
}

func ExampleNewWithParams() {
	s := countmin.NewWithParams(64, 4)
	fmt.Println(s.Width(), s.Depth())
	// Output:
	// 64 4
}

func ExampleSketch_UnmarshalBinary() {
	src := countmin.NewWithParams(16, 2)
	src.AddString("k", 5)
	raw, _ := src.MarshalBinary()
	var dst countmin.Sketch
	err := dst.UnmarshalBinary(raw)
	fmt.Println(err == nil, dst.EstimateString("k") >= 5)
	// Output:
	// true true
}

func ExampleSketch_MarshalBinary() {
	s := countmin.NewWithParams(4, 2)
	raw, _ := s.MarshalBinary()
	fmt.Println(len(raw))
	// Output:
	// 88
}

func ExampleSketch_AppendBinary() {
	s := countmin.NewWithParams(4, 2)
	out, _ := s.AppendBinary([]byte("hdr:"))
	fmt.Println(string(out[:4]), len(out))
	// Output:
	// hdr: 92
}

func ExampleSketch_Add() {
	s := countmin.New(0.01, 0.01)
	s.Add([]byte("k"), 3)
	fmt.Println(s.Estimate([]byte("k")) >= 3)
	// Output:
	// true
}

func ExampleSketch_AddString() {
	s := countmin.New(0.01, 0.01)
	s.AddString("k", 3)
	fmt.Println(s.EstimateString("k") >= 3)
	// Output:
	// true
}

func ExampleSketch_Estimate() {
	s := countmin.New(0.01, 0.01)
	s.Add([]byte("k"), 7)
	fmt.Println(s.Estimate([]byte("k")) >= 7)
	// Output:
	// true
}

func ExampleSketch_EstimateString() {
	s := countmin.New(0.01, 0.01)
	s.AddString("k", 7)
	fmt.Println(s.EstimateString("k") >= 7)
	// Output:
	// true
}

func ExampleSketch_Total() {
	s := countmin.New(0.01, 0.01)
	s.AddString("a", 2)
	s.AddString("b", 5)
	fmt.Println(s.Total())
	// Output:
	// 7
}

func ExampleSketch_Width() {
	s := countmin.NewWithParams(32, 4)
	fmt.Println(s.Width())
	// Output:
	// 32
}

func ExampleSketch_Depth() {
	s := countmin.NewWithParams(32, 4)
	fmt.Println(s.Depth())
	// Output:
	// 4
}

func ExampleSketch_Union() {
	a := countmin.NewWithParams(32, 4)
	b := countmin.NewWithParams(32, 4)
	a.AddString("x", 3)
	b.AddString("x", 4)
	a.Union(b)
	fmt.Println(a.Total(), a.EstimateString("x") >= 7)
	// Output:
	// 7 true
}

func ExampleSketch_Compatible() {
	a := countmin.NewWithParams(32, 4)
	b := countmin.NewWithParams(32, 4)
	fmt.Println(a.Compatible(b))
	// Output:
	// true
}

func ExampleSketch_Clear() {
	s := countmin.NewWithParams(32, 4)
	s.AddString("x", 10)
	s.Clear()
	fmt.Println(s.Total())
	// Output:
	// 0
}

func ExampleSketch_Clone() {
	a := countmin.NewWithParams(32, 4)
	a.AddString("x", 10)
	b := a.Clone()
	fmt.Println(a.Compatible(b), b.Total())
	// Output:
	// true 10
}

func ExampleSketch_String() {
	s := countmin.NewWithParams(16, 2)
	fmt.Println(s.String())
	// Output:
	// countmin[width=16 depth=2 total=0]
}
