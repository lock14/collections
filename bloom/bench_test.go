package bloom_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/lock14/collections/bloom"
)

var (
	sinkBool   bool
	sinkInt    int
	sinkFilter *bloom.Filter[int]
)

func BenchmarkFilter_Add(b *testing.B) {
	f := bloom.New[int](10000, 0.01)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		f.Add(i)
	}
}

func BenchmarkFilter_AddAll(b *testing.B) {
	batch := make([]int, 128)
	for i := range batch {
		batch[i] = i
	}
	f := bloom.New[int](10000, 0.01)
	seq := slices.Values(batch)
	b.ReportAllocs()
	for b.Loop() {
		f.AddAll(seq)
	}
}

func BenchmarkFilter_Has_Hit(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			f := bloom.New[int](size, 0.01)
			for i := range size {
				f.Add(i)
			}
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				sinkBool = f.Has(i % size)
			}
		})
	}
}

func BenchmarkFilter_Has_Miss(b *testing.B) {
	const n = 10000
	f := bloom.New[int](n, 0.01)
	for i := range n {
		f.Add(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkBool = f.Has(n + (i % n))
	}
}

func BenchmarkFilter_Add_String(b *testing.B) {
	const n = 1024
	keys := make([]string, n)
	for i := range keys {
		keys[i] = fmt.Sprintf("key:%06d", i)
	}
	f := bloom.New[string](n, 0.01)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		f.Add(keys[i&(n-1)])
	}
}

func BenchmarkFilter_Has_String(b *testing.B) {
	const n = 1024
	keys := make([]string, n)
	for i := range keys {
		keys[i] = fmt.Sprintf("key:%06d", i)
	}
	f := bloom.New[string](n, 0.01)
	for _, k := range keys {
		f.Add(k)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkBool = f.Has(keys[i&(n-1)])
	}
}

func BenchmarkFilter_Clear(b *testing.B) {
	f := bloom.New[int](10000, 0.01)
	b.ReportAllocs()
	for b.Loop() {
		f.Clear()
	}
}

func BenchmarkFilter_Union(b *testing.B) {
	a := bloom.New[int](10000, 0.01)
	other := a.Clone()
	for i := range 1000 {
		other.Add(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		a.Union(other)
	}
}

func BenchmarkFilter_Clone(b *testing.B) {
	f := bloom.New[int](10000, 0.01)
	for i := range 1000 {
		f.Add(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sinkFilter = f.Clone()
	}
}

func BenchmarkFilter_SetBits(b *testing.B) {
	f := bloom.New[int](10000, 0.01)
	for i := range 1000 {
		f.Add(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sinkInt = f.SetBits()
	}
}

func BenchmarkFilter_EstimatedCount(b *testing.B) {
	f := bloom.New[int](10000, 0.01)
	for i := range 1000 {
		f.Add(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sinkInt = f.EstimatedCount()
	}
}

func BenchmarkBytesFilter_Add(b *testing.B) {
	f := bloom.NewBytes(10000, 0.01)
	key := []byte("artifact/sha256:0123456789abcdef")
	b.ReportAllocs()
	for b.Loop() {
		f.Add(key)
	}
}

func BenchmarkBytesFilter_Has(b *testing.B) {
	f := bloom.NewBytes(10000, 0.01)
	key := []byte("artifact/sha256:0123456789abcdef")
	f.Add(key)
	b.ReportAllocs()
	for b.Loop() {
		sinkBool = f.Has(key)
	}
}

func BenchmarkBytesFilter_HasString(b *testing.B) {
	f := bloom.NewBytes(10000, 0.01)
	const key = "artifact/sha256:0123456789abcdef"
	f.AddString(key)
	b.ReportAllocs()
	for b.Loop() {
		sinkBool = f.HasString(key)
	}
}

func BenchmarkBytesFilter_AddString(b *testing.B) {
	f := bloom.NewBytes(10000, 0.01)
	const key = "artifact/sha256:0123456789abcdef"
	b.ReportAllocs()
	for b.Loop() {
		f.AddString(key)
	}
}

func BenchmarkBytesFilter_MarshalBinary(b *testing.B) {
	f := bloom.NewBytes(10000, 0.01)
	for i := range 1000 {
		f.AddString(fmt.Sprintf("item-%d", i))
	}
	b.ReportAllocs()
	for b.Loop() {
		raw, err := f.MarshalBinary()
		if err != nil {
			b.Fatal(err)
		}
		sinkInt = len(raw)
	}
}

func BenchmarkBytesFilter_AppendBinary(b *testing.B) {
	f := bloom.NewBytes(10000, 0.01)
	for i := range 1000 {
		f.AddString(fmt.Sprintf("item-%d", i))
	}
	buf := make([]byte, 0, 2048)
	b.ReportAllocs()
	for b.Loop() {
		var err error
		buf, err = f.AppendBinary(buf[:0])
		if err != nil {
			b.Fatal(err)
		}
		sinkInt = len(buf)
	}
}

func BenchmarkBytesFilter_UnmarshalBinary(b *testing.B) {
	f := bloom.NewBytes(10000, 0.01)
	for i := range 1000 {
		f.AddString(fmt.Sprintf("item-%d", i))
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		var decoded bloom.BytesFilter
		if err := decoded.UnmarshalBinary(raw); err != nil {
			b.Fatal(err)
		}
		sinkInt = decoded.BitLen()
	}
}

func BenchmarkBytesFilter_Union(b *testing.B) {
	a := bloom.NewBytes(10000, 0.01)
	other := bloom.NewBytes(10000, 0.01)
	for i := range 1000 {
		other.AddString(fmt.Sprintf("item-%d", i))
	}
	b.ReportAllocs()
	for b.Loop() {
		a.Union(other)
	}
}
