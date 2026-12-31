package hashset_test

import (
	"fmt"
	"testing"

	"github.com/lock14/collections/hashset"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkHashSet_Add_Default(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				s := hashset.New[int]()
				for i := range size {
					s.Add(i)
				}
				sinkInt = s.Len()
			}
		})
	}
}

func BenchmarkHashSet_Add_WithCapacity(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				s := hashset.New[int](hashset.WithCapacity(size))
				for i := range size {
					s.Add(i)
				}
				sinkInt = s.Len()
			}
		})
	}
}

func BenchmarkHashSet_Has(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			s := hashset.New[int](hashset.WithCapacity(size))
			for i := range size {
				s.Add(i)
			}
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				sinkBool = s.Has(i % size)
			}
		})
	}
}

func BenchmarkHashSet_AddDelete(b *testing.B) {
	const size = 1024
	s := hashset.New[int](hashset.WithCapacity(size * 2))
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

func BenchmarkHashSet_All(b *testing.B) {
	const size = 1024
	s := hashset.New[int](hashset.WithCapacity(size))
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

func BenchmarkHashSet_Intersect(b *testing.B) {
	const size = 1000
	other := hashset.New[int](hashset.WithCapacity(size / 2))
	for i := 0; i < size; i += 2 {
		other.Add(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		s := hashset.New[int](hashset.WithCapacity(size))
		for i := range size {
			s.Add(i)
		}
		b.StartTimer()
		s.Intersect(other)
		sinkInt = s.Len()
	}
}
