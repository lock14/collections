package bloom

import (
	"encoding/binary"
	"math"
	"slices"
	"testing"
)

func TestBytesFilter_ConstructorsAndPanics(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		fn        func()
		wantPanic bool
	}{
		{name: "NewBytes valid", fn: func() { _ = NewBytes(100, 0.01) }},
		{name: "NewBytesWithParams valid", fn: func() { _ = NewBytesWithParams(128, 3) }},
		{name: "NewBytes non-positive", fn: func() { _ = NewBytes(0, 0.01) }, wantPanic: true},
		{name: "NewBytes bad rate", fn: func() { _ = NewBytes(10, 1.0) }, wantPanic: true},
		{name: "NewBytesWithParams zero bits", fn: func() { _ = NewBytesWithParams(0, 3) }, wantPanic: true},
		{name: "NewBytesWithParams overflow bits", fn: func() { _ = NewBytesWithParams(math.MaxInt, 3) }, wantPanic: true},
		{name: "NewBytesWithParams zero hashes", fn: func() { _ = NewBytesWithParams(64, 0) }, wantPanic: true},
		{name: "zero Add panics", fn: func() { var f BytesFilter; f.Add([]byte("x")) }, wantPanic: true},
		{name: "zero AddString panics", fn: func() { var f BytesFilter; f.AddString("x") }, wantPanic: true},
		{
			name: "incompatible Union panics",
			fn: func() {
				a := NewBytesWithParams(64, 3)
				b := NewBytesWithParams(128, 3)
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

	maxU32 := uint64(math.MaxUint32)
	if uint64(math.MaxInt) > maxU32 {
		t.Run("NewBytesWithParams overflow hashes", func(t *testing.T) {
			t.Parallel()
			defer func() {
				if r := recover(); r == nil {
					t.Fatal("expected panic, got nil")
				}
			}()
			_ = NewBytesWithParams(64, int(maxU32+1))
		})
	}
}

func TestBytesFilter_ZeroValueAndCore(t *testing.T) {
	t.Parallel()
	var z BytesFilter
	if z.Has([]byte("a")) || z.HasString("a") || z.BitLen() != 0 || z.HashCount() != 0 || z.SetBits() != 0 {
		t.Fatalf("unexpected zero state")
	}
	if z.EstimatedCount() != 0 || z.EstimatedFalsePositiveRate() != 0 {
		t.Fatalf("unexpected zero estimates")
	}
	if _, err := z.MarshalBinary(); err == nil {
		t.Fatal("expected error marshaling uninitialized BytesFilter")
	}
	if _, err := z.AppendBinary(nil); err == nil {
		t.Fatal("expected error appending uninitialized BytesFilter")
	}
	if z.String() != "bloom[bits=0 hashes=0]" {
		t.Fatalf("String() = %q", z.String())
	}
	if z.Compatible(nil) {
		t.Fatal("expected Compatible(nil) false")
	}
	z.Clear()
	z.AddAll(slices.Values([][]byte(nil)))
	if c := z.Clone(); c.BitLen() != 0 {
		t.Fatalf("unexpected clone BitLen: %d", c.BitLen())
	}

	f := NewBytes(200, 0.01)
	if f.EstimatedCount() != 0 || f.EstimatedFalsePositiveRate() != 0 {
		t.Fatal("expected zero estimates on empty initialized filter")
	}
	f.Add([]byte("alpha"))
	f.AddString("beta")
	f.AddAll(slices.Values([][]byte{[]byte("gamma")}))
	if !f.HasString("alpha") || !f.Has([]byte("beta")) || !f.HasString("gamma") {
		t.Fatal("false negative detected")
	}
	if f.EstimatedCount() == 0 || f.EstimatedFalsePositiveRate() <= 0 {
		t.Fatal("expected positive estimates after insert")
	}
	g := NewBytesWithParams(f.BitLen(), f.HashCount())
	g.AddString("delta")
	if !f.Compatible(g) {
		t.Fatal("expected independently constructed filters compatible")
	}
	f.Union(g)
	if !f.HasString("delta") {
		t.Fatal("missing merged key after Union")
	}
	c := f.Clone()
	f.Clear()
	if f.SetBits() != 0 || !c.HasString("delta") {
		t.Fatal("Clear affected clone or failed to zero f")
	}

	// Full filter branch in EstimatedCount.
	tiny := NewBytesWithParams(8, 3)
	for i := range tiny.words {
		tiny.words[i] = math.MaxUint64
	}
	tiny.words[0] = (1 << 8) - 1
	if got := tiny.EstimatedCount(); got != 8 {
		t.Fatalf("full EstimatedCount() = %d, want 8", got)
	}
}

func TestBytesFilter_SerializationAndValidation(t *testing.T) {
	t.Parallel()
	f := NewBytesWithParams(70, 4)
	f.AddString("pkg/foo")
	f.Add([]byte("pkg/bar"))
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary failed: %v", err)
	}
	appended, err := f.AppendBinary([]byte("pfx:"))
	if err != nil || string(appended[:4]) != "pfx:" || !slices.Equal(appended[4:], raw) {
		t.Fatalf("AppendBinary mismatch: err=%v len=%d", err, len(appended))
	}

	var decoded BytesFilter
	if err := decoded.UnmarshalBinary(raw); err != nil {
		t.Fatalf("UnmarshalBinary failed: %v", err)
	}
	if !decoded.Compatible(f) || decoded.SetBits() != f.SetBits() {
		t.Fatal("roundtrip mismatch")
	}
	if !decoded.Has([]byte("pkg/foo")) || !decoded.HasString("pkg/bar") {
		t.Fatal("decoded missing inserted keys")
	}

	cases := []struct {
		name   string
		mutate func([]byte) []byte
	}{
		{name: "truncated", mutate: func(b []byte) []byte { return b[:bytesHeaderSize-1] }},
		{name: "bad_magic", mutate: func(b []byte) []byte { c := slices.Clone(b); c[0] = 'X'; return c }},
		{name: "bad_version", mutate: func(b []byte) []byte { c := slices.Clone(b); c[4] = 99; return c }},
		{name: "reserved_byte5", mutate: func(b []byte) []byte { c := slices.Clone(b); c[5] = 1; return c }},
		{
			name: "reserved_u32",
			mutate: func(b []byte) []byte {
				c := slices.Clone(b)
				binary.LittleEndian.PutUint32(c[20:24], 1)
				return c
			},
		},
		{
			name: "zero_bits",
			mutate: func(b []byte) []byte {
				c := slices.Clone(b)
				binary.LittleEndian.PutUint64(c[8:16], 0)
				return c
			},
		},
		{
			name: "overflow_bits",
			mutate: func(b []byte) []byte {
				c := slices.Clone(b)
				binary.LittleEndian.PutUint64(c[8:16], math.MaxUint64)
				return c
			},
		},
		{
			name: "zero_hashes",
			mutate: func(b []byte) []byte {
				c := slices.Clone(b)
				binary.LittleEndian.PutUint32(c[16:20], 0)
				return c
			},
		},
		{name: "bad_length", mutate: func(b []byte) []byte { return append(slices.Clone(b), 0) }},
		{
			name: "non_zero_padding",
			mutate: func(b []byte) []byte {
				c := slices.Clone(b)
				c[len(c)-1] |= 0x80
				return c
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			target := NewBytesWithParams(64, 3)
			target.AddString("keep-me")
			beforeBits := target.SetBits()
			if err := target.UnmarshalBinary(tc.mutate(raw)); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			if target.BitLen() != 64 || target.SetBits() != beforeBits || !target.HasString("keep-me") {
				t.Fatalf("UnmarshalBinary mutated receiver on error for %s", tc.name)
			}
		})
	}
}

func TestBytesFilter_ZeroAllocs(t *testing.T) {
	f := NewBytes(1024, 0.01)
	key := []byte("cache-key-123456")
	keyStr := "cache-key-123456"
	var sink bool
	if a := testing.AllocsPerRun(100, func() { f.Add(key) }); a != 0 {
		t.Fatalf("Add allocs = %v, want 0", a)
	}
	if a := testing.AllocsPerRun(100, func() { f.AddString(keyStr) }); a != 0 {
		t.Fatalf("AddString allocs = %v, want 0", a)
	}
	if a := testing.AllocsPerRun(100, func() { sink = f.Has(key) }); a != 0 {
		t.Fatalf("Has allocs = %v, want 0", a)
	}
	if a := testing.AllocsPerRun(100, func() { sink = f.HasString(keyStr) }); a != 0 {
		t.Fatalf("HasString allocs = %v, want 0", a)
	}
	_ = sink
}
