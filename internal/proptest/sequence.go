package proptest

import (
	"fmt"
	"slices"
	"testing"

	"github.com/lock14/collections"
	"pgregory.net/rapid"
)

// CollectionSpec configures the MutableCollection property suite.
type CollectionSpec[T comparable] struct {
	// New creates an empty collection under test.
	New func() collections.MutableCollection[T]
	// Elem generates elements for the collection.
	Elem *rapid.Generator[T]
	// Deduplicates reports whether the collection is a Set (keeps unique items)
	// rather than a multiset or sequence.
	Deduplicates bool
	// OrderedIter reports whether All() has a deterministic encounter or sorted
	// order across repeated calls on the same collection state.
	OrderedIter bool
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, col collections.MutableCollection[T])
}

// QueueSpec configures the MutableQueue property suite for either FIFO queues
// (Compare == nil) or priority queues (Compare != nil).
type QueueSpec[T comparable] struct {
	// New creates an empty queue under test.
	New func() collections.MutableQueue[T]
	// Elem generates elements for the queue.
	Elem *rapid.Generator[T]
	// Compare defines priority ordering when testing a priority queue (such as
	// Heap). Leave nil for FIFO queues (ArrayDeque and LinkedList).
	Compare func(a, b T) int
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, q collections.MutableQueue[T])
}

// ListSpec configures the MutableList property suite.
type ListSpec[T comparable] struct {
	// New creates an empty list under test.
	New func() collections.MutableList[T]
	// Elem generates elements to insert into the list.
	Elem *rapid.Generator[T]
	// RemoveFromBack reports whether Remove drains from the end (true for
	// ArrayList) or from the front (false for LinkedList).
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
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, deque collections.MutableDeque[T])
}

// MutableCollection verifies universal collections.MutableCollection laws.
func MutableCollection[T comparable](t *testing.T, spec CollectionSpec[T]) {
	t.Helper()

	Check(t, "Collection/Empty_invariants_and_Clear_idempotence", func(t *rapid.T) {
		c := spec.New()
		Equal(t, "Size", c.Size(), 0)
		True(t, "Empty", c.Empty())
		SliceEqual(t, "All", CollectSeq(c.All()), nil)
		AssertSeqContract(t, "empty All", c.All(), spec.OrderedIter)
		if s, ok := c.(fmt.Stringer); ok {
			Equal(t, "String", s.String(), "[]")
		}
		Panics(t, "Remove on empty", func() { c.Remove() })

		// AddAll of empty sequence is a no-op; Clear is reusable.
		c.AddAll(slices.Values([]T(nil)))
		Equal(t, "Size after empty AddAll", c.Size(), 0)
		v := spec.Elem.Draw(t, "v")
		c.Add(v)
		Equal(t, "Size after Add", c.Size(), 1)
		False(t, "Empty after Add", c.Empty())
		c.Clear()
		c.Clear()
		Equal(t, "Size after double Clear", c.Size(), 0)
		True(t, "Empty after double Clear", c.Empty())
		c.Add(v)
		Equal(t, "Size after reuse Add", c.Size(), 1)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, c)
		}
	})

	Check(t, "Collection/Self_AddAll_drain_conservation_and_iterators", func(t *rapid.T) {
		c := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 0, 20).Draw(t, "xs")
		c.AddAll(slices.Values(xs))
		AssertSeqContract(t, "All", c.All(), spec.OrderedIter)

		before := CollectSeq(c.All())
		// Self-AddAll: c.AddAll(c.All()) doubles multisets and sequences and is
		// idempotent on sets.
		c.AddAll(c.All())
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, c)
		}

		var want []T
		if spec.Deduplicates {
			want = before
		} else {
			want = append(slices.Clone(before), before...)
		}
		Equal(t, "Size after self AddAll", c.Size(), len(want))
		True(t, "multiset after self AddAll", SameMultiset(CollectSeq(c.All()), want))

		var drained []T
		for !c.Empty() {
			drained = append(drained, c.Remove())
		}
		True(t, "Remove drain conserves multiset", SameMultiset(drained, want))
		Panics(t, "Remove after full drain", func() { c.Remove() })
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, c)
		}
	})
}

