package linkedlist_test

import (
	"fmt"
	"testing"

	"github.com/lock14/collections/linkedlist"
)

var (
	sinkInt  int
	sinkBool bool
)

func BenchmarkLinkedList_PushBack(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				l := linkedlist.New[int]()
				for i := range size {
					l.PushBack(i)
				}
				sinkInt = l.Len()
			}
		})
	}
}

func BenchmarkLinkedList_Queue_PushBackPopFront(b *testing.B) {
	l := linkedlist.New[int]()
	for i := range 512 {
		l.PushBack(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		l.PushBack(i)
		sinkInt, sinkBool = l.PopFront()
	}
}

func BenchmarkLinkedList_Stack_PushBackPopBack(b *testing.B) {
	l := linkedlist.New[int]()
	for i := range 512 {
		l.PushBack(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		l.PushBack(i)
		sinkInt, sinkBool = l.PopBack()
	}
}

func BenchmarkLinkedList_Get(b *testing.B) {
	const size = 1024
	l := linkedlist.New[int]()
	for i := range size {
		l.PushBack(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkInt = l.Get(i & (size - 1))
	}
}

func BenchmarkLinkedList_PeekFront(b *testing.B) {
	l := linkedlist.New[int]()
	l.PushBack(42)
	b.ReportAllocs()
	for b.Loop() {
		sinkInt, sinkBool = l.PeekFront()
	}
}

func BenchmarkLinkedList_All(b *testing.B) {
	const size = 1024
	l := linkedlist.New[int]()
	for i := range size {
		l.PushBack(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for v := range l.All() {
			sum += v
		}
		sinkInt = sum
	}
}

func BenchmarkLinkedList_Backward(b *testing.B) {
	const size = 1024
	l := linkedlist.New[int]()
	for i := range size {
		l.PushBack(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for v := range l.Backward() {
			sum += v
		}
		sinkInt = sum
	}
}

func BenchmarkLinkedList_PushFront(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				l := linkedlist.New[int]()
				for i := range size {
					l.PushFront(i)
				}
				sinkInt = l.Len()
			}
		})
	}
}

func BenchmarkLinkedList_PeekBack(b *testing.B) {
	l := linkedlist.New[int]()
	l.PushBack(42)
	b.ReportAllocs()
	for b.Loop() {
		sinkInt, sinkBool = l.PeekBack()
	}
}

func BenchmarkLinkedList_InsertRemoveMiddle(b *testing.B) {
	const size = 1024
	l := linkedlist.New[int]()
	for i := range size {
		l.PushBack(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		l.Insert(size/2, i)
		sinkInt = l.RemoveAt(size / 2)
	}
}
