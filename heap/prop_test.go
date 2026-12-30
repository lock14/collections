package heap

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/comparator"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertHeapInvariants[T comparable](t *rapid.T, h *Heap[T]) {
	t.Helper()
	proptest.True(t, "bulk flags quiescent", !h.inBulk && !h.selfIter)
	proptest.Equal(t, "Size == len(elements)", h.Size(), len(h.elements))
	proptest.Equal(t, "Empty == (len==0)", h.Empty(), len(h.elements) == 0)

	// Binary min-heap property relative to comparator.
	for i := 1; i < len(h.elements); i++ {
		parent := (i - 1) >> 1
		proptest.True(t, "parent <= child", h.comparator(h.elements[parent], h.elements[i]) <= 0)
	}

	// Spare capacity slots must be zeroed for GC safety.
	var zero T
	full := h.elements[:cap(h.elements)]
	for i := len(h.elements); i < len(full); i++ {
		proptest.Equal(t, "spare slot zeroed", full[i], zero)
	}
}

func TestHeap_Properties(t *testing.T) {
	t.Parallel()

	proptest.MutableQueue(t, proptest.QueueSpec[int]{
		New:     func() collections.MutableQueue[int] { return Min[int]() },
		Elem:    rapid.IntRange(-40, 40),
		Compare: cmp.Compare[int],
		CheckInternal: func(t *rapid.T, q collections.MutableQueue[int]) {
			assertHeapInvariants(t, q.(*Heap[int]))
		},
	})

	proptest.Check(t, "Heap/Min_NewOrdered_and_Max_Reverse_constructor_isomorphism", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-50, 50), 0, 40).Draw(t, "xs")

		// Min == NewOrdered
		minH := Min[int](WithCapacity[int](0))
		ordH := NewOrdered[int](WithCapacity[int](0))
		minH.AddAll(slices.Values(xs))
		ordH.AddAll(slices.Values(xs))
		assertHeapInvariants(t, minH)
		assertHeapInvariants(t, ordH)
		for !minH.Empty() {
			proptest.Equal(t, "Min.Peek == NewOrdered.Peek", minH.Peek(), ordH.Peek())
			proptest.Equal(t, "Min.Remove == NewOrdered.Remove", minH.Remove(), ordH.Remove())
		}

		// Max == New(WithComparator(Reverse(NaturalOrder)))
		rev := comparator.Reverse(comparator.NaturalOrder[int]())
		maxH := Max[int]()
		revH := New[int](WithComparator(rev))
		for _, x := range xs {
			maxH.Add(x)
			revH.Add(x)
		}
		assertHeapInvariants(t, maxH)
		assertHeapInvariants(t, revH)
		for !maxH.Empty() {
			proptest.Equal(t, "Max.Peek == rev.Peek", maxH.Peek(), revH.Peek())
			proptest.Equal(t, "Max.Remove == rev.Remove", maxH.Remove(), revH.Remove())
		}
	})

	proptest.Check(t, "Heap/Equivalence_class_ties_preserve_full_multiset", func(t *rapid.T) {
		type task struct {
			priority int
			id       int
		}
		byPriority := func(a, b task) int { return cmp.Compare(a.priority, b.priority) }
		n := rapid.IntRange(0, 35).Draw(t, "n")
		tasks := make([]task, n)
		for i := range n {
			tasks[i] = task{
				priority: rapid.IntRange(-4, 4).Draw(t, "priority"),
				id:       i,
			}
		}

		h := New[task](WithComparator(byPriority))
		h.AddAll(slices.Values(tasks))
		assertHeapInvariants(t, h)

		var drained []task
		for !h.Empty() {
			drained = append(drained, h.Remove())
		}
		proptest.True(t, "drained sorted by priority", slices.IsSortedFunc(drained, byPriority))
		proptest.True(t, "exact task multiset preserved", proptest.SameMultiset(drained, tasks))
	})

	proptest.Check(t, "Heap/SelfAddAll_with_spare_capacity_doubles_multiset", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 20).Draw(t, "xs")
		extraCap := rapid.IntRange(0, 30).Draw(t, "extraCap")
		h := Min[int](WithCapacity[int](len(xs) + extraCap))
		h.AddAll(slices.Values(xs))
		h.AddAll(h.All())
		assertHeapInvariants(t, h)

		want := append(slices.Clone(xs), xs...)
		slices.Sort(want)
		var drained []int
		for !h.Empty() {
			drained = append(drained, h.Remove())
		}
		proptest.SliceEqual(t, "self AddAll drained", drained, want)
	})

	proptest.Check(t, "Heap/Stateful_pointer_GC_zeroing_and_Clear_capacity_retention", func(t *rapid.T) {
		cmpPtr := func(a, b *int) int { return cmp.Compare(*a, *b) }
		h := New[*int](WithComparator(cmpPtr))
		var model []int

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertHeapInvariants(t, h)
				proptest.Equal(t, "Size", h.Size(), len(model))
				if len(model) > 0 {
					proptest.Equal(t, "Peek min", *h.Peek(), model[0])
				}
			},
			"Add": func(t *rapid.T) {
				v := rapid.IntRange(-40, 40).Draw(t, "v")
				h.Add(&v)
				model = append(model, v)
				slices.Sort(model)
			},
			"AddAll": func(t *rapid.T) {
				vs := rapid.SliceOfN(rapid.IntRange(-40, 40), 0, 6).Draw(t, "vs")
				ptrs := make([]*int, len(vs))
				for i := range vs {
					v := vs[i]
					ptrs[i] = &v
				}
				h.AddAll(slices.Values(ptrs))
				model = append(model, vs...)
				slices.Sort(model)
			},
			"Remove": func(t *rapid.T) {
				if len(model) == 0 {
					proptest.Panics(t, "Remove on empty", func() { h.Remove() })
					return
				}
				want := model[0]
				model = model[1:]
				proptest.Equal(t, "Remove min", *h.Remove(), want)
			},
			"Clear_retains_capacity": func(t *rapid.T) {
				capBefore := cap(h.elements)
				h.Clear()
				model = nil
				proptest.Equal(t, "Clear retains cap", cap(h.elements), capBefore)
			},
		})
	})

	proptest.Check(t, "Heap/Float64_NaN_deterministic_ordering", func(t *rapid.T) {
		special := rapid.SampledFrom([]float64{
			math.NaN(), math.Inf(-1), -1.0, math.Copysign(0, -1), 0.0, 1.0, math.Inf(1),
		})
		xs := rapid.SliceOfN(rapid.OneOf(special, rapid.Float64Range(-10, 10)), 0, 25).Draw(t, "xs")
		h := Min[float64]()
		h.AddAll(slices.Values(xs))

		var drained []float64
		for !h.Empty() {
			drained = append(drained, h.Remove())
		}
		proptest.True(t, "drained sorted under cmp.Compare", slices.IsSortedFunc(drained, cmp.Compare[float64]))
		proptest.Equal(t, "drained count", len(drained), len(xs))
	})

	proptest.Check(t, "Heap/String_option_precedence_slice_isolation_and_panics", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-10, 10), 0, 10).Draw(t, "xs")
		rev := comparator.Reverse(comparator.NaturalOrder[int]())

		// Min overridden with reverse comparator behaves as Max; Max overridden
		// with natural comparator behaves as Min; caller opts slice unmutated.
		opts := make([]Option[int], 1, 4)
		opts[0] = WithComparator(rev)
		overriddenMin := Min[int](opts...)
		proptest.Equal(t, "caller opts len unchanged", len(opts), 1)
		overriddenMin.AddAll(slices.Values(xs))
		proptest.Equal(t, "String matches internal slice", overriddenMin.String(), fmt.Sprint(overriddenMin.elements))

		overriddenMax := Max[int](WithComparator(comparator.NaturalOrder[int]()))
		overriddenMax.AddAll(slices.Values(xs))
		if len(xs) > 0 {
			proptest.Equal(t, "Min(rev) Peek == max", overriddenMin.Peek(), slices.Max(xs))
			proptest.Equal(t, "Max(nat) Peek == min", overriddenMax.Peek(), slices.Min(xs))
		}

		negCap := rapid.IntRange(-1000, -1).Draw(t, "negCap")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			Min[int](WithCapacity[int](negCap))
		})
		proptest.Panics(t, "New without comparator", func() {
			New[int]()
		})
		proptest.Panics(t, "Min WithComparator(nil)", func() {
			Min[int](WithComparator[int](nil))
		})
	})
}

