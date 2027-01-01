package intervaltree

import (
	"slices"
	"testing"
)

func TestTree_ConstructorsAndPanics(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		fn        func()
		wantPanic bool
	}{
		{name: "New default", fn: func() { _ = New[int, string]() }},
		{name: "NewFunc valid", fn: func() { _ = NewFunc[int, string](func(a, b int) int { return a - b }) }},
		{name: "NewFunc nil panics", fn: func() { _ = NewFunc[int, string](nil) }, wantPanic: true},
		{name: "Set on zero value panics", fn: func() {
			var tr Tree[int, string]
			tr.Set(1, 2, "x")
		}, wantPanic: true},
		{name: "Set start == end panics", fn: func() {
			tr := New[int, string]()
			tr.Set(5, 5, "empty")
		}, wantPanic: true},
		{name: "Set start > end panics", fn: func() {
			tr := New[int, string]()
			tr.Set(6, 5, "inverted")
		}, wantPanic: true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				r := recover()
				if tc.wantPanic && r == nil {
					t.Fatalf("expected panic, got nil")
				}
				if !tc.wantPanic && r != nil {
					t.Fatalf("unexpected panic: %v", r)
				}
			}()
			tc.fn()
		})
	}
}

func TestTree_ZeroValue(t *testing.T) {
	t.Parallel()

	var tr Tree[int, string]
	if tr.Len() != 0 {
		t.Fatalf("Len() = %d, want 0", tr.Len())
	}
	if v, ok := tr.Get(1, 2); ok || v != "" {
		t.Fatalf("Get() = (%q, %v), want (\"\", false)", v, ok)
	}
	if tr.Has(1, 2) || tr.HasOverlap(1, 2) {
		t.Fatalf("expected Has/HasOverlap false on zero value")
	}
	tr.Delete(1, 2)
	tr.Clear()
	if tr.String() != "[]" {
		t.Fatalf("String() = %q, want []", tr.String())
	}
	for range tr.All() {
		t.Fatalf("All yielded on zero value")
	}
	for range tr.Overlapping(1, 2) {
		t.Fatalf("Overlapping yielded on zero value")
	}
	for range tr.Containing(1) {
		t.Fatalf("Containing yielded on zero value")
	}
}

func TestTree_CRUDAndRotations(t *testing.T) {
	t.Parallel()

	tr := New[int, string]()
	// Trigger LL, RR, LR, RL rotations.
	for _, iv := range [][2]int{
		{30, 40}, {20, 35}, {10, 15}, // LL
		{50, 60}, {60, 70}, // RR
		{25, 28}, {22, 24}, // LR
		{45, 48}, {47, 49}, // RL
	} {
		tr.Set(iv[0], iv[1], "v")
	}
	if tr.Len() != 9 {
		t.Fatalf("Len() = %d, want 9", tr.Len())
	}
	// Replace existing interval (same start, same end) and same start diff end.
	tr.Set(10, 15, "updated")
	tr.Set(10, 20, "wider")
	if v, ok := tr.Get(10, 15); !ok || v != "updated" {
		t.Fatalf("Get(10,15) = (%q, %v), want (updated, true)", v, ok)
	}
	if !tr.Has(10, 20) || tr.Has(99, 100) {
		t.Fatalf("unexpected Has results")
	}

	// Delete missing is no-op; delete leaf, 1-child, 2-child root.
	tr.Delete(99, 100)
	tr.Delete(60, 70)
	tr.Delete(20, 35)
	tr.Delete(30, 40)
	if tr.Has(30, 40) || tr.Has(20, 35) || tr.Has(60, 70) {
		t.Fatalf("deleted intervals still present")
	}

	// Cover single-left-child delete branch.
	t2 := New[int, int]()
	t2.Set(20, 30, 1)
	t2.Set(10, 15, 2)
	t2.Delete(20, 30)
	if t2.Len() != 1 || !t2.Has(10, 15) {
		t.Fatalf("single-left-child delete failed")
	}

	// Cover single-right-child delete branch.
	t3 := New[int, int]()
	t3.Set(20, 30, 1)
	t3.Set(30, 40, 2)
	t3.Delete(20, 30)
	if t3.Len() != 1 || !t3.Has(30, 40) {
		t.Fatalf("single-right-child delete failed")
	}

	// String and Clear.
	s := t3.String()
	if s != "[[30,40):2]" {
		t.Fatalf("String() = %q, want [[30,40):2]", s)
	}
	t3.Clear()
	if t3.Len() != 0 || t3.String() != "[]" {
		t.Fatalf("unexpected state after Clear")
	}
}

