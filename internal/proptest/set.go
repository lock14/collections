package proptest

import (
	"fmt"
	"iter"
	"maps"
	"slices"
	"testing"

	"github.com/lock14/collections"
	"pgregory.net/rapid"
)

// sliceCollection implements collections.Collection[T] without implementing
// collections.Set[T] to exercise generic Collection fallback paths.
type sliceCollection[T any] struct {
	items []T
}

func (c sliceCollection[T]) All() iter.Seq[T] { return slices.Values(c.items) }
func (c sliceCollection[T]) Size() int        { return len(c.items) }
func (c sliceCollection[T]) Empty() bool      { return len(c.items) == 0 }

// mapSet implements collections.Set[T] as a foreign concrete Set type so bulk
// operations (ContainsAll, RemoveAll, RetainAll) exercise the collections.Set
// interface fast path independently of concrete *BitSet or *HashSet checks.
type mapSet[T comparable] struct {
	m map[T]struct{}
}

func newMapSet[T comparable](xs []T) mapSet[T] {
	return mapSet[T]{m: toSetMap(xs)}
}

func (s mapSet[T]) All() iter.Seq[T] { return maps.Keys(s.m) }
func (s mapSet[T]) Size() int        { return len(s.m) }
func (s mapSet[T]) Empty() bool      { return len(s.m) == 0 }
func (s mapSet[T]) Contains(v T) bool {
	_, ok := s.m[v]
	return ok
}

func (s mapSet[T]) ContainsAll(col collections.Collection[T]) bool {
	for v := range col.All() {
		if !s.Contains(v) {
			return false
		}
	}
	return true
}

// SetSpec configures the MutableSet property suite.
type SetSpec[T comparable] struct {
	// New creates an empty set under test.
	New func() collections.MutableSet[T]
	// Elem generates elements for the set.
	Elem *rapid.Generator[T]
	// OrderedIter reports whether All() iterates in deterministic order.
	OrderedIter bool
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, set collections.MutableSet[T])
}

// SequencedSetSpec configures the MutableSequencedSet property suite.
type SequencedSetSpec[T comparable] struct {
	// New creates an empty unbounded insertion-order sequenced set under test.
	New func() collections.MutableSequencedSet[T]
	// Elem generates elements for the set.
	Elem *rapid.Generator[T]
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, set collections.MutableSequencedSet[T])
}

// NavigableSetSpec configures the MutableNavigableSet property suite.
type NavigableSetSpec[T comparable] struct {
	// New creates an empty navigable set under test.
	New func() collections.MutableNavigableSet[T]
	// Elem generates elements for the set.
	Elem *rapid.Generator[T]
	// Query optionally generates proximity and range query targets; defaults to
	// Elem when nil.
	Query *rapid.Generator[T]
	// Compare defines the set's strict total ordering.
	Compare func(a, b T) int
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, set collections.MutableNavigableSet[T])
}

func drawCollectionVariant[T comparable](t *rapid.T, spec SetSpec[T], xs []T) collections.Collection[T] {
	switch rapid.IntRange(0, 2).Draw(t, "colKind") {
	case 0:
		other := spec.New()
		other.AddAll(slices.Values(xs))
		return other
	case 1:
		return newMapSet(xs)
	default:
		return sliceCollection[T]{items: xs}
	}
}

func buildSet[T comparable](spec SetSpec[T], xs []T) collections.MutableSet[T] {
	s := spec.New()
	s.AddAll(slices.Values(xs))
	return s
}

func sameMembers[T comparable](a, b collections.Set[T]) bool {
	return a.Size() == b.Size() && a.ContainsAll(b) && b.ContainsAll(a)
}

