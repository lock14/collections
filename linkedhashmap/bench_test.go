package linkedhashmap_test

import (
	"fmt"
	"maps"
	"testing"

	"github.com/lock14/collections/linkedhashmap"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkLinkedHashMap_Set_Default(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				m := linkedhashmap.New[int, int]()
				for i := range size {
					m.Set(i, i)
				}
				sinkInt = m.Len()
			}
		})
	}
}

func BenchmarkLinkedHashMap_Set_WithCapacity(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				m := linkedhashmap.New[int, int](linkedhashmap.WithCapacity(size))
				for i := range size {
					m.Set(i, i)
				}
				sinkInt = m.Len()
			}
		})
	}
}

func BenchmarkLinkedHashMap_Get_InsertionOrder(b *testing.B) {
	const size = 4096
	m := linkedhashmap.New[int, int](linkedhashmap.WithCapacity(size))
	for i := range size {
		m.Set(i, i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt, sinkBool = m.Get(i % size)
	}
}

func BenchmarkLinkedHashMap_Get_AccessOrder(b *testing.B) {
	const size = 4096
	m := linkedhashmap.New[int, int](
		linkedhashmap.WithCapacity(size),
		linkedhashmap.WithAccessOrder(),
	)
	for i := range size {
		m.Set(i, i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt, sinkBool = m.Get(i % size)
	}
}

func BenchmarkLinkedHashMap_LRU_Evict(b *testing.B) {
	const size = 1024
	m := linkedhashmap.NewLRU[int, int](size, linkedhashmap.WithCapacity(size))
	for i := range size {
		m.Set(i, i)
	}
	b.ReportAllocs()
	for i := size; b.Loop(); i++ {
		m.Set(i, i)
	}
}

func BenchmarkLinkedHashMap_SetDelete(b *testing.B) {
	const size = 1024
	m := linkedhashmap.New[int, int](linkedhashmap.WithCapacity(size * 2))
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

func BenchmarkLinkedHashMap_All(b *testing.B) {
	const size = 1024
	m := linkedhashmap.New[int, int](linkedhashmap.WithCapacity(size))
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

func BenchmarkLinkedHashMap_Backward(b *testing.B) {
	const size = 1024
	m := linkedhashmap.New[int, int](linkedhashmap.WithCapacity(size))
	for i := range size {
		m.Set(i, i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for k, v := range m.Backward() {
			sum += k + v
		}
		sinkInt = sum
	}
}

func BenchmarkLinkedHashMap_SetAll(b *testing.B) {
	const size = 1000
	src := make(map[int]int, size)
	for i := range size {
		src[i] = i
	}
	b.ReportAllocs()
	for b.Loop() {
		m := linkedhashmap.New[int, int](linkedhashmap.WithCapacity(size))
		m.SetAll(maps.All(src))
		sinkInt = m.Len()
	}
}

func BenchmarkLinkedHashMap_First(b *testing.B) {
	m := linkedhashmap.New[int, int]()
	for i := range 64 {
		m.Set(i, i)
	}
	b.ReportAllocs()
	for b.Loop() {
		var k int
		k, sinkInt, sinkBool = m.First()
		sinkInt += k
	}
}

func BenchmarkLinkedHashMap_Peek(b *testing.B) {
	const size = 1024
	m := linkedhashmap.NewLRU[int, int](size, linkedhashmap.WithCapacity(size))
	for i := range size {
		m.Set(i, i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt, sinkBool = m.Peek(i % size)
	}
}

func BenchmarkLinkedHashMap_SetEvict_LRU(b *testing.B) {
	const capSize = 1024
	m := linkedhashmap.NewLRU[int, int](capSize, linkedhashmap.WithCapacity(capSize))
	for i := range capSize {
		m.Set(i, i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		ek, ev, evicted := m.SetEvict(capSize+i, i)
		sinkInt = ek + ev
		sinkBool = evicted
	}
}
