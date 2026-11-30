package heap

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/lock14/collections/comparator"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertHeapInvariants[T comparable](t *rapid.T, h *Heap[T]) {
	t.Helper()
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

	proptest.Check(t, "Heap/Empty_invariants_and_panics", func(t *rapid.T) {
		h := Min[int]()
		proptest.Equal(t, "Size", h.Size(), 0)
		proptest.True(t, "Empty", h.Empty())
		proptest.Equal(t, "String", h.String(), "[]")
		proptest.SliceEqual(t, "All", proptest.CollectSeq(h.All()), nil)
		proptest.Panics(t, "Peek on empty", func() { h.Peek() })
		proptest.Panics(t, "Remove on empty", func() { h.Remove() })
	})

	proptest.Check(t, "Heap/Min_Max_and_custom_comparator_sort_equivalence", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-50, 50), 0, 50).Draw(t, "xs")

		// Min heap drains in ascending order.
		minH := Min[int]()
		minH.AddAll(slices.Values(xs))
		assertHeapInvariants(t, minH)
		wantAsc := slices.Clone(xs)
		slices.Sort(wantAsc)
		gotAsc := make([]int, 0, len(xs))
		for !minH.Empty() {
			top := minH.Peek()
			got := minH.Remove()
			proptest.Equal(t, "Min Peek == Remove", got, top)
			assertHeapInvariants(t, minH)
			gotAsc = append(gotAsc, got)
		}
		proptest.SliceEqual(t, "Min drain sorted", gotAsc, wantAsc)

		// Max heap drains in descending order.
		maxH := Max[int]()
		for _, x := range xs {
			maxH.Add(x)
			assertHeapInvariants(t, maxH)
		}
		wantDesc := slices.Clone(wantAsc)
		slices.Reverse(wantDesc)
		gotDesc := make([]int, 0, len(xs))
		for !maxH.Empty() {
			gotDesc = append(gotDesc, maxH.Remove())
			assertHeapInvariants(t, maxH)
		}
		proptest.SliceEqual(t, "Max drain reverse sorted", gotDesc, wantDesc)
	})

	proptest.Check(t, "Heap/All_multiset_and_early_break", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-20, 20), 0, 30).Draw(t, "xs")
		h := NewOrdered[int]()
		h.AddAll(slices.Values(xs))

		gotAll := proptest.CollectSeq(h.All())
		slices.Sort(gotAll)
		wantSorted := slices.Clone(xs)
		slices.Sort(wantSorted)
		proptest.SliceEqual(t, "All multiset matches input", gotAll, wantSorted)

		limit := rapid.IntRange(0, len(xs)+1).Draw(t, "limit")
		proptest.Equal(t, "All early break len", len(proptest.CollectSeqPrefix(h.All(), limit)), min(limit, len(xs)))
	})

	proptest.Check(t, "Heap/Stateful_model_and_pointer_GC_zeroing", func(t *rapid.T) {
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
				p := &v
				h.Add(p)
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
			"Clear": func(_ *rapid.T) {
				h.Clear()
				model = nil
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

	proptest.Check(t, "Heap/String_and_invalid_options", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-10, 10), 0, 10).Draw(t, "xs")
		h := New[int](WithComparator(comparator.Reverse(comparator.NaturalOrder[int]())))
		h.AddAll(slices.Values(xs))
		proptest.Equal(t, "String matches internal slice", h.String(), fmt.Sprint(h.elements))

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