// MutableSet verifies the collections.MutableSet contract, Boolean-algebra
// laws, partial-order laws, Stringer formatting, and stateful equivalence.
func MutableSet[T comparable](t *testing.T, spec SetSpec[T]) {
	t.Helper()

	MutableCollection(t, CollectionSpec[T]{
		New:          func() collections.MutableCollection[T] { return spec.New() },
		Elem:         spec.Elem,
		Deduplicates: true,
		OrderedIter:  spec.OrderedIter,
		CheckInternal: func(t *rapid.T, c collections.MutableCollection[T]) {
			if spec.CheckInternal != nil {
				spec.CheckInternal(t, c.(collections.MutableSet[T]))
			}
		},
	})

	Check(t, "Set/Add_idempotence_and_Add_RemoveElement_cancellation", func(t *rapid.T) {
		xs := rapid.SliceOfN(spec.Elem, 0, 15).Draw(t, "xs")
		s := buildSet(spec, xs)
		before := toSetMap(xs)
		x := spec.Elem.Draw(t, "x")
		_, existed := before[x]

		s.Add(x)
		s.Add(x)
		True(t, "Contains(x) after Add", s.Contains(x))
		if existed {
			Equal(t, "Size unchanged when x existed", s.Size(), len(before))
		} else {
			Equal(t, "Size +1 when x absent", s.Size(), len(before)+1)
			s.RemoveElement(x)
			assertSetMatchesMap(t, s, before)
		}

		// Removing an absent element is an idempotent no-op.
		s.RemoveElement(x)
		s.RemoveElement(x)
		False(t, "Contains(x) after RemoveElement", s.Contains(x))
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, s)
		}
	})

	Check(t, "Set/Algebra_identity_annihilation_and_self_aliasing", func(t *rapid.T) {
		xs := rapid.SliceOfN(spec.Elem, 0, 18).Draw(t, "xs")
		empty := spec.New()

		// A ∪ ∅ == A and ∅ ∪ A == A
		a1 := buildSet(spec, xs)
		a1.AddAll(empty.All())
		True(t, "A ∪ ∅ == A", sameMembers(a1, buildSet(spec, xs)))
		eUnion := spec.New()
		eUnion.AddAll(a1.All())
		True(t, "∅ ∪ A == A", sameMembers(eUnion, a1))

		// A \ ∅ == A and ∅ \ A == ∅
		aDiffEmpty := buildSet(spec, xs)
		aDiffEmpty.RemoveAll(empty)
		True(t, "A \\ ∅ == A", sameMembers(aDiffEmpty, a1))
		emptyDiffA := spec.New()
		emptyDiffA.RemoveAll(a1)
		True(t, "∅ \\ A == ∅", emptyDiffA.Empty())

		// A ∩ ∅ == ∅ and ∅ ∩ A == ∅
		aInterEmpty := buildSet(spec, xs)
		aInterEmpty.RetainAll(empty)
		True(t, "A ∩ ∅ == ∅", aInterEmpty.Empty())
		emptyInterA := spec.New()
		emptyInterA.RetainAll(a1)
		True(t, "∅ ∩ A == ∅", emptyInterA.Empty())

		// Self-aliasing idempotence on RetainAll, RemoveAll, and ContainsAll.
		selfRetain := buildSet(spec, xs)
		selfRetain.RetainAll(selfRetain)
		True(t, "A.RetainAll(A) == A", sameMembers(selfRetain, a1))
		True(t, "A.ContainsAll(A)", selfRetain.ContainsAll(selfRetain))
		selfDiff := buildSet(spec, xs)
		selfDiff.RemoveAll(selfDiff)
		True(t, "A.RemoveAll(A) == ∅", selfDiff.Empty())
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, selfRetain)
			spec.CheckInternal(t, selfDiff)
		}
	})

	Check(t, "Set/Algebra_commutativity_associativity_distributivity_absorption", func(t *rapid.T) {
		xs := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "xs")
		ys := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "ys")
		zs := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "zs")

		colB := drawCollectionVariant(t, spec, ys)
		colC := drawCollectionVariant(t, spec, zs)

		// Commutativity: A ∪ B == B ∪ A and A ∩ B == B ∩ A
		uAB := buildSet(spec, xs)
		uAB.AddAll(colB.All())
		uBA := buildSet(spec, ys)
		uBA.AddAll(slices.Values(xs))
		True(t, "A ∪ B == B ∪ A", sameMembers(uAB, uBA))

		iAB := buildSet(spec, xs)
		iAB.RetainAll(colB)
		iBA := buildSet(spec, ys)
		iBA.RetainAll(drawCollectionVariant(t, spec, xs))
		True(t, "A ∩ B == B ∩ A", sameMembers(iAB, iBA))

		// Associativity: (A ∩ B) ∩ C == A ∩ (B ∩ C)
		iABC1 := buildSet(spec, xs)
		iABC1.RetainAll(colB)
		iABC1.RetainAll(colC)
		bc := buildSet(spec, ys)
		bc.RetainAll(colC)
		iABC2 := buildSet(spec, xs)
		iABC2.RetainAll(bc)
		True(t, "(A ∩ B) ∩ C == A ∩ (B ∩ C)", sameMembers(iABC1, iABC2))

		// Distributivity: A ∩ (B ∪ C) == (A ∩ B) ∪ (A ∩ C)
		bUnionC := buildSet(spec, ys)
		bUnionC.AddAll(colC.All())
		lhsDist := buildSet(spec, xs)
		lhsDist.RetainAll(bUnionC)
		iAC := buildSet(spec, xs)
		iAC.RetainAll(colC)
		rhsDist := buildSet(spec, nil)
		rhsDist.AddAll(iAB.All())
		rhsDist.AddAll(iAC.All())
		True(t, "A ∩ (B ∪ C) == (A ∩ B) ∪ (A ∩ C)", sameMembers(lhsDist, rhsDist))

		// Absorption: A ∪ (A ∩ B) == A and A ∩ (A ∪ B) == A
		abs1 := buildSet(spec, xs)
		abs1.AddAll(iAB.All())
		True(t, "A ∪ (A ∩ B) == A", sameMembers(abs1, buildSet(spec, xs)))
		abs2 := buildSet(spec, xs)
		abs2.RetainAll(uAB)
		True(t, "A ∩ (A ∪ B) == A", sameMembers(abs2, buildSet(spec, xs)))
	})

	Check(t, "Set/Algebra_De_Morgan_symmetric_difference_and_inclusion_exclusion", func(t *rapid.T) {
		xs := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "xs")
		ys := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "ys")
		zs := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "zs")

		a := buildSet(spec, xs)
		b := buildSet(spec, ys)

		// Universe U = A ∪ B ∪ Z
		uAll := append(append(slices.Clone(xs), ys...), zs...)

		// De Morgan 1: U \ (A ∪ B) == (U \ A) ∩ (U \ B)
		aUnionB := buildSet(spec, xs)
		aUnionB.AddAll(b.All())
		dm1LHS := buildSet(spec, uAll)
		dm1LHS.RemoveAll(aUnionB)
		uMinusA := buildSet(spec, uAll)
		uMinusA.RemoveAll(a)
		uMinusB := buildSet(spec, uAll)
		uMinusB.RemoveAll(b)
		uMinusA.RetainAll(uMinusB)
		True(t, "De Morgan U \\ (A ∪ B) == (U \\ A) ∩ (U \\ B)", sameMembers(dm1LHS, uMinusA))

		// De Morgan 2: U \ (A ∩ B) == (U \ A) ∪ (U \ B)
		aInterB := buildSet(spec, xs)
		aInterB.RetainAll(b)
		dm2LHS := buildSet(spec, uAll)
		dm2LHS.RemoveAll(aInterB)
		dm2RHS := buildSet(spec, uAll)
		dm2RHS.RemoveAll(a)
		dm2RHS.AddAll(uMinusB.All())
		True(t, "De Morgan U \\ (A ∩ B) == (U \\ A) ∪ (U \\ B)", sameMembers(dm2LHS, dm2RHS))

		// Symmetric difference: (A \ B) ∪ (B \ A) == (A ∪ B) \ (A ∩ B)
		aMinusB := buildSet(spec, xs)
		aMinusB.RemoveAll(b)
		bMinusA := buildSet(spec, ys)
		bMinusA.RemoveAll(a)
		symLHS := buildSet(spec, nil)
		symLHS.AddAll(aMinusB.All())
		symLHS.AddAll(bMinusA.All())
		symRHS := buildSet(spec, nil)
		symRHS.AddAll(aUnionB.All())
		symRHS.RemoveAll(aInterB)
		True(t, "symmetric difference identity", sameMembers(symLHS, symRHS))

		// Inclusion-exclusion: |A ∪ B| + |A ∩ B| == |A| + |B|
		Equal(t, "inclusion-exclusion", aUnionB.Size()+aInterB.Size(), a.Size()+b.Size())
	})

	Check(t, "Set/ContainsAll_partial_order_laws", func(t *rapid.T) {
		xs := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "xs")
		ys := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "ys")
		a := buildSet(spec, xs)
		b := buildSet(spec, ys)
		colB := drawCollectionVariant(t, spec, ys)

		aUnionB := buildSet(spec, xs)
		aUnionB.AddAll(b.All())
		aInterB := buildSet(spec, xs)
		aInterB.RetainAll(colB)

		// Monotonicity: (A ∪ B) ⊇ A ⊇ (A ∩ B)
		True(t, "(A ∪ B) ContainsAll A", aUnionB.ContainsAll(a))
		True(t, "A ContainsAll (A ∩ B)", a.ContainsAll(aInterB))
		True(t, "(A ∪ B) ContainsAll (A ∩ B)", aUnionB.ContainsAll(aInterB))

		// Antisymmetry: A ⊇ B && B ⊇ A is equivalent to sameMembers(A, B).
		Equal(t, "ContainsAll antisymmetry", a.ContainsAll(colB) && b.ContainsAll(a), sameMembers(a, b))
	})

	Check(t, "Set/Stateful_model_and_String_format", func(t *rapid.T) {
		s := spec.New()
		model := make(map[T]struct{})

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertSetMatchesMap(t, s, model)
				if spec.CheckInternal != nil {
					spec.CheckInternal(t, s)
				}
			},
			"Add": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				s.Add(v)
				model[v] = struct{}{}
			},
			"AddAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 6).Draw(t, "xs")
				s.AddAll(slices.Values(xs))
				for _, x := range xs {
					model[x] = struct{}{}
				}
			},
			"RemoveElement": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				s.RemoveElement(v)
				delete(model, v)
			},
			"Remove": func(t *rapid.T) {
				if len(model) == 0 {
					Panics(t, "Remove on empty", func() { s.Remove() })
					return
				}
				v := s.Remove()
				_, ok := model[v]
				True(t, "removed element existed", ok)
				delete(model, v)
			},
			"RemoveAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 6).Draw(t, "xs")
				s.RemoveAll(drawCollectionVariant(t, spec, xs))
				for _, x := range xs {
					delete(model, x)
				}
			},
			"RetainAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 8).Draw(t, "xs")
				s.RetainAll(drawCollectionVariant(t, spec, xs))
				keep := toSetMap(xs)
				for k := range model {
					if _, ok := keep[k]; !ok {
						delete(model, k)
					}
				}
			},
			"Clear": func(_ *rapid.T) {
				s.Clear()
				clear(model)
			},
		})
	})
}

