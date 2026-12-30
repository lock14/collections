package ringbuffer_test

import (
	"testing"

	"github.com/lock14/collections/ringbuffer"
)

func BenchmarkRingBuffer_PushOverwrite(b *testing.B) {
	rb := ringbuffer.New[int](1024)
	for i := range 1024 {
		rb.Push(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		_, _ = rb.Push(i)
		i++
	}
}

func BenchmarkRingBuffer_Get(b *testing.B) {
	rb := ringbuffer.New[int](1024)
	for i := range 1024 {
		rb.Push(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		_ = rb.Get(i & 1023)
		i++
	}
}
