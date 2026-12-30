package treemap_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/lock14/collections/treemap"
)

const benchSize = 1000

var (
	sinkInt  int
	sinkBool bool
)

func shuffledKeys(size int) []int {
	rng := rand.New(rand.NewPCG(42, uint64(size)))
	keys := make([]int, size)
	for i := range keys {
		keys[i] = i
	}
	rng.Shuffle(size, func(i, j int) {
		keys[i], keys[j] = keys[j], keys[i]
	})
	return keys
}

func BenchmarkTreeMap_Set(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			keys := shuffledKeys(size)
			for b.Loop() {
				m := treemap.New[int, int]()
				for _, k := range keys {
					m.Set(k, k)
				}
			}
		})
	}
}

func BenchmarkTreeMap_SetDelete(b *testing.B) {
	b.ReportAllocs()
	keys := shuffledKeys(benchSize)
	m := treemap.New[int, int]()
	for _, k := range keys {
		m.Set(k, k)
	}
	for i := 0; b.Loop(); i++ {
		k := keys[i%benchSize]
		m.Delete(k)
		m.Set(k, i)
	}
}

func BenchmarkTreeMap_Get(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			keys := shuffledKeys(size)
			m := treemap.New[int, int]()
			for _, k := range keys {
				m.Set(k, k)
			}
			for i := 0; b.Loop(); i++ {
				sinkInt, sinkBool = m.Get(keys[i%size])
			}
		})
	}
}

func BenchmarkTreeMap_Floor(b *testing.B) {
	b.ReportAllocs()
	m := treemap.New[int, int]()
	for i := 0; i < benchSize; i++ {
		m.Set(i*2, i)
	}
	for i := 0; b.Loop(); i++ {
		var v int
		sinkInt, v, sinkBool = m.Floor((i % benchSize) * 2)
		sinkInt += v
	}
}

func BenchmarkTreeMap_Higher(b *testing.B) {
	b.ReportAllocs()
	m := treemap.New[int, int]()
	for i := 0; i < benchSize; i++ {
		m.Set(i*2, i)
	}
	for i := 0; b.Loop(); i++ {
		var v int
		sinkInt, v, sinkBool = m.Higher((i % benchSize) * 2)
		sinkInt += v
	}
}

func BenchmarkTreeMap_First(b *testing.B) {
	b.ReportAllocs()
	m := treemap.New[int, int]()
	for i := 0; i < benchSize; i++ {
		m.Set(i, i)
	}
	for b.Loop() {
		k, v, ok := m.First()
		sinkInt = k + v
		sinkBool = ok
	}
}

func BenchmarkTreeMap_All(b *testing.B) {
	b.ReportAllocs()
	m := treemap.New[int, int]()
	for i := 0; i < benchSize; i++ {
		m.Set(i, i)
	}
	for b.Loop() {
		sum := 0
		for k, v := range m.All() {
			sum += k + v
		}
		sinkInt = sum
	}
}

func BenchmarkTreeMap_Between(b *testing.B) {
	b.ReportAllocs()
	const total = 10000
	m := treemap.New[int, int]()
	for i := 0; i < total; i++ {
		m.Set(i, i)
	}
	for b.Loop() {
		sum := 0
		for k, v := range m.Between(5000, 5020) {
			sum += k + v
		}
		sinkInt = sum
	}
}

func BenchmarkTreeMap_SetAll(b *testing.B) {
	b.ReportAllocs()
	src := treemap.New[int, int]()
	for i := 0; i < benchSize; i++ {
		src.Set(i, i)
	}
	for b.Loop() {
		dst := treemap.New[int, int]()
		dst.SetAll(src.All())
		sinkInt = dst.Len()
	}
}
