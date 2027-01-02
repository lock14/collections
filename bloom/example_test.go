package bloom_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/bloom"
)

func ExampleFilter_cachePrefilter() {
	// Partition URL ingestion across two compatible shards derived via Clone,
	// then merge them into a single prefilter with Union.
	primary := bloom.New[string](1000, 0.01)
	shard := primary.Clone()

	primary.Add("/api/v1/users")
	primary.AddAll(slices.Values([]string{"/api/v1/items", "/api/v1/health"}))
	shard.Add("/api/v1/orders")

	fmt.Printf("shards compatible: %v\n", primary.Compatible(shard))
	primary.Union(shard)

	// Inserted keys are guaranteed to return true (zero false negatives).
	fmt.Printf("shape: %s, bits: %d, hashes: %d\n",
		primary.String(), primary.BitLen(), primary.HashCount())
	fmt.Printf("has users: %v, has orders: %v, has items: %v\n",
		primary.Has("/api/v1/users"),
		primary.Has("/api/v1/orders"),
		primary.Has("/api/v1/items"))
	fmt.Printf("set bits > 0: %v, estimated >= 4: %v, fpr > 0: %v\n",
		primary.SetBits() > 0,
		primary.EstimatedCount() >= 4,
		primary.EstimatedFalsePositiveRate() > 0)

	primary.Clear()
	fmt.Printf("after clear set bits: %d, has users: %v\n",
		primary.SetBits(), primary.Has("/api/v1/users"))
	// Output:
	// shards compatible: true
	// shape: bloom[bits=9586 hashes=7], bits: 9586, hashes: 7
	// has users: true, has orders: true, has items: true
	// set bits > 0: true, estimated >= 4: true, fpr > 0: true
	// after clear set bits: 0, has users: false
}

func ExampleNewWithParams() {
	// Explicit dimensions let you size a filter to a fixed memory budget.
	// Separate Filter instances generate independent random hash seeds.
	a := bloom.NewWithParams[int](256, 4)
	b := bloom.NewWithParams[int](256, 4)
	a.Add(42)
	fmt.Printf("filter: %s, separate compatible: %v, has 42: %v\n",
		a.String(), a.Compatible(b), a.Has(42))
	// Output:
	// filter: bloom[bits=256 hashes=4], separate compatible: false, has 42: true
}

func ExampleBytesFilter_binarySnapshot() {
	// Build a deterministic cross-process prefilter, serialize it to bytes,
	// and restore it in a consumer process.
	producer := bloom.NewBytes(1000, 0.01)
	producer.AddString("object/sha256:aaa")
	producer.Add([]byte("object/sha256:bbb"))
	producer.AddAll(slices.Values([][]byte{
		[]byte("object/sha256:ccc"),
		[]byte("object/sha256:ddd"),
	}))

	wire, err := producer.MarshalBinary()
	if err != nil {
		panic(err)
	}
	framed, err := producer.AppendBinary([]byte("hdr:"))
	if err != nil {
		panic(err)
	}

	var consumer bloom.BytesFilter
	if err := consumer.UnmarshalBinary(wire); err != nil {
		panic(err)
	}

	fmt.Printf("shape: %s, bits: %d, hashes: %d\n",
		consumer.String(), consumer.BitLen(), consumer.HashCount())
	fmt.Printf("wire bytes: %d, framed prefix: %q, framed bytes: %d\n",
		len(wire), string(framed[:4]), len(framed))
	fmt.Printf("aaa: %v, bbb: %v, zzz: %v\n",
		consumer.Has([]byte("object/sha256:aaa")),
		consumer.HasString("object/sha256:bbb"),
		consumer.HasString("object/sha256:zzz"))
	fmt.Printf("set bits: %d, estimated: %d, fpr: %.4f\n",
		consumer.SetBits(),
		consumer.EstimatedCount(),
		consumer.EstimatedFalsePositiveRate())

	consumer.Clear()
	fmt.Printf("after clear set bits: %d, has aaa: %v\n",
		consumer.SetBits(), consumer.HasString("object/sha256:aaa"))
	// Output:
	// shape: bloom[bits=9586 hashes=7], bits: 9586, hashes: 7
	// wire bytes: 1224, framed prefix: "hdr:", framed bytes: 1228
	// aaa: true, bbb: true, zzz: false
	// set bits: 28, estimated: 4, fpr: 0.0000
	// after clear set bits: 0, has aaa: false
}

func ExampleBytesFilter_mergeShards() {
	// BytesFilter uses fixed seeds, so independently created filters with the
	// same dimensions are compatible and can be merged directly with Union.
	left := bloom.NewBytesWithParams(128, 3)
	right := bloom.NewBytesWithParams(128, 3)
	wider := bloom.NewBytesWithParams(256, 3)

	left.AddString("shard-a/key-1")
	right.AddString("shard-b/key-2")
	backup := left.Clone()
	left.Union(right)

	fmt.Printf("same dims compatible: %v, diff dims compatible: %v\n",
		backup.Compatible(right), left.Compatible(wider))
	fmt.Printf("merged has key-1: %v, key-2: %v, backup has key-2: %v\n",
		left.HasString("shard-a/key-1"),
		left.HasString("shard-b/key-2"),
		backup.HasString("shard-b/key-2"))
	// Output:
	// same dims compatible: true, diff dims compatible: false
	// merged has key-1: true, key-2: true, backup has key-2: false
}
