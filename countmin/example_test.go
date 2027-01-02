package countmin_test

import (
	"fmt"

	"github.com/lock14/collections/countmin"
)

func ExampleSketch_heavyHitters() {
	// Track approximate request frequencies across a stream in fixed memory.
	s := countmin.New(0.01, 0.01)
	s.AddString("/api/v1/search", 120)
	s.AddString("/api/v1/search", 30)
	s.Add([]byte("/api/v1/login"), 12)
	s.AddString("/api/v1/health", 2)

	fmt.Printf("sketch: %s\n", s.String())
	fmt.Printf("dims: width=%d depth=%d total=%d\n",
		s.Width(), s.Depth(), s.Total())
	fmt.Printf("search=%d login=%d health=%d missing=%d\n",
		s.EstimateString("/api/v1/search"),
		s.Estimate([]byte("/api/v1/login")),
		s.EstimateString("/api/v1/health"),
		s.EstimateString("/api/v1/missing"))

	s.Clear()
	fmt.Printf("after clear total=%d\n", s.Total())
	// Output:
	// sketch: countmin[width=272 depth=5 total=164]
	// dims: width=272 depth=5 total=164
	// search=150 login=12 health=2 missing=0
	// after clear total=0
}

func ExampleSketch_mergeShards() {
	// Independently populated sketches with matching dimensions merge
	// losslessly via Union.
	regionA := countmin.NewWithParams(64, 4)
	regionB := regionA.Clone()
	wider := countmin.NewWithParams(128, 4)

	regionA.AddString("tenant:acme", 40)
	regionA.AddString("tenant:globex", 5)
	regionB.AddString("tenant:acme", 25)
	regionB.AddString("tenant:initech", 10)

	fmt.Printf("same dims compatible: %v, diff width compatible: %v\n",
		regionA.Compatible(regionB), regionA.Compatible(wider))

	regionA.Union(regionB)
	fmt.Printf("merged acme=%d globex=%d initech=%d total=%d\n",
		regionA.EstimateString("tenant:acme"),
		regionA.EstimateString("tenant:globex"),
		regionA.EstimateString("tenant:initech"),
		regionA.Total())
	// Output:
	// same dims compatible: true, diff width compatible: false
	// merged acme=65 globex=5 initech=10 total=80
}

func ExampleSketch_binaryRoundTrip() {
	// Serialize a compact sketch to a framed buffer and restore it.
	src := countmin.NewWithParams(16, 2)
	src.AddString("hot-key", 17)
	src.Add([]byte("warm-key"), 3)

	raw, err := src.MarshalBinary()
	if err != nil {
		panic(err)
	}
	framed, err := src.AppendBinary([]byte("cms:"))
	if err != nil {
		panic(err)
	}

	var dst countmin.Sketch
	if err := dst.UnmarshalBinary(raw); err != nil {
		panic(err)
	}

	fmt.Printf("wire bytes: %d, framed prefix: %q, framed bytes: %d\n",
		len(raw), string(framed[:4]), len(framed))
	fmt.Printf("restored: %s, hot-key=%d warm-key=%d\n",
		dst.String(),
		dst.EstimateString("hot-key"),
		dst.Estimate([]byte("warm-key")))
	// Output:
	// wire bytes: 280, framed prefix: "cms:", framed bytes: 284
	// restored: countmin[width=16 depth=2 total=20], hot-key=17 warm-key=3
}