// MutableSequencedSet verifies the collections.MutableSequencedSet contract
// (insertion-order, unbounded) in addition to MutableSet.
func MutableSequencedSet[T comparable](t *testing.T, spec SequencedSetSpec[T]) {
	t.Helper()

	MutableSet(t, SetSpec[T]{
		New:         func() collections.MutableSet[T] { return spec.New() },
		Elem:        spec.Elem,
		OrderedIter: true,
		CheckInternal: func(t *rapid.T, s collections.MutableSet[T]) {
			if spec.CheckInternal != nil {
				spec.CheckInternal(t, s.(collections.MutableSequencedSet[T]))
			}
		},
	})

	Check(t, "SequencedSet/Empty_and_singleton_laws", func(t *rapid.T) {
		s := spec.New()
		Panics(t, "First", func() { s.First() })
		Panics(t, "Last", func() { s.Last() })
		Panics(t, "PollFirst", func() { s.PollFirst() })
		Panics(t, "PollLast", func() { s.PollLast() })
		SliceEqual(t, "Backward", CollectSeq(s.Backward()), nil)

		v := spec.Elem.Draw(t, "v")
		s.Add(v)
		Equal(t, "singleton First == Last", s.First(), s.Last())
		SliceEqual(t, "singleton All == Backward", CollectSeq(s.All()), CollectSeq(s.Backward()))
	})

	Check(t, "SequencedSet/Positioning_and_Backward_contract", func(t *rapid.T) {
		xs := rapid.SliceOfNDistinct(spec.Elem, 2, 15, rapid.ID[T]).Draw(t, "xs")
		s := spec.New()
		s.AddAll(slices.Values(xs))

		// Re-adding existing element via Add preserves encounter order.
		mid := xs[len(xs)/2]
		s.Add(mid)
		SliceEqual(t, "Add(existing) keeps order", CollectSeq(s.All()), xs)

		// AddFirst and AddLast relocate existing without changing Size.
		s.AddFirst(mid)
		Equal(t, "AddFirst(existing) Size", s.Size(), len(xs))
		Equal(t, "AddFirst(existing) First", s.First(), mid)

		s.AddLast(mid)
		Equal(t, "AddLast(existing) Size", s.Size(), len(xs))
		Equal(t, "AddLast(existing) Last", s.Last(), mid)

		AssertSeqContract(t, "Backward", s.Backward(), true)
		before := CollectSeq(s.All())
		s.AddAll(s.Backward())
		SliceEqual(t, "AddAll(Backward) keeps order", CollectSeq(s.All()), before)
	})

	Check(t, "SequencedSet/Stateful_encounter_order_model", func(t *rapid.T) {
		s := spec.New()
		var order []T

		removeFromOrder := func(v T) {
			if idx := slices.Index(order, v); idx >= 0 {
				order = slices.Delete(order, idx, idx+1)
			}
		}

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				Equal(t, "Size", s.Size(), len(order))
				Equal(t, "Empty", s.Empty(), len(order) == 0)
				SliceEqual(t, "All", CollectSeq(s.All()), order)
				rev := slices.Clone(order)
				slices.Reverse(rev)
				SliceEqual(t, "Backward", CollectSeq(s.Backward()), rev)
				if len(order) > 0 {
					Equal(t, "First", s.First(), order[0])
					Equal(t, "Last", s.Last(), order[len(order)-1])
				}
				if str, ok := s.(fmt.Stringer); ok {
					Equal(t, "String", str.String(), fmt.Sprint(order))
				}
				if spec.CheckInternal != nil {
					spec.CheckInternal(t, s)
				}
			},
			"Add": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				s.Add(v)
				if !slices.Contains(order, v) {
					order = append(order, v)
				}
			},
			"AddAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 6).Draw(t, "xs")
				s.AddAll(slices.Values(xs))
				for _, x := range xs {
					if !slices.Contains(order, x) {
						order = append(order, x)
					}
				}
			},
			"AddFirst": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				s.AddFirst(v)
				removeFromOrder(v)
				order = append([]T{v}, order...)
			},
			"AddLast": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				s.AddLast(v)
				removeFromOrder(v)
				order = append(order, v)
			},
			"PollFirst": func(t *rapid.T) {
				if len(order) == 0 {
					Panics(t, "PollFirst on empty", func() { s.PollFirst() })
					return
				}
				want := order[0]
				order = order[1:]
				Equal(t, "PollFirst", s.PollFirst(), want)
			},
			"PollLast": func(t *rapid.T) {
				if len(order) == 0 {
					Panics(t, "PollLast on empty", func() { s.PollLast() })
					return
				}
				want := order[len(order)-1]
				order = order[:len(order)-1]
				Equal(t, "PollLast", s.PollLast(), want)
			},
			"Remove": func(t *rapid.T) {
				if len(order) == 0 {
					Panics(t, "Remove on empty", func() { s.Remove() })
					return
				}
				want := order[0]
				order = order[1:]
				Equal(t, "Remove", s.Remove(), want)
			},
			"RemoveElement": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				s.RemoveElement(v)
				removeFromOrder(v)
			},
			"RemoveAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 6).Draw(t, "xs")
				drop := toSetMap(xs)
				s.RemoveAll(newMapSet(xs))
				order = slices.DeleteFunc(order, func(v T) bool {
					_, ok := drop[v]
					return ok
				})
			},
			"RetainAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 8).Draw(t, "xs")
				keep := toSetMap(xs)
				if rapid.Bool().Draw(t, "useSet") {
					s.RetainAll(newMapSet(xs))
				} else {
					s.RetainAll(sliceCollection[T]{items: xs})
				}
				order = slices.DeleteFunc(order, func(v T) bool {
					_, ok := keep[v]
					return !ok
				})
			},
			"Clear": func(_ *rapid.T) {
				s.Clear()
				order = nil
			},
		})
	})
}

