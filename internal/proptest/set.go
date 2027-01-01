package proptest

import (
	"fmt"
	"iter"
	"maps"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// mapSet implements SetContract[T, *mapSet[T]] as a foreign concrete Set type.
type mapSet[T comparable] struct {
	m map[T]struct{}
}

func (s *mapSet[T]) Len() int         { return len(s.m) }
func (s *mapSet[T]) Clear()           { clear(s.m) }
func (s *mapSet[T]) All() iter.Seq[T] { return maps.Keys(s.m) }
func (s *mapSet[T]) Add(v T)          { s.m[v] = struct{}{} }
func (s *mapSet[T]) Delete(v T)       { delete(s.m, v) }
func (s *mapSet[T]) Has(v T) bool     { _, ok := s.m[v]; return ok }
func (s *mapSet[T]) AddAll(seq iter.Seq[T]) {
	for v := range seq {
		s.m[v] = struct{}{}
	}
}
func (s *mapSet[T]) HasAll(seq iter.Seq[T]) bool {
	for v := range seq {
		if !s.Has(v) {
			return false
		}
	}
	return true
}
func (s *mapSet[T]) DeleteAll(seq iter.Seq[T]) {
	for v := range seq {
		delete(s.m, v)
	}
}
func (s *mapSet[T]) DeleteFunc(del func(T) bool) {
	if del == nil {
		panic("mapSet: predicate cannot be nil")
	}
	for v := range s.m {
		if del(v) {
			delete(s.m, v)
		}
	}
}
func (s *mapSet[T]) RetainFunc(keep func(T) bool) {
	if keep == nil {
		panic("mapSet: predicate cannot be nil")
	}
	for v := range s.m {
		if !keep(v) {
			delete(s.m, v)
		}
	}
}
func (s *mapSet[T]) Union(other *mapSet[T]) {
	if other == nil || other == s {
		return
	}
	for v := range other.m {
		s.m[v] = struct{}{}
	}
}
func (s *mapSet[T]) Intersect(other *mapSet[T]) {
	if other == s {
		return
	}
	if other == nil {
		clear(s.m)
		return
	}
	for v := range s.m {
		if !other.Has(v) {
			delete(s.m, v)
		}
	}
}
func (s *mapSet[T]) Difference(other *mapSet[T]) {
	if other == nil {
		return
	}
	if other == s {
		clear(s.m)
		return
	}
	for v := range other.m {
		delete(s.m, v)
	}
}
func (s *mapSet[T]) Equal(other *mapSet[T]) bool {
	if s == other {
		return true
	}
	if other == nil {
		return len(s.m) == 0
	}
	return maps.Equal(s.m, other.m)
}

// SetSpec configures the Set property suite.
type SetSpec[S SetContract[T, S], T comparable] struct {
	// New creates an empty set under test.
	New func() S
	// Elem generates elements for the set.
	Elem *rapid.Generator[T]
	// OrderedIter reports whether All() iterates in deterministic order.
	OrderedIter bool
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, set S)
}

// SequencedSetSpec configures the SequencedSet property suite.
type SequencedSetSpec[S SequencedSetContract[T, S], T comparable] struct {
	// New creates an empty unbounded insertion-order sequenced set under test.
	New func() S
	// Elem generates elements for the set.
	Elem *rapid.Generator[T]
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, set S)
}

// SortedSetSpec configures the SortedSet property suite.
type SortedSetSpec[S SortedSetContract[T, S], T comparable] struct {
	// New creates an empty sorted set under test.
	New func() S
	// Elem generates elements for the set.
	Elem *rapid.Generator[T]
	// Query optionally generates proximity and range query targets; defaults to
	// Elem when nil.
	Query *rapid.Generator[T]
	// Compare defines the set's strict total ordering.
	Compare func(a, b T) int
	// CheckInternal optionally verifies white-box invariants after mutations.
	CheckInternal func(t *rapid.T, set S)
}

