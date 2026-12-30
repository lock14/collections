package ringbuffer_test

import (
	"testing"

	"github.com/lock14/collections/ringbuffer"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkRingBuffer_PushOverwrite(b *testing.B) {
	rb := ringbuffer.New[int](1024)
	for i := range 1024 {
		rb.Push(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt, sinkBool = rb.Push(i)
	}
}

func BenchmarkRingBuffer_PushPop(b *testing.B) {
	rb := ringbuffer.New[int](1024)
	for i := range 512 {
		rb.Push(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt, sinkBool = rb.Push(i)
		sinkInt, sinkBool = rb.PopFront()
	}
}

func BenchmarkRingBuffer_Get(b *testing.B) {
	rb := ringbuffer.New[int](1024)
	for i := range 1024 {
		rb.Push(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt = rb.Get(i & 1023)
	}
}

func BenchmarkRingBuffer_Set(b *testing.B) {
	rb := ringbuffer.New[int](1024)
	for i := range 1024 {
		rb.Push(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		rb.Set(i&1023, i)
	}
}

func BenchmarkRingBuffer_First(b *testing.B) {
	rb := ringbuffer.New[int](1024)
	for i := range 1024 {
		rb.Push(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sinkInt, sinkBool = rb.First()
	}
}

func BenchmarkRingBuffer_All(b *testing.B) {
	rb := ringbuffer.New[int](1024)
	for i := range 1024 {
		rb.Push(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for v := range rb.All() {
			sum += v
		}
		sinkInt = sum
	}
}

func BenchmarkRingBuffer_Backward(b *testing.B) {
	rb := ringbuffer.New[int](1024)
	for i := range 1024 {
		rb.Push(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for v := range rb.Backward() {
			sum += v
		}
		sinkInt = sum
	}
}