// MutableQueue verifies the collections.MutableQueue contract in either FIFO
// mode (spec.Compare == nil) or Priority mode (spec.Compare != nil).
func MutableQueue[T comparable](t *testing.T, spec QueueSpec[T]) {
	t.Helper()

	MutableCollection(t, CollectionSpec[T]{
		New:         func() collections.MutableCollection[T] { return spec.New() },
		Elem:        spec.Elem,
		OrderedIter: true,
		CheckInternal: func(t *rapid.T, c collections.MutableCollection[T]) {
			if spec.CheckInternal != nil {
				spec.CheckInternal(t, c.(collections.MutableQueue[T]))
			}
		},
	})

	Check(t, "Queue/Empty_Peek_and_Remove_panic", func(t *rapid.T) {
		q := spec.New()
		Panics(t, "Peek on empty", func() { q.Peek() })
		Panics(t, "Remove on empty", func() { q.Remove() })
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, q)
		}
	})

	Check(t, "Queue/Peek_idempotence_head_agreement_and_drain_order", func(t *rapid.T) {
		q := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 1, 25).Draw(t, "xs")
		q.AddAll(slices.Values(xs))

		// Repeated Peek is idempotent and non-mutating.
		sizeBefore := q.Size()
		p1 := q.Peek()
		p2 := q.Peek()
		Equal(t, "Peek idempotent", p1, p2)
		Equal(t, "Peek non-mutating Size", q.Size(), sizeBefore)

		var drained []T
		for !q.Empty() {
			head := q.Peek()
			prevSize := q.Size()
			got := q.Remove()
			Equal(t, "Peek == Remove", got, head)
			Equal(t, "Remove decrements Size", q.Size(), prevSize-1)
			drained = append(drained, got)
		}
		if spec.Compare == nil {
			SliceEqual(t, "FIFO drain order", drained, xs)
		} else {
			True(t, "Priority drain conserves multiset", SameMultiset(drained, xs))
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
				Equal(t, "Size", q.Size(), len(model))
				Equal(t, "Empty", q.Empty(), len(model) == 0)
				True(t, "All multiset", SameMultiset(CollectSeq(q.All()), model))
				if len(model) > 0 {
					if spec.Compare == nil {
						Equal(t, "FIFO Peek", q.Peek(), model[0])
					} else {
						Equal(t, "Priority Peek", spec.Compare(q.Peek(), model[0]), 0)
					}
				}
				if spec.CheckInternal != nil {
					spec.CheckInternal(t, q)
				}
			},
			"Add": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				q.Add(v)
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
			"Remove": func(t *rapid.T) {
				if len(model) == 0 {
					Panics(t, "Remove on empty", func() { q.Remove() })
					return
				}
				got := q.Remove()
				if spec.Compare == nil {
					Equal(t, "FIFO Remove", got, model[0])
					model = model[1:]
				} else {
					Equal(t, "Priority Remove rank", spec.Compare(got, model[0]), 0)
					idx := slices.Index(model, got)
					True(t, "Priority removed item in model", idx >= 0)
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

// MutableList verifies the collections.MutableList contract against a slice
// model.
func MutableList[T comparable](t *testing.T, spec ListSpec[T]) {
	t.Helper()

	MutableCollection(t, CollectionSpec[T]{
		New:         func() collections.MutableCollection[T] { return spec.New() },
		Elem:        spec.Elem,
		OrderedIter: true,
		CheckInternal: func(t *rapid.T, c collections.MutableCollection[T]) {
			if spec.CheckInternal != nil {
				spec.CheckInternal(t, c.(collections.MutableList[T]))
			}
		},
	})

	Check(t, "List/Empty_invariants_and_bounds_panics", func(t *rapid.T) {
		l := spec.New()
		v := spec.Elem.Draw(t, "v")
		Panics(t, "Get(0)", func() { l.Get(0) })
		Panics(t, "Get(-1)", func() { l.Get(-1) })
		Panics(t, "Set(0)", func() { l.Set(0, v) })
		Panics(t, "Set(-1)", func() { l.Set(-1, v) })
		Panics(t, "Insert(-1)", func() { l.Insert(-1, v) })
		Panics(t, "Insert(1)", func() { l.Insert(1, v) })
		Panics(t, "RemoveAt(0)", func() { l.RemoveAt(0) })
		Panics(t, "RemoveAt(-1)", func() { l.RemoveAt(-1) })
		Panics(t, "Remove", func() { l.Remove() })
		SliceEqual(t, "empty Backward", CollectSeq(l.Backward()), nil)
		AssertSeqContract(t, "empty Backward", l.Backward(), true)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, l)
		}
	})

	Check(t, "List/Add_tail_postcondition_and_Set_frame_law", func(t *rapid.T) {
		l := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 1, 25).Draw(t, "xs")
		model := make([]T, 0, len(xs))
		for _, x := range xs {
			l.Add(x)
			model = append(model, x)
			Equal(t, "Get(Size-1) after Add", l.Get(l.Size()-1), x)
		}
		idx := rapid.IntRange(0, len(model)-1).Draw(t, "idx")
		repl := spec.Elem.Draw(t, "repl")
		before := slices.Clone(model)
		l.Set(idx, repl)
		Equal(t, "Size unchanged by Set", l.Size(), len(before))
		for i := range before {
			if i == idx {
				Equal(t, "Get(idx) updated", l.Get(i), repl)
			} else {
				Equal(t, "frame Get(j) unchanged", l.Get(i), before[i])
			}
		}

		badNeg := rapid.IntRange(-20, -1).Draw(t, "badNeg")
		badHigh := rapid.IntRange(len(before), len(before)+20).Draw(t, "badHigh")
		Panics(t, "Get(neg)", func() { l.Get(badNeg) })
		Panics(t, "Get(high)", func() { l.Get(badHigh) })
		Panics(t, "Set(neg)", func() { l.Set(badNeg, repl) })
		Panics(t, "Set(high)", func() { l.Set(badHigh, repl) })
		Panics(t, "Insert(neg)", func() { l.Insert(badNeg, repl) })
		Panics(t, "Insert(high+1)", func() { l.Insert(badHigh+1, repl) })
		Panics(t, "RemoveAt(neg)", func() { l.RemoveAt(badNeg) })
		Panics(t, "RemoveAt(high)", func() { l.RemoveAt(badHigh) })

		// Insert at idx then RemoveAt(idx) cancels out and restores state.
		stateBefore := CollectSeq(l.All())
		insIdx := rapid.IntRange(0, l.Size()).Draw(t, "insIdx")
		l.Insert(insIdx, repl)
		Equal(t, "Get(insIdx) after Insert", l.Get(insIdx), repl)
		Equal(t, "RemoveAt(insIdx)", l.RemoveAt(insIdx), repl)
		SliceEqual(t, "Insert+RemoveAt cancellation", CollectSeq(l.All()), stateBefore)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, l)
		}
	})

	Check(t, "List/AddAll_concatenation_homomorphism_and_drain", func(t *rapid.T) {
		xs := rapid.SliceOfN(spec.Elem, 0, 15).Draw(t, "xs")
		ys := rapid.SliceOfN(spec.Elem, 0, 15).Draw(t, "ys")

		// AddAll(xs) then AddAll(ys) == AddAll(xs ++ ys).
		l1 := spec.New()
		l1.AddAll(slices.Values(xs))
		l1.AddAll(slices.Values(ys))

		combined := append(slices.Clone(xs), ys...)
		l2 := spec.New()
		l2.AddAll(slices.Values(combined))
		SliceEqual(t, "AddAll homomorphism", CollectSeq(l1.All()), CollectSeq(l2.All()))
		SliceEqual(t, "All == combined", CollectSeq(l1.All()), combined)

		limit := rapid.IntRange(0, len(combined)+1).Draw(t, "limit")
		AssertSeqEarlyBreak(t, "All prefix", l1.All(), combined, limit)

		wantDrain := slices.Clone(combined)
		if spec.RemoveFromBack {
			slices.Reverse(wantDrain)
		}
		gotDrain := make([]T, 0, len(combined))
		for !l1.Empty() {
			gotDrain = append(gotDrain, l1.Remove())
		}
		SliceEqual(t, "drain order", gotDrain, wantDrain)
	})

	Check(t, "List/Stateful_model_equivalence", func(t *rapid.T) {
		l := spec.New()
		var model []T

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				Equal(t, "Size", l.Size(), len(model))
				Equal(t, "Empty", l.Empty(), len(model) == 0)
				SliceEqual(t, "All", CollectSeq(l.All()), model)
				rev := slices.Clone(model)
				slices.Reverse(rev)
				SliceEqual(t, "Backward", CollectSeq(l.Backward()), rev)
				for i, want := range model {
					Equal(t, "Get", l.Get(i), want)
				}
				if s, ok := l.(fmt.Stringer); ok {
					Equal(t, "String", s.String(), fmt.Sprint(model))
				}
				if spec.CheckInternal != nil {
					spec.CheckInternal(t, l)
				}
			},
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
			"Insert": func(t *rapid.T) {
				idx := rapid.IntRange(0, len(model)).Draw(t, "idx")
				v := spec.Elem.Draw(t, "v")
				l.Insert(idx, v)
				model = slices.Insert(model, idx, v)
			},
			"RemoveAt": func(t *rapid.T) {
				if len(model) == 0 {
					Panics(t, "RemoveAt on empty", func() { l.RemoveAt(0) })
					return
				}
				idx := rapid.IntRange(0, len(model)-1).Draw(t, "idx")
				got := l.RemoveAt(idx)
				want := model[idx]
				model = slices.Delete(model, idx, idx+1)
				Equal(t, "RemoveAt", got, want)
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
			"IterContract": func(t *rapid.T) {
				AssertSeqContract(t, "All", l.All(), true)
				AssertSeqContract(t, "Backward", l.Backward(), true)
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
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, s)
		}
	})

	Check(t, "Stack/Push_Pop_cancellation_and_LIFO_reversal", func(t *rapid.T) {
		s := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 1, 25).Draw(t, "xs")
		for _, x := range xs {
			s.Push(x)
			Equal(t, "Peek after Push", s.Peek(), x)
		}

		// Push then Pop cancels out and leaves exact prior state.
		before := CollectSeq(s.All())
		extra := spec.Elem.Draw(t, "extra")
		s.Push(extra)
		Equal(t, "Pop cancels Push", s.Pop(), extra)
		SliceEqual(t, "state restored after Push+Pop", CollectSeq(s.All()), before)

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
				True(t, "All multiset", SameMultiset(CollectSeq(s.All()), model))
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

	MutableCollection(t, CollectionSpec[T]{
		New:         func() collections.MutableCollection[T] { return spec.New() },
		Elem:        spec.Elem,
		OrderedIter: true,
		CheckInternal: func(t *rapid.T, c collections.MutableCollection[T]) {
			if spec.CheckInternal != nil {
				spec.CheckInternal(t, c.(collections.MutableDeque[T]))
			}
		},
	})

	Check(t, "Deque/Empty_invariants_and_panics", func(t *rapid.T) {
		d := spec.New()
		Equal(t, "Size", d.Size(), 0)
		True(t, "Empty", d.Empty())
		SliceEqual(t, "All", CollectSeq(d.All()), nil)
		SliceEqual(t, "Backward", CollectSeq(d.Backward()), nil)
		AssertSeqContract(t, "empty Backward", d.Backward(), true)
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

	Check(t, "Deque/Singleton_cancellation_and_method_aliases", func(t *rapid.T) {
		d := spec.New()
		single := spec.Elem.Draw(t, "single")
		d.AddFront(single)
		Equal(t, "singleton Peek", d.Peek(), single)
		Equal(t, "singleton PeekFront", d.PeekFront(), single)
		Equal(t, "singleton PeekBack", d.PeekBack(), single)
		d.Clear()

		xs := rapid.SliceOfN(spec.Elem, 0, 20).Draw(t, "xs")
		d.AddAll(slices.Values(xs))
		extra := spec.Elem.Draw(t, "extra")

		// AddFront and RemoveFront cancellation.
		d.AddFront(extra)
		Equal(t, "AddFront+RemoveFront", d.RemoveFront(), extra)
		SliceEqual(t, "restored after front cancel", CollectSeq(d.All()), xs)

		// AddBack and RemoveBack cancellation.
		d.AddBack(extra)
		Equal(t, "AddBack+RemoveBack", d.RemoveBack(), extra)
		SliceEqual(t, "restored after back cancel", CollectSeq(d.All()), xs)

		// Alias equivalence: Push==AddFront, Pop==RemoveFront,
		// Add==AddBack, and Remove==RemoveFront.
		d1, d2 := spec.New(), spec.New()
		for i, x := range xs {
			if i%2 == 0 {
				d1.Push(x)
				d2.AddFront(x)
			} else {
				d1.Add(x)
				d2.AddBack(x)
			}
		}
		SliceEqual(t, "Push/Add == AddFront/AddBack", CollectSeq(d1.All()), CollectSeq(d2.All()))
		for !d1.Empty() {
			Equal(t, "Peek == PeekFront", d1.Peek(), d2.PeekFront())
			Equal(t, "Pop == RemoveFront", d1.Pop(), d2.RemoveFront())
		}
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
			Equal(t, "RemoveBack", d.RemoveBack(), xs[i])
		}
		True(t, "Empty after RemoveBack drain", d.Empty())
	})

	Check(t, "Deque/Stateful_model_equivalence", func(t *rapid.T) {
		d := spec.New()
		var model []T

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				Equal(t, "Size", d.Size(), len(model))
				Equal(t, "Empty", d.Empty(), len(model) == 0)
				SliceEqual(t, "All", CollectSeq(d.All()), model)
				if len(model) > 0 {
					Equal(t, "Peek", d.Peek(), model[0])
					Equal(t, "PeekFront", d.PeekFront(), model[0])
					Equal(t, "PeekBack", d.PeekBack(), model[len(model)-1])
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
		})
	})
}
