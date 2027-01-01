package prioritymap

import (
	"cmp"
	"math"
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertPriorityMapInvariants[K comparable, P comparable](t *rapid.T, p *PriorityMap[K, P]) {
	t.Helper()
	proptest.True(t, "bulk flags quiescent", !p.inBulk && !p.selfIter)
	proptest.Equal(t, "len(entries) == len(index)", len(p.entries), len(p.index))

	for i, e := range p.entries {
		idx, ok := p.index[e.key]
		proptest.True(t, "entry key present in index", ok)
		proptest.Equal(t, "index bijection", idx, i)
		if i > 0 {
			parent := (i - 1) >> 2
			proptest.True(t, "parent <= child", p.cmp(p.entries[parent].priority, e.priority) <= 0)
		}
	}

	var zero entry[K, P]
	full := p.entries[:cap(p.entries)]
	for i := len(p.entries); i < len(full); i++ {
		proptest.Equal(t, "spare slot zeroed", full[i], zero)
	}
}

func TestPriorityMap_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "PriorityMap/Stateful_model_and_bijection", func(t *rapid.T) {
		p := New[int, int]()
		model := make(map[int]int)
		keyGen := rapid.IntRange(0, 30)
		prGen := rapid.IntRange(-50, 50)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertPriorityMapInvariants(t, p)
				proptest.Equal(t, "Len matches model", p.Len(), len(model))
			},
			"Set": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				pr := prGen.Draw(t, "pr")
				p.Set(k, pr)
				model[k] = pr
			},
			"Delete": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				p.Delete(k)
				delete(model, k)
			},
			"Pop": func(t *rapid.T) {
				k, pr, ok := p.Pop()
				if len(model) == 0 {
					proptest.False(t, "Pop empty", ok)
					return
				}
				proptest.True(t, "Pop non-empty", ok)
				mpr, exists := model[k]
				proptest.True(t, "popped key in model", exists)
				proptest.Equal(t, "popped priority matches", pr, mpr)
				for _, other := range model {
					proptest.True(t, "popped is minimum", pr <= other)
				}
				delete(model, k)
			},
			"Peek_Get": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				pr, ok := p.Get(k)
				mpr, mOk := model[k]
				proptest.Equal(t, "Get ok matches", ok, mOk)
				proptest.Equal(t, "Get value matches", pr, mpr)
				proptest.Equal(t, "Has matches", p.Has(k), mOk)
				_, ppr, pOk := p.Peek()
				proptest.Equal(t, "Peek ok matches", pOk, len(model) > 0)
				if pOk {
					for _, other := range model {
						proptest.True(t, "Peek is minimum", ppr <= other)
					}
				}
			},
			"SetAll_Self": func(t *rapid.T) {
				p.SetAll(p.All())
				assertPriorityMapInvariants(t, p)
				proptest.Equal(t, "Len unchanged after self SetAll", p.Len(), len(model))
			},
			"Clear": func(_ *rapid.T) {
				p.Clear()
				clear(model)
			},
		})
	})

	proptest.Check(t, "PriorityMap/New_and_NewMax_Reverse_constructor_isomorphism", func(t *rapid.T) {
		n := rapid.IntRange(0, 35).Draw(t, "n")
		minP := New[int, int](WithCapacity(0))
		natP := NewFunc[int](cmp.Compare[int], WithCapacity(0))
		maxP := NewMax[int, int]()
		revP := NewFunc[int](func(a, b int) int { return cmp.Compare(b, a) })

		wantAsc := make([]int, n)
		for i := range n {
			pr := rapid.IntRange(-50, 50).Draw(t, "pr")
			wantAsc[i] = pr
			minP.Set(i, pr)
			natP.Set(i, pr)
			maxP.Set(i, pr)
			revP.Set(i, pr)
		}
		slices.Sort(wantAsc)
		wantDesc := slices.Clone(wantAsc)
		slices.Reverse(wantDesc)
		assertPriorityMapInvariants(t, minP)
		assertPriorityMapInvariants(t, natP)
		assertPriorityMapInvariants(t, maxP)
		assertPriorityMapInvariants(t, revP)
		proptest.Equal(t, "minP Len", minP.Len(), n)
		proptest.Equal(t, "maxP Len", maxP.Len(), n)

		for i, want := range wantAsc {
			_, pr1, ok1 := minP.Pop()
			_, pr2, ok2 := natP.Pop()
			proptest.True(t, "minP/natP Pop ok", ok1 && ok2)
			proptest.Equal(t, "New priority sorted ascending", pr1, want)
			proptest.Equal(t, "New == NewFunc priority", pr1, pr2)
			_ = i
		}
		proptest.Equal(t, "natP empty", natP.Len(), 0)
		for i, want := range wantDesc {
			_, pr1, ok1 := maxP.Pop()
			_, pr2, ok2 := revP.Pop()
			proptest.True(t, "maxP/revP Pop ok", ok1 && ok2)
			proptest.Equal(t, "NewMax priority sorted descending", pr1, want)
			proptest.Equal(t, "NewMax == Reverse priority", pr1, pr2)
			_ = i
		}
		proptest.Equal(t, "revP empty", revP.Len(), 0)
	})

	proptest.Check(t, "PriorityMap/Stateful_pointer_GC_zeroing_and_Clear_capacity_retention", func(t *rapid.T) {
		cmpPtr := func(a, b *int) int { return cmp.Compare(*a, *b) }
		p := NewFunc[*int, *int](cmpPtr)
		keys := make(map[int]*int)
		vals := make(map[int]int)
		keyGen := rapid.IntRange(0, 20)
		prGen := rapid.IntRange(-40, 40)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertPriorityMapInvariants(t, p)
				proptest.Equal(t, "Len", p.Len(), len(vals))
			},
			"Set": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				pr := prGen.Draw(t, "pr")
				kp, ok := keys[k]
				if !ok {
					kv := k
					kp = &kv
					keys[k] = kp
				}
				p.Set(kp, &pr)
				vals[k] = pr
			},
			"Delete": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				if kp, ok := keys[k]; ok {
					p.Delete(kp)
					delete(keys, k)
					delete(vals, k)
				}
			},
			"Pop": func(t *rapid.T) {
				kp, prp, ok := p.Pop()
				if len(vals) == 0 {
					proptest.False(t, "Pop empty", ok)
					return
				}
				proptest.True(t, "Pop ok", ok)
				proptest.Equal(t, "Pop val", *prp, vals[*kp])
				delete(keys, *kp)
				delete(vals, *kp)
			},
			"Clear_retains_capacity": func(t *rapid.T) {
				capBefore := cap(p.entries)
				p.Clear()
				clear(keys)
				clear(vals)
				proptest.Equal(t, "Clear retains cap", cap(p.entries), capBefore)
			},
		})
	})

	proptest.Check(t, "PriorityMap/Float64_NaN_deterministic_ordering", func(t *rapid.T) {
		special := rapid.SampledFrom([]float64{
			math.NaN(), math.Inf(-1), -1.0, math.Copysign(0, -1), 0.0, 1.0, math.Inf(1),
		})
		xs := rapid.SliceOfN(rapid.OneOf(special, rapid.Float64Range(-10, 10)), 0, 25).Draw(t, "xs")
		p := New[int, float64]()
		for i, x := range xs {
			p.Set(i, x)
		}

		var drained []float64
		for p.Len() > 0 {
			_, pr, _ := p.Pop()
			drained = append(drained, pr)
		}
		proptest.True(t, "drained sorted under cmp.Compare", slices.IsSortedFunc(drained, cmp.Compare[float64]))
		proptest.Equal(t, "drained count", len(drained), len(xs))
	})

	proptest.Check(t, "PriorityMap/MidIterationPanic_resets_bulk_flags", func(t *rapid.T) {
		n := rapid.IntRange(1, 10).Draw(t, "n")
		p := New[int, int]()
		for i := range n {
			p.Set(i, i*10)
		}
		proptest.Panics(t, "panic during SetAll", func() {
			p.SetAll(func(yield func(int, int) bool) {
				for k, pr := range p.All() {
					if !yield(k, pr) {
						return
					}
					panic("boom")
				}
			})
		})
		assertPriorityMapInvariants(t, p)
	})

	proptest.Check(t, "PriorityMap/Values_contract_and_self_SetAll", func(t *rapid.T) {
		n := rapid.IntRange(1, 10).Draw(t, "n")
		p := New[int, int]()
		for i := range n {
			p.Set(i, (i+1)*10)
		}
		count := 0
		for range p.Values() {
			count++
			break
		}
		proptest.Equal(t, "Values early break", count, 1)
		p.SetAll(func(yield func(int, int) bool) {
			for pr := range p.Values() {
				if !yield(pr, pr) {
					return
				}
			}
		})
		assertPriorityMapInvariants(t, p)
		proptest.Equal(t, "Len after Values SetAll", p.Len(), n*2)
	})
}