func buildSet[S SetContract[T, S], T comparable](spec SetSpec[S, T], xs []T) S {
	s := spec.New()
	s.AddAll(slices.Values(xs))
	return s
}

func mapHasAll[T comparable](sup, sub map[T]struct{}) bool {
	for k := range sub {
		if _, ok := sup[k]; !ok {
			return false
		}
	}
	return true
}

// Set verifies the SetContract, Boolean-algebra laws, partial-order laws,
// predicate filtering, nil-safety, Stringer formatting, and stateful
// equivalence.
func Set[S SetContract[T, S], T comparable](t *testing.T, spec SetSpec[S, T]) {
	t.Helper()

	var zeroS S

	Check(t, "Set/Empty_invariants_and_Clear_idempotence", func(t *rapid.T) {
		s := spec.New()
		Equal(t, "Len", s.Len(), 0)
		SliceEqual(t, "All", CollectSeq(s.All()), nil)
		AssertSeqContract(t, "empty All", s.All(), spec.OrderedIter)
		if str, ok := any(s).(fmt.Stringer); ok {
			Equal(t, "String", str.String(), "[]")
		}
		s.AddAll(slices.Values([]T(nil)))
		Equal(t, "Len after empty AddAll", s.Len(), 0)
		v := spec.Elem.Draw(t, "v")
		s.Add(v)
		Equal(t, "Len after Add", s.Len(), 1)
		s.Clear()
		s.Clear()
		Equal(t, "Len after double Clear", s.Len(), 0)
		Panics(t, "DeleteFunc(nil)", func() { s.DeleteFunc(nil) })
		Panics(t, "RetainFunc(nil)", func() { s.RetainFunc(nil) })
		s.Add(v)
		Equal(t, "Len after reuse Add", s.Len(), 1)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, s)
		}
	})

	Check(t, "Set/Add_idempotence_self_AddAll_DeleteAll_and_Delete_cancellation", func(t *rapid.T) {
		xs := rapid.SliceOfN(spec.Elem, 0, 15).Draw(t, "xs")
		s := buildSet(spec, xs)
		before := toSetMap(xs)
		AssertSeqContract(t, "All", s.All(), spec.OrderedIter)

		s.AddAll(s.All())
		assertSetMatchesMap(t, s, before)

		x := spec.Elem.Draw(t, "x")
		_, existed := before[x]
		s.Add(x)
		s.Add(x)
		True(t, "Has(x) after Add", s.Has(x))
		if existed {
			Equal(t, "Len unchanged when x existed", s.Len(), len(before))
		} else {
			Equal(t, "Len +1 when x absent", s.Len(), len(before)+1)
			s.Delete(x)
			assertSetMatchesMap(t, s, before)
		}

		s.Delete(x)
		s.Delete(x)
		False(t, "Has(x) after Delete", s.Has(x))

		selfDel := buildSet(spec, xs)
		selfDel.DeleteAll(selfDel.All())
		Equal(t, "self DeleteAll empties set", selfDel.Len(), 0)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, s)
			spec.CheckInternal(t, selfDel)
		}
	})

	Check(t, "Set/Algebra_identity_annihilation_nil_safety_and_self_aliasing", func(t *rapid.T) {
		xs := rapid.SliceOfN(spec.Elem, 0, 18).Draw(t, "xs")
		empty := spec.New()

		a1 := buildSet(spec, xs)
		a1.Union(empty)
		True(t, "A ∪ ∅ == A", a1.Equal(buildSet(spec, xs)))
		a1.Union(zeroS)
		True(t, "A ∪ nil == A", a1.Equal(buildSet(spec, xs)))
		eUnion := spec.New()
		eUnion.Union(a1)
		True(t, "∅ ∪ A == A", eUnion.Equal(a1))
		True(t, "empty Equal nil", empty.Equal(zeroS))
		Equal(t, "A Equal nil iff empty", a1.Equal(zeroS), len(xs) == 0)

		aDiffEmpty := buildSet(spec, xs)
		aDiffEmpty.Difference(empty)
		True(t, "A \\ ∅ == A", aDiffEmpty.Equal(a1))
		aDiffEmpty.Difference(zeroS)
		True(t, "A \\ nil == A", aDiffEmpty.Equal(a1))
		emptyDiffA := spec.New()
		emptyDiffA.Difference(a1)
		Equal(t, "∅ \\ A == ∅", emptyDiffA.Len(), 0)

		aInterEmpty := buildSet(spec, xs)
		aInterEmpty.Intersect(empty)
		Equal(t, "A ∩ ∅ == ∅", aInterEmpty.Len(), 0)
		aInterNil := buildSet(spec, xs)
		aInterNil.Intersect(zeroS)
		Equal(t, "A ∩ nil == ∅", aInterNil.Len(), 0)
		emptyInterA := spec.New()
		emptyInterA.Intersect(a1)
		Equal(t, "∅ ∩ A == ∅", emptyInterA.Len(), 0)

		selfKeep := buildSet(spec, xs)
		selfKeep.Intersect(selfKeep)
		True(t, "A.Intersect(A) == A", selfKeep.Equal(a1))
		selfKeep.Union(selfKeep)
		True(t, "A.Union(A) == A", selfKeep.Equal(a1))
		True(t, "A.HasAll(A.All())", selfKeep.HasAll(selfKeep.All()))
		True(t, "A.Equal(A)", selfKeep.Equal(selfKeep))
		selfDiff := buildSet(spec, xs)
		selfDiff.Difference(selfDiff)
		Equal(t, "A.Difference(A) == ∅", selfDiff.Len(), 0)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, selfKeep)
			spec.CheckInternal(t, selfDiff)
		}
	})

	Check(t, "Set/Algebra_commutativity_associativity_distributivity_absorption", func(t *rapid.T) {
		xs := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "xs")
		ys := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "ys")
		zs := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "zs")

		b := buildSet(spec, ys)
		bSnap := toSetMap(ys)
		c := buildSet(spec, zs)

		uAB := buildSet(spec, xs)
		uAB.Union(b)
		assertSetMatchesMap(t, b, bSnap)
		uBA := buildSet(spec, ys)
		uBA.Union(buildSet(spec, xs))
		True(t, "A ∪ B == B ∪ A", uAB.Equal(uBA))

		uABC1 := buildSet(spec, xs)
		uABC1.Union(b)
		uABC1.Union(c)
		bUnionC := buildSet(spec, ys)
		bUnionC.Union(c)
		uABC2 := buildSet(spec, xs)
		uABC2.Union(bUnionC)
		True(t, "(A ∪ B) ∪ C == A ∪ (B ∪ C)", uABC1.Equal(uABC2))

		iAB := buildSet(spec, xs)
		iAB.Intersect(b)
		assertSetMatchesMap(t, b, bSnap)
		iBA := buildSet(spec, ys)
		iBA.Intersect(buildSet(spec, xs))
		True(t, "A ∩ B == B ∩ A", iAB.Equal(iBA))

		dAB := buildSet(spec, xs)
		dAB.Difference(b)
		assertSetMatchesMap(t, b, bSnap)

		iABC1 := buildSet(spec, xs)
		iABC1.Intersect(b)
		iABC1.Intersect(c)
		bc := buildSet(spec, ys)
		bc.Intersect(c)
		iABC2 := buildSet(spec, xs)
		iABC2.Intersect(bc)
		True(t, "(A ∩ B) ∩ C == A ∩ (B ∩ C)", iABC1.Equal(iABC2))

		lhsDist := buildSet(spec, xs)
		lhsDist.Intersect(bUnionC)
		iAC := buildSet(spec, xs)
		iAC.Intersect(c)
		rhsDist := spec.New()
		rhsDist.Union(iAB)
		rhsDist.Union(iAC)
		True(t, "A ∩ (B ∪ C) == (A ∩ B) ∪ (A ∩ C)", lhsDist.Equal(rhsDist))

		lhsUDist := buildSet(spec, xs)
		lhsUDist.Union(bc)
		uAC := buildSet(spec, xs)
		uAC.Union(c)
		rhsUDist := buildSet(spec, xs)
		rhsUDist.Union(b)
		rhsUDist.Intersect(uAC)
		True(t, "A ∪ (B ∩ C) == (A ∪ B) ∩ (A ∪ C)", lhsUDist.Equal(rhsUDist))

		abs1 := buildSet(spec, xs)
		abs1.Union(iAB)
		True(t, "A ∪ (A ∩ B) == A", abs1.Equal(buildSet(spec, xs)))
		abs2 := buildSet(spec, xs)
		abs2.Intersect(uAB)
		True(t, "A ∩ (A ∪ B) == A", abs2.Equal(buildSet(spec, xs)))
	})

	Check(t, "Set/Algebra_De_Morgan_symmetric_difference_and_inclusion_exclusion", func(t *rapid.T) {
		xs := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "xs")
		ys := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "ys")
		zs := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "zs")

		a := buildSet(spec, xs)
		b := buildSet(spec, ys)
		uAll := append(append(slices.Clone(xs), ys...), zs...)

		aUnionB := buildSet(spec, xs)
		aUnionB.Union(b)
		dm1LHS := buildSet(spec, uAll)
		dm1LHS.Difference(aUnionB)
		uMinusA := buildSet(spec, uAll)
		uMinusA.Difference(a)
		uMinusB := buildSet(spec, uAll)
		uMinusB.Difference(b)
		uMinusA.Intersect(uMinusB)
		True(t, "De Morgan U \\ (A ∪ B) == (U \\ A) ∩ (U \\ B)", dm1LHS.Equal(uMinusA))

		aInterB := buildSet(spec, xs)
		aInterB.Intersect(b)
		dm2LHS := buildSet(spec, uAll)
		dm2LHS.Difference(aInterB)
		dm2RHS := buildSet(spec, uAll)
		dm2RHS.Difference(a)
		dm2RHS.Union(uMinusB)
		True(t, "De Morgan U \\ (A ∩ B) == (U \\ A) ∪ (U \\ B)", dm2LHS.Equal(dm2RHS))

		aMinusB := buildSet(spec, xs)
		aMinusB.Difference(b)
		bMinusA := buildSet(spec, ys)
		bMinusA.Difference(a)
		symLHS := spec.New()
		symLHS.Union(aMinusB)
		symLHS.Union(bMinusA)
		symRHS := spec.New()
		symRHS.Union(aUnionB)
		symRHS.Difference(aInterB)
		True(t, "symmetric difference identity", symLHS.Equal(symRHS))

		Equal(t, "inclusion-exclusion", aUnionB.Len()+aInterB.Len(), a.Len()+b.Len())
	})

	Check(t, "Set/HasAll_partial_order_laws", func(t *rapid.T) {
		xs := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "xs")
		ys := rapid.SliceOfN(spec.Elem, 0, 14).Draw(t, "ys")
		a := buildSet(spec, xs)
		b := buildSet(spec, ys)
		mapA := toSetMap(xs)
		mapB := toSetMap(ys)

		aUnionB := buildSet(spec, xs)
		aUnionB.Union(b)
		aInterB := buildSet(spec, xs)
		aInterB.Intersect(b)

		True(t, "(A ∪ B) HasAll A", aUnionB.HasAll(a.All()))
		True(t, "A HasAll (A ∩ B)", a.HasAll(aInterB.All()))
		True(t, "(A ∪ B) HasAll (A ∩ B)", aUnionB.HasAll(aInterB.All()))
		Equal(t, "A HasAll B matches map", a.HasAll(slices.Values(ys)), mapHasAll(mapA, mapB))
		Equal(t, "B HasAll A matches map", b.HasAll(a.All()), mapHasAll(mapB, mapA))
		Equal(t, "Equal matches map", a.Equal(b), maps.Equal(mapA, mapB))
	})

	wSet := NewWitness(t, "add_existing", "delete_existing", "hasall_true", "hasall_false")
	Check(t, "Set/Stateful_model_and_String_format", func(t *rapid.T) {
		s := spec.New()
		model := make(map[T]struct{})

		drawExisting := func(t *rapid.T) T {
			elems := slices.Collect(maps.Keys(model))
			return rapid.SampledFrom(elems).Draw(t, "existingElem")
		}

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertSetMatchesMap(t, s, model)
				if spec.CheckInternal != nil {
					spec.CheckInternal(t, s)
				}
			},
			"Add": func(t *rapid.T) {
				var v T
				if len(model) > 0 && rapid.IntRange(0, 9).Draw(t, "reuse") < 4 {
					v = drawExisting(t)
				} else {
					v = spec.Elem.Draw(t, "v")
				}
				if _, existed := model[v]; existed {
					wSet.Hit("add_existing")
				}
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
			"Delete": func(t *rapid.T) {
				var v T
				if len(model) > 0 && rapid.IntRange(0, 9).Draw(t, "reuse") < 4 {
					v = drawExisting(t)
				} else {
					v = spec.Elem.Draw(t, "v")
				}
				if _, existed := model[v]; existed {
					wSet.Hit("delete_existing")
				}
				s.Delete(v)
				delete(model, v)
			},
			"DeleteAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 6).Draw(t, "xs")
				s.DeleteAll(slices.Values(xs))
				for _, x := range xs {
					delete(model, x)
				}
			},
			"DeleteFunc": func(t *rapid.T) {
				drop := toSetMap(rapid.SliceOfN(spec.Elem, 0, 6).Draw(t, "drop"))
				s.DeleteFunc(func(v T) bool {
					_, ok := drop[v]
					return ok
				})
				for k := range drop {
					delete(model, k)
				}
			},
			"RetainFunc": func(t *rapid.T) {
				keep := toSetMap(rapid.SliceOfN(spec.Elem, 0, 8).Draw(t, "keep"))
				s.RetainFunc(func(v T) bool {
					_, ok := keep[v]
					return ok
				})
				for k := range model {
					if _, ok := keep[k]; !ok {
						delete(model, k)
					}
				}
			},
			"Union": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 6).Draw(t, "xs")
				s.Union(buildSet(spec, xs))
				for _, x := range xs {
					model[x] = struct{}{}
				}
			},
			"Intersect": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 8).Draw(t, "xs")
				s.Intersect(buildSet(spec, xs))
				keep := toSetMap(xs)
				for k := range model {
					if _, ok := keep[k]; !ok {
						delete(model, k)
					}
				}
			},
			"Difference": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 6).Draw(t, "xs")
				s.Difference(buildSet(spec, xs))
				for _, x := range xs {
					delete(model, x)
				}
			},
			"HasAll": func(t *rapid.T) {
				var xs []T
				if len(model) > 0 && rapid.Bool().Draw(t, "subset") {
					elems := slices.Collect(maps.Keys(model))
					n := rapid.IntRange(1, len(elems)).Draw(t, "subLen")
					xs = elems[:n]
				} else {
					xs = rapid.SliceOfN(spec.Elem, 0, 8).Draw(t, "xs")
				}
				want := mapHasAll(model, toSetMap(xs))
				if want {
					wSet.Hit("hasall_true")
				} else {
					wSet.Hit("hasall_false")
				}
				Equal(t, "HasAll matches map", s.HasAll(slices.Values(xs)), want)
			},
			"Clear": func(_ *rapid.T) {
				s.Clear()
				clear(model)
			},
		})
	})
	wSet.Verify()
}

