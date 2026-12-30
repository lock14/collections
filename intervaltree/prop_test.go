package intervaltree

import (
	"cmp"
	"slices"
	"testing"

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

	proptest.Check(t, "Tree/Differential_model_and_AVL_maxEnd", func(t *rapid.T) {
		tr := New[int, int]()
		type iv struct{ s, e int }
		model := make(map[iv]int)

		steps := rapid.IntRange(0, 120).Draw(t, "steps")
		for range steps {
			op := rapid.IntRange(0, 4).Draw(t, "op")
			s := rapid.IntRange(-20, 20).Draw(t, "s")
			e := s + rapid.IntRange(1, 15).Draw(t, "len")
			switch op {
			case 0, 1: // Set
				v := rapid.IntRange(-50, 50).Draw(t, "v")
				tr.Set(s, e, v)
				model[iv{s, e}] = v
			case 2: // Delete
				tr.Delete(s, e)
				delete(model, iv{s, e})
			case 3: // Overlapping & HasOverlap
				got := slices.Collect(tr.Overlapping(s, e))
				var want []Entry[int, int]
				for k, v := range model {
					if k.s < e && k.e > s {
						want = append(want, Entry[int, int]{Start: k.s, End: k.e, Value: v})
					}
				}
				slices.SortFunc(want, func(a, b Entry[int, int]) int {
					if c := cmp.Compare(a.Start, b.Start); c != 0 {
						return c
					}
					return cmp.Compare(a.End, b.End)
				})
				proptest.True(t, "Overlapping matches brute force", slices.Equal(got, want))
				proptest.Equal(t, "HasOverlap matches", tr.HasOverlap(s, e), len(want) > 0)
			case 4: // Containing & rare Clear
				if rapid.IntRange(0, 12).Draw(t, "clearChance") == 0 {
					tr.Clear()
					clear(model)
				} else {
					pt := rapid.IntRange(-25, 35).Draw(t, "pt")
					got := slices.Collect(tr.Containing(pt))
					var want []Entry[int, int]
					for k, v := range model {
						if k.s <= pt && pt < k.e {
							want = append(want, Entry[int, int]{Start: k.s, End: k.e, Value: v})
						}
					}
					slices.SortFunc(want, func(a, b Entry[int, int]) int {
						if c := cmp.Compare(a.Start, b.Start); c != 0 {
							return c
						}
						return cmp.Compare(a.End, b.End)
					})
					proptest.True(t, "Containing matches brute force", slices.Equal(got, want))
				}
			}
			proptest.Equal(t, "Len matches model", tr.Len(), len(model))
			assertTreeInvariants(t, tr)
		}
	})
}

func TestTree_Complexity(t *testing.T) {
	const n = 50000
	tr := New[int, int]()
	for i := range n {
		tr.Set(i*10, i*10+5, i)
	}

	if allocs := testing.AllocsPerRun(200, func() {
		_, _ = tr.Get(250000, 250005)
	}); allocs != 0 {
		t.Fatalf("Get allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		_ = tr.Has(250000, 250005)
	}); allocs != 0 {
		t.Fatalf("Has allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		_ = tr.HasOverlap(250005, 250010)
	}); allocs != 0 {
		t.Fatalf("HasOverlap allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		for range tr.Overlapping(250000, 250005) {
			break
		}
	}); allocs != 0 {
		t.Fatalf("Overlapping early break allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		for range tr.Containing(250002) {
			break
		}
	}); allocs != 0 {
		t.Fatalf("Containing early break allocated %.2f allocs/op, want 0", allocs)
	}

	// Verify AVL height stays strictly O(log n) at N = 50,000.
	if h := nodeHeight(tr.root); h > 25 {
		t.Fatalf("AVL height %d exceeds 25 for N=%d", h, n)
	}
}

func TestTree_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	proptest.AssertBigO(t, "IntervalTree.Overlapping", proptest.BigOLogN, []int{1024, 4096, 16384, 65536}, func(n int) func(iters int) {
		tr := New[int, int]()
		for i := range n {
			tr.Set(i*10, i*10+5, i)
		}
		return func(iters int) {
			for i := range iters {
				s := (i % n) * 10
				for range tr.Overlapping(s, s+5) {
				}
			}
		}
	})
}
