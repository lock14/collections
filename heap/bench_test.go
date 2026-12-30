package heap_test

import (
	"fmt"
	"testing"

	"github.com/lock14/collections/heap"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkHeap_Push_Default(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				h := heap.New[int]()
				for i := range size {
					h.Push(size - i)
				}
				sinkInt = h.Len()
			}
		})
	}
}

func BenchmarkHeap_Push_WithCapacity(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				h := heap.New[int](heap.WithCapacity(size))
				for i := range size {
					h.Push(size - i)
				}
				sinkInt = h.Len()
			}
		})
	}
}

func BenchmarkHeap_PushPop(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			h := heap.New[int](heap.WithCapacity(size + 1))
			for i := range size {
				h.Push(i)
			}
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				h.Push(i)
				sinkInt, sinkBool = h.Pop()
			}
		})
	}
}

func BenchmarkHeap_Peek(b *testing.B) {
	h := heap.New[int](heap.WithCapacity(1024))
	for i := range 1000 {
		h.Push(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sinkInt, sinkBool = h.Peek()
	}
}

func BenchmarkHeap_All(b *testing.B) {
	const size = 1024
	h := heap.New[int](heap.WithCapacity(size))
	for i := range size {
		h.Push(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for v := range h.All() {
			sum += v
		}
		sinkInt = sum
	}
}
