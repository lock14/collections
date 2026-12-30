package proptest

import (
	"fmt"
	"slices"
	"testing"

	"github.com/lock14/collections"
	"pgregory.net/rapid"
)

// QueueSpec configures the Queue property suite for either FIFO queues
// (Compare == nil) or priority queues (Compare != nil).
type QueueSpec[T comparable] struct {
	// New creates an empty queue under test.
	New func() collections.Queue[T]
	// Elem generates elements for the queue.
	Elem *rapid.Generator[T]
	// Compare defines priority ordering when testing a priority queue (such as
	// Heap). Leave nil for FIFO queues.
	Compare func(a, b T) int
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, q collections.Queue[T])
}

// DequeSpec configures the Deque property suite.
type DequeSpec[T comparable] struct {
	// New creates an empty deque under test.
	New func() collections.Deque[T]
	// Elem generates elements to insert into the deque.
	Elem *rapid.Generator[T]
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, deque collections.Deque[T])
}

// Queue verifies the collections.Queue contract in either FIFO mode
// (spec.Compare == nil) or Priority mode (spec.Compare != nil).
func Queue[T comparable](t *testing.T, spec QueueSpec[T]) {
	t.Helper()

	Check(t, "Queue/Empty_invariants_and_Clear_idempotence", func(t *rapid.T) {
		q := spec.New()
		Equal(t, "Len", q.Len(), 0)
		SliceEqual(t, "All", CollectSeq(q.All()), nil)
		AssertSeqContract(t, "empty All", q.All(), true)
		if s, ok := q.(fmt.Stringer); ok {
			Equal(t, "String", s.String(), "[]")
		}
		_, ok := q.Peek()
		False(t, "Peek on empty", ok)
		_, ok = q.Pop()
		False(t, "Pop on empty", ok)

		q.AddAll(slices.Values([]T(nil)))
		Equal(t, "Len after empty AddAll", q.Len(), 0)
		v := spec.Elem.Draw(t, "v")
		q.Push(v)
		Equal(t, "Len after Push", q.Len(), 1)
		q.Clear()
		q.Clear()
		Equal(t, "Len after double Clear", q.Len(), 0)
		q.Push(v)
		Equal(t, "Len after reuse Push", q.Len(), 1)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, q)
		}
	})

	Check(t, "Queue/Peek_idempotence_self_AddAll_and_drain_order", func(t *rapid.T) {
		q := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 1, 25).Draw(t, "xs")
		q.AddAll(slices.Values(xs))
		AssertSeqContract(t, "All", q.All(), true)

		before := CollectSeq(q.All())
		q.AddAll(q.All())
		want := append(slices.Clone(before), before...)
		Equal(t, "Len after self AddAll", q.Len(), len(want))
		True(t, "multiset after self AddAll", SameMultiset(CollectSeq(q.All()), want))

		lenBefore := q.Len()
		p1, ok1 := q.Peek()
		p2, ok2 := q.Peek()
		True(t, "Peek ok1", ok1)
		True(t, "Peek ok2", ok2)
		Equal(t, "Peek idempotent", p1, p2)
		Equal(t, "Peek non-mutating Len", q.Len(), lenBefore)

		var drained []T
		for q.Len() > 0 {
			head, hok := q.Peek()
			prevLen := q.Len()
			got, gok := q.Pop()
			True(t, "Peek ok", hok)
			True(t, "Pop ok", gok)
			Equal(t, "Peek == Pop", got, head)
			Equal(t, "Pop decrements Len", q.Len(), prevLen-1)
			drained = append(drained, got)
		}
		_, ok := q.Pop()
		False(t, "Pop after drain", ok)
		if spec.Compare == nil {
			SliceEqual(t, "FIFO drain order", drained, want)
		} else {
			True(t, "Priority drain conserves multiset", SameMultiset(drained, want))
			True(t, "Priority drain sorted", slices.IsSortedFunc(drained, spec.Compare))
		}
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, q)
		}
	})

	Check(t, "Queue/Stateful_model_equivalence", func(t *rapid.T) {
		q := spec.New()
		var model []T

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				Equal(t, "Len", q.Len(), len(model))
				True(t, "All multiset", SameMultiset(CollectSeq(q.All()), model))
				if len(model) > 0 {
					got, ok := q.Peek()
					True(t, "Peek ok", ok)
					if spec.Compare == nil {
						Equal(t, "FIFO Peek", got, model[0])
					} else {
						Equal(t, "Priority Peek", spec.Compare(got, model[0]), 0)
					}
				}
				if spec.CheckInternal != nil {
					spec.CheckInternal(t, q)
				}
			},
			"Push": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				q.Push(v)
				model = append(model, v)
				if spec.Compare != nil {
					slices.SortFunc(model, spec.Compare)
				}
			},
			"AddAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 6).Draw(t, "xs")
				q.AddAll(slices.Values(xs))
				model = append(model, xs...)
				if spec.Compare != nil {
					slices.SortFunc(model, spec.Compare)
				}
			},
			"Pop": func(t *rapid.T) {
				if len(model) == 0 {
					_, ok := q.Pop()
					False(t, "Pop on empty", ok)
					return
				}
				got, ok := q.Pop()
				True(t, "Pop ok", ok)
				if spec.Compare == nil {
					Equal(t, "FIFO Pop", got, model[0])
					model = model[1:]
				} else {
					Equal(t, "Priority Pop rank", spec.Compare(got, model[0]), 0)
					idx := slices.Index(model, got)
					True(t, "Priority popped item in model", idx >= 0)
					model = slices.Delete(model, idx, idx+1)
				}
			},
			"Clear": func(_ *rapid.T) {
				q.Clear()
				model = nil
			},
		})
	})
}

