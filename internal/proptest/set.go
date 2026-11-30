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
// collections.Set[T] so bulk set operations (ContainsAll, RemoveAll, RetainAll)
// exercise both Set fast paths and generic Collection fallback paths.
type sliceCollection[T any] struct {
	items []T
}

func (c sliceCollection[T]) All() iter.Seq[T] { return slices.Values(c.items) }
func (c sliceCollection[T]) Size() int        { return len(c.items) }
func (c sliceCollection[T]) Empty() bool      { return len(c.items) == 0 }

// SetSpec configures the MutableSet property suite.
type SetSpec[T comparable] struct {
	// New creates an empty set under test.
	New func() collections.MutableSet[T]
	// Elem generates elements for the set.
	Elem *rapid.Generator[T]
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

// MutableSet verifies the collections.MutableSet contract against a Go map
// model.
func MutableSet[T comparable](t *testing.T, spec SetSpec[T]) {
	t.Helper()

	Check(t, "Set/Empty_invariants_and_Remove_panic", func(t *rapid.T) {
		s := spec.New()
		x := spec.Elem.Draw(t, "x")
		Equal(t, "Size", s.Size(), 0)
		True(t, "Empty", s.Empty())
		False(t, "Contains", s.Contains(x))
		SliceEqual(t, "All", CollectSeq(s.All()), nil)
		if str, ok := s.(fmt.Stringer); ok {
			Equal(t, "String", str.String(), "[]")
		}
		Panics(t, "Remove", func() { s.Remove() })
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, s)
		}
	})

	Check(t, "Set/Add_idempotent_and_RemoveElement_absent_noop", func(t *rapid.T) {
		s := spec.New()
		x := spec.Elem.Draw(t, "x")
		y := spec.Elem.Draw(t, "y")
		s.Add(x)
		s.Add(x)
		Equal(t, "Size after duplicate Add", s.Size(), 1)
		True(t, "Contains(x)", s.Contains(x))
		if y != x {
			s.RemoveElement(y)
			Equal(t, "Size after absent RemoveElement", s.Size(), 1)
			True(t, "Contains(x) after absent RemoveElement", s.Contains(x))
		}
		s.RemoveElement(x)
		Equal(t, "Size after RemoveElement(x)", s.Size(), 0)
		False(t, "Contains(x) after RemoveElement(x)", s.Contains(x))
		s.RemoveElement(x)
		Equal(t, "Size after repeated RemoveElement(x)", s.Size(), 0)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, s)
		}
	})

	Check(t, "Set/Bulk_union_difference_intersection_and_subset", func(t *rapid.T) {
		xs := rapid.SliceOfN(spec.Elem, 0, 20).Draw(t, "xs")
		ys := rapid.SliceOfN(spec.Elem, 0, 20).Draw(t, "ys")
		useNonSet := rapid.Bool().Draw(t, "useNonSet")

		a := spec.New()
		a.AddAll(slices.Values(xs))
		var other collections.Collection[T]
		if useNonSet {
			other = sliceCollection[T]{items: ys}
		} else {
			b := spec.New()
			b.AddAll(slices.Values(ys))
			other = b
		}

		modelA := toSetMap(xs)
		modelB := toSetMap(ys)

		// Subset check (ContainsAll)
		wantSubset := true
		for k := range modelB {
			if _, ok := modelA[k]; !ok {
				wantSubset = false
				break
			}
		}
		Equal(t, "ContainsAll", a.ContainsAll(other), wantSubset)
		True(t, "ContainsAll(self)", a.ContainsAll(a))
		True(t, "ContainsAll(empty)", a.ContainsAll(spec.New()))

		// Difference (RemoveAll)
		diffSet := spec.New()
		diffSet.AddAll(slices.Values(xs))
		diffSet.RemoveAll(other)
		wantDiff := maps.Clone(modelA)
		for k := range modelB {
			delete(wantDiff, k)
		}
		assertSetMatchesMap(t, diffSet, wantDiff)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, diffSet)
		}

		// Self RemoveAll empties set
		selfDiff := spec.New()
		selfDiff.AddAll(slices.Values(xs))
		selfDiff.RemoveAll(selfDiff)
		Equal(t, "RemoveAll(self) Size", selfDiff.Size(), 0)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, selfDiff)
		}

		// Intersection (RetainAll)
		interSet := spec.New()
		interSet.AddAll(slices.Values(xs))
		interSet.RetainAll(other)
		wantInter := make(map[T]struct{})
		for k := range modelA {
			if _, ok := modelB[k]; ok {
				wantInter[k] = struct{}{}
			}
		}
		assertSetMatchesMap(t, interSet, wantInter)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, interSet)
		}

		// Self RetainAll preserves set
		selfRetain := spec.New()
		selfRetain.AddAll(slices.Values(xs))
		selfRetain.RetainAll(selfRetain)
		assertSetMatchesMap(t, selfRetain, modelA)
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, selfRetain)
		}
	})

	Check(t, "Set/Drain_via_Remove_and_All_early_break", func(t *rapid.T) {
		s := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 0, 25).Draw(t, "xs")
		s.AddAll(slices.Values(xs))
		model := toSetMap(xs)

		// Early break yields at most limit distinct members.
		limit := rapid.IntRange(0, len(model)+1).Draw(t, "limit")
		prefix := CollectSeqPrefix(s.All(), limit)
		wantLen := min(limit, len(model))
		Equal(t, "All prefix length", len(prefix), wantLen)
		seen := make(map[T]struct{}, len(prefix))
		for _, v := range prefix {
			_, inModel := model[v]
			True(t, "prefix item in model", inModel)
			_, dup := seen[v]
			False(t, "prefix item unique", dup)
			seen[v] = struct{}{}
		}

		// Drain via Remove visits every element exactly once.
		drained := make(map[T]struct{}, len(model))
		for !s.Empty() {
			v := s.Remove()
			_, dup := drained[v]
			False(t, "drained item unique", dup)
			drained[v] = struct{}{}
		}
		True(t, "drained equals model", maps.Equal(drained, model))
		Panics(t, "Remove after drain", func() { s.Remove() })
		if spec.CheckInternal != nil {
			spec.CheckInternal(t, s)
		}
	})

	Check(t, "Set/Stateful_model_equivalence", func(t *rapid.T) {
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
				s.RemoveAll(sliceCollection[T]{items: xs})
				for _, x := range xs {
					delete(model, x)
				}
			},
			"RetainAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 8).Draw(t, "xs")
				other := spec.New()
				other.AddAll(slices.Values(xs))
				s.RetainAll(other)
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
		New:  func() collections.MutableSet[T] { return spec.New() },
		Elem: spec.Elem,
		CheckInternal: func(t *rapid.T, s collections.MutableSet[T]) {
			if spec.CheckInternal != nil {
				spec.CheckInternal(t, s.(collections.MutableSequencedSet[T]))
			}
		},
	})

	Check(t, "SequencedSet/Empty_First_Last_Poll_panic", func(t *rapid.T) {
		s := spec.New()
		Panics(t, "First", func() { s.First() })
		Panics(t, "Last", func() { s.Last() })
		Panics(t, "PollFirst", func() { s.PollFirst() })
		Panics(t, "PollLast", func() { s.PollLast() })
		SliceEqual(t, "Backward", CollectSeq(s.Backward()), nil)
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
			"RemoveElement": func(t *rapid.T) {
				v := spec.Elem.Draw(t, "v")
				s.RemoveElement(v)
				removeFromOrder(v)
			},
			"RetainAll": func(t *rapid.T) {
				xs := rapid.SliceOfN(spec.Elem, 0, 8).Draw(t, "xs")
				keep := toSetMap(xs)
				s.RetainAll(sliceCollection[T]{items: xs})
				order = slices.DeleteFunc(order, func(v T) bool {
					_, ok := keep[v]
					return !ok
				})
			},
			"Clear": func(_ *rapid.T) {
				s.Clear()
				order = nil
			},
			"EarlyBreak": func(t *rapid.T) {
				limit := rapid.IntRange(0, len(order)+1).Draw(t, "limit")
				AssertSeqEarlyBreak(t, "All prefix", s.All(), order, limit)
				rev := slices.Clone(order)
				slices.Reverse(rev)
				AssertSeqEarlyBreak(t, "Backward prefix", s.Backward(), rev, limit)
			},
		})
	})
}

