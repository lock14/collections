package countmin

import (
	"encoding/binary"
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
		{name: "New valid", fn: func() { _ = New(0.01, 0.01) }},
		{name: "NewWithParams valid", fn: func() { _ = NewWithParams(16, 4) }},
		{name: "bad epsilon", fn: func() { _ = New(0, 0.01) }, wantPanic: true},
		{name: "epsilon one", fn: func() { _ = New(1, 0.01) }, wantPanic: true},
		{name: "epsilon nan", fn: func() { _ = New(math.NaN(), 0.01) }, wantPanic: true},
		{name: "epsilon negative", fn: func() { _ = New(-0.1, 0.01) }, wantPanic: true},
		{name: "delta zero", fn: func() { _ = New(0.01, 0) }, wantPanic: true},
		{name: "bad delta", fn: func() { _ = New(0.01, 1) }, wantPanic: true},
		{name: "delta nan", fn: func() { _ = New(0.01, math.NaN()) }, wantPanic: true},
		{name: "delta negative", fn: func() { _ = New(0.01, -0.1) }, wantPanic: true},
		{name: "overflow epsilon", fn: func() { _ = New(1e-20, 0.01) }, wantPanic: true},
		{name: "zero width", fn: func() { _ = NewWithParams(0, 4) }, wantPanic: true},
		{name: "negative width", fn: func() { _ = NewWithParams(-1, 4) }, wantPanic: true},
		{name: "zero depth", fn: func() { _ = NewWithParams(16, 0) }, wantPanic: true},
		{name: "negative depth", fn: func() { _ = NewWithParams(16, -1) }, wantPanic: true},
		{
			name: "overflow table",
			fn: func() {
				maxDim := int(min(uint64(math.MaxUint32), uint64(math.MaxInt)))
				_ = NewWithParams(maxDim, maxDim)
			},
			wantPanic: true,
		},
		{name: "zero add", fn: func() { var s Sketch; s.Add([]byte("a"), 1) }, wantPanic: true},
		{name: "zero add string", fn: func() { var s Sketch; s.AddString("a", 1) }, wantPanic: true},
		{
			name: "incompatible union",
			fn: func() {
				a := NewWithParams(8, 2)
				b := NewWithParams(16, 2)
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

	if uint64(math.MaxInt) > math.MaxUint32 {
		// Exact math.MaxUint32 boundary is valid without allocating a multi-GB table.
		maxU32u := uint64(math.MaxUint32)
		maxU32 := int(maxU32u)
		validateDims(maxU32, 1)
		validateDims(1, maxU32)

		over := int(maxU32u + 1)
		for _, tc := range []struct {
			name string
			w, d int
		}{
			{name: "width_exceeds_uint32", w: over, d: 1},
			{name: "depth_exceeds_uint32", w: 1, d: over},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("expected panic, got nil")
					}
				}()
				_ = NewWithParams(tc.w, tc.d)
			})
		}
	}
}

func TestSketch_ZeroValueAndCore(t *testing.T) {
	t.Parallel()
	var z Sketch
	if z.Estimate([]byte("a")) != 0 || z.EstimateString("a") != 0 || z.Total() != 0 {
		t.Fatal("unexpected zero counts")
	}
	if z.Width() != 0 || z.Depth() != 0 || z.Compatible(nil) {
		t.Fatal("unexpected zero metadata")
	}
	if _, err := z.MarshalBinary(); err == nil {
		t.Fatal("expected error marshaling uninitialized Sketch")
	}
	if _, err := z.AppendBinary(nil); err == nil {
		t.Fatal("expected error appending uninitialized Sketch")
	}
	if z.String() != "countmin[width=0 depth=0 total=0]" {
		t.Fatalf("String() = %q", z.String())
	}
	z.Clear()
	if c := z.Clone(); c.Width() != 0 {
		t.Fatal("unexpected zero clone")
	}

	s := NewWithParams(64, 4)
	s.Add([]byte("foo"), 5)
	s.AddString("foo", 7)
	if got := s.EstimateString("foo"); got != 12 {
		t.Fatalf("EstimateString(foo) = %d, want 12", got)
	}
	if got := s.Estimate([]byte("foo")); got != 12 {
		t.Fatalf("Estimate(foo) = %d, want 12", got)
	}
	if s.Total() != 12 {
		t.Fatalf("Total() = %d, want 12", s.Total())
	}
	other := NewWithParams(64, 4)
	other.AddString("foo", 3)
	s.Union(other)
	if s.Total() != 15 || s.EstimateString("foo") != 15 {
		t.Fatal("Union failed")
	}
	c := s.Clone()
	s.Clear()
	if s.Total() != 0 || s.EstimateString("foo") != 0 || c.Total() != 15 || c.EstimateString("foo") != 15 {
		t.Fatal("Clear failed or mutated clone")
	}

	// Saturating addition.
	if got := satAdd(math.MaxUint64, 5); got != math.MaxUint64 {
		t.Fatalf("satAdd overflow = %d", got)
	}
}

