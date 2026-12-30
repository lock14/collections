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
