package btree

import (
	"cmp"
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

type fatalReporter interface {
	Helper()
	Fatal(args ...any)
	Fatalf(format string, args ...any)
}

func checkLeafInvariants[K comparable, V comparable](t fatalReporter, tr *Tree[K, V], lf *leafNode[K, V], isRoot bool) int {
	t.Helper()
	minAllowed := minLeaf
	if isRoot {
		minAllowed = 1
	}
	if lf.count < minAllowed || lf.count > maxLeaf {
		t.Fatalf("leaf count %d outside [%d, %d]", lf.count, minAllowed, maxLeaf)
	}
	for i := 1; i < lf.count; i++ {
		if tr.cmp(lf.keys[i-1], lf.keys[i]) >= 0 {
			t.Fatalf("leaf keys out of order at %d", i)
		}
	}
	var zeroK K
	var zeroV V
	for i := lf.count; i < maxLeaf; i++ {
		if lf.keys[i] != zeroK || lf.vals[i] != zeroV {
			t.Fatalf("non-zero tail slot at leaf index %d", i)
		}
	}
	return lf.count
}

func checkBranchInvariants[K comparable, V comparable](t fatalReporter, tr *Tree[K, V], b *branchNode[K, V], isRoot bool) int {
	t.Helper()
	minAllowed := minBranch
	if isRoot {
		minAllowed = 2
	}
	if b.count < minAllowed || b.count > maxBranch {
		t.Fatalf("branch count %d outside [%d, %d]", b.count, minAllowed, maxBranch)
	}
	if b.height < 1 {
		t.Fatalf("invalid branch height %d", b.height)
	}
	total := 0
	var zeroK K
	for i := range b.count {
		var fk K
		if b.height == 1 {
			lf := b.leaves[i]
			if lf == nil || b.children[i] != nil {
				t.Fatalf("invalid leaf/child pointers at height 1 slot %d", i)
			}
			total += checkLeafInvariants(t, tr, lf, false)
			fk = lf.keys[0]
		} else {
			ch := b.children[i]
			if ch == nil || b.leaves[i] != nil || ch.height != b.height-1 {
				t.Fatalf("invalid child branch at height %d slot %d", b.height, i)
			}
			total += checkBranchInvariants(t, tr, ch, false)
			fk = ch.firstKey[0]
		}
		if tr.cmp(b.firstKey[i], fk) != 0 {
			t.Fatalf("firstKey mismatch at slot %d", i)
		}
		if i > 0 && tr.cmp(b.firstKey[i-1], b.firstKey[i]) >= 0 {
			t.Fatalf("firstKey out of order at slot %d", i)
		}
	}
	for i := b.count; i < maxBranch; i++ {
		if b.firstKey[i] != zeroK || b.leaves[i] != nil || b.children[i] != nil {
			t.Fatalf("non-zero tail slot at branch index %d", i)
		}
	}
	return total
}

func assertInvariants[K comparable, V comparable](t fatalReporter, tr *Tree[K, V]) {
	t.Helper()
	if tr.size == 0 {
		if tr.rootLeaf != nil || tr.rootBranch != nil {
			t.Fatal("empty tree must have nil roots")
		}
		return
	}
	if (tr.rootLeaf == nil) == (tr.rootBranch == nil) {
		t.Fatal("rootLeaf and rootBranch must be mutually exclusive")
	}
	var cnt int
	if tr.rootLeaf != nil {
		cnt = checkLeafInvariants(t, tr, tr.rootLeaf, true)
	} else {
		cnt = checkBranchInvariants(t, tr, tr.rootBranch, true)
	}
	if cnt != tr.size {
		t.Fatalf("size mismatch: cnt=%d size=%d", cnt, tr.size)
	}
}

func TestTree_MultiLevelSplitsRebalanceAndPop(t *testing.T) {
	t.Parallel()

	// Exercise ascending, descending, and interleaved inserts through height >= 3
	// so both split branches (idx < min and idx >= min) run on leaves & branches.
	for _, mode := range []string{"asc", "desc", "interleaved"} {
		tr := NewFunc[int, int](cmp.Compare[int])
		const count = 4500
		for i := range count {
			var k int
			switch mode {
			case "asc":
				k = i * 2
			case "desc":
				k = (count - 1 - i) * 2
			default:
				if i%2 == 0 {
					k = (i / 2) * 2
				} else {
					k = (count - 1 - i/2) * 2
				}
			}
			tr.Set(k, k+1)
		}
		assertInvariants(t, &tr)
		if tr.rootBranch == nil || tr.rootBranch.height < 2 {
			t.Fatalf("%s: expected multi-level branch height >= 2", mode)
		}

		// Delete from middle, right, and left to cover all borrow/merge branches.
		for i := 0; i < count; i += 3 {
			tr.Delete(i * 2)
		}
		assertInvariants(t, &tr)
		for i := count - 1; i >= count/2; i-- {
			tr.Delete(i * 2)
		}
		assertInvariants(t, &tr)
		for i := 0; i < count/2; i++ {
			tr.Delete(i * 2)
		}
		assertInvariants(t, &tr)
		if tr.Len() != 0 {
			t.Fatalf("%s: expected empty tree, got %d", mode, tr.Len())
		}
	}

	// Single-descent PopFirst and PopLast drains through height >= 3.
	tr := NewFunc[int, int](cmp.Compare[int])
	const popN = 4500
	for i := range popN {
		tr.Set(i, i*10)
	}
	for i := range popN {
		k, v, ok := tr.PopFirst()
		if !ok || k != i || v != i*10 {
			t.Fatalf("PopFirst[%d] = (%d, %d, %v)", i, k, v, ok)
		}
	}
	assertInvariants(t, &tr)
	if _, _, ok := tr.PopFirst(); ok {
		t.Fatal("expected PopFirst false on empty tree")
	}

	for i := range popN {
		tr.Set(i, i*10)
	}
	for i := popN - 1; i >= 0; i-- {
		k, v, ok := tr.PopLast()
		if !ok || k != i || v != i*10 {
			t.Fatalf("PopLast[%d] = (%d, %d, %v)", i, k, v, ok)
		}
	}
	assertInvariants(t, &tr)
	if _, _, ok := tr.PopLast(); ok {
		t.Fatal("expected PopLast false on empty tree")
	}

	// Proximity queries across leaf boundaries and missing ends.
	for i := range 200 {
		tr.Set(i*10, i)
	}
	for _, k := range []int{-5, 0, 5, 310, 315, 1990, 2000} {
		tr.Lower(k)
		tr.Floor(k)
		tr.Ceiling(k)
		tr.Higher(k)
	}
	if _, _, ok := tr.Lower(0); ok {
		t.Fatal("expected no Lower(0)")
	}
	if _, _, ok := tr.Floor(-1); ok {
		t.Fatal("expected no Floor(-1)")
	}
	if _, _, ok := tr.Ceiling(2000); ok {
		t.Fatal("expected no Ceiling(2000)")
	}
	if _, _, ok := tr.Higher(1990); ok {
		t.Fatal("expected no Higher(1990)")
	}
	// Exact leaf-boundary Ceiling/Higher/Lower checks.
	for i := 1; i < 200; i++ {
		if k, _, ok := tr.Lower(i * 10); !ok || k != (i-1)*10 {
			t.Fatalf("Lower(%d) = (%d, %v)", i*10, k, ok)
		}
		if k, _, ok := tr.Higher((i - 1) * 10); !ok || k != i*10 {
			t.Fatalf("Higher(%d) = (%d, %v)", (i-1)*10, k, ok)
		}
		if k, _, ok := tr.Ceiling(i*10 - 1); !ok || k != i*10 {
			t.Fatalf("Ceiling(%d) = (%d, %v)", i*10-1, k, ok)
		}
	}

	// Early break on every iterator family (leaf and multi-level).
	for _, name := range []string{"All", "Keys", "Values", "Backward", "BackwardKeys", "BackwardValues", "From", "To", "Between", "FromKeys", "ToKeys", "BetweenKeys"} {
		n := 0
		switch name {
		case "All":
			for range tr.All() {
				n++
				break
			}
		case "Keys":
			for range tr.Keys() {
				n++
				break
			}
		case "Values":
			for range tr.Values() {
				n++
				break
			}
		case "Backward":
			for range tr.Backward() {
				n++
				break
			}
		case "BackwardKeys":
			for range tr.BackwardKeys() {
				n++
				break
			}
		case "BackwardValues":
			for range tr.BackwardValues() {
				n++
				break
			}
		case "From":
			for range tr.From(100) {
				n++
				break
			}
		case "To":
			for range tr.To(1000) {
				n++
				break
			}
		case "Between":
			for range tr.Between(100, 1000) {
				n++
				break
			}
		case "FromKeys":
			for range tr.FromKeys(100) {
				n++
				break
			}
		case "ToKeys":
			for range tr.ToKeys(1000) {
				n++
				break
			}
		case "BetweenKeys":
			for range tr.BetweenKeys(100, 1000) {
				n++
				break
			}
		}
		if n != 1 {
			t.Fatalf("%s early break count = %d, want 1", name, n)
		}
	}
	tr.Clear()
	assertInvariants(t, &tr)
}

func TestTree_AccessorsAndSingleLeaf(t *testing.T) {
	t.Parallel()
	var zero Tree[int, int]
	if zero.HasComparator() {
		t.Fatal("zero tree must not have comparator")
	}
	if zero.Has(1) {
		t.Fatal("zero tree must not contain keys")
	}
	if _, _, ok := zero.First(); ok {
		t.Fatal("zero tree First must be false")
	}
	if _, _, ok := zero.Last(); ok {
		t.Fatal("zero tree Last must be false")
	}

	tr := NewFunc[int, int](cmp.Compare[int])
	if !tr.HasComparator() {
		t.Fatal("initialized tree must have comparator")
	}
	for i := range 10 {
		tr.Set(i*2, i)
	}
	if !tr.Has(4) || tr.Has(5) {
		t.Fatal("single-leaf Has mismatch")
	}
	if k, v, ok := tr.First(); !ok || k != 0 || v != 0 {
		t.Fatalf("single-leaf First = (%d, %d, %v)", k, v, ok)
	}
	if k, v, ok := tr.Last(); !ok || k != 18 || v != 9 {
		t.Fatalf("single-leaf Last = (%d, %d, %v)", k, v, ok)
	}
	if got := len(slices.Collect(tr.FromKeys(6))); got != 7 {
		t.Fatalf("single-leaf FromKeys = %d, want 7", got)
	}
	if got := len(slices.Collect(tr.ToKeys(6))); got != 3 {
		t.Fatalf("single-leaf ToKeys = %d, want 3", got)
	}
	if got := len(slices.Collect(tr.BetweenKeys(4, 10))); got != 3 {
		t.Fatalf("single-leaf BetweenKeys = %d, want 3", got)
	}

	// Multi-level First/Last/Has through height >= 3.
	for i := range 2000 {
		tr.Set(i*2, i)
	}
	if k, v, ok := tr.First(); !ok || k != 0 || v != 0 {
		t.Fatalf("multi-level First = (%d, %d, %v)", k, v, ok)
	}
	if k, v, ok := tr.Last(); !ok || k != 3998 || v != 1999 {
		t.Fatalf("multi-level Last = (%d, %d, %v)", k, v, ok)
	}
	if !tr.Has(2000) || tr.Has(2001) {
		t.Fatal("multi-level Has mismatch")
	}
}

func TestTree_Properties(t *testing.T) {
	t.Parallel()
	proptest.Check(t, "btree/Stateful_model", func(t *rapid.T) {
		tr := NewFunc[int, int](cmp.Compare[int])
		model := make(map[int]int)
		keyGen := rapid.IntRange(-80, 80)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertInvariants(t, &tr)
				proptest.Equal(t, "Len", tr.Len(), len(model))
			},
			"Set": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				v := rapid.IntRange(-50, 50).Draw(t, "v")
				tr.Set(k, v)
				model[k] = v
			},
			"Delete": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				tr.Delete(k)
				delete(model, k)
			},
			"PopFirst": func(t *rapid.T) {
				gotK, gotV, ok := tr.PopFirst()
				if len(model) == 0 {
					proptest.False(t, "empty PopFirst", ok)
					return
				}
				keys := sortedKeys(model)
				proptest.True(t, "PopFirst ok", ok)
				proptest.Equal(t, "PopFirst k", gotK, keys[0])
				proptest.Equal(t, "PopFirst v", gotV, model[keys[0]])
				delete(model, keys[0])
			},
			"PopLast": func(t *rapid.T) {
				gotK, gotV, ok := tr.PopLast()
				if len(model) == 0 {
					proptest.False(t, "empty PopLast", ok)
					return
				}
				keys := sortedKeys(model)
				last := keys[len(keys)-1]
				proptest.True(t, "PopLast ok", ok)
				proptest.Equal(t, "PopLast k", gotK, last)
				proptest.Equal(t, "PopLast v", gotV, model[last])
				delete(model, last)
			},
			"Get": func(t *rapid.T) {
				k := keyGen.Draw(t, "k")
				gotV, gotOK := tr.Get(k)
				wantV, wantOK := model[k]
				proptest.Equal(t, "Get ok", gotOK, wantOK)
				proptest.Equal(t, "Get v", gotV, wantV)
			},
			"Clear": func(_ *rapid.T) {
				tr.Clear()
				clear(model)
			},
		})
	})
}

func sortedKeys(m map[int]int) []int {
	ks := make([]int, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	return ks
}
