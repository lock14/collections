package disjointset_test

import (
	"fmt"
	"testing"

	"github.com/lock14/collections/disjointset"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkDisjointSet_Add_Default(b *testing.B) {
	const n = 1024
	b.ReportAllocs()
	for b.Loop() {
		d := disjointset.New[int]()
		for i := range n {
			d.Add(i)
		}
		sinkInt = d.Len()
	}
}

func BenchmarkDisjointSet_Add_WithCapacity(b *testing.B) {
	const n = 1024
	b.ReportAllocs()
	for b.Loop() {
		d := disjointset.New[int](disjointset.WithCapacity(n))
		for i := range n {
			d.Add(i)
		}
		sinkInt = d.Len()
	}
}

func BenchmarkDisjointSet_UnionFind(b *testing.B) {
	const n = 4096
	d := disjointset.New[int](disjointset.WithCapacity(n))
	for i := range n {
		d.Add(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkBool = d.Union(i%n, (i*17+1)%n)
	}
}

func BenchmarkDisjointSet_Connected(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			d := disjointset.New[int](disjointset.WithCapacity(size))
			for i := range size - 1 {
				d.Union(i, i+1)
			}
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				sinkBool = d.Connected(i%size, (i*31)%size)
			}
		})
	}
}

func BenchmarkDisjointSet_Find(b *testing.B) {
	const n = 4096
	d := disjointset.New[int](disjointset.WithCapacity(n))
	for i := range n - 1 {
		d.Union(i, i+1)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt, sinkBool = d.Find(i % n)
	}
}

func BenchmarkDisjointSet_SetSize(b *testing.B) {
	const n = 4096
	d := disjointset.New[int](disjointset.WithCapacity(n))
	for i := range n - 1 {
		d.Union(i, i+1)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt, sinkBool = d.SetSize(i % n)
	}
}

func BenchmarkDisjointSet_All(b *testing.B) {
	const n = 1024
	d := disjointset.New[int](disjointset.WithCapacity(n))
	for i := range n {
		d.Add(i)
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