func TestTree_QueriesAndEarlyBreaks(t *testing.T) {
	t.Parallel()

	tr := New[int, string]()
	tr.Set(1, 5, "a")
	tr.Set(3, 8, "b")
	tr.Set(8, 12, "c")
	tr.Set(15, 20, "d")
	tr.Set(0, 25, "all")

	// Half-open boundary checks: [5, 8) overlaps [3, 8) and [0, 25), not
	// [1, 5) or [8, 12).
	ov := slices.Collect(tr.Overlapping(5, 8))
	var got []string
	for _, e := range ov {
		got = append(got, e.Value)
	}
	want := []string{"all", "b"}
	if !slices.Equal(got, want) {
		t.Fatalf("Overlapping(5,8) = %v, want %v", got, want)
	}
	if !tr.HasOverlap(5, 8) {
		t.Fatalf("HasOverlap(5,8) = false, want true")
	}
	if !tr.HasOverlap(12, 15) {
		t.Fatalf("HasOverlap(12,15) = false, want true (overlaps [0,25))")
	}

	// Disjoint HasOverlap on tree without spanning interval.
	d := New[int, string]()
	d.Set(1, 5, "a")
	d.Set(10, 15, "b")
	d.Set(20, 25, "c")
	if d.HasOverlap(5, 10) || d.HasOverlap(100, 200) || d.HasOverlap(10, 10) {
		t.Fatalf("expected HasOverlap false for disjoint/empty queries")
	}
	if len(slices.Collect(d.Overlapping(10, 10))) != 0 {
		t.Fatalf("expected empty Overlapping for start==end")
	}
	if len(slices.Collect(d.Overlapping(5, 10))) != 0 {
		t.Fatalf("expected empty Overlapping for disjoint range")
	}

	// Containing point queries.
	ct := slices.Collect(tr.Containing(8))
	got = nil
	for _, e := range ct {
		got = append(got, e.Value)
	}
	want = []string{"all", "c"}
	if !slices.Equal(got, want) {
		t.Fatalf("Containing(8) = %v, want %v", got, want)
	}
	if !slices.Equal(slices.Collect(d.Containing(5)), []Entry[int, string]{}) && len(slices.Collect(d.Containing(5))) != 0 {
		t.Fatalf("expected empty Containing(5) on half-open boundary")
	}

	// Multi-entry String formatting.
	if s := d.String(); s != "[[1,5):a [10,15):b [20,25):c]" {
		t.Fatalf("String() = %q", s)
	}

	// Early breaks on All, Overlapping, Containing.
	n := 0
	for range tr.All() {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("All early break = %d, want 1", n)
	}
	n = 0
	for range tr.Overlapping(0, 100) {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("Overlapping early break = %d, want 1", n)
	}
	n = 0
	for range tr.Containing(4) {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("Containing early break = %d, want 1", n)
	}
	// Early break inside left subtree of Overlapping/Containing/All.
	n = 0
	for range d.Overlapping(0, 30) {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("Overlapping left early break = %d, want 1", n)
	}
	n = 0
	for range tr.Containing(2) {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("Containing left early break = %d, want 1", n)
	}
}

