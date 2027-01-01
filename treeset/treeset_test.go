package treeset

import (
	"cmp"
	"iter"
	"slices"
	"strings"
	"testing"
)

func TestTreeSet_Constructors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		wantPanic bool
		check     func(*testing.T)
	}{
		{
			name:      "nil_comparator_panics",
			wantPanic: true,
			check: func(_ *testing.T) {
				NewFunc[int](nil)
			},
		},
		{
			name:      "zero_value_add_panics",
			wantPanic: true,
			check: func(_ *testing.T) {
				var s TreeSet[int]
				s.Add(1)
			},
		},
		{
			name:      "zero_value_non_empty_add_all_panics",
			wantPanic: true,
			check: func(_ *testing.T) {
				var s TreeSet[int]
				s.AddAll(slices.Values([]int{1}))
			},
		},
		{
			name: "zero_value_reads_safe",
			check: func(t *testing.T) {
				var s TreeSet[int]
				if s.Len() != 0 || s.Has(1) {
					t.Fatalf("expected empty zero-value TreeSet")
				}
				if _, ok := s.First(); ok {
					t.Fatalf("expected First ok=false")
				}
				if _, ok := s.Last(); ok {
					t.Fatalf("expected Last ok=false")
				}
				if _, ok := s.PopFirst(); ok {
					t.Fatalf("expected PopFirst ok=false")
				}
				if _, ok := s.PopLast(); ok {
					t.Fatalf("expected PopLast ok=false")
				}
				s.AddAll(slices.Values([]int(nil)))
				s.Delete(1)
				s.Clear()
				if got := s.String(); got != "[]" {
					t.Fatalf("String() = %q, want []", got)
				}
			},
		},
		{
			name: "custom_comparator",
			check: func(t *testing.T) {
				s := NewFunc[int](
					func(a, b int) int { return cmp.Compare(b, a) },
				)
				s.Add(1)
				s.Add(3)
				s.Add(2)
				if got := slices.Collect(s.All()); !slices.Equal(got, []int{3, 2, 1}) {
					t.Errorf("expected [3 2 1], got %v", got)
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				r := recover()
				if tc.wantPanic && r == nil {
					t.Errorf("expected panic but got none")
				}
				if !tc.wantPanic && r != nil {
					t.Errorf("expected no panic but got: %v", r)
				}
			}()
			tc.check(t)
		})
	}
}

