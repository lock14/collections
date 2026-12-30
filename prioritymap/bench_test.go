package prioritymap_test

import (
	"testing"

	"github.com/lock14/collections/prioritymap"
)

func BenchmarkPriorityMap_SetUpdate(b *testing.B) {
	const n = 1024
	p := prioritymap.New[int, int](prioritymap.WithCapacity(n))
	for i := range n {
		p.Set(i, i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		k := i % n
		p.Set(k, (i*31)%n)
		i++
	}
}

func BenchmarkPriorityMap_PushPop(b *testing.B) {
	const n = 1024
	p := prioritymap.New[int, int](prioritymap.WithCapacity(n))
	for i := range n {
		p.Set(i, i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		k, _, _ := p.Pop()
		p.Set(k, (i*37)%n)
		i++
	}
}

func BenchmarkPriorityMap_Get(b *testing.B) {
	const n = 1024
	p := prioritymap.New[int, int](prioritymap.WithCapacity(n))
	for i := range n {
		p.Set(i, i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		_, _ = p.Get(i % n)
		i++
	}
}

func BenchmarkPriorityMap_Peek(b *testing.B) {
	p := prioritymap.New[int, int](prioritymap.WithCapacity(64))
	for i := range 64 {
		p.Set(i, i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _, _ = p.Peek()
	}
}
