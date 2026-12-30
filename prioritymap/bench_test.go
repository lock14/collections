package prioritymap_test

import (
	"fmt"
	"testing"

	"github.com/lock14/collections/prioritymap"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkPriorityMap_Set_Default(b *testing.B) {
	const n = 1024
	b.ReportAllocs()
	for b.Loop() {
		p := prioritymap.New[int, int]()
		for i := range n {
			p.Set(i, n-i)
		}
		sinkInt = p.Len()
	}
}

func BenchmarkPriorityMap_Set_WithCapacity(b *testing.B) {
	const n = 1024
	b.ReportAllocs()
	for b.Loop() {
		p := prioritymap.New[int, int](prioritymap.WithCapacity(n))
		for i := range n {
			p.Set(i, n-i)
		}
		sinkInt = p.Len()
	}
}

func BenchmarkPriorityMap_SetUpdate(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			p := prioritymap.New[int, int](prioritymap.WithCapacity(size))
			for i := range size {
				p.Set(i, i)
			}
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				p.Set(i%size, (i*31)%size)
			}
		})
	}
}

func BenchmarkPriorityMap_PushPop(b *testing.B) {
	const n = 1024
	p := prioritymap.New[int, int](prioritymap.WithCapacity(n))
	for i := range n {
		p.Set(i, i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		k, pr, ok := p.Pop()
		sinkInt = pr
		sinkBool = ok
		p.Set(k, (i*37)%n)
	}
}

func BenchmarkPriorityMap_Delete(b *testing.B) {
	const n = 1024
	p := prioritymap.New[int, int](prioritymap.WithCapacity(n + 1))
	for i := range n {
		p.Set(i, i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		k := i % n
		p.Delete(k)
		p.Set(k, k)
	}
}

func BenchmarkPriorityMap_Get(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			p := prioritymap.New[int, int](prioritymap.WithCapacity(size))
			for i := range size {
				p.Set(i, i)
			}
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				sinkInt, sinkBool = p.Get(i % size)
			}
		})
	}
}

func BenchmarkPriorityMap_Has(b *testing.B) {
	const n = 1024
	p := prioritymap.New[int, int](prioritymap.WithCapacity(n))
	for i := range n {
		p.Set(i, i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkBool = p.Has(i % n)
	}
}

func BenchmarkPriorityMap_Peek(b *testing.B) {
	p := prioritymap.New[int, int](prioritymap.WithCapacity(64))
	for i := range 64 {
		p.Set(i, i)
	}
	b.ReportAllocs()
	for b.Loop() {
		var k int
		k, sinkInt, sinkBool = p.Peek()
		sinkInt += k
	}
}

func BenchmarkPriorityMap_All(b *testing.B) {
	const n = 1024
	p := prioritymap.New[int, int](prioritymap.WithCapacity(n))
	for i := range n {
		p.Set(i, i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for k, pr := range p.All() {
			sum += k + pr
		}
		sinkInt = sum
	}
}

func BenchmarkPriorityMap_Values(b *testing.B) {
	const n = 1024
	p := prioritymap.New[int, int](prioritymap.WithCapacity(n))
	for i := range n {
		p.Set(i, i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for pr := range p.Values() {
			sum += pr
		}
		sinkInt = sum
	}
}