// MutableNavigableSet verifies the collections.MutableNavigableSet contract
// (sorted order, proximity queries, range-proximity duality, Higher and Lower
// stepping, range iterators, and stateful equivalence) in addition to
// MutableSet.
func MutableNavigableSet[T comparable](t *testing.T, spec NavigableSetSpec[T]) {
	t.Helper()

	queryGen := spec.Query
	if queryGen == nil {
		queryGen = spec.Elem
	}

	MutableSet(t, SetSpec[T]{
		New:         func() collections.MutableSet[T] { return spec.New() },
		Elem:        spec.Elem,
		OrderedIter: true,
		CheckInternal: func(t *rapid.T, s collections.MutableSet[T]) {
			if spec.CheckInternal != nil {
				spec.CheckInternal(t, s.(collections.MutableNavigableSet[T]))
			}
		},
	})

	Check(t, "NavigableSet/Empty_bounds_and_queries", func(t *rapid.T) {
		s := spec.New()
		q := queryGen.Draw(t, "q")
		Panics(t, "First", func() { s.First() })
		Panics(t, "Last", func() { s.Last() })
		Panics(t, "PollFirst", func() { s.PollFirst() })
		Panics(t, "PollLast", func() { s.PollLast() })
		_, ok := s.Lower(q)
		False(t, "Lower empty", ok)
		_, ok = s.Floor(q)
		False(t, "Floor empty", ok)
		_, ok = s.Ceiling(q)
		False(t, "Ceiling empty", ok)
		_, ok = s.Higher(q)
		False(t, "Higher empty", ok)
		SliceEqual(t, "From empty", CollectSeq(s.From(q)), nil)
		SliceEqual(t, "To empty", CollectSeq(s.To(q)), nil)
		SliceEqual(t, "Between empty", CollectSeq(s.Between(q, q)), nil)
	})

	Check(t, "NavigableSet/Proximity_duality_and_Higher_Lower_stepping", func(t *rapid.T) {
		s := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 0, 25).Draw(t, "xs")
		s.AddAll(slices.Values(xs))
		sorted := uniqueSorted(xs, spec.Compare)

		q := queryGen.Draw(t, "q")
		assertNavigableSetProximity(t, s, sorted, q, spec.Compare)

		// Duality: Ceiling(q) == first of From(q); Lower(q) == last of To(q).
		fromQ := CollectSeq(s.From(q))
		ceil, okCeil := s.Ceiling(q)
		Equal(t, "Ceiling ok == len(From)>0", okCeil, len(fromQ) > 0)
		if okCeil {
			Equal(t, "Ceiling(q) == From(q)[0]", ceil, fromQ[0])
		}
		toQ := CollectSeq(s.To(q))
		lo, okLo := s.Lower(q)
		Equal(t, "Lower ok == len(To)>0", okLo, len(toQ) > 0)
		if okLo {
			Equal(t, "Lower(q) == To(q)[last]", lo, toQ[len(toQ)-1])
		}

		if len(sorted) == 0 {
			return
		}
		// Boundary extrema: Lower(First) and Higher(Last) are absent.
		_, hasBeforeFirst := s.Lower(s.First())
		False(t, "Lower(First) absent", hasBeforeFirst)
		_, hasAfterLast := s.Higher(s.Last())
		False(t, "Higher(Last) absent", hasAfterLast)

		// Stepping Higher from First reconstructs All(); stepping Lower from
		// Last reconstructs Backward().
		var steppedFwd []T
		for cur, ok := s.First(), true; ok; cur, ok = s.Higher(cur) {
			steppedFwd = append(steppedFwd, cur)
		}
		SliceEqual(t, "Higher stepping == All()", steppedFwd, sorted)

		var steppedBwd []T
		for cur, ok := s.Last(), true; ok; cur, ok = s.Lower(cur) {
			steppedBwd = append(steppedBwd, cur)
		}
		rev := slices.Clone(sorted)
		slices.Reverse(rev)
		SliceEqual(t, "Lower stepping == Backward()", steppedBwd, rev)
	})

	Check(t, "NavigableSet/Range_partition_degenerate_Between_and_iterator_contracts", func(t *rapid.T) {
		s := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 0, 25).Draw(t, "xs")
		s.AddAll(slices.Values(xs))
		sorted := uniqueSorted(xs, spec.Compare)

		// Degenerate half-open [x, x) on a present element must still be empty.
		if len(sorted) > 0 {
			member := sorted[len(sorted)/2]
			SliceEqual(t, "Between(member, member) empty", CollectSeq(s.Between(member, member)), nil)
		}

		a := queryGen.Draw(t, "a")
		b := queryGen.Draw(t, "b")
		fromA := CollectSeq(s.From(a))
		toA := CollectSeq(s.To(a))
		betweenAB := CollectSeq(s.Between(a, b))

		SliceEqual(t, "From(a)", fromA, filterSeq(sorted, func(x T) bool { return spec.Compare(x, a) >= 0 }))
		SliceEqual(t, "To(a)", toA, filterSeq(sorted, func(x T) bool { return spec.Compare(x, a) < 0 }))
		SliceEqual(t, "Between(a,b)", betweenAB, filterSeq(sorted, func(x T) bool {
			return spec.Compare(x, a) >= 0 && spec.Compare(x, b) < 0
		}))

		SliceEqual(t, "To(a) ++ From(a) == All()", append(slices.Clone(toA), fromA...), sorted)
		if spec.Compare(a, b) <= 0 {
			fromB := CollectSeq(s.From(b))
			combined := append(append(slices.Clone(toA), betweenAB...), fromB...)
			SliceEqual(t, "To(a) ++ Between(a,b) ++ From(b) == All()", combined, sorted)
		} else {
			Equal(t, "Between(a,b) empty when a > b", len(betweenAB), 0)
		}

		// Repeatability, re-entrancy, and strict early break on Backward and
		// all range iterators.
		rev := slices.Clone(sorted)
		slices.Reverse(rev)
		AssertSeqContract(t, "Backward", s.Backward(), true)
		AssertSeqContract(t, "From", s.From(a), true)
		AssertSeqContract(t, "To", s.To(a), true)
		AssertSeqContract(t, "Between", s.Between(a, b), true)

		limit := rapid.IntRange(0, len(sorted)+1).Draw(t, "limit")
		AssertSeqEarlyBreak(t, "Backward early break", s.Backward(), rev, limit)
		AssertSeqEarlyBreak(t, "From early break", s.From(a), fromA, limit)
		AssertSeqEarlyBreak(t, "To early break", s.To(a), toA, limit)
		AssertSeqEarlyBreak(t, "Between early break", s.Between(a, b), betweenAB, limit)
	})

	Check(t, "NavigableSet/Stateful_sorted_model", func(t *rapid.T) {
		s := spec.New()
		model := make(map[T]struct{})

		sortedModel := func() []T {
			out := make([]T, 0, len(model))
			for k := range model {
				out = append(out, k)
			}
			slices.SortFunc(out, spec.Compare)
			return out
		}

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				sorted := sortedModel()
				Equal(t, "Size", s.Size(), len(sorted))
				Equal(t, "Empty", s.Empty(), len(sorted) == 0)
				SliceEqual(t, "All", CollectSeq(s.All()), sorted)
				rev := slices.Clone(sorted)
				slices.Reverse(rev)
				SliceEqual(t, "Backward", CollectSeq(s.Backward()), rev)
				if len(sorted) > 0 {
					Equal(t, "First", s.First(), sorted[0])
					Equal(t, "Last", s.Last(), sorted[len(sorted)-1])
				}
				if str, ok := s.(fmt.Stringer); ok {
					Equal(t, "String", str.String(), fmt.Sprint(sorted))
				}
				if spec.CheckInternal != nil {
					spec.CheckInternal(t, s)
				}
			},
			"Add": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				s.Add(v)
				model[v] = struct{}{}
			},
			"AddAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 6).Draw(t, "xs")
				s.AddAll(slices.Values(xs))
				for _, x := range xs {
					model[x] = struct{}{}
				}
			},
			"RemoveElement": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				s.RemoveElement(v)
				delete(model, v)
			},
			"PollFirst": func(t *rapid.T) {
				sorted := sortedModel()
				if len(sorted) == 0 {
					Panics(t, "PollFirst on empty", func() { s.PollFirst() })
					return
				}
				want := sorted[0]
				delete(model, want)
				Equal(t, "PollFirst", s.PollFirst(), want)
			},
			"PollLast": func(t *rapid.T) {
				sorted := sortedModel()
				if len(sorted) == 0 {
					Panics(t, "PollLast on empty", func() { s.PollLast() })
					return
				}
				want := sorted[len(sorted)-1]
				delete(model, want)
				Equal(t, "PollLast", s.PollLast(), want)
			},
			"RemoveAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 6).Draw(t, "xs")
				s.RemoveAll(newMapSet(xs))
				for _, x := range xs {
					delete(model, x)
				}
			},
			"RetainAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 8).Draw(t, "xs")
				keep := toSetMap(xs)
				s.RetainAll(newMapSet(xs))
				for k := range model {
					if _, ok := keep[k]; !ok {
						delete(model, k)
					}
				}
			},
			"Proximity": func(t *rapid.T) {
				q := queryGen.Draw(t, "q")
				assertNavigableSetProximity(t, s, sortedModel(), q, spec.Compare)
			},
			"Range": func(t *rapid.T) {
				a := queryGen.Draw(t, "a")
				b := queryGen.Draw(t, "b")
				sorted := sortedModel()
				SliceEqual(t, "Between", CollectSeq(s.Between(a, b)), filterSeq(sorted, func(x T) bool {
					return spec.Compare(x, a) >= 0 && spec.Compare(x, b) < 0
				}))
				s.AddAll(s.Backward())
				SliceEqual(t, "AddAll(Backward)", CollectSeq(s.All()), sorted)
			},
			"Clear": func(_ *rapid.T) {
				s.Clear()
				clear(model)
			},
		})
	})
}

