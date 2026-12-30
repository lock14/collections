package intervaltree_test

import (
	"testing"

	"github.com/lock14/collections/intervaltree"
)

func BenchmarkTree_HasOverlap(b *testing.B) {
	const n = 10000
	tr := intervaltree.New[int, int]()
	for i := range n {
		tr.Set(i*10, i*10+5, i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		s := (i % n) * 10
		_ = tr.HasOverlap(s+5, s+10)
		i++
	}
}

func BenchmarkTree_Overlapping(b *testing.B) {
	const n = 10000
	tr := intervaltree.New[int, int]()
	for i := range n {
		tr.Set(i*10, i*10+5, i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		s := (i % n) * 10
		for range tr.Overlapping(s, s+25) {
		}
		i++
	}
}

func BenchmarkTree_Get(b *testing.B) {
	const n = 10000
	tr := intervaltree.New[int, int]()
	for i := range n {
		tr.Set(i*10, i*10+5, i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		s := (i % n) * 10
		_, _ = tr.Get(s, s+5)
		i++
	}
}
