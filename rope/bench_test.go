package rope_test

import (
	"io"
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

func BenchmarkRope_New(b *testing.B) {
	text := strings.Repeat("the quick brown fox jumps over the lazy dog\n", 256)
	b.ReportAllocs()
	for b.Loop() {
		sinkInt = rope.New(text).Len()
	}
}

func BenchmarkRope_Slice(b *testing.B) {
	r := rope.New(strings.Repeat("the quick brown fox jumps over the lazy dog\n", 4096))
	mid := r.Len() / 2
	b.ReportAllocs()
	for b.Loop() {
		sinkInt = len(r.Slice(mid, mid+128))
	}
}

func BenchmarkRope_OffsetToLineCol(b *testing.B) {
	r := rope.New(strings.Repeat("the quick brown fox jumps over the lazy dog\n", 4096))
	n := r.Len()
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		line, col := r.OffsetToLineCol((i * 131) % n)
		sinkInt = line + col
	}
}

func BenchmarkRope_LineColToOffset(b *testing.B) {
	r := rope.New(strings.Repeat("the quick brown fox jumps over the lazy dog\n", 4096))
	lines := r.LineCount() - 1
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt = r.LineColToOffset((i*97)%lines, 5)
	}
}

func BenchmarkRope_Replace(b *testing.B) {
	r := rope.New(strings.Repeat("line of text\n", 4096))
	b.ReportAllocs()
	for b.Loop() {
		mid := r.Len() / 2
		r.Replace(mid, mid+4, "edit")
		sinkInt = r.Len()
	}
}

func BenchmarkRope_Lines(b *testing.B) {
	r := rope.New(strings.Repeat("line of text\n", 256))
	b.ReportAllocs()
	for b.Loop() {
		total := 0
		for line := range r.Lines() {
			total += len(line)
		}
		sinkInt = total
	}
}

func BenchmarkRope_Chunks(b *testing.B) {
	r := rope.New(strings.Repeat("line of text\n", 4096))
	b.ReportAllocs()
	for b.Loop() {
		total := 0
		for chunk := range r.Chunks() {
			total += len(chunk)
		}
		sinkInt = total
	}
}

func BenchmarkRope_WriteTo(b *testing.B) {
	r := rope.New(strings.Repeat("line of text\n", 4096))
	b.ReportAllocs()
	for b.Loop() {
		n, err := r.WriteTo(io.Discard)
		if err != nil {
			b.Fatal(err)
		}
		sinkInt = int(n)
	}
}
