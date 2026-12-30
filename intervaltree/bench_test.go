package intervaltree_test

import (
	"fmt"
	"testing"

	"github.com/lock14/collections/intervaltree"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkTree_Set(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				tr := intervaltree.New[int, int]()
				for i := range size {
					tr.Set(i*10, i*10+5, i)
				}
				sinkInt = tr.Len()
			}
		})
	}
}

func BenchmarkTree_SetDelete(b *testing.B) {
	const n = 4096
	tr := intervaltree.New[int, int]()
	for i := range n {
		tr.Set(i*10, i*10+5, i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		s := (i % n) * 10
		tr.Delete(s, s+5)
		tr.Set(s, s+5, i)
	}
}

func BenchmarkTree_HasOverlap(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			tr := intervaltree.New[int, int]()
			for i := range size {
				tr.Set(i*10, i*10+5, i)
			}
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				s := (i % size) * 10
				sinkBool = tr.HasOverlap(s+5, s+10)
			}
		})
	}
}

func BenchmarkTree_Overlapping(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			tr := intervaltree.New[int, int]()
			for i := range size {
				tr.Set(i*10, i*10+5, i)
			}
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				s := (i % size) * 10
				sum := 0
				for e := range tr.Overlapping(s, s+25) {
					sum += e.Value
				}
				sinkInt = sum
			}
		})
	}
}

func BenchmarkTree_Containing(b *testing.B) {
	const n = 10000
	tr := intervaltree.New[int, int]()
	for i := range n {
		tr.Set(i*10, i*10+5, i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sum := 0
		for e := range tr.Containing((i%n)*10 + 2) {
			sum += e.Value
		}
		sinkInt = sum
	}
}

func BenchmarkTree_Get(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			tr := intervaltree.New[int, int]()
			for i := range size {
				tr.Set(i*10, i*10+5, i)
			}
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				s := (i % size) * 10
				sinkInt, sinkBool = tr.Get(s, s+5)
			}
		})
	}
}

func BenchmarkTree_All(b *testing.B) {
	const n = 1024
	tr := intervaltree.New[int, int]()
	for i := range n {
		tr.Set(i*10, i*10+5, i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for e := range tr.All() {
			sum += e.Value
		}
		sinkInt = sum
	}
}
