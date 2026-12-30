package linkedlist_test

import (
	"testing"

	"github.com/lock14/collections/linkedlist"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkLinkedList_PushBackPopFront(b *testing.B) {
	b.ReportAllocs()
	l := linkedlist.New[int]()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.PushBack(i)
		sinkInt, sinkBool = l.PopFront()
	}
}

func BenchmarkLinkedList_PeekFront(b *testing.B) {
	b.ReportAllocs()
	l := linkedlist.New[int]()
	l.PushBack(42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkInt, sinkBool = l.PeekFront()
	}
}
