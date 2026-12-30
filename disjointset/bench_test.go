package disjointset_test

import (
	"testing"

	"github.com/lock14/collections/disjointset"
)

func BenchmarkDisjointSet_UnionFind(b *testing.B) {
	const n = 4096
	d := disjointset.New[int](disjointset.WithCapacity(n))
	for i := range n {
		d.Add(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		_ = d.Union(i%n, (i*17+1)%n)
		i++
	}
}

func BenchmarkDisjointSet_Connected(b *testing.B) {
	const n = 4096
	d := disjointset.New[int](disjointset.WithCapacity(n))
	for i := range n - 1 {
		d.Union(i, i+1)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		_ = d.Connected(i%n, (i*31)%n)
		i++
	}
}

func BenchmarkDisjointSet_Find(b *testing.B) {
	const n = 4096
	d := disjointset.New[int](disjointset.WithCapacity(n))
	for i := range n - 1 {
		d.Union(i, i+1)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		_, _ = d.Find(i % n)
		i++
	}
}
