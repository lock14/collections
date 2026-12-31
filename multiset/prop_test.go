package multiset

import (
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertMultiSetInvariants[T comparable](t *rapid.T, s *MultiSet[T]) {
	t.Helper()
	proptest.True(t, "bulk flags quiescent", !s.inBulk && !s.selfIter)
	sum := 0
	for _, c := range s.counts {
		proptest.True(t, "count strictly positive", c > 0)
		sum += c
	}
	proptest.Equal(t, "total matches sum of counts", s.total, sum)
	proptest.Equal(t, "UniqueLen matches len(counts)", s.UniqueLen(), len(s.counts))
}

func TestMultiSet_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "MultiSet/Stateful_frequency_model", func(t *rapid.T) {
		s := New[int]()
		model := make(map[int]int)
		total := 0
		elemGen := rapid.IntRange(0, 15)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertMultiSetInvariants(t, s)
				proptest.Equal(t, "Len matches", s.Len(), total)
				seen := make(map[int]int)
				for e := range s.All() {
					seen[e]++
				}
				proptest.Equal(t, "All distinct count matches", len(seen), len(model))
				for k, v := range model {
					got, ok := seen[k]
					proptest.True(t, "All key present", ok)
					proptest.Equal(t, "All frequency matches", got, v)
				}
			},
			"Add": func(t *rapid.T) {
				elem := elemGen.Draw(t, "elem")
				s.Add(elem)
				model[elem]++
				total++
				proptest.Equal(t, "Count matches", s.Count(elem), model[elem])
				proptest.True(t, "Has true", s.Has(elem))
			},
			"AddN": func(t *rapid.T) {
				elem := elemGen.Draw(t, "elem")
				n := rapid.IntRange(0, 5).Draw(t, "n")
				s.AddN(elem, n)
				if n > 0 {
					model[elem] += n
					total += n
				}
				proptest.Equal(t, "Count matches", s.Count(elem), model[elem])
			},
			"Delete": func(t *rapid.T) {
				elem := elemGen.Draw(t, "elem")
				s.Delete(elem)
				if c := model[elem]; c > 0 {
					if c == 1 {
						delete(model, elem)
					} else {
						model[elem] = c - 1
					}
					total--
				}
				proptest.Equal(t, "Count matches", s.Count(elem), model[elem])
				proptest.Equal(t, "Has matches", s.Has(elem), model[elem] > 0)
			},
			"DeleteN": func(t *rapid.T) {
				elem := elemGen.Draw(t, "elem")
				n := rapid.IntRange(0, 5).Draw(t, "n")
				s.DeleteN(elem, n)
				if c := model[elem]; c > 0 && n > 0 {
					if n >= c {
						delete(model, elem)
						total -= c
					} else {
						model[elem] = c - n
						total -= n
					}
				}
				proptest.Equal(t, "Count matches", s.Count(elem), model[elem])
			},
			"DeleteAll": func(t *rapid.T) {
				elem := elemGen.Draw(t, "elem")
				s.DeleteAll(elem)
				total -= model[elem]
				delete(model, elem)
				proptest.False(t, "Has false after DeleteAll", s.Has(elem))
			},
			"SetCount": func(t *rapid.T) {
				elem := elemGen.Draw(t, "elem")
				n := rapid.IntRange(0, 5).Draw(t, "n")
				s.SetCount(elem, n)
				old := model[elem]
				if n == 0 {
					delete(model, elem)
				} else {
					model[elem] = n
				}
				total += n - old
				proptest.Equal(t, "Count matches", s.Count(elem), model[elem])
			},
			"AddAll_Self": func(t *rapid.T) {
				s.AddAll(s.All())
				for k, v := range model {
					model[k] = v * 2
				}
				total *= 2
			},
			"Clear": func(_ *rapid.T) {
				s.Clear()
				clear(model)
				total = 0
			},
		})
	})

	proptest.Check(t, "MultiSet/SelfAddAll_doubles_multiplicities", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-10, 10), 0, 25).Draw(t, "xs")
		s := New[int]()
		s.AddAll(slices.Values(xs))
		before := make(map[int]int)
		for k, c := range s.Counts() {
			before[k] = c
		}
		s.AddAll(s.All())
		assertMultiSetInvariants(t, s)
		proptest.Equal(t, "Len doubled", s.Len(), len(xs)*2)
		for k, c := range before {
			proptest.Equal(t, "count doubled", s.Count(k), c*2)
		}
	})

	proptest.Check(t, "MultiSet/MidIterationPanic_resets_bulk_flags", func(t *rapid.T) {
		n := rapid.IntRange(1, 10).Draw(t, "n")
		s := New[int]()
		for i := range n {
			s.AddN(i, i+1)
		}
		proptest.Panics(t, "panic during AddAll", func() {
			s.AddAll(func(yield func(int) bool) {
				for e := range s.All() {
					if !yield(e) {
						return
					}
					panic("boom")
				}
			})
		})
		assertMultiSetInvariants(t, s)
	})

	proptest.Check(t, "MultiSet/ZeroValue_usable", func(t *rapid.T) {
		var s MultiSet[int]
		proptest.Equal(t, "zero Len", s.Len(), 0)
		proptest.Equal(t, "zero String", s.String(), "[]")
		x := rapid.IntRange(-20, 20).Draw(t, "x")
		n := rapid.IntRange(1, 5).Draw(t, "n")
		s.AddN(x, n)
		proptest.Equal(t, "Count after AddN", s.Count(x), n)
		assertMultiSetInvariants(t, &s)
	})
}

func TestMultiSet_Complexity(t *testing.T) {
	const n = 2048
	s := New[int](WithCapacity(n))
	for i := range n {
		s.AddN(i, 3)
	}

	var sinkInt int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Count", func() { sinkInt = s.Count(n / 2) })
	proptest.AssertZeroAllocs(t, "Has", func() { sinkBool = s.Has(n / 2) })
	proptest.AssertZeroAllocs(t, "Len", func() { sinkInt = s.Len() })
	proptest.AssertZeroAllocs(t, "UniqueLen", func() { sinkInt = s.UniqueLen() })
	proptest.AssertZeroAllocs(t, "Add_Delete_Existing", func() {
		s.Add(n / 2)
		s.Delete(n / 2)
	})
	proptest.AssertZeroAllocsIter(t, "All_FullScan", func() int {
		sum, cnt := 0, 0
		for e := range s.All() {
			sum += e
			cnt++
		}
		sinkInt = sum
		return cnt
	})
	proptest.AssertZeroAllocsIter(t, "Counts_FullScan", func() int {
		sum, cnt := 0, 0
		for e, c := range s.Counts() {
			sum += e + c
			cnt++
		}
		sinkInt = sum
		return cnt
	})
	_, _ = sinkInt, sinkBool
}

func TestMultiSet_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sinkInt int
	proptest.AssertBigO(t, "Count", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		s := New[int](WithCapacity(n))
		for i := range n {
			s.Add(i)
		}
		return func(iters int) {
			for i := range iters {
				sinkInt = s.Count(i % n)
			}
		}
	})

	proptest.AssertBigO(t, "AddDelete", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		s := New[int](WithCapacity(n))
		for i := range n {
			s.Add(i)
		}
		return func(iters int) {
			for i := range iters {
				k := i % n
				s.Add(k)
				s.Delete(k)
			}
		}
	})
	_ = sinkInt
}