// MutableNavigableSet verifies the collections.MutableNavigableSet contract
// (sorted order, proximity queries, range iterators, and stateful equivalence)
// in addition to MutableSet.
func MutableNavigableSet[T comparable](t *testing.T, spec NavigableSetSpec[T]) {
	t.Helper()

	queryGen := spec.Query
	if queryGen == nil {
		queryGen = spec.Elem
	}

	MutableSet(t, SetSpec[T]{
		New:  func() collections.MutableSet[T] { return spec.New() },
		Elem: spec.Elem,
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

	Check(t, "NavigableSet/Proximity_Lower_Floor_Ceiling_Higher", func(t *rapid.T) {
		s := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 0, 30).Draw(t, "xs")
		s.AddAll(slices.Values(xs))
		sorted := uniqueSorted(xs, spec.Compare)

		q := queryGen.Draw(t, "q")
		assertNavigableSetProximity(t, s, sorted, q, spec.Compare)
	})

	Check(t, "NavigableSet/Range_iterators_and_partition_laws", func(t *rapid.T) {
		s := spec.New()
		xs := rapid.SliceOfN(spec.Elem, 0, 30).Draw(t, "xs")
		s.AddAll(slices.Values(xs))
		sorted := uniqueSorted(xs, spec.Compare)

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

		// Partition identities: To(a) ++ From(a) == All()
		SliceEqual(t, "To(a) ++ From(a) == All()", append(slices.Clone(toA), fromA...), sorted)
		if spec.Compare(a, b) <= 0 {
			fromB := CollectSeq(s.From(b))
			combined := append(append(slices.Clone(toA), betweenAB...), fromB...)
			SliceEqual(t, "To(a) ++ Between(a,b) ++ From(b) == All()", combined, sorted)
		} else {
			Equal(t, "Between(a,b) empty when a > b", len(betweenAB), 0)
		}

		// Early termination on all range iterators
		limit := rapid.IntRange(0, len(sorted)+1).Draw(t, "limit")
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
