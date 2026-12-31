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

func BenchmarkSketch_MarshalBinary(b *testing.B) {
	s := countmin.New(0.01, 0.01)
	s.AddString("hot", 10)
	b.ReportAllocs()
	for b.Loop() {
		raw, err := s.MarshalBinary()
		if err != nil {
			b.Fatal(err)
		}
		sinkU64 = uint64(len(raw))
	}
}

func BenchmarkSketch_AppendBinary(b *testing.B) {
	s := countmin.New(0.01, 0.01)
	s.AddString("hot", 10)
	buf := make([]byte, 0, 4096)
	b.ReportAllocs()
	for b.Loop() {
		var err error
		buf, err = s.AppendBinary(buf[:0])
		if err != nil {
			b.Fatal(err)
		}
		sinkU64 = uint64(len(buf))
	}
}

func BenchmarkSketch_UnmarshalBinary(b *testing.B) {
	s := countmin.New(0.01, 0.01)
	s.AddString("hot", 10)
	raw, err := s.MarshalBinary()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		var dec countmin.Sketch
		if err := dec.UnmarshalBinary(raw); err != nil {
			b.Fatal(err)
		}
		sinkU64 = dec.Total()
	}
}
