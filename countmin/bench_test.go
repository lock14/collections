package countmin_test

import (
	"testing"

	"github.com/lock14/collections/countmin"
)

var sinkU64 uint64

func BenchmarkSketch_AddString(b *testing.B) {
	s := countmin.New(0.01, 0.01)
	const key = "test/pkg/foo:TestBar"
	b.ReportAllocs()
	for b.Loop() {
		s.AddString(key, 1)
	}
}

func BenchmarkSketch_EstimateString(b *testing.B) {
	s := countmin.New(0.01, 0.01)
	const key = "test/pkg/foo:TestBar"
	s.AddString(key, 42)
	b.ReportAllocs()
	for b.Loop() {
		sinkU64 = s.EstimateString(key)
	}
}
