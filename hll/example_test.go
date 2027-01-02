package hll_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/hll"
)

func ExampleSketch_distinctUsers() {
	// Estimate distinct users across two overlapping shards, then merge them
	// losslessly with Union.
	shardA := hll.New(hll.WithPrecision(12))
	shardB := shardA.Clone()

	for i := range 500 {
		shardA.AddString(fmt.Sprintf("user-%d", i))
	}
	for i := 250; i < 750; i++ {
		shardB.AddString(fmt.Sprintf("user-%d", i))
	}
	shardB.Add([]byte("service-account"))
	shardB.AddAll(slices.Values([][]byte{[]byte("bot-a"), []byte("bot-b")}))
	shardB.AddHash(0x123456789abcdef0)

	fmt.Printf("precision: %d, shards compatible: %v\n",
		shardA.Precision(), shardA.Compatible(shardB))
	shardA.Union(shardB)
	fmt.Printf("merged: %s, count=%d\n", shardA.String(), shardA.Count())
	// Output:
	// precision: 12, shards compatible: true
	// merged: hll[p=12 count=745], count=745
}

func ExampleSketch_binaryRoundTrip() {
	// Serialize a sparse sketch to binary, frame it with AppendBinary, and
	// decode it into a fresh Sketch value.
	src := hll.New(hll.WithPrecision(8))
	src.AddString("session-1")
	src.AddString("session-2")
	src.AddString("session-2")

	raw, err := src.MarshalBinary()
	if err != nil {
		panic(err)
	}
	framed, err := src.AppendBinary([]byte("hll:"))
	if err != nil {
		panic(err)
	}

	var dst hll.Sketch
	if err := dst.UnmarshalBinary(raw); err != nil {
		panic(err)
	}

	fmt.Printf("wire bytes: %d, framed prefix: %q, framed bytes: %d\n",
		len(raw), string(framed[:4]), len(framed))
	fmt.Printf("restored: %s, compatible: %v\n",
		dst.String(), dst.Compatible(src))

	dst.Clear()
	fmt.Printf("after clear: %s, count=%d\n", dst.String(), dst.Count())
	// Output:
	// wire bytes: 14, framed prefix: "hll:", framed bytes: 18
	// restored: hll[p=8 count=2], compatible: true
	// after clear: hll[p=8 count=0], count=0
}

func ExampleSketch_Compatible() {
	// Sketches can only be merged with Union when their precisions match.
	p8 := hll.New(hll.WithPrecision(8))
	p8Other := hll.New(hll.WithPrecision(8))
	p10 := hll.New(hll.WithPrecision(10))

	fmt.Printf("p8 vs p8: %v, p8 vs p10: %v\n",
		p8.Compatible(p8Other), p8.Compatible(p10))
	// Output:
	// p8 vs p8: true, p8 vs p10: false
}
