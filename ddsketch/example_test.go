package ddsketch_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/ddsketch"
)

func ExampleSketch_latencyPercentiles() {
	// Merge request latencies from two API workers and report exact endpoints
	// alongside estimated p50 and p99 percentiles.
	workerA := ddsketch.New(
		ddsketch.WithRelativeAccuracy(0.01),
		ddsketch.WithMaxBins(2048),
	)
	workerB := workerA.Clone()

	for ms := 10; ms <= 100; ms++ {
		workerA.Add(float64(ms))
	}
	workerB.AddAll(slices.Values([]float64{120, 150, 200}))
	workerB.AddN(450, 2)

	fmt.Printf("alpha=%.2f maxBins=%d compatible=%v\n",
		workerA.RelativeAccuracy(), workerA.MaxBins(), workerA.Compatible(workerB))
	workerA.Union(workerB)

	minV, _ := workerA.Min()
	maxV, _ := workerA.Max()
	p50, _ := workerA.Quantile(0.50)
	p99, _ := workerA.Quantile(0.99)
	fmt.Printf("merged: %s\n", workerA.String())
	fmt.Printf("count=%d min=%.1f max=%.1f p50=%.1f p99=%.1f\n",
		workerA.Count(), minV, maxV, p50, p99)
	// Output:
	// alpha=0.01 maxBins=2048 compatible=true
	// merged: ddsketch[alpha=0.01 maxBins=2048 count=96]
	// count=96 min=10.0 max=450.0 p50=57.4 p99=450.0
}

func ExampleSketch_signedDeltasAndBinary() {
	// Track signed clock-skew deltas (negative, zero, and positive), encode
	// them to binary, restore into a fresh Sketch, and clear the copy.
	src := ddsketch.New()
	src.AddAll(slices.Values([]float64{-25, -10, 0, 10, 25}))

	raw, err := src.MarshalBinary()
	if err != nil {
		panic(err)
	}
	framed, err := src.AppendBinary([]byte("dds:"))
	if err != nil {
		panic(err)
	}

	var dst ddsketch.Sketch
	if err := dst.UnmarshalBinary(raw); err != nil {
		panic(err)
	}
	median, _ := dst.Quantile(0.50)
	fmt.Printf("framed prefix=%q match=%v\n", string(framed[:4]), slices.Equal(framed[4:], raw))
	fmt.Printf("restored: %s median=%.1f\n", dst.String(), median)

	dst.Clear()
	fmt.Printf("after clear: count=%d\n", dst.Count())
	// Output:
	// framed prefix="dds:" match=true
	// restored: ddsketch[alpha=0.01 maxBins=2048 count=5] median=0.0
	// after clear: count=0
}

func ExampleSketch_Compatible() {
	// Sketches require matching relative accuracy and max bin limits to merge.
	a := ddsketch.New(ddsketch.WithRelativeAccuracy(0.01))
	b := ddsketch.New(ddsketch.WithRelativeAccuracy(0.01))
	c := ddsketch.New(ddsketch.WithRelativeAccuracy(0.05))
	fmt.Printf("a vs b: %v, a vs c: %v\n", a.Compatible(b), a.Compatible(c))
	// Output:
	// a vs b: true, a vs c: false
}
