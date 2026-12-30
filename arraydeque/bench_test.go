package arraydeque_test

import (
	"testing"

	"github.com/lock14/collections/arraydeque"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkArrayDeque_PushBack(b *testing.B) {
	b.ReportAllocs()
	d := arraydeque.New[int]()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d.PushBack(i)
	}
}

func BenchmarkArrayDeque_PushBack_Preallocated(b *testing.B) {
	b.ReportAllocs()
	d := arraydeque.New[int](arraydeque.WithCapacity(b.N))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d.PushBack(i)
	}
}

func BenchmarkArrayDeque_PushBackPopFront(b *testing.B) {
	b.ReportAllocs()
	d := arraydeque.New[int](arraydeque.WithCapacity(1024))
	for i := 0; i < 512; i++ {
		d.PushBack(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d.PushBack(i)
		sinkInt, sinkBool = d.PopFront()
	}
}

func BenchmarkArrayDeque_PeekFront(b *testing.B) {
	b.ReportAllocs()
	d := arraydeque.New[int](arraydeque.WithCapacity(64))
	d.PushBack(42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkInt, sinkBool = d.PeekFront()
	}
}
