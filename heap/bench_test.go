package heap_test

import (
	"testing"

	"github.com/lock14/collections/heap"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkHeap_PushPop(b *testing.B) {
	b.ReportAllocs()
	h := heap.New[int](heap.WithCapacity(1024))
	for i := 0; i < 1000; i++ {
		h.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.Push(i)
		sinkInt, sinkBool = h.Pop()
	}
}

func BenchmarkHeap_Peek(b *testing.B) {
	b.ReportAllocs()
	h := heap.New[int](heap.WithCapacity(1024))
	for i := 0; i < 1000; i++ {
		h.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkInt, sinkBool = h.Peek()
	}
}
