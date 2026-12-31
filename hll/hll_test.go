package hll

import (
	"fmt"
	"math"
	"slices"
	"testing"
)

func TestSketch_ConstructorsAndPanics(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		fn        func()
		wantPanic bool
	}{
		{name: "default", fn: func() { _ = New() }},
		{name: "min_precision", fn: func() { _ = New(WithPrecision(MinPrecision)) }},
		{name: "max_precision", fn: func() { _ = New(WithPrecision(MaxPrecision)) }},
		{name: "nil_option", fn: func() { _ = New(nil) }, wantPanic: true},
		{name: "low_precision", fn: func() { _ = New(WithPrecision(MinPrecision - 1)) }, wantPanic: true},
		{name: "high_precision", fn: func() { _ = New(WithPrecision(MaxPrecision + 1)) }, wantPanic: true},
		{name: "zero_add", fn: func() { var h Sketch; h.Add([]byte("a")) }, wantPanic: true},
		{name: "zero_add_string", fn: func() { var h Sketch; h.AddString("a") }, wantPanic: true},
		{name: "zero_add_hash", fn: func() { var h Sketch; h.AddHash(1) }, wantPanic: true},
		{
			name: "incompatible_union",
			fn: func() {
				a := New(WithPrecision(6))
				b := New(WithPrecision(7))
				a.Union(b)
			},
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

func TestSketch_ZeroValueAndCore(t *testing.T) {
	t.Parallel()
	var z Sketch
	if z.Count() != 0 || z.Precision() != 0 || z.Compatible(nil) {
		t.Fatal("unexpected zero state")
	}
	if _, err := z.MarshalBinary(); err == nil {
		t.Fatal("expected error marshaling uninitialized Sketch")
	}
	if _, err := z.AppendBinary(nil); err == nil {
		t.Fatal("expected error appending uninitialized Sketch")
	}
	if z.String() != "hll[p=0 count=0]" {
		t.Fatalf("String() = %q", z.String())
	}
	z.Clear()
	z.AddAll(slices.Values([][]byte(nil)))
	if c := z.Clone(); c.Precision() != 0 {
		t.Fatal("unexpected zero clone")
	}

	// Hit all alpha(m) branches.
	for _, p := range []int{4, 5, 6, 7} {
		h := New(WithPrecision(p))
		h.AddString("alpha")
		h.Add([]byte("beta"))
		h.AddHash(0xdeadbeef)
		h.AddAll(slices.Values([][]byte{[]byte("gamma")}))
		if h.Count() == 0 {
			t.Fatalf("p=%d expected non-zero count", p)
		}
	}

	a := New(WithPrecision(10))
	b := New(WithPrecision(10))
	for i := range 50 {
		a.AddString(fmt.Sprintf("a-%d", i))
		b.AddString(fmt.Sprintf("b-%d", i))
	}
	c := a.Clone()
	a.Union(b)
	if a.Count() <= c.Count() || a.Count() < 70 || a.Count() > 130 {
		t.Fatalf("Union count = %d (before=%d), want in [70, 130] and > before", a.Count(), c.Count())
	}
	a.Clear()
	if a.Count() != 0 || c.Count() < 35 {
		t.Fatalf("Clear failed or mutated clone: a=%d c=%d", a.Count(), c.Count())
	}
}

func TestSketch_SerializationAndValidation(t *testing.T) {
	t.Parallel()
	h := New(WithPrecision(8))
	h.AddString("k1")
	h.AddString("k2")
	raw, err := h.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary failed: %v", err)
	}
	appended, err := h.AppendBinary([]byte("pfx:"))
	if err != nil || string(appended[:4]) != "pfx:" || !slices.Equal(appended[4:], raw) {
		t.Fatalf("AppendBinary mismatch: err=%v len=%d", err, len(appended))
	}

	var decoded Sketch
	if err := decoded.UnmarshalBinary(raw); err != nil {
		t.Fatalf("UnmarshalBinary failed: %v", err)
	}
	if !decoded.Compatible(h) || decoded.Count() != h.Count() {
		t.Fatal("roundtrip mismatch")
	}

	// Regression: all registers at maxRank (61 for p=4) must saturate at
	// math.MaxUint64.
	maxWire := make([]byte, wireHeaderSize+16)
	copy(maxWire[0:4], wireMagic)
	maxWire[4] = wireVersion
	maxWire[5] = 4
	for i := range 16 {
		maxWire[wireHeaderSize+i] = 61
	}
	var maxSketch Sketch
	if err := maxSketch.UnmarshalBinary(maxWire); err != nil {
		t.Fatalf("UnmarshalBinary maxRank failed: %v", err)
	}
	if got := maxSketch.Count(); got != math.MaxUint64 {
		t.Fatalf("maxRank Count() = %d, want MaxUint64", got)
	}

	cases := []struct {
		name   string
		mutate func([]byte) []byte
	}{
		{name: "truncated", mutate: func(b []byte) []byte { return b[:wireHeaderSize-1] }},
		{name: "bad_magic", mutate: func(b []byte) []byte { c := slices.Clone(b); c[0] = 'X'; return c }},
		{name: "bad_version", mutate: func(b []byte) []byte { c := slices.Clone(b); c[4] = 9; return c }},
		{name: "bad_precision", mutate: func(b []byte) []byte { c := slices.Clone(b); c[5] = 2; return c }},
		{name: "reserved", mutate: func(b []byte) []byte { c := slices.Clone(b); c[6] = 1; return c }},
		{name: "bad_len", mutate: func(b []byte) []byte { return append(slices.Clone(b), 0) }},
		{name: "reg_overflow", mutate: func(b []byte) []byte { c := slices.Clone(b); c[wireHeaderSize] = 255; return c }},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			target := New(WithPrecision(6))
			target.AddString("keep-me")
			beforeCount := target.Count()
			if err := target.UnmarshalBinary(tc.mutate(raw)); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			if target.Precision() != 6 || target.Count() != beforeCount {
				t.Fatalf("UnmarshalBinary mutated receiver on error for %s", tc.name)
			}
		})
	}
}
