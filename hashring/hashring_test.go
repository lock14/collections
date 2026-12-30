package hashring

import (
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
	z.Add("node-x")
	z.Clear()
	if z.Len() != 0 {
		t.Fatalf("Clear failed")
	}
}