func TestTreeSet_OperationsAndBulk(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T, *TreeSet[int])
	}{
		{
			name: "add_duplicate_has_delete_and_clear",
			check: func(t *testing.T, s *TreeSet[int]) {
				s.Add(1)
				s.Add(2)
				s.Add(2)
				s.Add(3)
				if s.Len() != 3 || !s.Has(2) || s.Has(4) {
					t.Errorf("unexpected set state: %s", s.String())
				}
				s.Delete(2)
				s.Delete(99)
				if s.Has(2) || s.Len() != 2 {
					t.Errorf("Delete failed: %s", s.String())
				}
				s.Clear()
				if s.Len() != 0 {
					t.Errorf("Clear failed")
				}
			},
		},
		{
			name: "has_all_including_self_alias",
			check: func(t *testing.T, s *TreeSet[int]) {
				s.AddAll(slices.Values([]int{1, 2, 3}))
				if !s.HasAll(s.All()) {
					t.Errorf("expected HasAll(self) to return true")
				}
				s.AddAll(s.All())
				s.AddAll(s.Backward())
				if got := slices.Collect(s.All()); !slices.Equal(got, []int{1, 2, 3}) {
					t.Errorf("self AddAll = %v", got)
				}
				d2 := New[int]()
				d2.AddAll(slices.Values([]int{1, 2, 3, 4, 5, 6, 7}))
				d2.AddAll(d2.All())
				if got := slices.Collect(d2.All()); !slices.Equal(got, []int{1, 2, 3, 4, 5, 6, 7}) {
					t.Errorf("Degree=2 self AddAll = %v", got)
				}
				if !s.HasAll(slices.Values([]int{1, 2})) {
					t.Errorf("expected subset HasAll to return true")
				}
				if s.HasAll(slices.Values([]int{1, 4})) {
					t.Errorf("expected non-subset HasAll to return false")
				}
			},
		},
		{
			name: "delete_all_empty_normal_and_self_alias",
			check: func(t *testing.T, s *TreeSet[int]) {
				s.DeleteAll(slices.Values([]int{1, 2}))
				if s.Len() != 0 {
					t.Errorf("expected empty set to remain empty")
				}

				s.AddAll(slices.Values([]int{1, 2, 3}))
				s.DeleteAll(slices.Values([]int{2, 3}))
				if s.Len() != 1 || !s.Has(1) {
					t.Errorf("expected [1], got %s", s.String())
				}

				s.Add(2)
				s.DeleteAll(s.All())
				if s.Len() != 0 {
					t.Errorf("expected empty set after DeleteAll(self)")
				}
			},
		},
		{
			name: "intersect_union_difference_equal_and_predicates",
			check: func(t *testing.T, s *TreeSet[int]) {
				empty := New[int]()
				s.Intersect(empty)
				if s.Len() != 0 {
					t.Errorf("expected empty set to remain empty")
				}

				s.AddAll(slices.Values([]int{1, 2, 3}))
				s.Intersect(s)
				if s.Len() != 3 {
					t.Errorf("expected Intersect(self) to preserve len 3, got %d", s.Len())
				}

				// s.Len() <= other.Len() branch.
				big := New[int]()
				big.AddAll(slices.Values([]int{1, 3, 4, 5}))
				s.Intersect(big)
				if !slices.Equal(slices.Collect(s.All()), []int{1, 3}) {
					t.Errorf("Intersect(bigger Set) = %s, want [1 3]", s.String())
				}

				// s.Len() > other.Len() branch.
				s.AddAll(slices.Values([]int{1, 2, 4, 5}))
				small := New[int]()
				small.AddAll(slices.Values([]int{2, 5}))
				s.Intersect(small)
				if !slices.Equal(slices.Collect(s.All()), []int{2, 5}) {
					t.Errorf("Intersect(smaller Set) = %s, want [2 5]", s.String())
				}
				if !s.Equal(small) {
					t.Errorf("expected Equal true")
				}
				s.Union(big)
				s.Difference(big)
				if !slices.Equal(slices.Collect(s.All()), []int{2}) {
					t.Errorf("Union/Difference = %s, want [2]", s.String())
				}
				s.AddAll(slices.Values([]int{1, 3, 4}))
				s.DeleteFunc(func(v int) bool { return v%2 == 0 })
				if !slices.Equal(slices.Collect(s.All()), []int{1, 3}) {
					t.Errorf("DeleteFunc = %s, want [1 3]", s.String())
				}
				s.RetainFunc(func(v int) bool { return v == 3 })
				if !slices.Equal(slices.Collect(s.All()), []int{3}) {
					t.Errorf("RetainFunc = %s, want [3]", s.String())
				}
				s.Intersect(nil)
				if s.Len() != 0 {
					t.Errorf("Intersect(nil) = %s, want []", s.String())
				}
			},
		},
		{
			name: "intersect_preserves_equivalence_class_representative",
			check: func(t *testing.T, _ *TreeSet[int]) {
				type item struct {
					key int
					tag string
				}
				byKey := func(a, b item) int {
					return cmp.Compare(a.key, b.key)
				}
				s := NewFunc[item](byKey)
				s.Add(item{key: 1, tag: "orig"})
				s.Add(item{key: 2, tag: "drop"})
				s.Add(item{key: 3, tag: "drop2"})
				probe := NewFunc[item](byKey)
				probe.Add(item{key: 1, tag: "probe"})
				s.Intersect(probe)
				first, ok := s.First()
				if !ok || s.Len() != 1 || first.tag != "orig" {
					t.Errorf("expected original representative preserved, got len=%d first=%+v", s.Len(), first)
				}
			},
		},
		{
			name: "recovered_panic_in_range_and_add_all_restores_flags",
			check: func(t *testing.T, s *TreeSet[int]) {
				s.AddAll(slices.Values([]int{1, 2, 3}))
				var gotPanic any
				func() {
					defer func() { gotPanic = recover() }()
					for v := range s.All() {
						if v == 2 {
							panic("boom")
						}
					}
				}()
				if gotPanic != "boom" {
					t.Fatalf("All panic = %v, want boom", gotPanic)
				}
				if s.tree.InBulk || s.tree.SelfIter {
					t.Fatalf("flags leaked after range panic: inBulk=%v selfIter=%v", s.tree.InBulk, s.tree.SelfIter)
				}
				gotPanic = nil
				func() {
					defer func() { gotPanic = recover() }()
					s.AddAll(func(yield func(int) bool) {
						for v := range s.All() {
							if !s.tree.InBulk || !s.tree.SelfIter {
								t.Errorf("expected inBulk && selfIter during self-iter AddAll")
							}
							if v == 2 {
								panic("boom")
							}
							if !yield(v) {
								return
							}
						}
					})
				}()
				if gotPanic != "boom" {
					t.Fatalf("AddAll panic = %v, want boom", gotPanic)
				}
				if s.tree.InBulk || s.tree.SelfIter {
					t.Fatalf("flags leaked after AddAll panic: inBulk=%v selfIter=%v", s.tree.InBulk, s.tree.SelfIter)
				}
				s.AddAll(func(yield func(int) bool) {
					for range s.From(1) {
						break
					}
					if !s.tree.SelfIter {
						t.Errorf("expected selfIter=true after From inside AddAll")
					}
					s.tree.SelfIter = false
					for range s.To(3) {
						break
					}
					if !s.tree.SelfIter {
						t.Errorf("expected selfIter=true after To inside AddAll")
					}
					s.tree.SelfIter = false
					for range s.Between(1, 3) {
						break
					}
					if !s.tree.SelfIter {
						t.Errorf("expected selfIter=true after Between inside AddAll")
					}
					_ = yield(99)
				})
				if s.tree.InBulk || s.tree.SelfIter {
					t.Fatalf("flags leaked after AddAll: inBulk=%v selfIter=%v", s.tree.InBulk, s.tree.SelfIter)
				}
				if !s.Has(99) {
					t.Fatalf("expected 99 inserted by self-iter AddAll")
				}
			},
		},
		{
			name: "string_empty_single_and_multiple",
			check: func(t *testing.T, s *TreeSet[int]) {
				if got := s.String(); got != "[]" {
					t.Errorf("expected [], got %s", got)
				}
				s.Add(2)
				if got := s.String(); got != "[2]" {
					t.Errorf("expected [2], got %s", got)
				}
				s.Add(1)
				s.Add(3)
				if got := s.String(); got != "[1 2 3]" {
					t.Errorf("expected [1 2 3], got %s", got)
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := New[int]()
			tc.check(t, s)
		})
	}
}

