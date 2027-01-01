package prioritymap

import (
	"math"
	"slices"
	"testing"
)

func TestPriorityMap_ConstructorsAndOptions(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		fn        func()
		wantPanic bool
	}{
		{
			name: "New default",
			fn:   func() { _ = New[string, int]() },
		},
		{
			name: "New with capacity",
			fn:   func() { _ = New[string, int](WithCapacity(32)) },
		},
		{
			name: "New with zero capacity",
			fn:   func() { _ = New[string, int](WithCapacity(0)) },
		},
		{
			name: "NewMax default",
			fn:   func() { _ = NewMax[string, int]() },
		},
		{
			name: "NewFunc custom",
			fn:   func() { _ = NewFunc[string](func(a, b int) int { return a - b }) },
		},
		{
			name:      "NewFunc nil comparator panics",
			fn:        func() { _ = NewFunc[string, int](nil) },
			wantPanic: true,
		},
		{
			name:      "New nil option panics",
			fn:        func() { _ = New[string, int](nil) },
			wantPanic: true,
		},
		{
			name:      "New negative capacity panics",
			fn:        func() { _ = New[string, int](WithCapacity(-1)) },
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

func TestPriorityMap_ZeroValue(t *testing.T) {
	t.Parallel()

	var p PriorityMap[string, int]
	if got := p.Len(); got != 0 {
		t.Fatalf("Len() = %d, want 0", got)
	}
	if pr, ok := p.Get("a"); ok || pr != 0 {
		t.Fatalf("Get() = (%d, %v), want (0, false)", pr, ok)
	}
	if p.Has("a") {
		t.Fatalf("Has() = true, want false")
	}
	if k, pr, ok := p.Peek(); ok || k != "" || pr != 0 {
		t.Fatalf("Peek() = (%q, %d, %v), want (\"\", 0, false)", k, pr, ok)
	}
	if k, pr, ok := p.Pop(); ok || k != "" || pr != 0 {
		t.Fatalf("Pop() = (%q, %d, %v), want (\"\", 0, false)", k, pr, ok)
	}
	p.Delete("a")
	p.Clear()
	if got := p.String(); got != "map[]" {
		t.Fatalf("String() = %q, want %q", got, "map[]")
	}
	for range p.All() {
		t.Fatalf("All() yielded on zero value")
	}
	for range p.Keys() {
		t.Fatalf("Keys() yielded on zero value")
	}
	for range p.Values() {
		t.Fatalf("Values() yielded on zero value")
	}
	p.SetAll(func(func(string, int) bool) {})

	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic calling Set on zero value")
		}
	}()
	p.Set("a", 1)
}

func TestPriorityMap_SetGetUpdatePopDelete(t *testing.T) {
	t.Parallel()

	p := New[string, int]()
	p.Set("c", 30)
	p.Set("a", 10)
	p.Set("b", 20)
	p.Set("d", 40)
	p.Set("e", 50)

	if p.Len() != 5 {
		t.Fatalf("Len() = %d, want 5", p.Len())
	}
	if !p.Has("b") || p.Has("missing") {
		t.Fatalf("unexpected Has results")
	}
	if pr, ok := p.Get("b"); !ok || pr != 20 {
		t.Fatalf("Get(b) = (%d, %v), want (20, true)", pr, ok)
	}
	if pr, ok := p.Get("missing"); ok || pr != 0 {
		t.Fatalf("Get(missing) = (%d, %v), want (0, false)", pr, ok)
	}

	// Update priority upward (siftDown) and downward (siftUp).
	p.Set("a", 60)
	p.Set("e", 5)
	if k, pr, ok := p.Peek(); !ok || k != "e" || pr != 5 {
		t.Fatalf("Peek() = (%q, %d, %v), want (\"e\", 5, true)", k, pr, ok)
	}

	// Delete missing is no-op; delete middle and tail.
	p.Delete("missing")
	p.Delete("d")
	p.Delete("a") // likely tail after siftDown

	var popped []string
	for p.Len() > 0 {
		k, _, ok := p.Pop()
		if !ok {
			t.Fatalf("Pop() returned ok=false with Len() > 0")
		}
		popped = append(popped, k)
	}
	want := []string{"e", "b", "c"}
	if !slices.Equal(popped, want) {
		t.Fatalf("popped = %v, want %v", popped, want)
	}
	if k, pr, ok := p.Pop(); ok || k != "" || pr != 0 {
		t.Fatalf("Pop() on empty = (%q, %d, %v), want (\"\", 0, false)", k, pr, ok)
	}
}

func TestPriorityMap_DeleteLastElement(t *testing.T) {
	t.Parallel()

	p := New[string, int]()
	p.Set("only", 1)
	p.Delete("only")
	if p.Len() != 0 {
		t.Fatalf("Len() = %d, want 0", p.Len())
	}

	p.Set("a", 1)
	p.Set("b", 2)
	// Delete the slice tail directly.
	p.Delete("b")
	if p.Len() != 1 || !p.Has("a") || p.Has("b") {
		t.Fatalf("unexpected state after tail delete: len=%d", p.Len())
	}
}

