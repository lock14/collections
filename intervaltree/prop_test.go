package intervaltree

import (
	"cmp"
	"math"
	"slices"
	"testing"

	"github.com/lock14/collections/comparator"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func checkNodeInvariants[K, V any](t *rapid.T, tr *Tree[K, V], n *node[K, V]) (int, int, K) {
	if n == nil {
		var zero K
		return 0, 0, zero
	}
	proptest.True(t, "start < end", tr.cmp(n.start, n.end) < 0)

	lh, lcnt, lmax := checkNodeInvariants(t, tr, n.left)
	rh, rcnt, rmax := checkNodeInvariants(t, tr, n.right)

	if n.left != nil {
		proptest.True(t, "BST left < node", tr.compareKey(n.left.start, n.left.end, n.start, n.end) < 0)
	}
	if n.right != nil {
		proptest.True(t, "BST right > node", tr.compareKey(n.right.start, n.right.end, n.start, n.end) > 0)
	}

	diff := lh - rh
	proptest.True(t, "AVL balance in [-1, 1]", diff >= -1 && diff <= 1)

	wantH := lh
	if rh > wantH {
		wantH = rh
	}
	proptest.Equal(t, "height accurate", n.height, wantH+1)

	wantMax := n.end
	if n.left != nil && tr.cmp(lmax, wantMax) > 0 {
		wantMax = lmax
	}
	if n.right != nil && tr.cmp(rmax, wantMax) > 0 {
		wantMax = rmax
	}
	proptest.True(t, "maxEnd accurate", tr.cmp(n.maxEnd, wantMax) == 0)

	return n.height, lcnt + rcnt + 1, n.maxEnd
}

func assertTreeInvariants[K, V any](t *rapid.T, tr *Tree[K, V]) {
	t.Helper()
	_, cnt, _ := checkNodeInvariants(t, tr, tr.root)
	proptest.Equal(t, "Len matches node count", tr.size, cnt)
}

func TestTree_Properties(t *testing.T) {
	t.Parallel()

	wOverlap := proptest.NewWitness(t, "overlap_hit", "overlap_miss")
	proptest.Check(t, "Tree/Differential_model_and_AVL_maxEnd", func(t *rapid.T) {
		tr := New[int, int]()
		type iv struct{ s, e int }
		model := make(map[iv]int)
		sortEntries := func(es []Entry[int, int]) {
			slices.SortFunc(es, func(a, b Entry[int, int]) int {
				if c := cmp.Compare(a.Start, b.Start); c != 0 {
					return c
				}
				return cmp.Compare(a.End, b.End)
			})
		}
		drawIv := func(t *rapid.T) (int, int) {
			s := rapid.IntRange(-20, 20).Draw(t, "s")
			e := s + rapid.IntRange(1, 15).Draw(t, "len")
			return s, e
		}

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertTreeInvariants(t, tr)
				proptest.Equal(t, "Len matches model", tr.Len(), len(model))
			},
			"Set": func(t *rapid.T) {
				s, e := drawIv(t)
				v := rapid.IntRange(-50, 50).Draw(t, "v")
				tr.Set(s, e, v)
				model[iv{s, e}] = v
			},
			"Delete": func(t *rapid.T) {
				s, e := drawIv(t)
				tr.Delete(s, e)
				delete(model, iv{s, e})
			},
			"Get_Has": func(t *rapid.T) {
				s, e := drawIv(t)
				got, ok := tr.Get(s, e)
				want, wOk := model[iv{s, e}]
				proptest.Equal(t, "Get ok", ok, wOk)
				proptest.Equal(t, "Get val", got, want)
				proptest.Equal(t, "Has matches", tr.Has(s, e), wOk)
			},
			"Overlapping_HasOverlap": func(t *rapid.T) {
				s, e := drawIv(t)
				got := slices.Collect(tr.Overlapping(s, e))
				var want []Entry[int, int]
				for k, v := range model {
					if k.s < e && k.e > s {
						want = append(want, Entry[int, int]{Start: k.s, End: k.e, Value: v})
					}
				}
				sortEntries(want)
				if len(want) > 0 {
					wOverlap.Hit("overlap_hit")
				} else {
					wOverlap.Hit("overlap_miss")
				}
				proptest.True(t, "Overlapping matches brute force", slices.Equal(got, want))
				proptest.Equal(t, "HasOverlap matches", tr.HasOverlap(s, e), len(want) > 0)
			},
			"Containing": func(t *rapid.T) {
				pt := rapid.IntRange(-25, 35).Draw(t, "pt")
				got := slices.Collect(tr.Containing(pt))
				var want []Entry[int, int]
				for k, v := range model {
					if k.s <= pt && pt < k.e {
						want = append(want, Entry[int, int]{Start: k.s, End: k.e, Value: v})
					}
				}
				sortEntries(want)
				proptest.True(t, "Containing matches brute force", slices.Equal(got, want))
			},
			"All": func(t *rapid.T) {
				got := slices.Collect(tr.All())
				var want []Entry[int, int]
				for k, v := range model {
					want = append(want, Entry[int, int]{Start: k.s, End: k.e, Value: v})
				}
				sortEntries(want)
				proptest.True(t, "All matches sorted model", slices.Equal(got, want))
			},
			"Clear": func(_ *rapid.T) {
				tr.Clear()
				clear(model)
			},
		})
	})
	wOverlap.Verify()

	proptest.Check(t, "Tree/ReverseComparator_isomorphism", func(t *rapid.T) {
		rev := comparator.Reverse(comparator.NaturalOrder[int]())
		fwdTr := New[int, int]()
		revTr := NewFunc[int, int](rev)

		n := rapid.IntRange(0, 30).Draw(t, "n")
		for i := range n {
			a := rapid.IntRange(-20, 20).Draw(t, "a")
			b := a + rapid.IntRange(1, 10).Draw(t, "len")
			fwdTr.Set(a, b, i)
			// Under reverse order, b < a, so [b, a) is valid.
			revTr.Set(b, a, i)
		}
		assertTreeInvariants(t, fwdTr)
		assertTreeInvariants(t, revTr)
		proptest.Equal(t, "Len matches", fwdTr.Len(), revTr.Len())

		fwdAll := slices.Collect(fwdTr.All())
		revAll := slices.Collect(revTr.All())
		proptest.Equal(t, "All length matches", len(fwdAll), len(revAll))
		for _, e := range fwdAll {
			got, ok := revTr.Get(e.End, e.Start)
			proptest.True(t, "rev Get ok", ok)
			proptest.Equal(t, "rev Get val", got, e.Value)
		}
	})

	proptest.Check(t, "Tree/Float64_NaN_and_signed_zero_ordering", func(t *rapid.T) {
		tr := New[float64, int]()
		special := []float64{
			math.NaN(), math.Inf(-1), -10.0, -1.0, math.Copysign(0, -1), 0.0, 1.0, 10.0, math.Inf(1),
		}
		var model []Entry[float64, int]
		n := rapid.IntRange(0, 25).Draw(t, "n")
		for i := range n {
			a := rapid.SampledFrom(special).Draw(t, "a")
			b := rapid.SampledFrom(special).Draw(t, "b")
			if cmp.Compare(a, b) < 0 {
				tr.Set(a, b, i)
				idx := slices.IndexFunc(model, func(e Entry[float64, int]) bool {
					return cmp.Compare(e.Start, a) == 0 && cmp.Compare(e.End, b) == 0
				})
				if idx >= 0 {
					model[idx].Value = i
				} else {
					model = append(model, Entry[float64, int]{Start: a, End: b, Value: i})
				}
			}
		}
		slices.SortFunc(model, func(x, y Entry[float64, int]) int {
			if c := cmp.Compare(x.Start, y.Start); c != 0 {
				return c
			}
			return cmp.Compare(x.End, y.End)
		})
		assertTreeInvariants(t, tr)
		proptest.Equal(t, "Len", tr.Len(), len(model))
		all := slices.Collect(tr.All())
		proptest.Equal(t, "len(All)", len(all), len(model))
		for i, want := range model {
			proptest.Equal(t, "Start", cmp.Compare(all[i].Start, want.Start), 0)
			proptest.Equal(t, "End", cmp.Compare(all[i].End, want.End), 0)
			proptest.Equal(t, "Value", all[i].Value, want.Value)
			gotV, ok := tr.Get(want.Start, want.End)
			proptest.True(t, "Get ok", ok)
			proptest.Equal(t, "Get val", gotV, want.Value)
		}
	})

	proptest.Check(t, "Tree/SameStart_different_End_tiebreaking", func(t *rapid.T) {
		tr := New[int, int]()
		start := rapid.IntRange(-10, 10).Draw(t, "start")
		ends := rapid.SliceOfN(rapid.IntRange(start+1, start+30), 1, 20).Draw(t, "ends")
		model := make(map[int]int, len(ends))
		for i, e := range ends {
			tr.Set(start, e, i)
			model[e] = i
		}
		wantEnds := make([]int, 0, len(model))
		for e := range model {
			wantEnds = append(wantEnds, e)
		}
		slices.Sort(wantEnds)
		assertTreeInvariants(t, tr)
		proptest.Equal(t, "Len", tr.Len(), len(wantEnds))
		all := slices.Collect(tr.All())
		proptest.Equal(t, "len(All)", len(all), len(wantEnds))
		for i, e := range wantEnds {
			proptest.Equal(t, "Start", all[i].Start, start)
			proptest.Equal(t, "End", all[i].End, e)
			proptest.Equal(t, "Value", all[i].Value, model[e])
		}
		proptest.AssertSeqContract(t, "All", tr.All(), true)
		proptest.AssertSeqContract(t, "Overlapping", tr.Overlapping(start, start+10), true)
		proptest.AssertSeqContract(t, "Containing", tr.Containing(start+5), true)
	})
}

