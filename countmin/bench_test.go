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

func BenchmarkSketch_Add(b *testing.B) {
	s := countmin.New(0.01, 0.01)
	key := []byte("test/pkg/foo:TestBar")
	b.ReportAllocs()
	for b.Loop() {
		s.Add(key, 1)
	}
}

func BenchmarkSketch_Estimate(b *testing.B) {
	s := countmin.New(0.01, 0.01)
	key := []byte("test/pkg/foo:TestBar")
	s.Add(key, 42)
	b.ReportAllocs()
	for b.Loop() {
		sinkU64 = s.Estimate(key)
	}
}

func BenchmarkSketch_Union(b *testing.B) {
	a := countmin.New(0.01, 0.01)
	other := countmin.New(0.01, 0.01)
	other.AddString("hot", 10)
	b.ReportAllocs()
	for b.Loop() {
		a.Union(other)
	}
}

func BenchmarkSketch_ToBytes(b *testing.B) {
	s := countmin.New(0.01, 0.01)
	s.AddString("hot", 10)
	b.ReportAllocs()
	for b.Loop() {
		sinkU64 = uint64(len(s.ToBytes()))
	}
}

func BenchmarkSketch_FromBytes(b *testing.B) {
	s := countmin.New(0.01, 0.01)
	s.AddString("hot", 10)
	raw := s.ToBytes()
	b.ReportAllocs()
	for b.Loop() {
		dec, err := countmin.FromBytes(raw)
		if err != nil {
			b.Fatal(err)
		}
		sinkU64 = dec.Total()
	}
}
