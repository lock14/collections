package multiset_test

import (
	"fmt"
	"testing"

	"github.com/lock14/collections/multiset"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkMultiSet_Add_Default(b *testing.B) {
	const n = 1024
	b.ReportAllocs()
	for b.Loop() {
		s := multiset.New[int]()
		for i := range n {
			s.Add(i)
		}
		sinkInt = s.Len()
	}
}

func BenchmarkMultiSet_Add_WithCapacity(b *testing.B) {
	const n = 1024
	b.ReportAllocs()
	for b.Loop() {
		s := multiset.New[int](multiset.WithCapacity(n))
		for i := range n {
			s.Add(i)
		}
		sinkInt = s.Len()
	}
}

func BenchmarkMultiSet_AddDelete(b *testing.B) {
	const n = 4096
	s := multiset.New[int](multiset.WithCapacity(n))
	for i := range n {
		s.Add(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		k := i % n
		s.Add(k)
		s.Delete(k)
	}
}

func BenchmarkMultiSet_AddNDeleteN(b *testing.B) {
	const n = 4096
	s := multiset.New[int](multiset.WithCapacity(n))
	for i := range n {
		s.AddN(i, 5)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		k := i % n
		s.AddN(k, 3)
		s.DeleteN(k, 3)
	}
}

func BenchmarkMultiSet_Count(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			s := multiset.New[int](multiset.WithCapacity(size))
			for i := range size {
				s.AddN(i, 3)
			}
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				sinkInt = s.Count(i % size)
			}
		})
	}
}

func BenchmarkMultiSet_Has(b *testing.B) {
	const n = 4096
	s := multiset.New[int](multiset.WithCapacity(n))
	for i := range n {
		s.Add(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkBool = s.Has(i % n)
	}
}

func BenchmarkMultiSet_Counts(b *testing.B) {
	const n = 1024
	s := multiset.New[int](multiset.WithCapacity(n))
	for i := range n {
		s.AddN(i, 3)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for e, c := range s.Counts() {
			sum += e + c
		}
		sinkInt = sum
	}
}

func BenchmarkMultiSet_All(b *testing.B) {
	const n = 512
	s := multiset.New[int](multiset.WithCapacity(n))
	for i := range n {
		s.AddN(i, 2)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for e := range s.All() {
			sum += e
		}
		sinkInt = sum
	}
}