func TestTreeSet_SortedAndIterators(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T, *TreeSet[int])
	}{
		{
			name: "empty_first_last_pop_return_false",
			check: func(t *testing.T, s *TreeSet[int]) {
				if _, ok := s.First(); ok {
					t.Errorf("First() ok = true on empty")
				}
				if _, ok := s.Last(); ok {
					t.Errorf("Last() ok = true on empty")
				}
				if _, ok := s.PopFirst(); ok {
					t.Errorf("PopFirst() ok = true on empty")
				}
				if _, ok := s.PopLast(); ok {
					t.Errorf("PopLast() ok = true on empty")
				}
			},
		},
		{
			name: "first_last_pop_first_pop_last",
			check: func(t *testing.T, s *TreeSet[int]) {
				s.AddAll(slices.Values([]int{10, 20, 30}))
				if v, ok := s.First(); !ok || v != 10 {
					t.Errorf("First() = (%d, %v), want (10, true)", v, ok)
				}
				if v, ok := s.Last(); !ok || v != 30 {
					t.Errorf("Last() = (%d, %v), want (30, true)", v, ok)
				}
				if v, ok := s.PopFirst(); !ok || v != 10 || s.Has(10) {
					t.Errorf("PopFirst() = (%d, %v)", v, ok)
				}
				if v, ok := s.PopLast(); !ok || v != 30 || s.Has(30) {
					t.Errorf("PopLast() = (%d, %v)", v, ok)
				}
			},
		},
		{
			name: "navigable_lower_floor_ceiling_higher",
			check: func(t *testing.T, s *TreeSet[int]) {
				if _, ok := s.Lower(10); ok {
					t.Errorf("expected false on empty Lower")
				}
				s.AddAll(slices.Values([]int{10, 20, 30, 40, 50}))

				if k, ok := s.Lower(30); !ok || k != 20 {
					t.Errorf("Lower(30) = (%d, %v)", k, ok)
				}
				if _, ok := s.Lower(10); ok {
					t.Errorf("Lower(10) expected false")
				}
				if k, ok := s.Floor(30); !ok || k != 30 {
					t.Errorf("Floor(30) = (%d, %v)", k, ok)
				}
				if k, ok := s.Floor(25); !ok || k != 20 {
					t.Errorf("Floor(25) = (%d, %v)", k, ok)
				}
				if _, ok := s.Floor(5); ok {
					t.Errorf("Floor(5) expected false")
				}
				if k, ok := s.Ceiling(30); !ok || k != 30 {
					t.Errorf("Ceiling(30) = (%d, %v)", k, ok)
				}
				if k, ok := s.Ceiling(35); !ok || k != 40 {
					t.Errorf("Ceiling(35) = (%d, %v)", k, ok)
				}
				if _, ok := s.Ceiling(60); ok {
					t.Errorf("Ceiling(60) expected false")
				}
				if k, ok := s.Higher(30); !ok || k != 40 {
					t.Errorf("Higher(30) = (%d, %v)", k, ok)
				}
				if _, ok := s.Higher(50); ok {
					t.Errorf("Higher(50) expected false")
				}
			},
		},
		{
			name: "all_backward_from_to_between_and_early_breaks",
			check: func(t *testing.T, s *TreeSet[int]) {
				for i := 1; i <= 10; i++ {
					s.Add(i)
				}
				if got := slices.Collect(s.Backward()); !slices.Equal(got, []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}) {
					t.Errorf("Backward() = %v", got)
				}
				if got := slices.Collect(s.From(5)); !slices.Equal(got, []int{5, 6, 7, 8, 9, 10}) {
					t.Errorf("From(5) = %v", got)
				}
				if got := slices.Collect(s.To(5)); !slices.Equal(got, []int{1, 2, 3, 4}) {
					t.Errorf("To(5) = %v", got)
				}
				if got := slices.Collect(s.Between(4, 8)); !slices.Equal(got, []int{4, 5, 6, 7}) {
					t.Errorf("Between(4, 8) = %v", got)
				}

				for _, seq := range []iter.Seq[int]{
					s.All(),
					s.Backward(),
					s.From(2),
					s.To(9),
					s.Between(2, 9),
				} {
					count := 0
					for range seq {
						count++
						break
					}
					if count != 1 {
						t.Errorf("expected early break count 1, got %d", count)
					}
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := New[int]()
			tc.check(t, s)
		})
	}
}

