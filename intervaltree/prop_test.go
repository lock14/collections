package intervaltree

import (
	"cmp"
	"math"
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func checkLeafInvariants[K, V any](t *rapid.T, tr *Tree[K, V], lf *leafNode[K, V], isRoot bool) (int, K) {
	if isRoot {
		proptest.True(t, "root leaf count in [1, maxEntries]", lf.count >= 1 && lf.count <= maxEntries)
	} else {
		proptest.True(t, "leaf count in [minEntries, maxEntries]", lf.count >= minEntries && lf.count <= maxEntries)
	}
	wantMax := lf.ends[0]
	for i := range lf.count {
		proptest.True(t, "start < end", tr.cmp(lf.starts[i], lf.ends[i]) < 0)
		if i > 0 {
			proptest.True(t, "strict leaf order", tr.compareKey(lf.starts[i-1], lf.ends[i-1], lf.starts[i], lf.ends[i]) < 0)
		}
		if tr.cmp(lf.ends[i], wantMax) > 0 {
			wantMax = lf.ends[i]
		}
	}
	proptest.True(t, "leaf maxEnd accurate", tr.cmp(lf.maxEnd, wantMax) == 0)
	return lf.count, lf.maxEnd
}

func checkBranchInvariants[K, V any](t *rapid.T, tr *Tree[K, V], b *branchNode[K, V], isRoot bool) (int, int, K) {
	if isRoot {
		proptest.True(t, "root branch count in [2, maxChildren]", b.count >= 2 && b.count <= maxChildren)
	} else {
		proptest.True(t, "branch count in [minChildren, maxChildren]", b.count >= minChildren && b.count <= maxChildren)
	}
	proptest.True(t, "branch height >= 1", b.height >= 1)
	total := 0
	var wantMax K
	var prevFirstS, prevFirstE K
	for i := range b.count {
		var childMax K
		var childCount int
		var fS, fE K
		if b.height == 1 {
			lf := b.leaves[i]
			proptest.True(t, "non-nil leaf", lf != nil)
			proptest.True(t, "nil branch slot at height 1", b.children[i] == nil)
			childCount, childMax = checkLeafInvariants(t, tr, lf, false)
			fS, fE = lf.starts[0], lf.ends[0]
		} else {
			ch := b.children[i]
			proptest.True(t, "non-nil child branch", ch != nil)
			proptest.True(t, "nil leaf slot at height >= 2", b.leaves[i] == nil)
			proptest.Equal(t, "child height consistent", ch.height, b.height-1)
			var chH int
			chH, childCount, childMax = checkBranchInvariants(t, tr, ch, false)
			proptest.Equal(t, "subtree height matches", chH, b.height-1)
			fS, fE = ch.firstStart[0], ch.firstEnd[0]
		}
		proptest.True(t, "firstStart accurate", tr.cmp(b.firstStart[i], fS) == 0)
		proptest.True(t, "firstEnd accurate", tr.cmp(b.firstEnd[i], fE) == 0)
		proptest.True(t, "childMaxEnd accurate", tr.cmp(b.childMaxEnd[i], childMax) == 0)
		if i > 0 {
			proptest.True(t, "strict child separation", tr.compareKey(prevFirstS, prevFirstE, fS, fE) < 0)
		}
		prevFirstS, prevFirstE = fS, fE
		if i == 0 || tr.cmp(childMax, wantMax) > 0 {
			wantMax = childMax
		}
		total += childCount
	}
	for i := b.count; i < maxChildren; i++ {
		proptest.True(t, "tail leaf nil", b.leaves[i] == nil)
		proptest.True(t, "tail child nil", b.children[i] == nil)
	}
	proptest.True(t, "branch maxEnd accurate", tr.cmp(b.maxEnd, wantMax) == 0)
	return b.height, total, b.maxEnd
}

func assertTreeInvariants[K, V any](t *rapid.T, tr *Tree[K, V]) {
	t.Helper()
	if tr.size == 0 {
		proptest.True(t, "empty rootLeaf nil", tr.rootLeaf == nil)
		proptest.True(t, "empty rootBranch nil", tr.rootBranch == nil)
		return
	}
	proptest.True(t, "rootLeaf and rootBranch mutually exclusive", (tr.rootLeaf == nil) != (tr.rootBranch == nil))
	var cnt int
	if tr.rootLeaf != nil {
		cnt, _ = checkLeafInvariants(t, tr, tr.rootLeaf, true)
	} else {
		_, cnt, _ = checkBranchInvariants(t, tr, tr.rootBranch, true)
	}
	proptest.Equal(t, "Len matches entry count", tr.size, cnt)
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
		rev := func(a, b int) int { return cmp.Compare(b, a) }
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
	if h := tr.treeHeight(); h > 6 {
		t.Fatalf("B+ tree height %d exceeds 6 for N=%d", h, n)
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

func checkIntervalBTreeLeaf[K, V any](t testing.TB, tr *Tree[K, V], lf *leafNode[K, V], isRoot bool) (int, K) {
	t.Helper()
	minAllowed := minEntries
	if isRoot {
		minAllowed = 1
	}
	if lf.count < minAllowed || lf.count > maxEntries {
		t.Fatalf("leaf count %d outside [%d, %d]", lf.count, minAllowed, maxEntries)
	}
	wantMax := lf.ends[0]
	for i := range lf.count {
		if tr.cmp(lf.starts[i], lf.ends[i]) >= 0 {
			t.Fatalf("invalid interval at slot %d", i)
		}
		if i > 0 && tr.compareKey(lf.starts[i-1], lf.ends[i-1], lf.starts[i], lf.ends[i]) >= 0 {
			t.Fatalf("leaf out of order at slot %d", i)
		}
		if tr.cmp(lf.ends[i], wantMax) > 0 {
			wantMax = lf.ends[i]
		}
	}
	if tr.cmp(lf.maxEnd, wantMax) != 0 {
		t.Fatal("invalid leaf maxEnd")
	}
	return lf.count, lf.maxEnd
}

func checkIntervalBTreeBranch[K, V any](t testing.TB, tr *Tree[K, V], b *branchNode[K, V], isRoot bool) (int, K) {
	t.Helper()
	minAllowed := minChildren
	if isRoot {
		minAllowed = 2
	}
	if b.count < minAllowed || b.count > maxChildren {
		t.Fatalf("branch count %d outside [%d, %d]", b.count, minAllowed, maxChildren)
	}
	if b.height < 1 {
		t.Fatalf("invalid branch height %d", b.height)
	}
	total := 0
	var wantMax K
	var prevS, prevE K
	for i := range b.count {
		var childCnt int
		var childMax, fS, fE K
		if b.height == 1 {
			lf := b.leaves[i]
			if lf == nil || b.children[i] != nil {
				t.Fatalf("invalid leaf/branch pointers at height 1 slot %d", i)
			}
			childCnt, childMax = checkIntervalBTreeLeaf(t, tr, lf, false)
			fS, fE = lf.starts[0], lf.ends[0]
		} else {
			ch := b.children[i]
			if ch == nil || b.leaves[i] != nil || ch.height != b.height-1 {
				t.Fatalf("invalid child branch at height %d slot %d", b.height, i)
			}
			childCnt, childMax = checkIntervalBTreeBranch(t, tr, ch, false)
			fS, fE = ch.firstStart[0], ch.firstEnd[0]
		}
		if tr.cmp(b.firstStart[i], fS) != 0 || tr.cmp(b.firstEnd[i], fE) != 0 || tr.cmp(b.childMaxEnd[i], childMax) != 0 {
			t.Fatalf("branch metadata mismatch at slot %d", i)
		}
		if i > 0 && tr.compareKey(prevS, prevE, fS, fE) >= 0 {
			t.Fatalf("branch children out of order at slot %d", i)
		}
		prevS, prevE = fS, fE
		if i == 0 || tr.cmp(childMax, wantMax) > 0 {
			wantMax = childMax
		}
		total += childCnt
	}
	for i := b.count; i < maxChildren; i++ {
		if b.leaves[i] != nil || b.children[i] != nil {
			t.Fatalf("non-nil tail pointer at slot %d", i)
		}
	}
	if tr.cmp(b.maxEnd, wantMax) != 0 {
		t.Fatal("invalid branch maxEnd")
	}
	return total, b.maxEnd
}

func checkIntervalTreeTest[K, V any](t testing.TB, tr *Tree[K, V]) int {
	t.Helper()
	if tr.size == 0 {
		if tr.rootLeaf != nil || tr.rootBranch != nil {
			t.Fatal("empty tree has non-nil root")
		}
		return 0
	}
	if (tr.rootLeaf == nil) == (tr.rootBranch == nil) {
		t.Fatal("rootLeaf and rootBranch must be mutually exclusive")
	}
	var cnt int
	if tr.rootLeaf != nil {
		cnt, _ = checkIntervalBTreeLeaf(t, tr, tr.rootLeaf, true)
	} else {
		cnt, _ = checkIntervalBTreeBranch(t, tr, tr.rootBranch, true)
	}
	if cnt != tr.size {
		t.Fatalf("tree size mismatch: cnt=%d size=%d", cnt, tr.size)
	}
	return cnt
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
		cnt := checkIntervalTreeTest(t, tr)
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