func TestTree_Complexity(t *testing.T) {
	const n = 50_000
	cmpFn, calls := proptest.CountingComparator(cmp.Compare[int])
	tr := NewFunc[int, int](cmpFn)
	for i := range n {
		tr.Set(i*10, i*10+5, i)
	}
	logN := int64(math.Log2(float64(n + 1)))
	if h := nodeHeight(tr.root); h > 25 {
		t.Fatalf("AVL height %d exceeds 25 for N=%d", h, n)
	}

	*calls = 0
	_, _ = tr.Get(250000, 250005)
	proptest.AssertCallsInRange(t, "Get", *calls, 1, 4*logN+4)

	*calls = 0
	tr.Set(250006, 250009, -1)
	proptest.AssertCallsInRange(t, "Set_Insert", *calls, 1, 12*logN+12)

	*calls = 0
	tr.Delete(250006, 250009)
	proptest.AssertCallsInRange(t, "Delete", *calls, 1, 12*logN+12)

	*calls = 0
	_ = tr.HasOverlap(250005, 250010)
	proptest.AssertCallsInRange(t, "HasOverlap_Disjoint", *calls, 1, 8*logN+8)

	*calls = 0
	_ = tr.HasOverlap(250000, 250005)
	proptest.AssertCallsInRange(t, "HasOverlap_Hit", *calls, 1, 8*logN+8)

	*calls = 0
	for range tr.Overlapping(250000, 250005) {
	}
	proptest.AssertCallsInRange(t, "Overlapping_SingleHit", *calls, 1, 10*logN+10)

	*calls = 0
	for range tr.Containing(250002) {
	}
	proptest.AssertCallsInRange(t, "Containing_SingleHit", *calls, 1, 10*logN+10)

	var sinkVal int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Get_ZeroAllocs", func() { sinkVal, sinkBool = tr.Get(250000, 250005) })
	if !sinkBool {
		t.Fatal("expected Get(250000, 250005) hit")
	}
	proptest.AssertZeroAllocs(t, "Has_ZeroAllocs", func() { sinkBool = tr.Has(250000, 250005) })
	if !sinkBool {
		t.Fatal("expected Has(250000, 250005) hit")
	}
	proptest.AssertZeroAllocs(t, "HasOverlap_Hit_ZeroAllocs", func() { sinkBool = tr.HasOverlap(250000, 250005) })
	if !sinkBool {
		t.Fatal("expected HasOverlap hit")
	}
	proptest.AssertZeroAllocs(t, "HasOverlap_Disjoint_ZeroAllocs", func() { sinkBool = tr.HasOverlap(250005, 250010) })
	if sinkBool {
		t.Fatal("expected HasOverlap disjoint miss")
	}
	proptest.AssertZeroAllocsIter(t, "Overlapping_SingleHit_Iter", func() int {
		cnt := 0
		for e := range tr.Overlapping(250000, 250005) {
			sinkVal = e.Value
			cnt++
		}
		return cnt
	})
	proptest.AssertZeroAllocsIter(t, "Containing_SingleHit_Iter", func() int {
		cnt := 0
		for e := range tr.Containing(250002) {
			sinkVal = e.Value
			cnt++
		}
		return cnt
	})
	proptest.AssertZeroAllocsIter(t, "All_FullScan_Iter", func() int {
		sum, cnt := 0, 0
		for e := range tr.All() {
			sum += e.Value
			cnt++
		}
		sinkVal = sum
		return cnt
	})
	_, _ = sinkVal, sinkBool
}