func TestTreeSet_EqualDifferentComparators(t *testing.T) {
	t.Parallel()
	ci := NewFunc(func(a, b string) int {
		return cmp.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	cs := New[string]()
	ci.AddAll(slices.Values([]string{"a", "b"}))
	cs.AddAll(slices.Values([]string{"A", "B"}))

	if ci.Equal(cs) {
		t.Fatal("expected ci.Equal(cs) to be false when case-sensitive set does not contain lowercase keys")
	}
	if cs.Equal(ci) {
		t.Fatal("expected cs.Equal(ci) to be false when case-sensitive set does not contain lowercase keys")
	}
}

func TestTreeSet_IntersectAndAddAllBranches(t *testing.T) {
	s := New[int]()
	other := New[int]()
	for i := 1; i <= 5; i++ {
		s.Add(i)
		other.Add(i)
	}

	// Equal-size matching Intersect should stay in-place without allocating a new tree.
	sets := [2]*TreeSet[int]{s, other}
	allocs := testing.AllocsPerRun(1, func() {
		sets[0].Intersect(sets[1])
	})
	if allocs != 0 {
		t.Fatalf("expected 0 allocs for equal-size matching Intersect, got %v", allocs)
	}
	if s.Len() != 5 {
		t.Fatalf("expected Len() == 5 after Intersect, got %d", s.Len())
	}

	// Self-iterating AddAll must buffer so derived items added during iteration
	// do not re-enter the active scan.
	seen := 0
	s.AddAll(func(yield func(int) bool) {
		for x := range s.All() {
			seen++
			if seen > 10 {
				return
			}
			if !yield(x + 10) {
				return
			}
		}
	})
	if s.Len() != 10 {
		t.Fatalf("expected Len() == 10 after self-iter AddAll, got %d", s.Len())
	}

	// Non-matching equal-size Intersect with nil and empty sets.
	empty := New[int]()
	s.Intersect(empty)
	if s.Len() != 0 {
		t.Fatalf("expected Len() == 0 after Intersect(empty), got %d", s.Len())
	}
	s.Add(1)
	s.Intersect(nil)
	if s.Len() != 0 {
		t.Fatalf("expected Len() == 0 after Intersect(nil), got %d", s.Len())
	}
}
