package multiset

import (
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

		steps := rapid.IntRange(0, 120).Draw(t, "steps")
		for range steps {
			op := rapid.IntRange(0, 5).Draw(t, "op")
			elem := rapid.IntRange(0, 15).Draw(t, "elem")
			switch op {
			case 0:
				s.Add(elem)
				model[elem]++
				total++
			case 1:
				n := rapid.IntRange(0, 5).Draw(t, "n")
				s.AddN(elem, n)
				if n > 0 {
					model[elem] += n
					total += n
				}
			case 2:
				s.Delete(elem)
				if c := model[elem]; c > 0 {
					if c == 1 {
						delete(model, elem)
					} else {
						model[elem] = c - 1
					}
					total--
				}
			case 3:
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
			case 4:
				n := rapid.IntRange(0, 5).Draw(t, "n")
				s.SetCount(elem, n)
				old := model[elem]
				if n == 0 {
					delete(model, elem)
				} else {
					model[elem] = n
				}
				total += n - old
			case 5:
				if rapid.IntRange(0, 10).Draw(t, "clearChance") == 0 {
					s.Clear()
					clear(model)
					total = 0
				} else {
					s.DeleteAll(elem)
					total -= model[elem]
					delete(model, elem)
				}
			}
			proptest.Equal(t, "Len matches", s.Len(), total)
			proptest.Equal(t, "Count matches", s.Count(elem), model[elem])
			proptest.Equal(t, "Has matches", s.Has(elem), model[elem] > 0)
			assertMultiSetInvariants(t, s)
		}
	})
}

func TestMultiSet_Complexity(t *testing.T) {
	const n = 2048
	s := New[int](WithCapacity(n))
	for i := range n {
		s.AddN(i, 3)
	}

	if allocs := testing.AllocsPerRun(200, func() {
		_ = s.Count(n / 2)
	}); allocs != 0 {
		t.Fatalf("Count allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		_ = s.Has(n / 2)
	}); allocs != 0 {
		t.Fatalf("Has allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		for range s.All() {
			break
		}
	}); allocs != 0 {
		t.Fatalf("All early break allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		for range s.Counts() {
			break
		}
	}); allocs != 0 {
		t.Fatalf("Counts early break allocated %.2f allocs/op, want 0", allocs)
	}
}

func TestMultiSet_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	proptest.AssertBigO(t, "MultiSet.Count", proptest.BigO1, []int{1024, 4096, 16384, 65536}, func(n int) func(iters int) {
		s := New[int](WithCapacity(n))
		for i := range n {
			s.Add(i)
		}
		return func(iters int) {
			for i := range iters {
				_ = s.Count(i % n)
			}
		}
	})
}