// SequencedSet verifies the SequencedSetContract
// (insertion-order, unbounded) in addition to Set.
func SequencedSet[S SequencedSetContract[T, S], T comparable](t *testing.T, spec SequencedSetSpec[S, T]) {
	t.Helper()

	Set(t, SetSpec[S, T]{
		New:           spec.New,
		Elem:          spec.Elem,
		OrderedIter:   true,
		CheckInternal: spec.CheckInternal,
	})

	Check(t, "SequencedSet/Empty_and_singleton_laws", func(t *rapid.T) {
		s := spec.New()
		_, ok := s.First()
		False(t, "First empty", ok)
		_, ok = s.Last()
		False(t, "Last empty", ok)
		_, ok = s.PopFirst()
		False(t, "PopFirst empty", ok)
		_, ok = s.PopLast()
		False(t, "PopLast empty", ok)
		SliceEqual(t, "Backward", CollectSeq(s.Backward()), nil)

		v := spec.Elem.Draw(t, "v")
		s.Add(v)
		f, fok := s.First()
		l, lok := s.Last()
		True(t, "singleton First ok", fok)
		True(t, "singleton Last ok", lok)
		Equal(t, "singleton First == Last", f, l)
		SliceEqual(t, "singleton All == Backward", CollectSeq(s.All()), CollectSeq(s.Backward()))
	})

	Check(t, "SequencedSet/Positioning_and_Backward_contract", func(t *rapid.T) {
		xs := rapid.SliceOfNDistinct(spec.Elem, 2, 15, rapid.ID[T]).Draw(t, "xs")
		s := spec.New()
		s.AddAll(slices.Values(xs))

		mid := xs[len(xs)/2]
		s.Add(mid)
		SliceEqual(t, "Add(existing) keeps order", CollectSeq(s.All()), xs)

		s.AddFirst(mid)
		Equal(t, "AddFirst(existing) Len", s.Len(), len(xs))
		f, _ := s.First()
		Equal(t, "AddFirst(existing) First", f, mid)

		s.AddLast(mid)
		Equal(t, "AddLast(existing) Len", s.Len(), len(xs))
		l, _ := s.Last()
		Equal(t, "AddLast(existing) Last", l, mid)

		AssertSeqContract(t, "Backward", s.Backward(), true)
		before := CollectSeq(s.All())
		s.AddAll(s.Backward())
		SliceEqual(t, "AddAll(Backward) keeps order", CollectSeq(s.All()), before)

		// Mid-iteration Clear must terminate cleanly on All and Backward.
		for _, tc := range []struct {
			label string
			fn    func() iter.Seq[T]
		}{
			{"All", s.All},
			{"Backward", s.Backward},
		} {
			s.Clear()
			s.AddAll(slices.Values(xs))
			seen := 0
			for range tc.fn() {
				seen++
				s.Clear()
			}
			Equal(t, tc.label+" mid-iter Clear Len", s.Len(), 0)
			True(t, tc.label+" mid-iter Clear terminates", seen >= 1 && seen <= len(xs))
		}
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
				Equal(t, "Len", s.Len(), len(order))
				SliceEqual(t, "All", CollectSeq(s.All()), order)
				rev := slices.Clone(order)
				slices.Reverse(rev)
				SliceEqual(t, "Backward", CollectSeq(s.Backward()), rev)
				if len(order) > 0 {
					f, fok := s.First()
					l, lok := s.Last()
					True(t, "First ok", fok)
					True(t, "Last ok", lok)
					Equal(t, "First", f, order[0])
					Equal(t, "Last", l, order[len(order)-1])
				}
				if str, ok := any(s).(fmt.Stringer); ok {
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
			"PopFirst": func(t *rapid.T) {
				if len(order) == 0 {
					_, ok := s.PopFirst()
					False(t, "PopFirst on empty", ok)
					return
				}
				want := order[0]
				order = order[1:]
				got, ok := s.PopFirst()
				True(t, "PopFirst ok", ok)
				Equal(t, "PopFirst", got, want)
			},
			"PopLast": func(t *rapid.T) {
				if len(order) == 0 {
					_, ok := s.PopLast()
					False(t, "PopLast on empty", ok)
					return
				}
				want := order[len(order)-1]
				order = order[:len(order)-1]
				got, ok := s.PopLast()
				True(t, "PopLast ok", ok)
				Equal(t, "PopLast", got, want)
			},
			"Delete": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				s.Delete(v)
				removeFromOrder(v)
			},
			"DeleteAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 6).Draw(t, "xs")
				drop := toSetMap(xs)
				s.DeleteAll(slices.Values(xs))
				order = slices.DeleteFunc(order, func(v T) bool {
					_, ok := drop[v]
					return ok
				})
			},
			"DeleteFunc": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 8).Draw(t, "xs")
				drop := toSetMap(xs)
				s.DeleteFunc(func(v T) bool {
					_, ok := drop[v]
					return ok
				})
				order = slices.DeleteFunc(order, func(v T) bool {
					_, ok := drop[v]
					return ok
				})
			},
			"RetainFunc": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 8).Draw(t, "xs")
				keep := toSetMap(xs)
				s.RetainFunc(func(v T) bool {
					_, ok := keep[v]
					return ok
				})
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

