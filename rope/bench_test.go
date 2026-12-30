package rope_test

import (
	"strings"
	"testing"

	"github.com/lock14/collections/rope"
)

var (
	sinkByte byte
	sinkInt  int
)

func BenchmarkRope_ByteAt(b *testing.B) {
	r := rope.New(strings.Repeat("the quick brown fox jumps over the lazy dog\n", 4096))
	n := r.Len()
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkByte = r.ByteAt((i * 131) % n)
	}
}

func BenchmarkRope_LineStart(b *testing.B) {
	r := rope.New(strings.Repeat("the quick brown fox jumps over the lazy dog\n", 4096))
	lines := r.LineCount()
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt = r.LineStart((i * 97) % lines)
	}
}

func BenchmarkRope_InsertMiddle(b *testing.B) {
	r := rope.New(strings.Repeat("line of text\n", 4096))
	b.ReportAllocs()
	for b.Loop() {
		mid := r.Len() / 2
		r.Insert(mid, "patch")
		r.Delete(mid, mid+5)
		sinkInt = r.Len()
	}
}
