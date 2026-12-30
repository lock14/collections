package bimap_test

import (
	"testing"

	"github.com/lock14/collections/bimap"
)

func BenchmarkBiMap_Get(b *testing.B) {
	const n = 4096
	m := bimap.New[int, int](bimap.WithCapacity(n))
	for i := range n {
		m.Set(i, i+n)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		_, _ = m.Get(i % n)
		i++
	}
}

func BenchmarkBiMap_GetKey(b *testing.B) {
	const n = 4096
	m := bimap.New[int, int](bimap.WithCapacity(n))
	for i := range n {
		m.Set(i, i+n)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		_, _ = m.GetKey((i % n) + n)
		i++
	}
}

func BenchmarkBiMap_SetDelete(b *testing.B) {
	const n = 1024
	m := bimap.New[int, int](bimap.WithCapacity(n * 2))
	for i := range n {
		m.Set(i, i+10000)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		k := n + (i % n)
		m.Set(k, k+10000)
		m.Delete(k)
		i++
	}
}