func TestPriorityMap_Complexity(t *testing.T) {
	const n = 50_000
	cmpFn, calls := proptest.CountingComparator(cmp.Compare[int])
	p := NewFunc[int](cmpFn, WithCapacity(n+16))
	for i := range n {
		p.Set(i, i*2)
	}
	log4N := int64(math.Ceil(math.Log2(float64(n+1)) / 2))

	*calls = 0
	p.Set(-1, -10)
	proptest.AssertCallsInRange(t, "Set_Insert_WorstCaseSiftUp", *calls, 1, log4N+1)

	*calls = 0
	p.Set(-1, n*10)
	proptest.AssertCallsInRange(t, "Set_Update_WorstCaseSiftDown", *calls, 1, 4*log4N+1)

	*calls = 0
	_, _, _ = p.Pop()
	proptest.AssertCallsInRange(t, "Pop_WorstCaseSiftDown", *calls, 1, 4*log4N+1)

	*calls = 0
	p.Delete(n / 2)
	proptest.AssertCallsInRange(t, "Delete_MidKey", *calls, 1, 4*log4N+1)

	var sinkK, sinkP int
	var sinkOK bool
	proptest.AssertZeroAllocs(t, "Get", func() { sinkP, sinkOK = p.Get(n / 4) })
	if !sinkOK {
		t.Fatal("expected Get hit")
	}
	proptest.AssertZeroAllocs(t, "Has", func() { sinkOK = p.Has(n / 4) })
	if !sinkOK {
		t.Fatal("expected Has hit")
	}
	proptest.AssertZeroAllocs(t, "Peek", func() { sinkK, sinkP, sinkOK = p.Peek() })
	if !sinkOK {
		t.Fatal("expected Peek hit")
	}
	i := 0
	proptest.AssertZeroAllocs(t, "Set_Update", func() {
		p.Set(i%1000, (i*17)%1000)
		i++
	})
	proptest.AssertZeroAllocsIter(t, "All_FullScan", func() int {
		sum, cnt := 0, 0
		for k, pr := range p.All() {
			sum += k + pr
			cnt++
		}
		sinkK = sum
		return cnt
	})
	proptest.AssertZeroAllocsIter(t, "Keys_FullScan", func() int {
		sum, cnt := 0, 0
		for k := range p.Keys() {
			sum += k
			cnt++
		}
		sinkK = sum
		return cnt
	})
	proptest.AssertZeroAllocsIter(t, "Values_FullScan", func() int {
		sum, cnt := 0, 0
		for pr := range p.Values() {
			sum += pr
			cnt++
		}
		sinkP = sum
		return cnt
	})
	proptest.AssertMaxAllocs(t, "GeometricGrowth_10k", 120, func() {
		g := New[int, int]()
		for j := range 10_000 {
			g.Set(j, j)
		}
	})
	_, _, _ = sinkK, sinkP, sinkOK
}