func TestTree_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sinkVal int
	var sinkBool bool
	proptest.AssertBigO(t, "Overlapping", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		tr := New[int, int]()
		for i := range n {
			tr.Set(i*10, i*10+5, i)
		}
		return func(iters int) {
			for i := range iters {
				s := (i % n) * 10
				for e := range tr.Overlapping(s, s+5) {
					sinkVal = e.Value
				}
			}
		}
	})

	proptest.AssertBigO(t, "HasOverlap", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		tr := New[int, int]()
		for i := range n {
			tr.Set(i*10, i*10+5, i)
		}
		return func(iters int) {
			for i := range iters {
				s := (i % n) * 10
				sinkBool = tr.HasOverlap(s+5, s+10)
			}
		}
	})

	proptest.AssertBigO(t, "Containing", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		tr := New[int, int]()
		for i := range n {
			tr.Set(i*10, i*10+5, i)
		}
		return func(iters int) {
			for i := range iters {
				for e := range tr.Containing((i%n)*10 + 2) {
					sinkVal = e.Value
				}
			}
		}
	})

	proptest.AssertBigO(t, "Get", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		tr := New[int, int]()
		for i := range n {
			tr.Set(i*10, i*10+5, i)
		}
		return func(iters int) {
			for i := range iters {
				s := (i % n) * 10
				sinkVal, sinkBool = tr.Get(s, s+5)
			}
		}
	})
	_, _ = sinkVal, sinkBool
}

