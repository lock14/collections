package proptest

import (
	"fmt"
	"iter"
	"slices"
	"testing"

	"github.com/lock14/collections"
	"pgregory.net/rapid"
)

// ListSpec configures the MutableList property suite.
type ListSpec[T comparable] struct {
	// New creates an empty list under test.
	New func() collections.MutableList[T]
	// Elem generates elements to insert into the list.
	Elem *rapid.Generator[T]
	// RemoveFromBack reports whether Remove drains from the end (true for
	// SliceWrapper) or from the front (false for LinkedList).
	RemoveFromBack bool
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, list collections.MutableList[T])
}

// StackSpec configures the MutableStack property suite.
type StackSpec[T comparable] struct {
	// New creates an empty stack under test.
	New func() collections.MutableStack[T]
	// Elem generates elements to push onto the stack.
	Elem *rapid.Generator[T]
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, stack collections.MutableStack[T])
}

// DequeSpec configures the MutableDeque property suite.
type DequeSpec[T comparable] struct {
	// New creates an empty deque under test.
	New func() collections.MutableDeque[T]
	// Elem generates elements to insert into the deque.
	Elem *rapid.Generator[T]
	// Backward optionally returns a reverse iterator for the deque.
	Backward func(collections.MutableDeque[T]) iter.Seq[T]
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, deque collections.MutableDeque[T])
}

// MutableList verifies the collections.MutableList contract against a slice
// model.
func MutableList[T comparable](t *testing.T, spec ListSpec[T]) {
	t.Helper()

	Check(t, "List/Empty_invariants_and_panics", func(t *rapid.T) {
		l := spec.New()
		v := spec.Elem.Draw(t, "v")
		Equal(t, "Size", l.Size(), 0)
		True(t, "Empty", l.Empty())
		SliceEqual(t, "All", CollectSeq(l.All()), nil)
		if s, ok := l.(fmt.Stringer); ok {
			Equal(t, "String", s.String(), "[]")
		}
		Panics(t, "Get(0)", func() { l.Get(0) })
		Panics(t, "Get(-1)", func() { l.Get(-1) })
		Panics(t, "Set(0)", func() { l.Set(0, v) })
		Panics(t, "Set(-1)", func() { l.Set(-1, v) })
		Panics(t, "Remove", func() { l.Remove() })
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, l)
		}
	})

	Check(t, "List/Add_Get_Set_and_bounds_panics", func(t *rapid.T) {
		l := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 1, 30).Draw(t, "xs")
		model := make([]T, 0, len(xs))
		for _, x := range xs {
			l.Add(x)
			model = append(model, x)
		}
		idx := rapid.IntRange(0, len(model)-1).Draw(t, "idx")
		repl := spec.Elem.Draw(t, "repl")
		l.Set(idx, repl)
		model[idx] = repl

		for i, want := range model {
			Equal(t, "Get", l.Get(i), want)
		}
		badNeg := rapid.IntRange(-20, -1).Draw(t, "badNeg")
		badHigh := rapid.IntRange(len(model), len(model)+20).Draw(t, "badHigh")
		Panics(t, "Get(neg)", func() { l.Get(badNeg) })
		Panics(t, "Get(high)", func() { l.Get(badHigh) })
		Panics(t, "Set(neg)", func() { l.Set(badNeg, repl) })
		Panics(t, "Set(high)", func() { l.Set(badHigh, repl) })
		SliceEqual(t, "unchanged after panics", CollectSeq(l.All()), model)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, l)
		}
	})

	Check(t, "List/AddAll_All_early_break_and_drain", func(t *rapid.T) {
		l := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 0, 30).Draw(t, "xs")
		l.AddAll(slices.Values(xs))
		SliceEqual(t, "All", CollectSeq(l.All()), xs)
		limit := rapid.IntRange(0, len(xs)+1).Draw(t, "limit")
		AssertSeqEarlyBreak(t, "All prefix", l.All(), xs, limit)

		wantDrain := slices.Clone(xs)
		if spec.RemoveFromBack {
			slices.Reverse(wantDrain)
		}
		gotDrain := make([]T, 0, len(xs))
		for !l.Empty() {
			gotDrain = append(gotDrain, l.Remove())
		}
		SliceEqual(t, "drain order", gotDrain, wantDrain)
		Panics(t, "Remove after drain", func() { l.Remove() })
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, l)
		}
	})

	Check(t, "List/Stateful_model_equivalence", func(t *rapid.T) {
		l := spec.New()
		var model []T

		check := func(t *rapid.T) {
			Equal(t, "Size", l.Size(), len(model))
			Equal(t, "Empty", l.Empty(), len(model) == 0)
			SliceEqual(t, "All", CollectSeq(l.All()), model)
			for i, want := range model {
				Equal(t, "Get", l.Get(i), want)
			}
			if s, ok := l.(fmt.Stringer); ok {
				Equal(t, "String", s.String(), fmt.Sprint(model))
			}
			if spec.CheckInternal != nil {
				spec.CheckInternal(t, l)
			}
		}

		t.Repeat(map[string]func(*rapid.T){
			"": check,
			"Add": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				l.Add(v)
				model = append(model, v)
			},
			"AddAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 8).Draw(t, "xs")
				l.AddAll(slices.Values(xs))
				model = append(model, xs...)
			},
			"Set": func(t *rapid.T) {
				if len(model) == 0 {
					t.Skip("empty list")
				}
				idx := rapid.IntRange(0, len(model)-1).Draw(t, "idx")
				v := spec.Elem.Draw(t, "v")
				l.Set(idx, v)
				model[idx] = v
			},
			"Remove": func(t *rapid.T) {
				if len(model) == 0 {
					Panics(t, "Remove on empty", func() { l.Remove() })
					return
				}
				got := l.Remove()
				var want T
				if spec.RemoveFromBack {
					want = model[len(model)-1]
					model = model[:len(model)-1]
				} else {
					want = model[0]
					model = model[1:]
				}
				Equal(t, "Remove", got, want)
			},
			"Clear": func(_ *rapid.T) {
				l.Clear()
				model = nil
			},
			"EarlyBreak": func(t *rapid.T) {
				limit := rapid.IntRange(0, len(model)+1).Draw(t, "limit")
				AssertSeqEarlyBreak(t, "All prefix", l.All(), model, limit)
			},
		})
	})
}

