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
	if z.Count() != 0 || z.Precision() != DefaultPrecision || z.Compatible(nil) {
		t.Fatalf("unexpected zero state: count=%d p=%d", z.Count(), z.Precision())
	}
	if !z.Compatible(New()) {
		t.Fatal("zero value should be compatible with New()")
	}
	if z.String() != fmt.Sprintf("hll[p=%d count=0]", DefaultPrecision) {
		t.Fatalf("String() = %q", z.String())
	}

	raw, err := z.MarshalBinary()
	if err != nil || len(raw) != wireHeaderSize {
		t.Fatalf("zero MarshalBinary() = len %d, err %v", len(raw), err)
	}
	appended, err := z.AppendBinary([]byte("p:"))
	if err != nil || string(appended[:2]) != "p:" || !slices.Equal(appended[2:], raw) {
		t.Fatalf("zero AppendBinary() mismatch: err=%v len=%d", err, len(appended))
	}
	var dec Sketch
	if err := dec.UnmarshalBinary(raw); err != nil || !dec.Compatible(&z) || dec.Count() != 0 {
		t.Fatalf("zero roundtrip failed: err=%v", err)
	}

	z.Clear()
	z.AddAll(slices.Values([][]byte(nil)))
	if c := z.Clone(); c.Precision() != DefaultPrecision || c.Count() != 0 {
		t.Fatal("unexpected zero clone")
	}

	// Zero-value sketch accepts adds directly at DefaultPrecision.
	z.Add([]byte("alpha"))
	z.AddString("beta")
	z.AddHash(0xdeadbeef)
	z.AddAll(slices.Values([][]byte{[]byte("gamma")}))
	if z.Count() == 0 || z.regs != nil {
		t.Fatalf("expected non-zero sparse count on zero-value sketch, got count=%d dense=%v", z.Count(), z.regs != nil)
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
	if a.Count() != 0 || a.regs != nil || a.Precision() != 10 || c.Count() < 35 {
		t.Fatalf("Clear failed or mutated clone: a=%d p=%d c=%d", a.Count(), a.Precision(), c.Count())
	}
}

func TestSketch_SparseToDenseAndUnionModes(t *testing.T) {
	t.Parallel()

	// Exact transition boundary for p=8 (maxSparseCount = 16).
	h := New(WithPrecision(8))
	limit := maxSparseCount(8)
	for i := range limit {
		h.addRegister(8, uint32(i), 1)
	}
	if h.regs != nil || h.sparseCount != limit {
		t.Fatalf("expected sparse at exact limit %d: dense=%v count=%d", limit, h.regs != nil, h.sparseCount)
	}
	// Updating an existing register must not trigger promotion.
	h.addRegister(8, 0, 3)
	if h.regs != nil || h.sparseCount != limit {
		t.Fatalf("updating existing entry should stay sparse: dense=%v count=%d", h.regs != nil, h.sparseCount)
	}
	beforeCount := h.Count()
	// Adding one more distinct register triggers promotion.
	h.addRegister(8, uint32(limit), 1)
	if h.regs == nil || h.sparse != nil || h.sparseCount != 0 {
		t.Fatal("expected promotion to dense mode")
	}
	afterCount := h.Count()
	if afterCount < beforeCount {
		t.Fatalf("count dropped across promotion: before=%d after=%d", beforeCount, afterCount)
	}

	// Sparse + sparse staying sparse.
	s1 := New(WithPrecision(10))
	s2 := New(WithPrecision(10))
	s1.addRegister(10, 1, 2)
	s1.addRegister(10, 5, 4)
	s2.addRegister(10, 1, 3)
	s2.addRegister(10, 6, 1)
	s1.Union(s2)
	if s1.regs != nil || s1.sparseCount != 3 {
		t.Fatalf("expected sparse+sparse to stay sparse with 3 entries, got dense=%v count=%d", s1.regs != nil, s1.sparseCount)
	}
	if got := s1.materializeRegs(); got[1] != 3 || got[5] != 4 || got[6] != 1 {
		t.Fatalf("unexpected merged registers: [1]=%d [5]=%d [6]=%d", got[1], got[5], got[6])
	}

	// Self-union and empty union are no-ops.
	s1.Union(s1)
	s1.Union(New(WithPrecision(10)))
	if s1.sparseCount != 3 {
		t.Fatalf("self/empty union changed sparseCount to %d", s1.sparseCount)
	}

	// Dense + sparse and sparse + dense.
	dense := New(WithPrecision(8))
	for i := range 20 {
		dense.addRegister(8, uint32(i), 2)
	}
	sparse := New(WithPrecision(8))
	sparse.addRegister(8, 2, 7)
	sparse.addRegister(8, 30, 5)

	ds := dense.Clone()
	ds.Union(sparse)
	if got := ds.materializeRegs(); got[2] != 7 || got[30] != 5 || got[0] != 2 {
		t.Fatalf("dense+sparse mismatch: [0]=%d [2]=%d [30]=%d", got[0], got[2], got[30])
	}

	sd := sparse.Clone()
	sd.Union(dense)
	if sd.regs == nil || !slices.Equal(sd.regs, ds.regs) {
		t.Fatal("sparse+dense did not match dense+sparse")
	}

	// Dense + dense.
	dense2 := New(WithPrecision(8))
	for i := range 20 {
		dense2.addRegister(8, uint32(i), 4)
	}
	ds.Union(dense2)
	if ds.regs[0] != 4 || ds.regs[2] != 7 {
		t.Fatalf("dense+dense mismatch: [0]=%d [2]=%d", ds.regs[0], ds.regs[2])
	}

	// Sparse + sparse promoting to dense.
	pa := New(WithPrecision(8))
	pb := New(WithPrecision(8))
	for i := range 12 {
		pa.addRegister(8, uint32(i), 1)
		pb.addRegister(8, uint32(i+12), 1)
	}
	pa.Union(pb)
	if pa.regs == nil {
		t.Fatal("expected sparse+sparse union exceeding maxSparseCount to promote to dense")
	}
}