func checkIntervalAVLTest(t testing.TB, n *node[int, int]) (int, int, int) {
	t.Helper()
	if n == nil {
		return 0, 0, 0
	}
	if n.start >= n.end {
		t.Fatalf("invalid interval [%d,%d)", n.start, n.end)
	}
	lh, lc, lmax := checkIntervalAVLTest(t, n.left)
	rh, rc, rmax := checkIntervalAVLTest(t, n.right)
	if lh-rh < -1 || lh-rh > 1 {
		t.Fatalf("AVL balance out of range: %d", lh-rh)
	}
	wantMax := n.end
	if n.left != nil && lmax > wantMax {
		wantMax = lmax
	}
	if n.right != nil && rmax > wantMax {
		wantMax = rmax
	}
	if n.height != max(lh, rh)+1 || n.maxEnd != wantMax {
		t.Fatal("invalid node height or maxEnd")
	}
	return n.height, lc + rc + 1, n.maxEnd
}

func intervalTreeFuzzSeeds() [][]byte {
	return [][]byte{
		{0, 5, 3, 0, 2, 10, 2, 4, 4, 3, 6, 1, 5, 3},
		{0, 0, 1, 0, 1, 1, 1, 0, 1, 0, 2, 1, 4, 0, 0},
	}
}

func runIntervalTreeFuzzScript(t *testing.T, script []byte, opsSeen *[5]bool) {
	t.Helper()
	if len(script) > 256 {
		script = script[:256]
	}
	type iv struct{ s, e int }
	tr := New[int, int]()
	model := make(map[iv]int)
	sortEntries := func(es []Entry[int, int]) {
		slices.SortFunc(es, func(a, b Entry[int, int]) int {
			if c := cmp.Compare(a.Start, b.Start); c != 0 {
				return c
			}
			return cmp.Compare(a.End, b.End)
		})
	}
	ops := 0
	for i := 0; i+2 < len(script) && ops < 64; ops++ {
		op := script[i] % 5
		if opsSeen != nil {
			opsSeen[op] = true
		}
		s := int(script[i+1]%40) - 20
		e := s + int(script[i+2]%15) + 1
		i += 3
		switch op {
		case 0:
			tr.Set(s, e, ops)
			model[iv{s, e}] = ops
		case 1:
			tr.Delete(s, e)
			delete(model, iv{s, e})
		case 2:
			got := slices.Collect(tr.Overlapping(s, e))
			var want []Entry[int, int]
			for k, v := range model {
				if k.s < e && k.e > s {
					want = append(want, Entry[int, int]{Start: k.s, End: k.e, Value: v})
				}
			}
			sortEntries(want)
			if !slices.Equal(got, want) || tr.HasOverlap(s, e) != (len(want) > 0) {
				t.Fatalf("Overlapping mismatch for [%d,%d)", s, e)
			}
		case 3:
			got := slices.Collect(tr.Containing(s))
			var want []Entry[int, int]
			for k, v := range model {
				if k.s <= s && s < k.e {
					want = append(want, Entry[int, int]{Start: k.s, End: k.e, Value: v})
				}
			}
			sortEntries(want)
			if !slices.Equal(got, want) {
				t.Fatalf("Containing mismatch for %d", s)
			}
		case 4:
			tr.Clear()
			clear(model)
		}
		_, cnt, _ := checkIntervalAVLTest(t, tr.root)
		if cnt != len(model) || tr.Len() != len(model) {
			t.Fatalf("size mismatch: cnt=%d Len=%d model=%d", cnt, tr.Len(), len(model))
		}
	}
}

func FuzzIntervalTree(f *testing.F) {
	for _, s := range intervalTreeFuzzSeeds() {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, script []byte) {
		runIntervalTreeFuzzScript(t, script, nil)
	})
}

func TestFuzzIntervalTree_SeedsCoverAllOpcodes(t *testing.T) {
	t.Parallel()
	var seen [5]bool
	for _, s := range intervalTreeFuzzSeeds() {
		runIntervalTreeFuzzScript(t, s, &seen)
	}
	for op, ok := range seen {
		if !ok {
			t.Fatalf("FuzzIntervalTree seed corpus missed opcode %d", op)
		}
	}
}
