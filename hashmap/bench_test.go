package hashmap_test

import (
	"fmt"
	"maps"
	"testing"

	"github.com/lock14/collections/hashmap"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkHashMap_Set_Default(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				m := hashmap.New[int, int]()
				for i := range size {
					m.Set(i, i)
				}
				sinkInt = m.Len()
			}
		})
	}
}

func BenchmarkHashMap_Set_WithCapacity(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				m := hashmap.New[int, int](hashmap.WithCapacity(size))
				for i := range size {
					m.Set(i, i)
				}
				sinkInt = m.Len()
			}
		})
	}
}

func BenchmarkHashMap_Get(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			m := hashmap.New[int, int](hashmap.WithCapacity(size))
			for i := range size {
				m.Set(i, i)
			}
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				sinkInt, sinkBool = m.Get(i % size)
			}
		})
	}
}

func BenchmarkHashMap_Has(b *testing.B) {
	const size = 4096
	m := hashmap.New[int, int](hashmap.WithCapacity(size))
	for i := range size {
		m.Set(i, i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkBool = m.Has(i % size)
	}
}

func BenchmarkHashMap_SetDelete(b *testing.B) {
	const size = 1024
	m := hashmap.New[int, int](hashmap.WithCapacity(size * 2))
	for i := range size {
		m.Set(i, i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		k := size + (i % size)
		m.Set(k, i)
		m.Delete(k)
	}
}

func BenchmarkHashMap_All(b *testing.B) {
	const size = 1024
	m := hashmap.New[int, int](hashmap.WithCapacity(size))
	for i := range size {
		m.Set(i, i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for k, v := range m.All() {
			sum += k + v
		}
		sinkInt = sum
	}
}

func BenchmarkHashMap_SetAll(b *testing.B) {
	const size = 1000
	src := make(map[int]int, size)
	for i := range size {
		src[i] = i
	}
	b.ReportAllocs()
	for b.Loop() {
		m := hashmap.New[int, int](hashmap.WithCapacity(size))
		m.SetAll(maps.All(src))
		sinkInt = m.Len()
	}
}
