package heap

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertHeapInvariants[T comparable](t *rapid.T, h *Heap[T]) {
	t.Helper()
	proptest.True(t, "bulk flags quiescent", !h.inBulk && !h.selfIter)
	proptest.Equal(t, "Len == len(elements)", h.Len(), len(h.elements))

	for i := 1; i < len(h.elements); i++ {
		parent := (i - 1) >> 2
		proptest.True(t, "parent <= child", h.comparator(h.elements[parent], h.elements[i]) <= 0)
	}

	var zero T
	full := h.elements[:cap(h.elements)]
	for i := len(h.elements); i < len(full); i++ {
		proptest.Equal(t, "spare slot zeroed", full[i], zero)
	}
}

func TestHeap_Properties(t *testing.T) {
	t.Parallel()

	proptest.Queue(t, proptest.QueueSpec[int]{
		New:     func() proptest.QueueContract[int] { return New[int]() },
		Elem:    rapid.IntRange(-40, 40),
		Compare: cmp.Compare[int],
		CheckInternal: func(t *rapid.T, q proptest.QueueContract[int]) {
			assertHeapInvariants(t, q.(*Heap[int]))
		},
	})

	proptest.Check(t, "Heap/New_and_NewMax_Reverse_constructor_isomorphism", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-50, 50), 0, 40).Draw(t, "xs")

		minH := New[int](WithCapacity(0))
		natH := NewFunc(cmp.Compare[int], WithCapacity(0))
		minH.AddAll(slices.Values(xs))
		natH.AddAll(slices.Values(xs))
		assertHeapInvariants(t, minH)
		assertHeapInvariants(t, natH)
		for minH.Len() > 0 {
			p1, _ := minH.Peek()
			p2, _ := natH.Peek()
			proptest.Equal(t, "New.Peek == NewFunc.Peek", p1, p2)
			v1, _ := minH.Pop()
			v2, _ := natH.Pop()
			proptest.Equal(t, "New.Pop == NewFunc.Pop", v1, v2)
		}

		rev := func(a, b int) int { return cmp.Compare(b, a) }
		maxH := NewMax[int]()
		revH := NewFunc(rev)
		for _, x := range xs {
			maxH.Push(x)
			revH.Push(x)
		}
		assertHeapInvariants(t, maxH)
		assertHeapInvariants(t, revH)
		for maxH.Len() > 0 {
			p1, _ := maxH.Peek()
			p2, _ := revH.Peek()
			proptest.Equal(t, "NewMax.Peek == rev.Peek", p1, p2)
			v1, _ := maxH.Pop()
			v2, _ := revH.Pop()
			proptest.Equal(t, "NewMax.Pop == rev.Pop", v1, v2)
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

		h := NewFunc(byPriority)
		h.AddAll(slices.Values(tasks))
		assertHeapInvariants(t, h)

		var drained []task
		for h.Len() > 0 {
			v, _ := h.Pop()
			drained = append(drained, v)
		}
		proptest.True(t, "drained sorted by priority", slices.IsSortedFunc(drained, byPriority))
		proptest.True(t, "exact task multiset preserved", proptest.SameMultiset(drained, tasks))
	})

	proptest.Check(t, "Heap/SelfAddAll_with_spare_capacity_doubles_multiset", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 20).Draw(t, "xs")
		extraCap := rapid.IntRange(0, 30).Draw(t, "extraCap")
		h := New[int](WithCapacity(len(xs) + extraCap))
		h.AddAll(slices.Values(xs))
		h.AddAll(h.All())
		assertHeapInvariants(t, h)

		want := append(slices.Clone(xs), xs...)
		slices.Sort(want)
		var drained []int
		for h.Len() > 0 {
			v, _ := h.Pop()
			drained = append(drained, v)
		}
		proptest.SliceEqual(t, "self AddAll drained", drained, want)
	})

	proptest.Check(t, "Heap/Stateful_pointer_GC_zeroing_and_Clear_capacity_retention", func(t *rapid.T) {
		cmpPtr := func(a, b *int) int { return cmp.Compare(*a, *b) }
		h := NewFunc(cmpPtr)
		var model []int

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertHeapInvariants(t, h)
				proptest.Equal(t, "Len", h.Len(), len(model))
				if len(model) > 0 {
					p, ok := h.Peek()
					proptest.True(t, "Peek ok", ok)
					proptest.Equal(t, "Peek min", *p, model[0])
				}
			},
			"Push": func(t *rapid.T) {
				v := rapid.IntRange(-40, 40).Draw(t, "v")
				h.Push(&v)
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
			"Pop": func(t *rapid.T) {
				if len(model) == 0 {
					_, ok := h.Pop()
					proptest.False(t, "Pop on empty", ok)
					return
				}
				want := model[0]
				model = model[1:]
				got, ok := h.Pop()
				proptest.True(t, "Pop ok", ok)
				proptest.Equal(t, "Pop min", *got, want)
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
		h := New[float64]()
		h.AddAll(slices.Values(xs))

		var drained []float64
		for h.Len() > 0 {
			v, _ := h.Pop()
			drained = append(drained, v)
		}
		proptest.True(t, "drained sorted under cmp.Compare", slices.IsSortedFunc(drained, cmp.Compare[float64]))
		proptest.Equal(t, "drained count", len(drained), len(xs))
	})

	proptest.Check(t, "Heap/String_zero_value_and_option_panics", func(t *rapid.T) {
		var z Heap[int]
		proptest.Equal(t, "zero Len", z.Len(), 0)
		proptest.Equal(t, "zero String", z.String(), "[]")
		_, ok := z.Peek()
		proptest.False(t, "zero Peek", ok)
		_, ok = z.Pop()
		proptest.False(t, "zero Pop", ok)
		z.Clear()
		proptest.Panics(t, "zero Push panics", func() { z.Push(1) })
		proptest.Panics(t, "zero non-empty AddAll panics", func() { z.AddAll(slices.Values([]int{1})) })

		xs := rapid.SliceOfN(rapid.IntRange(-10, 10), 0, 10).Draw(t, "xs")
		h := New[int](WithCapacity(len(xs)))
		h.AddAll(slices.Values(xs))
		proptest.Equal(t, "String matches internal slice", h.String(), fmt.Sprint(h.elements))

		negCap := rapid.IntRange(-1000, -1).Draw(t, "negCap")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New[int](WithCapacity(negCap))
		})
		proptest.Panics(t, "NewFunc(nil)", func() {
			NewFunc[int](nil)
		})
		proptest.Panics(t, "nil option", func() {
			New[int](nil)
		})
	})
}

