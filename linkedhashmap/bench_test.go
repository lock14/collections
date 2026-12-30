package linkedhashmap_test

import (
	"testing"

	"github.com/lock14/collections/linkedhashmap"
)

const benchSize = 1000

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkLinkedHashMap_Set(b *testing.B) {
	b.ReportAllocs()
	m := linkedhashmap.New[int, int]()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Set(i, i)
	}
}

func BenchmarkLinkedHashMap_Set_Evict(b *testing.B) {
	b.ReportAllocs()
	m := linkedhashmap.NewLRU[int, int](benchSize, linkedhashmap.WithCapacity(benchSize))
	for i := 0; i < benchSize; i++ {
		m.Set(i, i)
	}
	b.ResetTimer()
	for i := benchSize; i < b.N+benchSize; i++ {
		m.Set(i, i)
	}
}

func BenchmarkLinkedHashMap_Get_AccessOrder(b *testing.B) {
	b.ReportAllocs()
	m := linkedhashmap.New[int, int](
		linkedhashmap.WithCapacity(benchSize),
		linkedhashmap.WithAccessOrder(),
	)
	for i := 0; i < benchSize; i++ {
		m.Set(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkInt, sinkBool = m.Get(i % benchSize)
	}
}
