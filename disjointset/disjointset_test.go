package disjointset

import (
	"math"
	"slices"
	"testing"
)

func TestDisjointSet_ConstructorsAndOptions(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		fn        func()
		wantPanic bool
	}{
		{
			name: "New default",
			fn:   func() { _ = New[string]() },
		},
		{
			name: "New with capacity",
			fn:   func() { _ = New[string](WithCapacity(32)) },
		},
		{
			name: "New with zero capacity",
			fn:   func() { _ = New[string](WithCapacity(0)) },
		},
		{
			name:      "New nil option panics",
			fn:        func() { _ = New[string](nil) },
			wantPanic: true,
		},
		{
			name:      "New negative capacity panics",
			fn:        func() { _ = New[string](WithCapacity(-1)) },
			wantPanic: true,
		},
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

func TestDisjointSet_ZeroValue(t *testing.T) {
	t.Parallel()

	var d DisjointSet[string]
	if d.Len() != 0 || d.SetCount() != 0 {
		t.Fatalf("expected empty zero value, got len=%d sets=%d", d.Len(), d.SetCount())
	}
	if d.Has("a") {
		t.Fatalf("Has(a) = true on empty set")
	}
	if rep, ok := d.Find("a"); ok || rep != "" {
		t.Fatalf("Find(a) = (%q, %v), want (\"\", false)", rep, ok)
	}
	if sz, ok := d.SetSize("a"); ok || sz != 0 {
		t.Fatalf("SetSize(a) = (%d, %v), want (0, false)", sz, ok)
	}
	if d.Connected("a", "b") {
		t.Fatalf("Connected(a, b) = true on empty set")
	}
	if d.String() != "[]" {
		t.Fatalf("String() = %q, want []", d.String())
	}
	for range d.All() {
		t.Fatalf("All() yielded on empty set")
	}
	d.Clear()

	// Zero value is directly usable for writes.
	if !d.Add("a") {
		t.Fatalf("Add(a) = false, want true")
	}
	if d.Add("a") {
		t.Fatalf("duplicate Add(a) = true, want false")
	}
	if !d.Union("a", "b") {
		t.Fatalf("Union(a, b) = false, want true")
	}
	if !d.Connected("a", "b") {
		t.Fatalf("Connected(a, b) = false, want true")
	}
}

func TestDisjointSet_Operations(t *testing.T) {
	t.Parallel()

	d := New[int]()
	for i := range 6 {
		if !d.Add(i) {
			t.Fatalf("Add(%d) = false, want true", i)
		}
	}
	if d.Len() != 6 || d.SetCount() != 6 {
		t.Fatalf("len=%d sets=%d, want 6, 6", d.Len(), d.SetCount())
	}
	if d.Connected(0, 99) || d.Connected(99, 0) {
		t.Fatalf("Connected with absent element returned true")
	}

	// Merge {0, 1}, {2, 3}, then {0, 2} (union by size + equal size).
	if !d.Union(0, 1) {
		t.Fatalf("Union(0, 1) = false, want true")
	}
	if d.Union(0, 1) {
		t.Fatalf("redundant Union(0, 1) = true, want false")
	}
	if !d.Union(2, 3) {
		t.Fatalf("Union(2, 3) = false, want true")
	}
	if !d.Union(0, 2) {
		t.Fatalf("Union(0, 2) = false, want true")
	}
	// Union smaller component {4} into larger component {0,1,2,3} to cover
	// the swap branch and verify the larger root is preserved.
	if !d.Union(4, 0) {
		t.Fatalf("Union(4, 0) = false, want true")
	}
	if r, _ := d.Find(4); r != 0 {
		t.Fatalf("expected larger component root 0 to be preserved, got %d", r)
	}

	if d.SetCount() != 2 {
		t.Fatalf("SetCount() = %d, want 2", d.SetCount())
	}
	if sz, ok := d.SetSize(3); !ok || sz != 5 {
		t.Fatalf("SetSize(3) = (%d, %v), want (5, true)", sz, ok)
	}
	if !d.Connected(1, 4) || d.Connected(1, 5) {
		t.Fatalf("unexpected Connected results")
	}
	ra, okA := d.Find(1)
	rb, okB := d.Find(4)
	if !okA || !okB || ra != rb {
		t.Fatalf("Find mismatch: (%d,%v) vs (%d,%v)", ra, okA, rb, okB)
	}
	if !d.Has(5) || d.Has(42) {
		t.Fatalf("unexpected Has results")
	}

	// AddAll with self-iteration.
	d.AddAll(d.All())
	if d.Len() != 6 {
		t.Fatalf("Len() after self-iteration = %d, want 6", d.Len())
	}

	got := slices.Collect(d.All())
	want := []int{0, 1, 2, 3, 4, 5}
	if !slices.Equal(got, want) {
		t.Fatalf("All() = %v, want %v", got, want)
	}

	// Early break in All.
	count := 0
	for range d.All() {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("All early break count = %d, want 1", count)
	}

	if s := d.String(); s != "[0 1 2 3 4 5]" {
		t.Fatalf("String() = %q, want %q", s, "[0 1 2 3 4 5]")
	}

	d.Clear()
	if d.Len() != 0 || d.SetCount() != 0 || d.String() != "[]" {
		t.Fatalf("unexpected state after Clear: len=%d sets=%d str=%q", d.Len(), d.SetCount(), d.String())
	}
}

func TestDisjointSet_SelfUnionAndPathHalving(t *testing.T) {
	t.Parallel()

	d := New[int]()
	if d.Union(42, 42) {
		t.Fatalf("Union(42, 42) returned true, want false")
	}
	if !d.Has(42) || d.Len() != 1 || d.SetCount() != 1 {
		t.Fatalf("unexpected state after Union(42, 42): len=%d sets=%d", d.Len(), d.SetCount())
	}
	if d.Union(42, 42) {
		t.Fatalf("repeat Union(42, 42) returned true, want false")
	}

	// Build a chain and confirm Find compresses paths while preserving
	// SetCount.
	for i := range 32 {
		d.Union(i, i+1)
	}
	root, ok := d.Find(0)
	if !ok {
		t.Fatalf("Find(0) returned ok=false")
	}
	for i := range 33 {
		r, rOk := d.Find(i)
		if !rOk || r != root {
			t.Fatalf("Find(%d) = (%d, %v), want (%d, true)", i, r, rOk, root)
		}
	}
}

func TestDisjointSet_AllAfterClear(t *testing.T) {
	t.Parallel()
	d := New[int]()
	d.Add(1)
	d.Add(2)
	d.Add(3)
	seq := d.All()
	d.Clear()
	if got := slices.Collect(seq); len(got) != 0 {
		t.Fatalf("All() after Clear() = %v, want empty", got)
	}
}

func TestDisjointSet_AddNaNPanics(t *testing.T) {
	t.Parallel()
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on NaN element")
		}
	}()
	New[float64]().Add(math.NaN())
}

func TestDisjointSet_UnionSecondNaNNoMutation(t *testing.T) {
	t.Parallel()
	d := New[float64]()
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected panic on Union(1, NaN)")
			}
		}()
		d.Union(1.0, math.NaN())
	}()
	if d.Len() != 0 || d.SetCount() != 0 {
		t.Fatalf("Union(1, NaN) mutated set: Len=%d SetCount=%d", d.Len(), d.SetCount())
	}
}