func TestSketch_ErtlEdgeCases(t *testing.T) {
	t.Parallel()

	// All registers at maxRank (61 for p=4) saturate at math.MaxUint64.
	hMax := New(WithPrecision(4))
	hMax.promoteToDense(4)
	for i := range hMax.regs {
		hMax.regs[i] = 61
	}
	if got := hMax.Count(); got != math.MaxUint64 {
		t.Fatalf("maxRank Count() = %d, want MaxUint64", got)
	}

	// Half registers at maxRank and half at 1 exercises hllTau(0.5) non-trivially.
	hTau := New(WithPrecision(4))
	hTau.promoteToDense(4)
	for i := range hTau.regs {
		if i < 8 {
			hTau.regs[i] = 61
		} else {
			hTau.regs[i] = 1
		}
	}
	if got := hTau.Count(); got == 0 || got == math.MaxUint64 {
		t.Fatalf("unexpected tau edge Count() = %d", got)
	}
}

func TestSketch_SerializationAndValidation(t *testing.T) {
	t.Parallel()

	// Sparse roundtrip.
	sp := New(WithPrecision(8))
	sp.AddString("k1")
	sp.AddString("k2")
	spRaw, err := sp.MarshalBinary()
	if err != nil {
		t.Fatalf("sparse MarshalBinary failed: %v", err)
	}
	var spDec Sketch
	if err := spDec.UnmarshalBinary(spRaw); err != nil {
		t.Fatalf("sparse UnmarshalBinary failed: %v", err)
	}
	if !spDec.Compatible(sp) || spDec.regs != nil || spDec.Count() != sp.Count() {
		t.Fatal("sparse roundtrip mismatch")
	}

	// Sparse roundtrip with >256 entries (heap buffer path).
	bigSp := New(WithPrecision(14))
	for i := range 300 {
		bigSp.addRegister(14, uint32(i*7), uint8((i%10)+1))
	}
	bigRaw, err := bigSp.MarshalBinary()
	if err != nil {
		t.Fatalf("big sparse MarshalBinary failed: %v", err)
	}
	var bigDec Sketch
	if err := bigDec.UnmarshalBinary(bigRaw); err != nil {
		t.Fatalf("big sparse UnmarshalBinary failed: %v", err)
	}
	if !slices.Equal(bigDec.materializeRegs(), bigSp.materializeRegs()) {
		t.Fatal("big sparse roundtrip mismatch")
	}

	// Dense roundtrip.
	dn := New(WithPrecision(8))
	for i := range 50 {
		dn.AddString(fmt.Sprintf("dense-%d", i))
	}
	if dn.regs == nil {
		t.Fatal("expected dense sketch")
	}
	dnRaw, err := dn.MarshalBinary()
	if err != nil {
		t.Fatalf("dense MarshalBinary failed: %v", err)
	}
	wantDenseLen := wireHeaderSize + (256*3)/4
	if len(dnRaw) != wantDenseLen {
		t.Fatalf("dense wire len = %d, want %d", len(dnRaw), wantDenseLen)
	}
	var dnDec Sketch
	if err := dnDec.UnmarshalBinary(dnRaw); err != nil {
		t.Fatalf("dense UnmarshalBinary failed: %v", err)
	}
	if dnDec.regs == nil || !slices.Equal(dnDec.regs, dn.regs) {
		t.Fatal("dense roundtrip mismatch")
	}

	cases := []struct {
		name string
		data []byte
	}{
		{name: "truncated", data: spRaw[:wireHeaderSize-1]},
		{name: "bad_magic", data: mutateBytes(spRaw, func(c []byte) { c[0] = 'X' })},
		{name: "bad_version", data: mutateBytes(spRaw, func(c []byte) { c[4] = 1 })},
		{name: "bad_precision", data: mutateBytes(spRaw, func(c []byte) { c[5] = 2 })},
		{name: "bad_mode", data: mutateBytes(spRaw, func(c []byte) { c[6] = 9 })},
		{name: "reserved", data: mutateBytes(spRaw, func(c []byte) { c[7] = 1 })},
		{name: "sparse_bad_len", data: append(slices.Clone(spRaw), 0)},
		{
			name: "sparse_too_many",
			data: func() []byte {
				b := []byte{wireMagic[0], wireMagic[1], wireMagic[2], wireMagic[3], wireVersion, 4, wireModeSparse, 0}
				b = append(b, 1, 0, 0, 65, 0, 0)
				return b
			}(),
		},
		{
			name: "sparse_unsorted",
			data: func() []byte {
				b := []byte{wireMagic[0], wireMagic[1], wireMagic[2], wireMagic[3], wireVersion, 8, wireModeSparse, 0}
				e1 := uint32(5<<6 | 1)
				e2 := uint32(5<<6 | 1)
				b = append(b, byte(e1), byte(e1>>8), byte(e1>>16), byte(e2), byte(e2>>8), byte(e2>>16))
				return b
			}(),
		},
		{
			name: "sparse_idx_oob",
			data: func() []byte {
				b := []byte{wireMagic[0], wireMagic[1], wireMagic[2], wireMagic[3], wireVersion, 4, wireModeSparse, 0}
				e := uint32(16<<6 | 1)
				b = append(b, byte(e), byte(e>>8), byte(e>>16))
				return b
			}(),
		},
		{
			name: "sparse_rank_zero",
			data: func() []byte {
				b := []byte{wireMagic[0], wireMagic[1], wireMagic[2], wireMagic[3], wireVersion, 4, wireModeSparse, 0}
				e := uint32(1 << 6)
				b = append(b, byte(e), byte(e>>8), byte(e>>16))
				return b
			}(),
		},
		{
			name: "sparse_rank_overflow",
			data: func() []byte {
				b := []byte{wireMagic[0], wireMagic[1], wireMagic[2], wireMagic[3], wireVersion, 4, wireModeSparse, 0}
				e := uint32(1<<6 | 62)
				b = append(b, byte(e), byte(e>>8), byte(e>>16))
				return b
			}(),
		},
		{name: "dense_bad_len", data: append(slices.Clone(dnRaw), 0)},
		{name: "dense_reg_overflow", data: mutateBytes(dnRaw, func(c []byte) { c[wireHeaderSize] = 0x3f })},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			target := New(WithPrecision(6))
			target.AddString("keep-me")
			beforeCount := target.Count()
			if err := target.UnmarshalBinary(tc.data); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			if target.Precision() != 6 || target.Count() != beforeCount {
				t.Fatalf("UnmarshalBinary mutated receiver on error for %s", tc.name)
			}
		})
	}
}

func mutateBytes(src []byte, fn func([]byte)) []byte {
	c := slices.Clone(src)
	fn(c)
	return c
}