func assertNavigableSetProximity[T comparable](
	t *rapid.T,
	s collections.NavigableSet[T],
	sorted []T,
	q T,
	cmpFn func(T, T) int,
) {
	t.Helper()
	var (
		wantLower, wantFloor, wantCeil, wantHigher     T
		hasLower, hasFloor, hasCeil, hasHigher, member bool
	)
	for _, x := range sorted {
		c := cmpFn(x, q)
		if c < 0 {
			wantLower, hasLower = x, true
			wantFloor, hasFloor = x, true
		} else if c == 0 {
			member = true
			wantFloor, hasFloor = x, true
			if !hasCeil {
				wantCeil, hasCeil = x, true
			}
		} else {
			if !hasCeil {
				wantCeil, hasCeil = x, true
			}
			if !hasHigher {
				wantHigher, hasHigher = x, true
			}
		}
	}

	gotLower, okLower := s.Lower(q)
	Equal(t, "Lower ok", okLower, hasLower)
	if hasLower {
		Equal(t, "Lower val", gotLower, wantLower)
	}

	gotFloor, okFloor := s.Floor(q)
	Equal(t, "Floor ok", okFloor, hasFloor)
	if hasFloor {
		Equal(t, "Floor val", gotFloor, wantFloor)
	}

	gotCeil, okCeil := s.Ceiling(q)
	Equal(t, "Ceiling ok", okCeil, hasCeil)
	if hasCeil {
		Equal(t, "Ceiling val", gotCeil, wantCeil)
	}

	gotHigher, okHigher := s.Higher(q)
	Equal(t, "Higher ok", okHigher, hasHigher)
	if hasHigher {
		Equal(t, "Higher val", gotHigher, wantHigher)
	}

	if member {
		True(t, "member has Floor==Ceiling", okFloor && okCeil && gotFloor == gotCeil)
	} else {
		Equal(t, "absent Lower==Floor ok", okLower, okFloor)
		Equal(t, "absent Ceiling==Higher ok", okCeil, okHigher)
	}
}

