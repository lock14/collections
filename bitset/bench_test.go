package bitset_test

import (
	"fmt"
	"testing"

	"github.com/lock14/collections/bitset"
)

var (
	sinkInt    int
	sinkBool   bool
	sinkBitSet *bitset.BitSet
)

func BenchmarkBitSet_SetBit_Default(b *testing.B) {
	for _, size := range []int{1024, 16384} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				s := bitset.New()
				for i := range size {
					s.SetBit(i)
				}
				sinkInt = s.Len()
			}
		})
	}
}

func BenchmarkBitSet_SetBit_WithCapacity(b *testing.B) {
	for _, size := range []int{1024, 16384} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				s := bitset.New(bitset.WithCapacity(size))
				for i := range size {
					s.SetBit(i)
				}
				sinkInt = s.Len()
			}
		})
	}
}

func BenchmarkBitSet_GetBit(b *testing.B) {
	const size = 16384
	s := bitset.New(bitset.WithCapacity(size))
	for i := 0; i < size; i += 2 {
		s.SetBit(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkBool = s.GetBit(i & (size - 1))
	}
}

func BenchmarkBitSet_SetClearBit(b *testing.B) {
	const size = 4096
	s := bitset.New(bitset.WithCapacity(size))
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		idx := i & (size - 1)
		s.SetBit(idx)
		s.ClearBit(idx)
	}
}

func BenchmarkBitSet_FlipRange(b *testing.B) {
	const size = 16384
	s := bitset.New(bitset.WithCapacity(size))
	b.ReportAllocs()
	for b.Loop() {
		s.FlipRange(100, size-100)
	}
}

func BenchmarkBitSet_Floor(b *testing.B) {
	const size = 16384
	s := bitset.New(bitset.WithCapacity(size))
	for i := 0; i < size; i += 4 {
		s.SetBit(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt, sinkBool = s.Floor(i & (size - 1))
	}
}

func BenchmarkBitSet_All(b *testing.B) {
	const size = 16384
	s := bitset.New(bitset.WithCapacity(size))
	for i := 0; i < size; i += 8 {
		s.SetBit(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for v := range s.All() {
			sum += v
		}
		sinkInt = sum
	}
}

func BenchmarkBitSet_Backward(b *testing.B) {
	const size = 16384
	s := bitset.New(bitset.WithCapacity(size))
	for i := 0; i < size; i += 8 {
		s.SetBit(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for v := range s.Backward() {
			sum += v
		}
		sinkInt = sum
	}
}

func BenchmarkBitSet_Higher(b *testing.B) {
	const size = 16384
	s := bitset.New(bitset.WithCapacity(size))
	for i := 0; i < size; i += 10 {
		s.SetBit(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt, sinkBool = s.Higher(i % size)
	}
}

func BenchmarkBitSet_SetBits_Sparse(b *testing.B) {
	s := bitset.New(bitset.WithCapacity(1_000_000))
	s.SetBit(0)
	s.SetBit(5)
	s.SetBit(63)
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for bit := range s.SetBits() {
			sum += bit
		}
		sinkInt = sum
	}
}

func BenchmarkBitSet_Between(b *testing.B) {
	s := bitset.New(bitset.WithCapacity(100_000))
	for i := 0; i < 100_000; i += 4 {
		s.SetBit(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for bit := range s.Between(10_000, 10_500) {
			sum += bit
		}
		sinkInt = sum
	}
}

func BenchmarkBitSet_PrimesLessThan(b *testing.B) {
	const n = 10000
	b.ReportAllocs()
	for b.Loop() {
		sieve := bitset.New(bitset.WithCapacity(n))
		sieve.SetBit(0)
		sieve.SetBit(1)
		for i := 4; i < n; i += 2 {
			sieve.SetBit(i)
		}
		for i := 3; i*i < n; i += 2 {
			if !sieve.GetBit(i) {
				for j := i * i; j < n; j += i {
					sieve.SetBit(j)
				}
			}
		}
		sieve.FlipRange(0, n)
		sinkBitSet = sieve
	}
}

func BenchmarkBitSet_Union(b *testing.B) {
	a := bitset.New(bitset.WithCapacity(4096))
	other := bitset.New(bitset.WithCapacity(4096))
	for i := 0; i < 4096; i += 2 {
		a.SetBit(i)
	}
	for i := 1; i < 4096; i += 2 {
		other.SetBit(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		a.Union(other)
		sinkInt = a.Len()
	}
}

func BenchmarkBitSet_Intersects(b *testing.B) {
	a := bitset.New(bitset.WithCapacity(4096))
	other := bitset.New(bitset.WithCapacity(4096))
	a.SetBit(4095)
	other.SetBit(4095)
	b.ReportAllocs()
	for b.Loop() {
		sinkBool = a.Intersects(other)
	}
}

func BenchmarkBitSet_Clone(b *testing.B) {
	a := bitset.New(bitset.WithCapacity(4096))
	for i := 0; i < 4096; i += 3 {
		a.SetBit(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sinkBitSet = a.Clone()
	}
}