func TestHeap_Complexity(t *testing.T) {
	const n = 100_000
	cmpFn, calls := proptest.CountingComparator(cmp.Compare[int])
	h := NewFunc(cmpFn, WithCapacity(n+16))
	for i := range n {
		h.Push(i * 2)
	}

	log4N := int64(math.Ceil(math.Log2(float64(n+1)) / 2))

	*calls = 0
	h.Push(-1)
	proptest.AssertCallsInRange(t, "Push_WorstCaseSiftUp", *calls, 1, log4N+1)

	*calls = 0
	_, _ = h.Pop()
	proptest.AssertCallsInRange(t, "Pop_WorstCaseSiftDown", *calls, 1, 4*log4N)

	*calls = 0
	var sink int
	var sinkOK bool
	proptest.AssertZeroAllocs(t, "Peek", func() { sink, sinkOK = h.Peek() })
	proptest.AssertZeroAllocsIter(t, "All_FullScan", func() int {
		sum, cnt := 0, 0
		for v := range h.All() {
			sum += v
			cnt++
		}
		sink = sum
		return cnt
	})
	proptest.AssertMaxCalls(t, "Peek_and_All_ZeroComparisons", *calls, 0)
	_, _ = sink, sinkOK

	*calls = 0
	parentIdx := (len(h.elements) - 1) >> 2
	h.Push(h.elements[parentIdx])
	proptest.AssertCallsInRange(t, "Push_EqualPriority", *calls, 1, 1)

	cmpFloyd, callsFloyd := proptest.CountingComparator(cmp.Compare[int])
	hf := NewFunc(cmpFloyd)
	desc := make([]int, 10_000)
	for i := range desc {
		desc[i] = len(desc) - i
	}
	hf.AddAll(slices.Values(desc))
	proptest.AssertCallsInRange(t, "AddAll_Floyd_10k_Desc", *callsFloyd, 1, 20_000)

	proptest.AssertMaxAllocs(t, "GeometricGrowth_100k", 40, func() {
		g := New[int]()
		for i := range n {
			g.Push(i)
		}
	})
}

func TestHeap_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	var sinkOK bool
	proptest.AssertBigO(t, "Push_Pop", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		h := New[int](WithCapacity(n + 16))
		for i := range n {
			h.Push(i)
		}
		return func(iters int) {
			for i := range iters {
				h.Push(i)
				sink, sinkOK = h.Pop()
			}
		}
	})

	proptest.AssertBigO(t, "Peek", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		h := New[int](WithCapacity(n))
		for i := range n {
			h.Push(i)
		}
		return func(iters int) {
			for range iters {
				sink, sinkOK = h.Peek()
			}
		}
	})
	_, _ = sink, sinkOK
}

func TestHeap_EqualElementsSiftComparisons(t *testing.T) {
	t.Parallel()
	var calls int
	h := NewFunc(func(a, b int) int {
		calls++
		return cmp.Compare(a, b)
	})
	for range 25 {
		h.Push(7)
	}
	calls = 0
	if _, ok := h.Pop(); !ok {
		t.Fatal("expected non-empty pop")
	}
	// With equal elements, siftDown compares the 4 children (3 calls) plus
	// 1 call against item, then stops without descending further.
	if calls != 4 {
		t.Fatalf("Pop on equal elements made %d comparisons, want 4", calls)
	}

	// Tie-breaking in siftDown must prefer the earliest equal child (< 0, not <= 0).
	type item struct {
		prio int
		tag  string
	}
	ht := NewFunc(func(a, b item) int { return cmp.Compare(a.prio, b.prio) })
	ht.Push(item{0, "root"})
	ht.Push(item{1, "c1"})
	ht.Push(item{1, "c2"})
	ht.Push(item{1, "c3"})
	ht.Push(item{1, "c4"})
	ht.Push(item{2, "last"})
	_, _ = ht.Pop()
	if got, _ := ht.Peek(); got.tag != "c1" {
		t.Fatalf("expected earliest equal child c1, got %q", got.tag)
	}
}