func TestPriorityMap_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sinkK, sinkP int
	var sinkOK bool
	proptest.AssertBigO(t, "PushPop", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		p := New[int, int](WithCapacity(n))
		for i := range n {
			p.Set(i, i)
		}
		return func(iters int) {
			for i := range iters {
				k, _, _ := p.Pop()
				p.Set(k, (i*97)%n)
			}
		}
	})

	proptest.AssertBigO(t, "SetUpdate", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		p := New[int, int](WithCapacity(n))
		for i := range n {
			p.Set(i, i)
		}
		return func(iters int) {
			for i := range iters {
				p.Set(i%n, (i*31)%n)
			}
		}
	})

	proptest.AssertBigO(t, "Get", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		p := New[int, int](WithCapacity(n))
		for i := range n {
			p.Set(i, i)
		}
		return func(iters int) {
			for i := range iters {
				sinkP, sinkOK = p.Get(i % n)
			}
		}
	})

	proptest.AssertBigO(t, "Peek", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		p := New[int, int](WithCapacity(n))
		for i := range n {
			p.Set(i, i)
		}
		return func(iters int) {
			for range iters {
				sinkK, sinkP, sinkOK = p.Peek()
			}
		}
	})
	_, _, _ = sinkK, sinkP, sinkOK
}

func TestPriorityMap_EqualPriorityAndDeleteFix(t *testing.T) {
	t.Parallel()
	var calls int
	p := NewFunc[int, int](func(a, b int) int {
		calls++
		return cmp.Compare(a, b)
	})
	for i := range 25 {
		p.Set(i, 5)
	}

	// Updating the root or an interior node to the exact same priority must
	// perform only 1 comparison.
	calls = 0
	p.Set(0, 5)
	if calls != 1 {
		t.Fatalf("equal-priority root Set made %d comparisons, want 1", calls)
	}
	calls = 0
	p.Set(10, 5)
	if calls != 1 {
		t.Fatalf("equal-priority interior Set made %d comparisons, want 1", calls)
	}

	// Pushing an equal priority should stop after 1 parent comparison.
	calls = 0
	p.Set(100, 5)
	if calls != 1 {
		t.Fatalf("equal-priority insert made %d comparisons, want 1", calls)
	}

	// Pop on equal priorities compares the 4 children (3 calls) plus 1 call
	// against item, then stops at the root without descending further.
	calls = 0
	if _, _, ok := p.Pop(); !ok {
		t.Fatal("expected non-empty Pop")
	}
	if calls != 4 {
		t.Fatalf("equal-priority Pop made %d comparisons, want 4", calls)
	}

	// Delete where the last element has strictly smaller priority than the
	// deleted slot's parent must sift up and preserve heap order.
	p3 := New[int, int]()
	p3.Set(0, 0)
	p3.Set(1, 100)
	p3.Set(2, 2)
	p3.Set(3, 3)
	p3.Set(4, 4)
	p3.Set(5, 101)
	p3.Set(6, 1)
	p3.Set(7, 102)
	p3.Set(8, 103)
	p3.Set(9, 104)
	p3.Set(10, 5)
	p3.Delete(5)
	prev := -1
	for p3.Len() > 0 {
		_, pr, _ := p3.Pop()
		if pr < prev {
			t.Fatalf("heap order broken after Delete: %d after %d", pr, prev)
		}
		prev = pr
	}
}