func TestHeap_Complexity(t *testing.T) {
	const n = 100_000
	cmpFn, calls := proptest.CountingComparator(cmp.Compare[int])
	h := New[int](WithComparator(cmpFn), WithCapacity[int](n+16))
	for i := range n {
		h.Add(i * 2)
	}

	logN := int64(math.Log2(float64(n + 1))) // 16 for n = 100,000

	// Worst-case Add: inserting a new global minimum climbs rootward.
	*calls = 0
	h.Add(-1)
	proptest.AssertMaxCalls(t, "Add_WorstCaseSiftUp", *calls, logN+1)

	// Remove sifts down at most 2 comparisons per tree level.
	*calls = 0
	_ = h.Remove()
	proptest.AssertMaxCalls(t, "Remove_WorstCaseSiftDown", *calls, 2*logN+2)

	// Peek and All make 0 comparator calls and 0 heap allocations.
	*calls = 0
	var sink int
	proptest.AssertZeroAllocs(t, "Peek", func() { sink = h.Peek() })
	proptest.AssertZeroAllocsIter(t, "All_FullScan", func() {
		sum := 0
		for v := range h.All() {
			sum += v
		}
		sink = sum
	})
	proptest.AssertMaxCalls(t, "Peek_and_All_ZeroComparisons", *calls, 0)
	_ = sink

	// Equal-priority Add stops after 1 comparison.
	*calls = 0
	h.Add(h.elements[len(h.elements)/2])
	proptest.AssertMaxCalls(t, "Add_EqualPriority", *calls, 1)

	// Empty-heap AddAll uses Floyd's O(k) bottom-up heapify.
	cmpFloyd, callsFloyd := proptest.CountingComparator(cmp.Compare[int])
	hf := New[int](WithComparator(cmpFloyd))
	desc := make([]int, 10_000)
	for i := range desc {
		desc[i] = len(desc) - i
	}
	hf.AddAll(slices.Values(desc))
	proptest.AssertMaxCalls(t, "AddAll_Floyd_10k_Desc", *callsFloyd, 20_000)

	proptest.AssertMaxAllocs(t, "GeometricGrowth_100k", 40, func() {
		g := Min[int]()
		for i := range n {
			g.Add(i)
		}
	})
}

func TestHeap_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	proptest.AssertBigO(t, "Peek", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		h := Min[int](WithCapacity[int](n))
		for i := range n {
			h.Add(i)
		}
		return func(iters int) {
			for range iters {
				sink = h.Peek()
			}
		}
	})

	proptest.AssertBigO(t, "Add_Remove_WorstCaseRoot", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		h := Min[int](WithCapacity[int](n + 16))
		for i := 1; i <= n; i++ {
			h.Add(i * 2)
		}
		return func(iters int) {
			for range iters {
				h.Add(0)
				sink = h.Remove()
			}
		}
	})

	proptest.AssertBigO(t, "All", proptest.BigON, proptest.StandardSizes, func(n int) func(int) {
		h := Min[int](WithCapacity[int](n))
		for i := range n {
			h.Add(i)
		}
		return func(iters int) {
			for range iters {
				sum := 0
				for v := range h.All() {
					sum += v
				}
				sink = sum
			}
		}
	})
	_ = sink
}
