package arraylist_test

import (
	"testing"

	"github.com/lock14/collections/arraylist"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkArrayList_PushBack(b *testing.B) {
	b.ReportAllocs()
	l := arraylist.New[int]()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.PushBack(i)
	}
}

func BenchmarkArrayList_PushBack_Preallocated(b *testing.B) {
	b.ReportAllocs()
	l := arraylist.New[int](arraylist.WithCapacity(b.N))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.PushBack(i)
	}
}

func BenchmarkArrayList_Get(b *testing.B) {
	b.ReportAllocs()
	l := arraylist.New[int](arraylist.WithCapacity(1000))
	for i := 0; i < 1000; i++ {
		l.PushBack(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkInt = l.Get(i % 1000)
	}
}

func BenchmarkArrayList_PushBackPopBack(b *testing.B) {
	b.ReportAllocs()
	l := arraylist.New[int](arraylist.WithCapacity(16))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.PushBack(i)
		sinkInt, sinkBool = l.PopBack()
	}
}
