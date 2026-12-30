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

func BenchmarkLinkedHashSet_First(b *testing.B) {
	s := linkedhashset.New[int]()
	for i := range 64 {
		s.Add(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sinkInt, sinkBool = s.First()
	}
}

func BenchmarkLinkedHashSet_RetainAll(b *testing.B) {
	const size = 1000
	other := linkedhashset.New[int](linkedhashset.WithCapacity(size / 2))
	for i := 0; i < size; i += 2 {
		other.Add(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		s := linkedhashset.New[int](linkedhashset.WithCapacity(size))
		for i := range size {
			s.Add(i)
		}
		b.StartTimer()
		s.RetainAll(other)
		sinkInt = s.Len()
	}
}

func BenchmarkLinkedHashSet_AddEvict_LRU(b *testing.B) {
	const capSize = 1024
	s := linkedhashset.NewLRU[int](capSize, linkedhashset.WithCapacity(capSize))
	for i := range capSize {
		s.Add(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt, sinkBool = s.AddEvict(capSize + i)
	}
}
