package multiset_test

import (
	"testing"

	"github.com/lock14/collections/multiset"
)

func BenchmarkMultiSet_AddDelete(b *testing.B) {
	const n = 4096
	s := multiset.New[int](multiset.WithCapacity(n))
	for i := range n {
		s.Add(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		k := i % n
		s.Add(k)
		s.Delete(k)
		i++
	}
}

func BenchmarkMultiSet_Count(b *testing.B) {
	const n = 4096
	s := multiset.New[int](multiset.WithCapacity(n))
	for i := range n {
		s.AddN(i, 3)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		_ = s.Count(i % n)
		i++
	}
}