// Deque verifies the double-ended collections.Deque contract against a slice
// model.
func Deque[T comparable](t *testing.T, spec DequeSpec[T]) {
	t.Helper()

	Check(t, "Deque/Empty_invariants_and_comma_ok", func(t *rapid.T) {
		d := spec.New()
		Equal(t, "Len", d.Len(), 0)
		SliceEqual(t, "All", CollectSeq(d.All()), nil)
		SliceEqual(t, "Backward", CollectSeq(d.Backward()), nil)
		AssertSeqContract(t, "empty All", d.All(), true)
		AssertSeqContract(t, "empty Backward", d.Backward(), true)
		if s, ok := d.(fmt.Stringer); ok {
			Equal(t, "String", s.String(), "[]")
		}
		_, ok := d.PeekFront()
		False(t, "PeekFront empty", ok)
		_, ok = d.PeekBack()
		False(t, "PeekBack empty", ok)
		_, ok = d.PopFront()
		False(t, "PopFront empty", ok)
		_, ok = d.PopBack()
		False(t, "PopBack empty", ok)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, d)
		}
	})

	Check(t, "Deque/Singleton_cancellation_and_symmetry", func(t *rapid.T) {
		d := spec.New()
		single := spec.Elem.Draw(t, "single")
		d.PushFront(single)
		pf, fok := d.PeekFront()
		pb, bok := d.PeekBack()
		True(t, "singleton PeekFront ok", fok)
		True(t, "singleton PeekBack ok", bok)
		Equal(t, "singleton PeekFront", pf, single)
		Equal(t, "singleton PeekBack", pb, single)
		d.Clear()

		xs := rapid.SliceOfN(spec.Elem, 0, 20).Draw(t, "xs")
		d.AddAll(slices.Values(xs))
		extra := spec.Elem.Draw(t, "extra")

		d.PushFront(extra)
		gotF, okF := d.PopFront()
		True(t, "PopFront ok", okF)
		Equal(t, "PushFront+PopFront", gotF, extra)
		SliceEqual(t, "restored after front cancel", CollectSeq(d.All()), xs)

		d.PushBack(extra)
		gotB, okB := d.PopBack()
		True(t, "PopBack ok", okB)
		Equal(t, "PushBack+PopBack", gotB, extra)
		SliceEqual(t, "restored after back cancel", CollectSeq(d.All()), xs)

		d.AddAll(d.All())
		SliceEqual(t, "self AddAll", CollectSeq(d.All()), append(slices.Clone(xs), xs...))
	})

	Check(t, "Deque/Front_Back_symmetry_and_Backward_contract", func(t *rapid.T) {
		d := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 0, 25).Draw(t, "xs")
		d.AddAll(slices.Values(xs))
		SliceEqual(t, "All", CollectSeq(d.All()), xs)

		rev := slices.Clone(xs)
		slices.Reverse(rev)
		SliceEqual(t, "Backward", CollectSeq(d.Backward()), rev)
		AssertSeqContract(t, "Backward", d.Backward(), true)
		limit := rapid.IntRange(0, len(rev)+1).Draw(t, "limit")
		AssertSeqEarlyBreak(t, "Backward prefix", d.Backward(), rev, limit)

		dSelf := spec.New()
		dSelf.AddAll(slices.Values(xs))
		dSelf.AddAll(dSelf.Backward())
		SliceEqual(t, "AddAll(Backward)", CollectSeq(dSelf.All()), append(slices.Clone(xs), rev...))

		for i := len(xs) - 1; i >= 0; i-- {
			got, ok := d.PopBack()
			True(t, "PopBack ok", ok)
			Equal(t, "PopBack", got, xs[i])
		}
		Equal(t, "Len after PopBack drain", d.Len(), 0)
	})

	Check(t, "Deque/Stateful_model_equivalence", func(t *rapid.T) {
		d := spec.New()
		var model []T

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				Equal(t, "Len", d.Len(), len(model))
				SliceEqual(t, "All", CollectSeq(d.All()), model)
				if len(model) > 0 {
					pf, fok := d.PeekFront()
					pb, bok := d.PeekBack()
					True(t, "PeekFront ok", fok)
					True(t, "PeekBack ok", bok)
					Equal(t, "PeekFront", pf, model[0])
					Equal(t, "PeekBack", pb, model[len(model)-1])
				}
				rev := slices.Clone(model)
				slices.Reverse(rev)
				SliceEqual(t, "Backward", CollectSeq(d.Backward()), rev)
				if s, ok := d.(fmt.Stringer); ok {
					Equal(t, "String", s.String(), fmt.Sprint(model))
				}
				if spec.CheckInternal != nil {
					spec.CheckInternal(t, d)
				}
			},
			"PushFront": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				d.PushFront(v)
				model = append([]T{v}, model...)
			},
			"PushBack": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				d.PushBack(v)
				model = append(model, v)
			},
			"AddAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 8).Draw(t, "xs")
				d.AddAll(slices.Values(xs))
				model = append(model, xs...)
			},
			"PopFront": func(t *rapid.T) {
				if len(model) == 0 {
					_, ok := d.PopFront()
					False(t, "PopFront on empty", ok)
					return
				}
				want := model[0]
				model = model[1:]
				got, ok := d.PopFront()
				True(t, "PopFront ok", ok)
				Equal(t, "PopFront", got, want)
			},
			"PopBack": func(t *rapid.T) {
				if len(model) == 0 {
					_, ok := d.PopBack()
					False(t, "PopBack on empty", ok)
					return
				}
				want := model[len(model)-1]
				model = model[:len(model)-1]
				got, ok := d.PopBack()
				True(t, "PopBack ok", ok)
				Equal(t, "PopBack", got, want)
			},
			"Clear": func(_ *rapid.T) {
				d.Clear()
				model = nil
			},
		})
	})
}
