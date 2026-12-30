package bimap_test

import (
	"fmt"
	"testing"

	"github.com/lock14/collections/bimap"
)

var (
	sinkInt   int
	sinkBool  bool
	sinkBiMap *bimap.BiMap[int, int]
)

func BenchmarkBiMap_Set_Default(b *testing.B) {
	const n = 1024
	b.ReportAllocs()
	for b.Loop() {
		m := bimap.New[int, int]()
		for i := range n {
			m.Set(i, i+n)
		}
		sinkInt = m.Len()
	}
}

func BenchmarkBiMap_Set_WithCapacity(b *testing.B) {
	const n = 1024
	b.ReportAllocs()
	for b.Loop() {
		m := bimap.New[int, int](bimap.WithCapacity(n))
		for i := range n {
			m.Set(i, i+n)
		}
		sinkInt = m.Len()
	}
}

func BenchmarkBiMap_Get(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			m := bimap.New[int, int](bimap.WithCapacity(size))
			for i := range size {
				m.Set(i, i+size)
			}
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				sinkInt, sinkBool = m.Get(i % size)
			}
		})
	}
}

func BenchmarkBiMap_GetKey(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			m := bimap.New[int, int](bimap.WithCapacity(size))
			for i := range size {
				m.Set(i, i+size)
			}
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				sinkInt, sinkBool = m.GetKey((i % size) + size)
			}
		})
	}
}

func BenchmarkBiMap_Has(b *testing.B) {
	const n = 4096
	m := bimap.New[int, int](bimap.WithCapacity(n))
	for i := range n {
		m.Set(i, i+n)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkBool = m.Has(i % n)
	}
}

func BenchmarkBiMap_HasValue(b *testing.B) {
	const n = 4096
	m := bimap.New[int, int](bimap.WithCapacity(n))
	for i := range n {
		m.Set(i, i+n)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkBool = m.HasValue((i % n) + n)
	}
}

func BenchmarkBiMap_SetDelete(b *testing.B) {
	const n = 1024
	m := bimap.New[int, int](bimap.WithCapacity(n * 2))
	for i := range n {
		m.Set(i, i+10000)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		k := n + (i % n)
		m.Set(k, k+10000)
		m.Delete(k)
	}
}

func BenchmarkBiMap_Clone(b *testing.B) {
	const n = 1024
	m := bimap.New[int, int](bimap.WithCapacity(n))
	for i := range n {
		m.Set(i, i+n)
	}
	b.ReportAllocs()
	for b.Loop() {
		sinkBiMap = m.Clone()
	}
}

func BenchmarkBiMap_All(b *testing.B) {
	const n = 1024
	m := bimap.New[int, int](bimap.WithCapacity(n))
	for i := range n {
		m.Set(i, i+n)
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
