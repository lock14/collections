package linkedhashset_test

import (
	"testing"

	"github.com/lock14/collections/linkedhashset"
)

var sinkBool bool

func BenchmarkLinkedHashSet_Add_Evict(b *testing.B) {
	b.ReportAllocs()
	s := linkedhashset.NewLRU[int](1000, linkedhashset.WithCapacity(1000))
	for i := 0; i < 1000; i++ {
		s.Add(i)
	}
	b.ResetTimer()
	for i := 1000; i < b.N+1000; i++ {
		s.Add(i)
	}
}

func BenchmarkLinkedHashSet_Has(b *testing.B) {
	b.ReportAllocs()
	s := linkedhashset.New[int](linkedhashset.WithCapacity(1000))
	for i := 0; i < 1000; i++ {
		s.Add(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkBool = s.Has(i % 1000)
	}
}
