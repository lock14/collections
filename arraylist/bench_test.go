package arraylist_test

import (
	"fmt"
	"testing"

	"github.com/lock14/collections/arraylist"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkArrayList_PushBack_Default(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				l := arraylist.New[int]()
				for i := range size {
					l.PushBack(i)
				}
				sinkInt = l.Len()
			}
		})
	}
}

func BenchmarkArrayList_PushBack_WithCapacity(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				l := arraylist.New[int](arraylist.WithCapacity(size))
				for i := range size {
					l.PushBack(i)
				}
				sinkInt = l.Len()
			}
		})
	}
}

func BenchmarkArrayList_Get(b *testing.B) {
	const size = 1024
	l := arraylist.New[int](arraylist.WithCapacity(size))
	for i := range size {
		l.PushBack(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt = l.Get(i & (size - 1))
	}
}

func BenchmarkArrayList_Set(b *testing.B) {
	const size = 1024
	l := arraylist.New[int](arraylist.WithCapacity(size))
	for i := range size {
		l.PushBack(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		l.Set(i&(size-1), i)
	}
}

func BenchmarkArrayList_InsertRemoveMiddle(b *testing.B) {
	const size = 1024
	l := arraylist.New[int](arraylist.WithCapacity(size + 1))
	for i := range size {
		l.PushBack(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		l.Insert(size/2, i)
		sinkInt = l.RemoveAt(size / 2)
	}
}

func BenchmarkArrayList_PushPopBack(b *testing.B) {
	l := arraylist.New[int](arraylist.WithCapacity(1024))
	for i := range 512 {
		l.PushBack(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		l.PushBack(i)
		sinkInt, sinkBool = l.PopBack()
	}
}

func BenchmarkArrayList_All(b *testing.B) {
	const size = 1024
	l := arraylist.New[int](arraylist.WithCapacity(size))
	for i := range size {
		l.PushBack(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for v := range l.All() {
			sum += v
		}
		sinkInt = sum
	}
}

func BenchmarkArrayList_Backward(b *testing.B) {
	const size = 1024
	l := arraylist.New[int](arraylist.WithCapacity(size))
	for i := range size {
		l.PushBack(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for v := range l.Backward() {
			sum += v
		}
		sinkInt = sum
	}
}

func BenchmarkArrayList_PeekBack(b *testing.B) {
	l := arraylist.New[int]()
	l.PushBack(42)
	b.ReportAllocs()
	for b.Loop() {
		sinkInt, sinkBool = l.PeekBack()
	}
}