// SortedSet verifies the SortedSetContract (sorted order,
// proximity queries, range-proximity duality, Higher and Lower stepping, range
// iterators, and stateful equivalence) in addition to Set.
func SortedSet[S SortedSetContract[T, S], T comparable](t *testing.T, spec SortedSetSpec[S, T]) {
	t.Helper()

	queryGen := spec.Query
	if queryGen == nil {
		queryGen = spec.Elem
	}

	Set(t, SetSpec[S, T]{
		New:           spec.New,
		Elem:          spec.Elem,
		OrderedIter:   true,
		CheckInternal: spec.CheckInternal,
	})

	Check(t, "SortedSet/Empty_bounds_and_queries", func(t *rapid.T) {
		s := spec.New()
		q := queryGen.Draw(t, "q")
		_, ok := s.First()
		False(t, "First empty", ok)
		_, ok = s.Last()
		False(t, "Last empty", ok)
		_, ok = s.PopFirst()
		False(t, "PopFirst empty", ok)
		_, ok = s.PopLast()
		False(t, "PopLast empty", ok)
		_, ok = s.Lower(q)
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

	wProx := NewWitness(t, "nonempty", "member_hit", "absent_miss")
	Check(t, "SortedSet/Proximity_duality_and_Higher_Lower_stepping", func(t *rapid.T) {
		s := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 0, 25).Draw(t, "xs")
		s.AddAll(slices.Values(xs))
		sorted := uniqueSorted(xs, spec.Compare)
		inSet := toSetMap(xs)

		q := queryGen.Draw(t, "q")
		if _, ok := inSet[q]; !ok {
			wProx.Hit("absent_miss")
		}
		assertSortedSetProximity(t, s, sorted, q, spec.Compare)
		if len(sorted) > 0 {
			wProx.Hit("nonempty")
			member := sorted[len(sorted)/2]
			wProx.Hit("member_hit")
			assertSortedSetProximity(t, s, sorted, member, spec.Compare)
		}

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
		first, _ := s.First()
		last, _ := s.Last()
		_, hasBeforeFirst := s.Lower(first)
		False(t, "Lower(First) absent", hasBeforeFirst)
		_, hasAfterLast := s.Higher(last)
		False(t, "Higher(Last) absent", hasAfterLast)

		var steppedFwd []T
		for cur, ok := first, true; ok; cur, ok = s.Higher(cur) {
			steppedFwd = append(steppedFwd, cur)
		}
		SliceEqual(t, "Higher stepping == All()", steppedFwd, sorted)

		var steppedBwd []T
		for cur, ok := last, true; ok; cur, ok = s.Lower(cur) {
			steppedBwd = append(steppedBwd, cur)
		}
		rev := slices.Clone(sorted)
		slices.Reverse(rev)
		SliceEqual(t, "Lower stepping == Backward()", steppedBwd, rev)
	})
	wProx.Verify()

	Check(t, "SortedSet/Range_partition_degenerate_Between_and_iterator_contracts", func(t *rapid.T) {
		s := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 0, 25).Draw(t, "xs")
		s.AddAll(slices.Values(xs))
		sorted := uniqueSorted(xs, spec.Compare)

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

		s.AddAll(s.From(a))
		SliceEqual(t, "AddAll(From)", CollectSeq(s.All()), sorted)
		s.AddAll(s.To(a))
		SliceEqual(t, "AddAll(To)", CollectSeq(s.All()), sorted)
		s.AddAll(s.Between(a, b))
		SliceEqual(t, "AddAll(Between)", CollectSeq(s.All()), sorted)
	})

	Check(t, "SortedSet/Stateful_sorted_model", func(t *rapid.T) {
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
				Equal(t, "Len", s.Len(), len(sorted))
				SliceEqual(t, "All", CollectSeq(s.All()), sorted)
				rev := slices.Clone(sorted)
				slices.Reverse(rev)
				SliceEqual(t, "Backward", CollectSeq(s.Backward()), rev)
				if len(sorted) > 0 {
					f, fok := s.First()
					l, lok := s.Last()
					True(t, "First ok", fok)
					True(t, "Last ok", lok)
					Equal(t, "First", f, sorted[0])
					Equal(t, "Last", l, sorted[len(sorted)-1])
				}
				if str, ok := any(s).(fmt.Stringer); ok {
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
			"Delete": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				s.Delete(v)
				delete(model, v)
			},
			"PopFirst": func(t *rapid.T) {
				sorted := sortedModel()
				if len(sorted) == 0 {
					_, ok := s.PopFirst()
					False(t, "PopFirst on empty", ok)
					return
				}
				want := sorted[0]
				delete(model, want)
				got, ok := s.PopFirst()
				True(t, "PopFirst ok", ok)
				Equal(t, "PopFirst", got, want)
			},
			"PopLast": func(t *rapid.T) {
				sorted := sortedModel()
				if len(sorted) == 0 {
					_, ok := s.PopLast()
					False(t, "PopLast on empty", ok)
					return
				}
				want := sorted[len(sorted)-1]
				delete(model, want)
				got, ok := s.PopLast()
				True(t, "PopLast ok", ok)
				Equal(t, "PopLast", got, want)
			},
			"DeleteAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 6).Draw(t, "xs")
				s.DeleteAll(slices.Values(xs))
				for _, x := range xs {
					delete(model, x)
				}
			},
			"DeleteFunc": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 8).Draw(t, "xs")
				drop := toSetMap(xs)
				s.DeleteFunc(func(v T) bool {
					_, ok := drop[v]
					return ok
				})
				for k := range drop {
					delete(model, k)
				}
			},
			"RetainFunc": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 8).Draw(t, "xs")
				keep := toSetMap(xs)
				s.RetainFunc(func(v T) bool {
					_, ok := keep[v]
					return ok
				})
				for k := range model {
					if _, ok := keep[k]; !ok {
						delete(model, k)
					}
				}
			},
			"Proximity": func(t *rapid.T) {
				q := queryGen.Draw(t, "q")
				assertSortedSetProximity(t, s, sortedModel(), q, spec.Compare)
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

func assertSortedSetProximity[S SortedSetContract[T, S], T comparable](
	t *rapid.T,
	s S,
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

func assertSetMatchesMap[S SetContract[T, S], T comparable](t *rapid.T, s S, model map[T]struct{}) {
	t.Helper()
	Equal(t, "Len", s.Len(), len(model))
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
		True(t, "Has(member)", s.Has(k))
	}
	if str, ok := any(s).(fmt.Stringer); ok {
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
