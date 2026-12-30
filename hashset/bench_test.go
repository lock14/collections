package hashset_test

import (
	"testing"

	"github.com/lock14/collections/hashset"
)

var (
	sinkBool bool
)

func BenchmarkHashSet_Add(b *testing.B) {
	b.ReportAllocs()
	s := hashset.New[int]()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Add(i)
	}
}

func BenchmarkHashSet_Has(b *testing.B) {
	b.ReportAllocs()
	s := hashset.New[int](hashset.WithCapacity(1000))
	for i := 0; i < 1000; i++ {
		s.Add(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkBool = s.Has(i % 1000)
	}
}
