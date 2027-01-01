package arraydeque_test

import (
	"fmt"
	"testing"

	"github.com/lock14/collections/arraydeque"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkArrayDeque_PushBack_Default(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				d := arraydeque.New[int]()
				for i := range size {
					d.PushBack(i)
				}
				sinkInt = d.Len()
			}
		})
	}
}

func BenchmarkArrayDeque_PushBack_WithCapacity(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				d := arraydeque.New[int](arraydeque.WithCapacity(size))
				for i := range size {
					d.PushBack(i)
				}
				sinkInt = d.Len()
			}
		})
	}
}

func BenchmarkArrayDeque_PushFront_WithCapacity(b *testing.B) {
	const size = 1000
	b.ReportAllocs()
	for b.Loop() {
		d := arraydeque.New[int](arraydeque.WithCapacity(size))
		for i := range size {
			d.PushFront(i)
		}
		sinkInt = d.Len()
	}
}

func BenchmarkArrayDeque_Queue_PushBackPopFront(b *testing.B) {
	d := arraydeque.New[int](arraydeque.WithCapacity(1024))
	for i := range 512 {
		d.PushBack(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		d.PushBack(i)
		sinkInt, sinkBool = d.PopFront()
	}
}

func BenchmarkArrayDeque_Stack_PushBackPopBack(b *testing.B) {
	d := arraydeque.New[int](arraydeque.WithCapacity(1024))
	for i := range 512 {
		d.PushBack(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		d.PushBack(i)
		sinkInt, sinkBool = d.PopBack()
	}
}

func BenchmarkArrayDeque_PeekFront(b *testing.B) {
	d := arraydeque.New[int]()
	d.PushBack(42)
	b.ReportAllocs()
	for b.Loop() {
		sinkInt, sinkBool = d.PeekFront()
	}
}

func BenchmarkArrayDeque_PeekBack(b *testing.B) {
	d := arraydeque.New[int]()
	d.PushBack(42)
	b.ReportAllocs()
	for b.Loop() {
		sinkInt, sinkBool = d.PeekBack()
	}
}

func BenchmarkArrayDeque_All(b *testing.B) {
	d := arraydeque.New[int](arraydeque.WithCapacity(1024))
	for i := range 1024 {
		d.PushBack(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for v := range d.All() {
			sum += v
		}
		sinkInt = sum
	}
}

func BenchmarkArrayDeque_Backward(b *testing.B) {
	d := arraydeque.New[int](arraydeque.WithCapacity(1024))
	for i := range 1024 {
		d.PushBack(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for v := range d.Backward() {
			sum += v
		}
		sinkInt = sum
	}
}

func BenchmarkArrayDeque_Get(b *testing.B) {
	d := arraydeque.New[int](arraydeque.WithCapacity(1024))
	for i := range 1024 {
		d.PushBack(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt = d.Get(i & 1023)
	}
}

func BenchmarkArrayDeque_Set(b *testing.B) {
	d := arraydeque.New[int](arraydeque.WithCapacity(1024))
	for i := range 1024 {
		d.PushBack(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		d.Set(i&1023, i)
	}
}
