package hashmap_test

import (
	"testing"

	"github.com/lock14/collections/hashmap"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkHashMap_Set(b *testing.B) {
	b.ReportAllocs()
	m := hashmap.New[int, int]()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Set(i, i)
	}
}

func BenchmarkHashMap_Set_Preallocated(b *testing.B) {
	b.ReportAllocs()
	m := hashmap.New[int, int](hashmap.WithCapacity(b.N))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Set(i, i)
	}
}

func BenchmarkHashMap_Get(b *testing.B) {
	b.ReportAllocs()
	m := hashmap.New[int, int](hashmap.WithCapacity(1000))
	for i := 0; i < 1000; i++ {
		m.Set(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkInt, sinkBool = m.Get(i % 1000)
	}
}