// MutableStack verifies the LIFO collections.MutableStack contract against a
// slice model.
func MutableStack[T comparable](t *testing.T, spec StackSpec[T]) {
	t.Helper()

	Check(t, "Stack/Empty_Peek_and_Pop_panic", func(t *rapid.T) {
		s := spec.New()
		Equal(t, "Size", s.Size(), 0)
		True(t, "Empty", s.Empty())
		Panics(t, "Peek", func() { s.Peek() })
		Panics(t, "Pop", func() { s.Pop() })
	})

	Check(t, "Stack/LIFO_push_peek_pop_order", func(t *rapid.T) {
		s := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 1, 30).Draw(t, "xs")
		for _, x := range xs {
			s.Push(x)
			Equal(t, "Peek after Push", s.Peek(), x)
		}
		for i := len(xs) - 1; i >= 0; i-- {
			Equal(t, "Peek before Pop", s.Peek(), xs[i])
			Equal(t, "Pop", s.Pop(), xs[i])
		}
		True(t, "Empty after drain", s.Empty())
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, s)
		}
	})

	Check(t, "Stack/Stateful_LIFO_model", func(t *rapid.T) {
		s := spec.New()
		var model []T

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				Equal(t, "Size", s.Size(), len(model))
				Equal(t, "Empty", s.Empty(), len(model) == 0)
				if len(model) > 0 {
					Equal(t, "Peek", s.Peek(), model[len(model)-1])
				}
				if spec.CheckInternal != nil {
					spec.CheckInternal(t, s)
				}
			},
			"Push": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				s.Push(v)
				model = append(model, v)
			},
			"Pop": func(t *rapid.T) {
				if len(model) == 0 {
					Panics(t, "Pop on empty", func() { s.Pop() })
					return
				}
				want := model[len(model)-1]
				model = model[:len(model)-1]
				Equal(t, "Pop", s.Pop(), want)
			},
			"Clear": func(_ *rapid.T) {
				s.Clear()
				model = nil
			},
		})
	})
}