func assertSetMatchesMap[T comparable](t *rapid.T, s collections.Set[T], model map[T]struct{}) {
	t.Helper()
	Equal(t, "Size", s.Size(), len(model))
	Equal(t, "Empty", s.Empty(), len(model) == 0)
	got := CollectSeq(s.All())
	Equal(t, "len(All)", len(got), len(model))
	seen := make(map[T]struct{}, len(got))
	for _, v := range got {
		_, inModel := model[v]
		True(t, "yielded element in model", inModel)
		_, dup := seen[v]
		False(t, "yielded element unique", dup)
		seen[v] = struct{}{}
	}
	for k := range model {
		True(t, "Contains(member)", s.Contains(k))
	}
	if str, ok := s.(fmt.Stringer); ok {
		AssertUnorderedCollectionString(t, "Set", str.String(), got)
	}
}

func toSetMap[T comparable](xs []T) map[T]struct{} {
	m := make(map[T]struct{}, len(xs))
	for _, x := range xs {
		m[x] = struct{}{}
	}
	return m
}

func uniqueSorted[T comparable](xs []T, cmpFn func(T, T) int) []T {
	m := toSetMap(xs)
	out := make([]T, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.SortFunc(out, cmpFn)
	return out
}

func filterSeq[T any](xs []T, keep func(T) bool) []T {
	var out []T
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}
