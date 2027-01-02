package ddsketch_test

import (
	"math"
	"testing"

	"github.com/lock14/collections/ddsketch"
)

var (
	sinkFloat float64
	sinkBool  bool
	sinkInt   int
)

func BenchmarkSketch_Add(b *testing.B) {
	s := ddsketch.New()
	vals := make([]float64, 1024)
	for i := range vals {
		vals[i] = 1.0 + float64((i*73)%1000)*0.1
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		s.Add(vals[i&1023])
	}
	sinkInt = int(s.Count())
}

func BenchmarkSketch_AddSigned(b *testing.B) {
	s := ddsketch.New()
	vals := make([]float64, 1024)
	for i := range vals {
		v := float64((i*97)%500 - 250)
		vals[i] = v * 0.25
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		s.Add(vals[i&1023])
	}
	sinkInt = int(s.Count())
}

func BenchmarkSketch_Quantile(b *testing.B) {
	s := ddsketch.New()
	for i := 1; i <= 10000; i++ {
		s.Add(math.Exp(float64(i%500) * 0.01))
	}
	b.ReportAllocs()
	for b.Loop() {
		sinkFloat, sinkBool = s.Quantile(0.99)
	}
}

func BenchmarkSketch_Union(b *testing.B) {
	a := ddsketch.New()
	c := ddsketch.New()
	for i := 1; i <= 1000; i++ {
		a.Add(float64(i))
		c.Add(float64(i + 500))
	}
	b.ReportAllocs()
	for b.Loop() {
		dst := a.Clone()
		dst.Union(c)
		sinkInt = int(dst.Count())
	}
}

func BenchmarkSketch_MarshalBinary(b *testing.B) {
	s := ddsketch.New()
	for i := 1; i <= 1000; i++ {
		s.Add(float64(i))
	}
	b.ReportAllocs()
	for b.Loop() {
		raw, err := s.MarshalBinary()
		if err != nil {
			b.Fatal(err)
		}
		sinkInt = len(raw)
	}
}

func BenchmarkSketch_UnmarshalBinary(b *testing.B) {
	s := ddsketch.New()
	for i := 1; i <= 1000; i++ {
		s.Add(float64(i))
	}
	raw, err := s.MarshalBinary()
	if err != nil {
		b.Fatal(err)
	}
	var dst ddsketch.Sketch
	b.ReportAllocs()
	for b.Loop() {
		if err := dst.UnmarshalBinary(raw); err != nil {
			b.Fatal(err)
		}
	}
	sinkInt = int(dst.Count())
}
