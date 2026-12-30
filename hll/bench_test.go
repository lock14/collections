package hll_test

import (
	"testing"

	"github.com/lock14/collections/hll"
)

var sinkU64 uint64

func BenchmarkSketch_AddString(b *testing.B) {
	h := hll.New()
	const key = "request:user:0123456789abcdef"
	b.ReportAllocs()
	for b.Loop() {
		h.AddString(key)
	}
}

func BenchmarkSketch_Count(b *testing.B) {
	h := hll.New()
	for i := range 1000 {
		h.AddHash(uint64(i) * 0x9e3779b97f4a7c15)
	}
	b.ReportAllocs()
	for b.Loop() {
		sinkU64 = h.Count()
	}
}

func BenchmarkSketch_Add(b *testing.B) {
	h := hll.New()
	key := []byte("request:user:0123456789abcdef")
	b.ReportAllocs()
	for b.Loop() {
		h.Add(key)
	}
}

func BenchmarkSketch_AddHash(b *testing.B) {
	h := hll.New()
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		h.AddHash(uint64(i) * 0x9e3779b97f4a7c15)
	}
}

func BenchmarkSketch_Union(b *testing.B) {
	a := hll.New()
	other := hll.New()
	for i := range 1000 {
		other.AddHash(uint64(i) * 0x9e3779b97f4a7c15)
	}
	b.ReportAllocs()
	for b.Loop() {
		a.Union(other)
	}
}

func BenchmarkSketch_ToBytes(b *testing.B) {
	h := hll.New()
	for i := range 1000 {
		h.AddHash(uint64(i) * 0x9e3779b97f4a7c15)
	}
	b.ReportAllocs()
	for b.Loop() {
		sinkU64 = uint64(len(h.ToBytes()))
	}
}

func BenchmarkSketch_FromBytes(b *testing.B) {
	h := hll.New()
	for i := range 1000 {
		h.AddHash(uint64(i) * 0x9e3779b97f4a7c15)
	}
	raw := h.ToBytes()
	b.ReportAllocs()
	for b.Loop() {
		dec, err := hll.FromBytes(raw)
		if err != nil {
			b.Fatal(err)
		}
		sinkU64 = dec.Count()
	}
}