// MutableDeque verifies the double-ended collections.MutableDeque contract
// against a slice model.
func MutableDeque[T comparable](t *testing.T, spec DequeSpec[T]) {
	t.Helper()

	Check(t, "Deque/Empty_invariants_and_panics", func(t *rapid.T) {
		d := spec.New()
		Equal(t, "Size", d.Size(), 0)
		True(t, "Empty", d.Empty())
		SliceEqual(t, "All", CollectSeq(d.All()), nil)
		if spec.Backward != nil {
			SliceEqual(t, "Backward", CollectSeq(spec.Backward(d)), nil)
		}
		if s, ok := d.(fmt.Stringer); ok {
			Equal(t, "String", s.String(), "[]")
		}
		Panics(t, "Peek", func() { d.Peek() })
		Panics(t, "PeekFront", func() { d.PeekFront() })
		Panics(t, "PeekBack", func() { d.PeekBack() })
		Panics(t, "Remove", func() { d.Remove() })
		Panics(t, "RemoveFront", func() { d.RemoveFront() })
		Panics(t, "RemoveBack", func() { d.RemoveBack() })
		Panics(t, "Pop", func() { d.Pop() })
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, d)
		}
	})

	Check(t, "Deque/FIFO_queue_and_LIFO_stack_order", func(t *rapid.T) {
		xs := rapid.SliceOfN(spec.Elem, 1, 30).Draw(t, "xs")

		// FIFO via Add / Remove
		q := spec.New()
		for _, x := range xs {
			q.Add(x)
		}
		Equal(t, "FIFO Peek", q.Peek(), xs[0])
		Equal(t, "FIFO PeekFront", q.PeekFront(), xs[0])
		Equal(t, "FIFO PeekBack", q.PeekBack(), xs[len(xs)-1])
		for _, want := range xs {
			Equal(t, "FIFO Remove", q.Remove(), want)
		}
		True(t, "FIFO Empty", q.Empty())

		// LIFO via Push / Pop
		st := spec.New()
		for _, x := range xs {
			st.Push(x)
		}
		for i := len(xs) - 1; i >= 0; i-- {
			Equal(t, "LIFO Pop", st.Pop(), xs[i])
		}
		True(t, "LIFO Empty", st.Empty())
	})

	Check(t, "Deque/Front_Back_symmetry_and_Backward_reverse", func(t *rapid.T) {
		d := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 0, 30).Draw(t, "xs")
		d.AddAll(slices.Values(xs))
		SliceEqual(t, "All", CollectSeq(d.All()), xs)

		if spec.Backward != nil {
			rev := slices.Clone(xs)
			slices.Reverse(rev)
			SliceEqual(t, "Backward", CollectSeq(spec.Backward(d)), rev)
			limit := rapid.IntRange(0, len(rev)+1).Draw(t, "limit")
			AssertSeqEarlyBreak(t, "Backward prefix", spec.Backward(d), rev, limit)
		}
		for i := len(xs) - 1; i >= 0; i-- {
			Equal(t, "RemoveBack", d.RemoveBack(), xs[i])
		}
		True(t, "Empty after RemoveBack drain", d.Empty())
	})

	Check(t, "Deque/Stateful_model_equivalence", func(t *rapid.T) {
		d := spec.New()
		var model []T

		check := func(t *rapid.T) {
			Equal(t, "Size", d.Size(), len(model))
			Equal(t, "Empty", d.Empty(), len(model) == 0)
			SliceEqual(t, "All", CollectSeq(d.All()), model)
			if len(model) > 0 {
				Equal(t, "Peek", d.Peek(), model[0])
				Equal(t, "PeekFront", d.PeekFront(), model[0])
				Equal(t, "PeekBack", d.PeekBack(), model[len(model)-1])
			}
			if spec.Backward != nil {
				rev := slices.Clone(model)
				slices.Reverse(rev)
				SliceEqual(t, "Backward", CollectSeq(spec.Backward(d)), rev)
			}
			if s, ok := d.(fmt.Stringer); ok {
				Equal(t, "String", s.String(), fmt.Sprint(model))
			}
			if spec.CheckInternal != nil {
				spec.CheckInternal(t, d)
			}
		}

		t.Repeat(map[string]func(*rapid.T){
			"": check,
			"AddFront": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				d.AddFront(v)
				model = append([]T{v}, model...)
			},
			"AddBack": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				d.AddBack(v)
				model = append(model, v)
			},
			"Add": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				d.Add(v)
				model = append(model, v)
			},
			"Push": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				d.Push(v)
				model = append([]T{v}, model...)
			},
			"AddAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 8).Draw(t, "xs")
				d.AddAll(slices.Values(xs))
				model = append(model, xs...)
			},
			"RemoveFront": func(t *rapid.T) {
				if len(model) == 0 {
					Panics(t, "RemoveFront on empty", func() { d.RemoveFront() })
					return
				}
				want := model[0]
				model = model[1:]
				Equal(t, "RemoveFront", d.RemoveFront(), want)
			},
			"RemoveBack": func(t *rapid.T) {
				if len(model) == 0 {
					Panics(t, "RemoveBack on empty", func() { d.RemoveBack() })
					return
				}
				want := model[len(model)-1]
				model = model[:len(model)-1]
				Equal(t, "RemoveBack", d.RemoveBack(), want)
			},
			"Remove": func(t *rapid.T) {
				if len(model) == 0 {
					Panics(t, "Remove on empty", func() { d.Remove() })
					return
				}
				want := model[0]
				model = model[1:]
				Equal(t, "Remove", d.Remove(), want)
			},
			"Pop": func(t *rapid.T) {
				if len(model) == 0 {
					Panics(t, "Pop on empty", func() { d.Pop() })
					return
				}
				want := model[0]
				model = model[1:]
				Equal(t, "Pop", d.Pop(), want)
			},
			"Clear": func(_ *rapid.T) {
				d.Clear()
				model = nil
			},
			"EarlyBreak": func(t *rapid.T) {
				limit := rapid.IntRange(0, len(model)+1).Draw(t, "limit")
				AssertSeqEarlyBreak(t, "All prefix", d.All(), model, limit)
				if spec.Backward != nil {
					rev := slices.Clone(model)
					slices.Reverse(rev)
					AssertSeqEarlyBreak(t, "Backward prefix", spec.Backward(d), rev, limit)
				}
			},
		})
	})
}