func TestTree_DeleteRotationsAndTieBreaking(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		insert [][2]int
		del    [2]int
	}{
		{
			name:   "delete triggers LL rotation",
			insert: [][2]int{{20, 25}, {10, 15}, {30, 35}, {5, 10}},
			del:    [2]int{30, 35},
		},
		{
			name:   "delete triggers LR rotation",
			insert: [][2]int{{20, 25}, {10, 15}, {30, 35}, {15, 18}},
			del:    [2]int{30, 35},
		},
		{
			name:   "delete triggers RR rotation",
			insert: [][2]int{{20, 25}, {10, 15}, {30, 35}, {35, 40}},
			del:    [2]int{10, 15},
		},
		{
			name:   "delete triggers RL rotation",
			insert: [][2]int{{20, 25}, {10, 15}, {30, 35}, {25, 28}},
			del:    [2]int{10, 15},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tr := New[int, int]()
			for i, iv := range tc.insert {
				tr.Set(iv[0], iv[1], i)
			}
			tr.Delete(tc.del[0], tc.del[1])
			if tr.Has(tc.del[0], tc.del[1]) || tr.Len() != len(tc.insert)-1 {
				t.Fatalf("unexpected state after delete: len=%d", tr.Len())
			}
			checkIntervalTreeTest(t, tr)
		})
	}

	// Same-Start tie-breaking across CRUD and overlap queries.
	tr := New[int, string]()
	tr.Set(10, 30, "wide")
	tr.Set(10, 15, "short")
	tr.Set(10, 20, "mid")
	var got []string
	for e := range tr.All() {
		got = append(got, e.Value)
	}
	want := []string{"short", "mid", "wide"}
	if !slices.Equal(got, want) {
		t.Fatalf("same-start order = %v, want %v", got, want)
	}
	tr.Delete(10, 20)
	if tr.Has(10, 20) || !tr.Has(10, 15) || !tr.Has(10, 30) {
		t.Fatalf("same-start delete affected sibling interval")
	}
}

func TestTree_MultiLevelSplitsAndRebalance(t *testing.T) {
	t.Parallel()

	// Ascending, descending, and interleaved inserts exercise leaf and branch
	// splits on both idx < min and idx >= min paths and reach height >= 3.
	t.Run("ascending_descending_interleaved_splits", func(t *testing.T) {
		t.Parallel()
		for _, mode := range []string{"asc", "desc", "interleaved"} {
			tr := New[int, int]()
			const count = 2600
			for i := range count {
				var k int
				switch mode {
				case "asc":
					k = i * 4
				case "desc":
					k = (count - 1 - i) * 4
				default:
					if i%2 == 0 {
						k = (i / 2) * 4
					} else {
						k = (count - 1 - i/2) * 4
					}
				}
				tr.Set(k, k+3, k)
			}
			checkIntervalTreeTest(t, tr)
			if h := tr.treeHeight(); h < 3 {
				t.Fatalf("%s: expected height >= 3, got %d", mode, h)
			}
			if tr.Len() != count {
				t.Fatalf("%s: Len() = %d, want %d", mode, tr.Len(), count)
			}
			// Delete from left, middle, and right to exercise borrow-left,
			// borrow-right, merge-left, and merge-right on leaves and branches.
			for i := 0; i < count; i += 3 {
				k := i * 4
				tr.Delete(k, k+3)
			}
			checkIntervalTreeTest(t, tr)
			for i := count - 1; i >= count/2; i-- {
				k := i * 4
				tr.Delete(k, k+3)
			}
			checkIntervalTreeTest(t, tr)
			for i := 0; i < count/2; i++ {
				k := i * 4
				tr.Delete(k, k+3)
			}
			checkIntervalTreeTest(t, tr)
			if tr.Len() != 0 {
				t.Fatalf("%s: expected empty tree, got %d", mode, tr.Len())
			}
		}
	})

	// Explicit leaf and branch borrow/merge with maxEnd updates on borrowed
	// items and deleted maxEnd.
	t.Run("rebalance_and_maxEnd_propagation", func(t *testing.T) {
		t.Parallel()
		tr := New[int, int]()
		const n = 2500
		for i := range n {
			tr.Set(i*10, i*10+5, i)
		}
		// Add a spanning interval in child 0 to force maxEnd tracking through
		// branch splits, borrows, and merges.
		tr.Set(0, n*10+100, -1)
		checkIntervalTreeTest(t, tr)

		// Delete from the left half so borrow-right and merge-right fire.
		for i := 1; i < 600; i++ {
			tr.Delete(i*10, i*10+5)
		}
		checkIntervalTreeTest(t, tr)
		// Delete from the right half so borrow-left and merge-left fire.
		for i := n - 1; i >= 1800; i-- {
			tr.Delete(i*10, i*10+5)
		}
		checkIntervalTreeTest(t, tr)
		// Delete the spanning interval and verify maxEnd recomputes downward.
		tr.Delete(0, n*10+100)
		checkIntervalTreeTest(t, tr)
		if tr.HasOverlap(n*10, n*10+50) {
			t.Fatal("stale maxEnd after deleting spanning interval")
		}
	})
}

