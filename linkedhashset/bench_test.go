package linkedhashset_test

import (
	"fmt"
	"testing"

	"github.com/lock14/collections/linkedhashset"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkLinkedHashSet_Add_Default(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				s := linkedhashset.New[int]()
				for i := range size {
					s.Add(i)
				}
				sinkInt = s.Len()
			}
		})
	}
}

func BenchmarkLinkedHashSet_Add_WithCapacity(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				s := linkedhashset.New[int](linkedhashset.WithCapacity(size))
				for i := range size {
					s.Add(i)
				}
				sinkInt = s.Len()
			}
		})
	}
}

func BenchmarkLinkedHashSet_Has(b *testing.B) {
	const size = 4096
	s := linkedhashset.New[int](linkedhashset.WithCapacity(size))
	for i := range size {
		s.Add(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkBool = s.Has(i % size)
	}
}

func BenchmarkLinkedHashSet_LRU_Evict(b *testing.B) {
	const size = 1024
	s := linkedhashset.NewLRU[int](size, linkedhashset.WithCapacity(size))
	for i := range size {
		s.Add(i)
	}
	b.ReportAllocs()
	for i := size; b.Loop(); i++ {
		s.Add(i)
	}
}

func BenchmarkLinkedHashSet_AddDelete(b *testing.B) {
	const size = 1024
	s := linkedhashset.New[int](linkedhashset.WithCapacity(size * 2))
	for i := range size {
		s.Add(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		k := size + (i % size)
		s.Add(k)
		s.Delete(k)
	}
}

func BenchmarkLinkedHashSet_All(b *testing.B) {
	const size = 1024
	s := linkedhashset.New[int](linkedhashset.WithCapacity(size))
	for i := range size {
		s.Add(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for v := range s.All() {
			sum += v
		}
		sinkInt = sum
	}
}

func BenchmarkLinkedHashSet_Backward(b *testing.B) {
	const size = 1024
	s := linkedhashset.New[int](linkedhashset.WithCapacity(size))
	for i := range size {
		s.Add(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for v := range s.Backward() {
			sum += v
		}
		sinkInt = sum
	}
}