func TestSketch_SerializationAndValidation(t *testing.T) {
	t.Parallel()
	s := NewWithParams(16, 3)
	s.AddString("alpha", 9)
	raw, err := s.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary failed: %v", err)
	}
	appended, err := s.AppendBinary([]byte("pfx:"))
	if err != nil || string(appended[:4]) != "pfx:" || !slices.Equal(appended[4:], raw) {
		t.Fatalf("AppendBinary mismatch: err=%v len=%d", err, len(appended))
	}

	var decoded Sketch
	if err := decoded.UnmarshalBinary(raw); err != nil {
		t.Fatalf("UnmarshalBinary failed: %v", err)
	}
	if !decoded.Compatible(s) || decoded.Total() != 9 || decoded.EstimateString("alpha") < 9 {
		t.Fatal("roundtrip mismatch")
	}

	cases := []struct {
		name   string
		mutate func([]byte) []byte
	}{
		{name: "truncated", mutate: func(b []byte) []byte { return b[:wireHeaderSize-1] }},
		{name: "bad_magic", mutate: func(b []byte) []byte { c := slices.Clone(b); c[0] = 'X'; return c }},
		{name: "bad_version", mutate: func(b []byte) []byte { c := slices.Clone(b); c[4] = 9; return c }},
		{name: "reserved", mutate: func(b []byte) []byte { c := slices.Clone(b); c[5] = 1; return c }},
		{
			name: "zero_width",
			mutate: func(b []byte) []byte {
				c := slices.Clone(b)
				binary.LittleEndian.PutUint32(c[8:12], 0)
				return c
			},
		},
		{
			name: "zero_depth",
			mutate: func(b []byte) []byte {
				c := slices.Clone(b)
				binary.LittleEndian.PutUint32(c[12:16], 0)
				return c
			},
		},
		{
			name: "overflow_cells",
			mutate: func(b []byte) []byte {
				c := slices.Clone(b)
				binary.LittleEndian.PutUint32(c[8:12], math.MaxUint32)
				binary.LittleEndian.PutUint32(c[12:16], math.MaxUint32)
				return c
			},
		},
		{name: "bad_len", mutate: func(b []byte) []byte { return append(slices.Clone(b), 0) }},
		{
			name: "cell_exceeds_total",
			mutate: func(b []byte) []byte {
				c := slices.Clone(b)
				binary.LittleEndian.PutUint64(c[wireHeaderSize:wireHeaderSize+8], 999)
				return c
			},
		},
		{
			name: "row_sum_mismatch",
			mutate: func(b []byte) []byte {
				c := slices.Clone(b)
				binary.LittleEndian.PutUint64(c[16:24], 10)
				return c
			},
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			target := NewWithParams(8, 2)
			target.AddString("keep", 5)
			if err := target.UnmarshalBinary(tc.mutate(raw)); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			if target.Width() != 8 || target.Depth() != 2 || target.Total() != 5 {
				t.Fatalf("UnmarshalBinary mutated receiver on error for %s", tc.name)
			}
		})
	}

	if NewWithParams(8, 2).Compatible(NewWithParams(8, 3)) {
		t.Fatal("expected mismatched depth to be incompatible")
	}
	if NewWithParams(8, 2).Compatible(NewWithParams(16, 2)) {
		t.Fatal("expected mismatched width to be incompatible")
	}
	if NewWithParams(8, 2).Compatible(nil) {
		t.Fatal("expected nil sketch to be incompatible")
	}
}

func TestSketch_ByteSizeOverflowAndSaturationRoundtrip(t *testing.T) {
	t.Parallel()

	// NewWithParams rejects width*depth*8 overflowing int.
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected byte-size overflow panic")
			}
		}()
		w := 1 << 20
		d := int(uint64(math.MaxInt-wireHeaderSize)/8/uint64(w)) + 1
		_ = NewWithParams(w, d)
	}()

	// Row > 0 sum mismatch must fail UnmarshalBinary.
	src := NewWithParams(4, 2)
	src.AddString("a", 5)
	raw, err := src.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	// Corrupt row 1, col 0 (offset wireHeaderSize + 4*8).
	bad := slices.Clone(raw)
	bad[wireHeaderSize+4*8]++
	var dst Sketch
	if err := dst.UnmarshalBinary(bad); err == nil {
		t.Fatal("expected UnmarshalBinary error on row 1 sum mismatch")
	}

	// Saturating Add/Union roundtrip preserves total == math.MaxUint64.
	a := NewWithParams(4, 2)
	b := NewWithParams(4, 2)
	a.AddString("hot", math.MaxUint64-2)
	b.AddString("hot", 10)
	a.Union(b)
	satRaw, err := a.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary saturated: %v", err)
	}
	var satDst Sketch
	if err := satDst.UnmarshalBinary(satRaw); err != nil {
		t.Fatalf("UnmarshalBinary saturated: %v", err)
	}
	if satDst.Total() != math.MaxUint64 {
		t.Fatalf("Total() = %d, want MaxUint64", satDst.Total())
	}
}
