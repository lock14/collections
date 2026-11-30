package hashset_test

import (
	"testing"

	"github.com/lock14/collections/hashset"
)

const benchSize = 1000

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkHashSet_Add(b *testing.B) {
	b.ReportAllocs()
	s := hashset.New[int]()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Add(i)
	}
}

func BenchmarkHashSet_Add_Preallocated(b *testing.B) {
	b.ReportAllocs()
	s := hashset.New[int](hashset.WithCapacity(b.N))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Add(i)
	}
}

func BenchmarkHashSet_AddRemove(b *testing.B) {
	b.ReportAllocs()
	s := hashset.New[int](hashset.WithCapacity(benchSize))
	for i := 0; i < benchSize; i++ {
		s.Add(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		k := i % benchSize
		s.RemoveElement(k)
		s.Add(k)
	}
}

func BenchmarkHashSet_Contains(b *testing.B) {
	b.ReportAllocs()
	s := hashset.New[int](hashset.WithCapacity(benchSize))
	for i := 0; i < benchSize; i++ {
		s.Add(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkBool = s.Contains(i % benchSize)
	}
}

func BenchmarkHashSet_All(b *testing.B) {
	b.ReportAllocs()
	s := hashset.New[int](hashset.WithCapacity(benchSize))
	for i := 0; i < benchSize; i++ {
		s.Add(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sum := 0
		for v := range s.All() {
			sum += v
		}
		sinkInt = sum
	}
}

func BenchmarkHashSet_RetainAll(b *testing.B) {
	b.ReportAllocs()
	const batch = 64
	other := hashset.New[int](hashset.WithCapacity(benchSize / 2))
	for i := 0; i < benchSize/2; i++ {
		other.Add(i)
	}
	sets := make([]*hashset.HashSet[int], batch)
	for k := range sets {
		sets[k] = hashset.New[int](hashset.WithCapacity(benchSize))
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		idx := i % batch
		if idx == 0 {
			b.StopTimer()
			count := min(batch, b.N-i)
			for k := 0; k < count; k++ {
				for j := benchSize / 2; j < benchSize; j++ {
					sets[k].Add(j)
				}
				if i == 0 {
					for j := 0; j < benchSize/2; j++ {
						sets[k].Add(j)
					}
				}
			}
			b.StartTimer()
		}
		sets[idx].RetainAll(other)
	}
}
