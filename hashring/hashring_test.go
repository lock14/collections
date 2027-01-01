package hashring

import (
	"fmt"
	"math"
	"slices"
	"testing"
)

func TestRing_ConstructorsAndPanics(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		fn        func()
		wantPanic bool
	}{
		{name: "default", fn: func() { _ = New() }},
		{name: "with_replicas", fn: func() { _ = New(WithReplicas(16)) }},
		{name: "nil_option", fn: func() { _ = New(nil) }, wantPanic: true},
		{name: "zero_replicas", fn: func() { _ = New(WithReplicas(0)) }, wantPanic: true},
		{name: "negative_weight", fn: func() { var r Ring; r.AddWeighted("a", 0) }, wantPanic: true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				r := recover()
				if tc.wantPanic && r == nil {
					t.Fatal("expected panic, got nil")
				}
				if !tc.wantPanic && r != nil {
					t.Fatalf("unexpected panic: %v", r)
				}
			}()
			tc.fn()
		})
	}
}

func TestRing_Operations(t *testing.T) {
	t.Parallel()
	var z Ring
	if z.Len() != 0 || z.Has("a") || z.String() != "hashring[]" {
		t.Fatal("unexpected zero state")
	}
	if _, ok := z.Weight("a"); ok {
		t.Fatal("expected Weight false")
	}
	if _, ok := z.Get("k"); ok {
		t.Fatal("expected Get false")
	}
	if _, ok := z.GetBytes([]byte("k")); ok {
		t.Fatal("expected GetBytes false")
	}
	if z.GetN("k", 2) != nil || z.GetNBytes([]byte("k"), 2) != nil {
		t.Fatal("expected GetN nil on empty ring")
	}
	z.Delete("missing")
	z.Clear()

	z.Add("node-a")
	z.Add("node-a") // same weight no-op
	z.AddWeighted("node-b", 2)
	z.Add("node-c")
	if z.Len() != 3 || !z.Has("node-b") {
		t.Fatalf("unexpected ring: %s", z.String())
	}
	if w, ok := z.Weight("node-b"); !ok || w != 2 {
		t.Fatalf("Weight(node-b) = (%d, %v)", w, ok)
	}
	if got := z.String(); got != "hashring[node-a node-b node-c]" {
		t.Fatalf("String() = %q", got)
	}

	g1, ok1 := z.Get("user:42")
	g2, ok2 := z.GetBytes([]byte("user:42"))
	if !ok1 || !ok2 || g1 != g2 {
		t.Fatalf("Get vs GetBytes mismatch: (%q,%v) vs (%q,%v)", g1, ok1, g2, ok2)
	}

	ns := z.GetN("user:42", 10)
	if len(ns) != 3 || ns[0] != g1 {
		t.Fatalf("GetN = %v, want len 3 starting with %q", ns, g1)
	}
	nsb := z.GetNBytes([]byte("user:42"), 2)
	if len(nsb) != 2 || !slices.Equal(nsb, ns[:2]) {
		t.Fatalf("GetNBytes = %v, want %v", nsb, ns[:2])
	}

	// Nodes early break.
	count := 0
	for range z.Nodes() {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("Nodes early break = %d, want 1", count)
	}

	// Delete until empty.
	z.Delete("node-a")
	z.Delete("node-b")
	z.Delete("node-c")
	if z.Len() != 0 || z.String() != "hashring[]" {
		t.Fatalf("ring not empty after deletes: %s", z.String())
	}
	if _, ok := z.Get("user:42"); ok || len(z.GetN("user:42", 3)) != 0 {
		t.Fatalf("expected empty routing after deletes")
	}
	z.Add("node-x")
	z.Clear()
	if z.Len() != 0 {
		t.Fatalf("Clear failed")
	}
	if _, ok := z.Get("user:42"); ok || len(z.GetN("user:42", 3)) != 0 {
		t.Fatalf("expected empty routing after Clear")
	}
}

func TestRing_AddWeightedOverflowAndGetNMapPath(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		replicas int
		node     string
		weight   int
	}{
		{name: "mul_overflow", replicas: 64, node: "b", weight: math.MaxInt/64 + 1},
		{name: "exceeds_uint32", replicas: 64, node: "b", weight: (1 << 26) + 1},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := New(WithReplicas(tc.replicas))
			r.Add("a")
			beforeLen := r.Len()
			beforeNode, beforeOK := r.Get("k")
			defer func() {
				if rec := recover(); rec == nil {
					t.Fatalf("expected panic for %s", tc.name)
				}
				if r.Len() != beforeLen {
					t.Fatalf("ring Len corrupted after panic: got %d, want %d", r.Len(), beforeLen)
				}
				afterNode, afterOK := r.Get("k")
				if afterNode != beforeNode || afterOK != beforeOK {
					t.Fatalf("ring Get corrupted after panic")
				}
			}()
			r.AddWeighted(tc.node, tc.weight)
		})
	}

	t.Run("update_existing_weight", func(t *testing.T) {
		t.Parallel()
		r := New(WithReplicas(8))
		r.Add("a")
		r.AddWeighted("a", 3)
		w, ok := r.Weight("a")
		if !ok || w != 3 || r.Len() != 1 {
			t.Fatalf("unexpected state after weight update: w=%d ok=%v len=%d", w, ok, r.Len())
		}
	})

	t.Run("total_overflow", func(t *testing.T) {
		t.Parallel()
		defer func() {
			if rec := recover(); rec == nil {
				t.Fatal("expected panic on total overflow")
			}
		}()
		_ = checkedVnodeCount(math.MaxInt-5, 0, 10, 1)
	})

	// Exercise GetN map-dedup path (n > 8).
	r := New(WithReplicas(8))
	for i := range 32 {
		r.Add(fmt.Sprintf("n%02d", i))
	}
	ns := r.GetN("key", 32)
	if len(ns) != 32 {
		t.Fatalf("GetN len = %d, want 32", len(ns))
	}
	seen := make(map[string]struct{}, len(ns))
	for _, node := range ns {
		if _, dup := seen[node]; dup {
			t.Fatalf("duplicate node %q in GetN result", node)
		}
		seen[node] = struct{}{}
	}

	// Nodes() yields sorted order; GetN/GetNBytes handle n <= 0.
	if got := slices.Collect(r.Nodes()); !slices.IsSorted(got) || len(got) != 32 {
		t.Fatalf("Nodes() not sorted or wrong len: len=%d", len(got))
	}
	if r.GetN("key", 0) != nil || r.GetNBytes([]byte("key"), -1) != nil {
		t.Fatal("expected nil for n <= 0")
	}

	// Embedded null bytes and downward weight updates.
	rn := New(WithReplicas(4))
	rn.AddWeighted("a\x001", 3)
	rn.AddWeighted("a\x002", 2)
	rn.AddWeighted("a\x001", 1)
	if w, ok := rn.Weight("a\x001"); !ok || w != 1 {
		t.Fatalf("Weight after downward update = (%d, %v), want (1, true)", w, ok)
	}
	rn.Delete("a\x001")
	rn.Delete("a\x002")
	if rn.weights != nil || rn.nodes != nil {
		t.Fatalf("expected nil weights and nodes after deleting all nodes")
	}
}
