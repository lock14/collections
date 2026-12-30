package bitset_test

import (
	"testing"

	"github.com/lock14/collections/bitset"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkBitSet_Add(b *testing.B) {
	b.ReportAllocs()
	s := bitset.New(bitset.WithCapacity(b.N))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Add(i)
	}
}

func BenchmarkBitSet_Has(b *testing.B) {
	b.ReportAllocs()
	s := bitset.New(bitset.WithCapacity(10000))
	for i := 0; i < 10000; i += 2 {
		s.Add(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkBool = s.Has(i % 10000)
		sinkInt = s.Len()
	}
}
