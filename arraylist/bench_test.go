package arraylist_test

import (
	"testing"

	"github.com/lock14/collections/arraylist"
)

const benchSize = 1000

var sinkInt int

func BenchmarkArrayList_Add(b *testing.B) {
	b.ReportAllocs()
	l := arraylist.New[int]()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.Add(i)
	}
}

func BenchmarkArrayList_Add_Preallocated(b *testing.B) {
	b.ReportAllocs()
	l := arraylist.New[int](arraylist.WithCapacity(b.N))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.Add(i)
	}
}

func BenchmarkArrayList_AddRemove(b *testing.B) {
	b.ReportAllocs()
	l := arraylist.New[int](arraylist.WithCapacity(benchSize * 2))
	for i := 0; i < benchSize; i++ {
		l.Add(i)
	}
	var r int
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.Add(i)
		r = l.Remove()
	}
	sinkInt = r
}

func BenchmarkArrayList_Get(b *testing.B) {
	b.ReportAllocs()
	l := arraylist.Wrap(make([]int, benchSize))
	var r int
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r = l.Get(i % benchSize)
	}
	sinkInt = r
}

func BenchmarkArrayList_Peek(b *testing.B) {
	b.ReportAllocs()
	l := arraylist.Wrap(make([]int, benchSize))
	var r int
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r = l.Peek()
	}
	sinkInt = r
}

func BenchmarkArrayList_Set(b *testing.B) {
	b.ReportAllocs()
	l := arraylist.Wrap(make([]int, benchSize))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.Set(i%benchSize, i)
	}
}

func BenchmarkArrayList_All(b *testing.B) {
	b.ReportAllocs()
	l := arraylist.Wrap(make([]int, benchSize))
	var sum int
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for v := range l.All() {
			sum += v
		}
	}
	sinkInt = sum
}

func BenchmarkArrayList_Backward(b *testing.B) {
	b.ReportAllocs()
	l := arraylist.Wrap(make([]int, benchSize))
	var sum int
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for v := range l.Backward() {
			sum += v
		}
	}
	sinkInt = sum
}

func BenchmarkArrayList_Insert(b *testing.B) {
	const batch = 64
	l := arraylist.New[int](arraylist.WithCapacity(benchSize + batch))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i += batch {
		count := min(batch, b.N-i)
		b.StopTimer()
		l.Clear()
		for j := range benchSize {
			l.Add(j)
		}
		b.StartTimer()
		for j := range count {
			l.Insert(l.Size()/2, j)
		}
	}
	sinkInt = l.Size()
}

func BenchmarkArrayList_RemoveAt(b *testing.B) {
	const batch = 64
	l := arraylist.New[int](arraylist.WithCapacity(benchSize + batch))
	var r int
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i += batch {
		count := min(batch, b.N-i)
		b.StopTimer()
		l.Clear()
		for j := range benchSize + count {
			l.Add(j)
		}
		b.StartTimer()
		for range count {
			r = l.RemoveAt(l.Size() / 2)
		}
	}
	sinkInt = r
}