func TestPriorityMap_NewMax(t *testing.T) {
	t.Parallel()

	p := NewMax[string, int]()
	p.Set("low", 1)
	p.Set("mid", 5)
	p.Set("high", 10)

	k, pr, ok := p.Pop()
	if !ok || k != "high" || pr != 10 {
		t.Fatalf("Pop() = (%q, %d, %v), want (\"high\", 10, true)", k, pr, ok)
	}
	k, pr, ok = p.Pop()
	if !ok || k != "mid" || pr != 5 {
		t.Fatalf("Pop() = (%q, %d, %v), want (\"mid\", 5, true)", k, pr, ok)
	}
	k, pr, ok = p.Pop()
	if !ok || k != "low" || pr != 1 {
		t.Fatalf("Pop() = (%q, %d, %v), want (\"low\", 1, true)", k, pr, ok)
	}
}

func TestPriorityMap_SetAllAndIterators(t *testing.T) {
	t.Parallel()

	p := New[string, int]()
	p.Set("a", 3)
	p.Set("b", 1)
	p.Set("c", 2)

	// Self-iteration through All().
	p.SetAll(p.All())
	if p.Len() != 3 {
		t.Fatalf("Len() after self-iteration = %d, want 3", p.Len())
	}

	// Non-self SetAll inserts new entries directly.
	p.SetAll(func(yield func(string, int) bool) {
		yield("d", 4)
	})
	if pr, ok := p.Get("d"); !ok || pr != 4 {
		t.Fatalf("Get(d) = (%d, %v), want (4, true)", pr, ok)
	}

	// Self-iteration via Keys() -> SetAll.
	p.SetAll(func(yield func(string, int) bool) {
		for k := range p.Keys() {
			if !yield(k, 10) {
				return
			}
		}
	})
	for k, pr := range p.All() {
		if pr != 10 {
			t.Fatalf("after Keys self-iter, %q has priority %d, want 10", k, pr)
		}
	}

	// Early break on All and Keys.
	count := 0
	for range p.All() {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("All early break count = %d, want 1", count)
	}
	count = 0
	for range p.Keys() {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("Keys early break count = %d, want 1", count)
	}

	// String formatting.
	s := p.String()
	if len(s) < 6 || s[:4] != "map[" || s[len(s)-1] != ']' {
		t.Fatalf("String() = %q, want map[...]", s)
	}

	p.Clear()
	if p.Len() != 0 || p.String() != "map[]" {
		t.Fatalf("after Clear: Len=%d String=%q", p.Len(), p.String())
	}
}

func TestPriorityMap_PointerGCZeroing(t *testing.T) {
	t.Parallel()

	p := NewFunc[*int, *int](func(a, b *int) int { return *a - *b })
	k1, k2, k3 := new(int), new(int), new(int)
	v1, v2, v3 := 3, 1, 2
	p.Set(k1, &v1)
	p.Set(k2, &v2)
	p.Set(k3, &v3)

	_, _, _ = p.Pop()
	if full := p.entries[:cap(p.entries)]; full[2].key != nil || full[2].priority != nil {
		t.Fatalf("tail slot not zeroed after Pop")
	}
	p.Delete(k1)
	if full := p.entries[:cap(p.entries)]; full[1].key != nil || full[1].priority != nil {
		t.Fatalf("tail slot not zeroed after Delete")
	}
	p.Clear()
	for i, e := range p.entries[:cap(p.entries)] {
		if e.key != nil || e.priority != nil {
			t.Fatalf("slot %d not zeroed after Clear", i)
		}
	}
}

func TestPriorityMap_NestedSetAllSelfIteration(t *testing.T) {
	t.Parallel()

	p := New[string, int]()
	p.Set("a", 1)
	p.Set("b", 2)
	nested := false
	p.SetAll(func(yield func(string, int) bool) {
		for k, v := range p.All() {
			if !nested {
				nested = true
				p.SetAll(func(inner func(string, int) bool) {
					_ = inner("c", 3)
				})
			}
			if !yield(k, v+10) {
				return
			}
		}
	})
	if p.inBulk || p.selfIter {
		t.Fatalf("flags leaked: inBulk=%v selfIter=%v", p.inBulk, p.selfIter)
	}
	if p.Len() != 3 {
		t.Fatalf("Len() = %d, want 3", p.Len())
	}
	if v, ok := p.Get("a"); !ok || v != 11 {
		t.Fatalf("Get(a) = (%d, %v), want (11, true)", v, ok)
	}
	if v, ok := p.Get("b"); !ok || v != 12 {
		t.Fatalf("Get(b) = (%d, %v), want (12, true)", v, ok)
	}
	if v, ok := p.Get("c"); !ok || v != 3 {
		t.Fatalf("Get(c) = (%d, %v), want (3, true)", v, ok)
	}
}

func TestPriorityMap_SetNaNPanics(t *testing.T) {
	t.Parallel()
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on NaN key")
		}
	}()
	New[float64, int]().Set(math.NaN(), 1)
}