func TestTree_HasOverlapAndQueryBranches(t *testing.T) {
	t.Parallel()

	// Single-leaf branches.
	lf := New[int, int]()
	if lf.HasOverlap(0, 10) || lf.HasOverlap(5, 5) {
		t.Fatal("empty single-leaf HasOverlap should be false")
	}
	lf.Set(10, 20, 1)
	lf.Set(30, 40, 2)
	if lf.HasOverlap(40, 50) {
		t.Fatal("expected maxEnd <= start miss on single leaf")
	}
	if lf.HasOverlap(20, 30) {
		t.Fatal("expected gap miss on single leaf")
	}
	if !lf.HasOverlap(15, 25) || !lf.HasOverlap(35, 45) {
		t.Fatal("expected overlap hit on single leaf")
	}
	if len(slices.Collect(lf.Overlapping(40, 50))) != 0 {
		t.Fatal("expected empty Overlapping when maxEnd <= start")
	}
	if len(slices.Collect(lf.Containing(40))) != 0 {
		t.Fatal("expected empty Containing when maxEnd <= point")
	}
	if len(slices.Collect(lf.Containing(25))) != 0 {
		t.Fatal("expected empty Containing in gap")
	}

	// Multi-level height == 2 and height >= 3 branches.
	tr := New[int, int]()
	for i := range 2200 {
		tr.Set(i*10, i*10+4, i)
	}
	// Spanning interval inside child 0 triggers early true at i < hi-1.
	tr.Set(0, 50_000, -1)
	if !tr.HasOverlap(10_000, 10_002) {
		t.Fatal("expected early true from childMaxEnd[0]")
	}
	// Miss where maxEnd <= start.
	if tr.HasOverlap(50_000, 60_000) {
		t.Fatal("expected root maxEnd <= start miss")
	}
	tr.Delete(0, 50_000)
	// hi == 0 (query ends before firstStart[0]).
	if tr.HasOverlap(-100, 0) {
		t.Fatal("expected hi == 0 miss")
	}
	// childMaxEnd[last] <= start miss.
	if tr.HasOverlap(504, 510) {
		t.Fatal("expected gap miss between intervals")
	}
	// Descent into last leaf: hit and miss.
	if !tr.HasOverlap(501, 503) {
		t.Fatal("expected last-leaf overlap hit")
	}
	if tr.HasOverlap(505, 509) {
		t.Fatal("expected last-leaf overlap miss")
	}
	// Early break on multi-level All, Overlapping, Containing.
	n := 0
	for range tr.All() {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("multi-level All early break = %d", n)
	}
	n = 0
	for range tr.Overlapping(0, 22_000) {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("multi-level Overlapping early break = %d", n)
	}
	n = 0
	for range tr.Containing(502) {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("multi-level Containing early break = %d", n)
	}
	if len(slices.Collect(tr.Overlapping(50_000, 60_000))) != 0 {
		t.Fatal("expected empty multi-level Overlapping when maxEnd <= start")
	}
	if len(slices.Collect(tr.Containing(50_000))) != 0 {
		t.Fatal("expected empty multi-level Containing when maxEnd <= point")
	}
	// Prune child branches where childMaxEnd[i] <= start / point.
	if got := len(slices.Collect(tr.Overlapping(10_000, 10_004))); got != 1 {
		t.Fatalf("expected 1 overlapping interval, got %d", got)
	}
	if got := len(slices.Collect(tr.Containing(10_002))); got != 1 {
		t.Fatalf("expected 1 containing interval, got %d", got)
	}
}
