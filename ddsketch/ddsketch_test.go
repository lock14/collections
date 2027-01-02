package ddsketch

import (
	"encoding/binary"
	"math"
	"slices"
	"strings"
	"testing"
)

func assertPanics(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("%s: expected panic", name)
		}
	}()
	fn()
}

func TestSketch_OptionsAndPanics(t *testing.T) {
	t.Parallel()

	s := New(WithRelativeAccuracy(0.05), WithMaxBins(64))
	if s.RelativeAccuracy() != 0.05 || s.MaxBins() != 64 {
		t.Fatalf("got alpha=%g maxBins=%d, want 0.05/64", s.RelativeAccuracy(), s.MaxBins())
	}

	var zero Sketch
	if zero.RelativeAccuracy() != DefaultRelativeAccuracy || zero.MaxBins() != DefaultMaxBins {
		t.Fatalf("zero defaults: alpha=%g maxBins=%d", zero.RelativeAccuracy(), zero.MaxBins())
	}
	if zero.Count() != 0 {
		t.Fatalf("zero Count = %d, want 0", zero.Count())
	}
	if _, ok := zero.Quantile(0.5); ok {
		t.Fatal("expected empty Quantile ok=false")
	}
	if _, ok := zero.Min(); ok {
		t.Fatal("expected empty Min ok=false")
	}
	if _, ok := zero.Max(); ok {
		t.Fatal("expected empty Max ok=false")
	}
	if zero.Compatible(nil) {
		t.Fatal("expected Compatible(nil) == false")
	}
	if !zero.Compatible(New()) {
		t.Fatal("expected zero compatible with New()")
	}
	if zero.String() != "ddsketch[alpha=0.01 maxBins=2048 count=0]" {
		t.Fatalf("zero String = %q", zero.String())
	}

	zero.Add(42)
	if zero.Count() != 1 {
		t.Fatalf("zero after Add Count = %d, want 1", zero.Count())
	}
	zero.AddN(100, 0)
	if zero.Count() != 1 {
		t.Fatalf("AddN(v, 0) mutated count: %d", zero.Count())
	}

	badOpts := []struct {
		name string
		opts []Option
	}{
		{"nil_opt", []Option{nil}},
		{"alpha_nan", []Option{WithRelativeAccuracy(math.NaN())}},
		{"alpha_inf", []Option{WithRelativeAccuracy(math.Inf(1))}},
		{"alpha_low", []Option{WithRelativeAccuracy(MinRelativeAccuracy / 2)}},
		{"alpha_high", []Option{WithRelativeAccuracy(MaxRelativeAccuracy + 0.01)}},
		{"bins_low", []Option{WithMaxBins(MinMaxBins - 1)}},
		{"bins_high", []Option{WithMaxBins(MaxMaxBins + 1)}},
	}
	for _, tc := range badOpts {
		t.Run(tc.name, func(t *testing.T) {
			assertPanics(t, tc.name, func() { _ = New(tc.opts...) })
		})
	}

	for _, badV := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		assertPanics(t, "Add bad", func() { s.Add(badV) })
		assertPanics(t, "AddN(bad, 0)", func() { s.AddN(badV, 0) })
	}
	for _, badQ := range []float64{math.NaN(), -0.01, 1.01} {
		assertPanics(t, "Quantile bad", func() { _, _ = s.Quantile(badQ) })
	}
	assertPanics(t, "Union nil", func() { s.Union(nil) })
	assertPanics(t, "Union incompatible alpha", func() { s.Union(New(WithRelativeAccuracy(0.02))) })
	assertPanics(t, "Union incompatible maxBins", func() { s.Union(New(WithRelativeAccuracy(0.05), WithMaxBins(32))) })
}

func TestSketch_SignedZeroSubnormalAndExtremes(t *testing.T) {
	t.Parallel()

	s := New(WithRelativeAccuracy(0.01), WithMaxBins(64))
	s.Add(math.Copysign(0, -1))
	s.Add(minNormalFloat64 / 2)
	s.Add(-minNormalFloat64 / 2)
	s.Add(math.MaxFloat64)
	s.Add(-math.MaxFloat64)
	s.Add(10.0)
	s.Add(-10.0)
	s.AddAll(slices.Values([]float64{0, 1.0, -1.0}))

	if s.Count() != 10 {
		t.Fatalf("Count = %d, want 10", s.Count())
	}
	minV, ok := s.Min()
	if !ok || minV != -math.MaxFloat64 {
		t.Fatalf("Min = %v, %v", minV, ok)
	}
	maxV, ok := s.Max()
	if !ok || maxV != math.MaxFloat64 {
		t.Fatalf("Max = %v, %v", maxV, ok)
	}
	if q0, ok := s.Quantile(0); !ok || q0 != minV {
		t.Fatalf("Quantile(0) = %v, want %v", q0, minV)
	}
	if q1, ok := s.Quantile(1); !ok || q1 != maxV {
		t.Fatalf("Quantile(1) = %v, want %v", q1, maxV)
	}
	if qMid, ok := s.Quantile(0.5); !ok || qMid != 0 {
		t.Fatalf("Quantile(0.5) = %v, want 0", qMid)
	}
	if math.Float64bits(s.minVal) == negZeroBits {
		t.Fatal("negative zero leaked into minVal")
	}

	// Single negative-zero value normalizes to +0.0.
	nz := New()
	nz.Add(math.Copysign(0, -1))
	if bits := math.Float64bits(nz.minVal); bits != 0 {
		t.Fatalf("minVal bits = %x, want 0", bits)
	}
	if bits := math.Float64bits(nz.maxVal); bits != 0 {
		t.Fatalf("maxVal bits = %x, want 0", bits)
	}

	// Saturation check.
	sat := New()
	sat.AddN(1, math.MaxUint64-2)
	sat.AddN(1, 10)
	if sat.Count() != math.MaxUint64 {
		t.Fatalf("saturated Count = %d, want MaxUint64", sat.Count())
	}
	sat.Union(sat)
	if sat.Count() != math.MaxUint64 {
		t.Fatalf("self-Union saturated Count = %d, want MaxUint64", sat.Count())
	}

	// Clear resets counts and preserves config.
	s.Clear()
	if s.Count() != 0 || s.RelativeAccuracy() != 0.01 || s.MaxBins() != 64 {
		t.Fatalf("after Clear: %s", s.String())
	}
	if _, ok := s.Quantile(0.5); ok {
		t.Fatal("expected empty after Clear")
	}
}

func TestSketch_CollapsingAndUnion(t *testing.T) {
	t.Parallel()

	// Exercise low-insert, high-insert within cap, and collapsing high-insert.
	s := New(WithRelativeAccuracy(0.1), WithMaxBins(4))
	s.Add(100)
	s.Add(1)     // low insert within cap -> prepend
	s.Add(1000)  // high insert within/over cap
	s.Add(1e12)  // collapses lowest bins
	s.Add(1e-6)  // low insert when already at maxBins -> folds into bins[0]
	s.Add(-100)  // negative store
	s.Add(-1e12) // negative store collapse
	s.Add(0)     // zero bucket
	if s.Count() != 8 {
		t.Fatalf("Count = %d, want 8", s.Count())
	}
	if len(s.pos.bins) > 4 || len(s.neg.bins) > 4 {
		t.Fatalf("bins exceeded maxBins=4: pos=%d neg=%d", len(s.pos.bins), len(s.neg.bins))
	}

	// Union into empty zero value.
	var dst Sketch
	src := New()
	src.Add(10)
	src.Add(-5)
	dst.Union(src)
	if dst.Count() != 2 {
		t.Fatalf("dst.Count = %d, want 2", dst.Count())
	}
	dst.Union(New())
	if dst.Count() != 2 {
		t.Fatalf("union with empty changed count: %d", dst.Count())
	}
	// Union with smaller/larger min/max.
	other := New()
	other.Add(-100)
	other.Add(1000)
	dst.Union(other)
	minV, _ := dst.Min()
	maxV, _ := dst.Max()
	if minV != -100 || maxV != 1000 {
		t.Fatalf("merged min/max = (%v, %v), want (-100, 1000)", minV, maxV)
	}
	// Clone independence.
	cl := dst.Clone()
	cl.Add(5000)
	if maxOrig, _ := dst.Max(); maxOrig != 1000 {
		t.Fatalf("Clone mutation leaked to original: %v", maxOrig)
	}
	// Self-union doubles count without mutating min/max.
	dst.Union(&dst)
	if dst.Count() != 8 {
		t.Fatalf("self-Union Count = %d, want 8", dst.Count())
	}

	// Union when s is non-empty and other has overlapping/collapsed bins with
	// zero holes in bins[].
	a := New(WithRelativeAccuracy(0.1), WithMaxBins(4))
	b := New(WithRelativeAccuracy(0.1), WithMaxBins(4))
	a.Add(1)
	a.Add(100)
	b.Add(10)
	b.Add(100000)
	a.Union(b)
	if a.Count() != 4 || len(a.pos.bins) > 4 {
		t.Fatalf("collapsed union mismatch: count=%d len=%d", a.Count(), len(a.pos.bins))
	}
}

func TestSketch_UnmarshalBinaryValidation(t *testing.T) {
	t.Parallel()

	s := New(WithRelativeAccuracy(0.05), WithMaxBins(16))
	s.Add(-12.5)
	s.Add(0)
	s.Add(1.5)
	s.Add(250.0)
	raw, err := s.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	framed, err := s.AppendBinary([]byte("hdr:"))
	if err != nil || string(framed[:4]) != "hdr:" || !slices.Equal(framed[4:], raw) {
		t.Fatalf("AppendBinary mismatch: err=%v", err)
	}

	var emptyRaw []byte
	emptyRaw, err = New(WithRelativeAccuracy(0.05), WithMaxBins(16)).MarshalBinary()
	if err != nil {
		t.Fatalf("empty MarshalBinary: %v", err)
	}

	mutate := func(base []byte, fn func([]byte)) []byte {
		cp := slices.Clone(base)
		fn(cp)
		return cp
	}

	shiftOffset := func(val float64, off int, adj int32) []byte {
		one := New(WithRelativeAccuracy(0.01), WithMaxBins(2048))
		one.Add(val)
		b, _ := one.MarshalBinary()
		orig := int32(binary.LittleEndian.Uint32(b[off : off+4]))
		binary.LittleEndian.PutUint32(b[off:off+4], uint32(orig+adj))
		return b
	}

	cases := []struct {
		name    string
		data    []byte
		wantErr string
	}{
		{"truncated_header", raw[:10], "truncated header"},
		{"bad_magic", mutate(raw, func(b []byte) { b[0] = 'X' }), "invalid magic"},
		{"bad_version", mutate(raw, func(b []byte) { b[4] = 2 }), "unsupported version"},
		{"reserved_nonzero", mutate(raw, func(b []byte) { b[5] = 1 }), "reserved header"},
		{"alpha_nan", mutate(raw, func(b []byte) { binary.LittleEndian.PutUint64(b[8:16], math.Float64bits(math.NaN())) }), "relative accuracy"},
		{"alpha_pos_inf", mutate(raw, func(b []byte) { binary.LittleEndian.PutUint64(b[8:16], math.Float64bits(math.Inf(1))) }), "relative accuracy"},
		{"alpha_neg_inf", mutate(raw, func(b []byte) { binary.LittleEndian.PutUint64(b[8:16], math.Float64bits(math.Inf(-1))) }), "relative accuracy"},
		{"alpha_low", mutate(raw, func(b []byte) { binary.LittleEndian.PutUint64(b[8:16], math.Float64bits(1e-7)) }), "relative accuracy"},
		{"alpha_high", mutate(raw, func(b []byte) { binary.LittleEndian.PutUint64(b[8:16], math.Float64bits(0.9)) }), "relative accuracy"},
		{"maxbins_low", mutate(raw, func(b []byte) { binary.LittleEndian.PutUint32(b[16:20], 1) }), "max bins"},
		{"maxbins_high", mutate(raw, func(b []byte) { binary.LittleEndian.PutUint32(b[16:20], MaxMaxBins+1) }), "max bins"},
		{"trailing_byte", append(slices.Clone(raw), 0x00), "trailing bytes"},
		{"empty_nonzero_min", mutate(emptyRaw, func(b []byte) { binary.LittleEndian.PutUint64(b[28:36], math.Float64bits(1.0)) }), "zero min/max"},
		{"empty_nonzero_max", mutate(emptyRaw, func(b []byte) { binary.LittleEndian.PutUint64(b[36:44], math.Float64bits(1.0)) }), "zero min/max"},
		{"empty_pos_nonzero_offset", mutate(emptyRaw, func(b []byte) { binary.LittleEndian.PutUint32(b[44:48], 1) }), "zero offset"},
		{"empty_neg_nonzero_offset", mutate(emptyRaw, func(b []byte) { binary.LittleEndian.PutUint32(b[52:56], 1) }), "zero offset"},
		{"nonfinite_min", mutate(raw, func(b []byte) { binary.LittleEndian.PutUint64(b[28:36], math.Float64bits(math.Inf(-1))) }), "non-finite min/max"},
		{"nonfinite_max", mutate(raw, func(b []byte) { binary.LittleEndian.PutUint64(b[36:44], math.Float64bits(math.Inf(1))) }), "non-finite min/max"},
		{"negzero_min", mutate(raw, func(b []byte) { binary.LittleEndian.PutUint64(b[28:36], negZeroBits) }), "negative zero"},
		{"negzero_max", mutate(raw, func(b []byte) { binary.LittleEndian.PutUint64(b[36:44], negZeroBits) }), "negative zero"},
		{"min_gt_max", mutate(raw, func(b []byte) {
			binary.LittleEndian.PutUint64(b[28:36], math.Float64bits(500.0))
			binary.LittleEndian.PutUint64(b[36:44], math.Float64bits(1.0))
		}), "min exceeds max"},
		{"pos_max_below_normal", mutate(raw, func(b []byte) {
			binary.LittleEndian.PutUint64(b[28:36], math.Float64bits(-100.0))
			binary.LittleEndian.PutUint64(b[36:44], math.Float64bits(0.0))
		}), "inconsistent with non-empty positive store"},
		{"neg_min_above_neg_normal", mutate(raw, func(b []byte) {
			binary.LittleEndian.PutUint64(b[28:36], math.Float64bits(0.0))
			binary.LittleEndian.PutUint64(b[36:44], math.Float64bits(500.0))
		}), "inconsistent with non-empty negative store"},
		{"pos_max_bin_mismatch", func() []byte {
			one := New(WithRelativeAccuracy(0.01), WithMaxBins(2048))
			one.Add(1.0)
			b, _ := one.MarshalBinary()
			binary.LittleEndian.PutUint32(b[44:48], 35000)
			return b
		}(), "positive store max bin inconsistent with max"},
		{"pos_max_bin_plus2", shiftOffset(1.0, 44, 2), "positive store max bin inconsistent with max"},
		{"pos_max_bin_minus2", shiftOffset(1.0, 44, -2), "positive store max bin inconsistent with max"},
		{"neg_min_bin_mismatch", func() []byte {
			one := New(WithRelativeAccuracy(0.01), WithMaxBins(2048))
			one.Add(-1.0)
			b, _ := one.MarshalBinary()
			binary.LittleEndian.PutUint32(b[52:56], 35000)
			return b
		}(), "negative store max bin inconsistent with min"},
		{"neg_min_bin_plus2", shiftOffset(-1.0, 52, 2), "negative store max bin inconsistent with min"},
		{"neg_min_bin_minus2", shiftOffset(-1.0, 52, -2), "negative store max bin inconsistent with min"},
		{"pos_empty_with_pos_max", func() []byte {
			z := New(WithRelativeAccuracy(0.05), WithMaxBins(16))
			z.Add(0)
			b, _ := z.MarshalBinary()
			binary.LittleEndian.PutUint64(b[36:44], math.Float64bits(10.0))
			return b
		}(), "empty positive store"},
		{"neg_empty_with_neg_min", func() []byte {
			z := New(WithRelativeAccuracy(0.05), WithMaxBins(16))
			z.Add(0)
			b, _ := z.MarshalBinary()
			binary.LittleEndian.PutUint64(b[28:36], math.Float64bits(-10.0))
			return b
		}(), "empty negative store"},
		{"pos_only_with_zero_min", func() []byte {
			p := New(WithRelativeAccuracy(0.05), WithMaxBins(16))
			p.Add(10)
			p.Add(20)
			b, _ := p.MarshalBinary()
			binary.LittleEndian.PutUint64(b[28:36], math.Float64bits(0.0))
			return b
		}(), "positive-only sketch"},
		{"neg_only_with_zero_max", func() []byte {
			n := New(WithRelativeAccuracy(0.05), WithMaxBins(16))
			n.Add(-20)
			n.Add(-10)
			b, _ := n.MarshalBinary()
			binary.LittleEndian.PutUint64(b[36:44], math.Float64bits(0.0))
			return b
		}(), "negative-only sketch"},
		{"zero_bucket_outside_min", func() []byte {
			zp := New(WithRelativeAccuracy(0.05), WithMaxBins(16))
			zp.Add(0)
			zp.Add(10)
			b, _ := zp.MarshalBinary()
			binary.LittleEndian.PutUint64(b[28:36], math.Float64bits(10.0))
			return b
		}(), "zero bucket"},
		{"single_obs_min_ne_max", func() []byte {
			one := New(WithRelativeAccuracy(0.05), WithMaxBins(16))
			one.Add(10)
			b, _ := one.MarshalBinary()
			binary.LittleEndian.PutUint64(b[36:44], math.Float64bits(20.0))
			return b
		}(), "single observation"},
		{"pos_len_exceeds_maxbins", mutate(raw, func(b []byte) { binary.LittleEndian.PutUint32(b[48:52], 17) }), "exceeds maxBins"},
		{"pos_offset_oob_high", mutate(raw, func(b []byte) { binary.LittleEndian.PutUint32(b[44:48], uint32(math.MaxInt32)) }), "out of bounds"},
		{"pos_offset_oob_low", mutate(raw, func(b []byte) {
			neg := int32(math.MinInt32)
			binary.LittleEndian.PutUint32(b[44:48], uint32(neg))
		}), "out of bounds"},
		{"pos_truncated_bins_dos", mutate(emptyRaw, func(b []byte) {
			binary.LittleEndian.PutUint64(b[8:16], math.Float64bits(MinRelativeAccuracy))
			binary.LittleEndian.PutUint32(b[16:20], MaxMaxBins)
			binary.LittleEndian.PutUint32(b[48:52], MaxMaxBins)
		}), "truncated store bins"},
		{"pos_invalid_uvarint", func() []byte {
			// Replace first bin with an unterminated continuation byte sequence while keeping len >= 60.
			out := slices.Clone(raw)
			out[wireHeaderSize+8] = 0x80
			out[wireHeaderSize+9] = 0x80
			for i := wireHeaderSize + 10; i < len(out); i++ {
				out[i] = 0x80
			}
			return out
		}(), "invalid uvarint"},
		{"pos_first_bin_zero", mutate(raw, func(b []byte) { b[wireHeaderSize+8] = 0 }), "boundary bin"},
		{"pos_noncanonical_uvarint", func() []byte {
			// Replace first bin uvarint with non-canonical 2-byte encoding [0x81, 0x00].
			out := slices.Clone(raw[:wireHeaderSize+8])
			out = append(out, 0x81, 0x00)
			out = append(out, raw[wireHeaderSize+9:]...)
			return out
		}(), "non-canonical uvarint"},
		{"neg_truncated_header", func() []byte {
			posOnly := New(WithRelativeAccuracy(0.05), WithMaxBins(16))
			posOnly.Add(1.5)
			posOnly.Add(250.0)
			b, _ := posOnly.MarshalBinary()
			return b[:len(b)-4]
		}(), "truncated store header"},
	}

	sentinel := New(WithRelativeAccuracy(0.02), WithMaxBins(8))
	sentinel.Add(7)
	wantRaw, _ := sentinel.MarshalBinary()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dst := sentinel.Clone()
			err := dst.UnmarshalBinary(tc.data)
			if err == nil {
				t.Fatalf("%s: expected error", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("%s: error %q does not contain %q", tc.name, err.Error(), tc.wantErr)
			}
			gotRaw, _ := dst.MarshalBinary()
			if !slices.Equal(gotRaw, wantRaw) {
				t.Fatalf("%s: failed UnmarshalBinary mutated dst", tc.name)
			}
		})
	}
}

func TestSketch_BoundaryValues(t *testing.T) {
	t.Parallel()

	// Exact inclusive valid option boundaries (also round-tripped through binary).
	for _, tc := range []struct {
		name    string
		alpha   float64
		maxBins int
	}{
		{"min_bounds", MinRelativeAccuracy, MinMaxBins},
		{"max_bounds", MaxRelativeAccuracy, MaxMaxBins},
	} {
		s := New(WithRelativeAccuracy(tc.alpha), WithMaxBins(tc.maxBins))
		s.Add(minNormalFloat64)
		s.Add(-minNormalFloat64)
		if s.pos.count != 1 || s.neg.count != 1 || s.zeroCount != 0 {
			t.Fatalf("%s: minNormal misclassified: pos=%d neg=%d zero=%d",
				tc.name, s.pos.count, s.neg.count, s.zeroCount)
		}
		raw, err := s.MarshalBinary()
		if err != nil {
			t.Fatalf("%s MarshalBinary: %v", tc.name, err)
		}
		var dec Sketch
		if err := dec.UnmarshalBinary(raw); err != nil {
			t.Fatalf("%s UnmarshalBinary: %v", tc.name, err)
		}
		if !dec.Compatible(s) || dec.Count() != 2 {
			t.Fatalf("%s decoded mismatch", tc.name)
		}
	}

	// Reject reserved bytes [6] and [7], and boundary zero in last bin.
	base := New(WithRelativeAccuracy(0.05), WithMaxBins(16))
	base.Add(10)
	base.Add(100)
	raw, _ := base.MarshalBinary()
	for _, idx := range []int{6, 7} {
		cp := slices.Clone(raw)
		cp[idx] = 1
		var dec Sketch
		if err := dec.UnmarshalBinary(cp); err == nil {
			t.Fatalf("expected error for reserved byte %d", idx)
		}
	}
	lastZero := slices.Clone(raw)
	lastZero[len(lastZero)-9] = 0 // last bin of pos store before 8-byte empty neg store header
	var dec Sketch
	if err := dec.UnmarshalBinary(lastZero); err == nil {
		t.Fatal("expected error for zero last bin")
	}

	// Exact satAdd non-overflow boundary.
	if got := satAdd(math.MaxUint64-5, 5); got != math.MaxUint64 {
		t.Fatalf("satAdd boundary = %d, want MaxUint64", got)
	}
	if got := satAdd(math.MaxUint64-5, 4); got != math.MaxUint64-1 {
		t.Fatalf("satAdd below boundary = %d, want MaxUint64-1", got)
	}

	// Verify exact minVal == -minNormalFloat64 passes decoder consistency.
	negOnly := New()
	negOnly.Add(-minNormalFloat64)
	nRaw, _ := negOnly.MarshalBinary()
	if err := dec.UnmarshalBinary(nRaw); err != nil {
		t.Fatalf("negOnly UnmarshalBinary: %v", err)
	}

	// Verify ±1 rounding margin is accepted for both positive and negative max bin checks.
	for _, tc := range []struct {
		name string
		val  float64
		off  int
		adj  int32
	}{
		{"pos_plus_one", 1.0, 44, 1},
		{"pos_minus_one", 1.0, 44, -1},
		{"neg_plus_one", -1.0, 52, 1},
		{"neg_minus_one", -1.0, 52, -1},
	} {
		one := New(WithRelativeAccuracy(0.01), WithMaxBins(2048))
		one.Add(tc.val)
		b, _ := one.MarshalBinary()
		orig := int32(binary.LittleEndian.Uint32(b[tc.off : tc.off+4]))
		binary.LittleEndian.PutUint32(b[tc.off:tc.off+4], uint32(orig+tc.adj))
		if err := dec.UnmarshalBinary(b); err != nil {
			t.Fatalf("%s: expected ±1 margin to succeed, got %v", tc.name, err)
		}
	}

	// Verify downward in-place shift reuses capacity without exceeding maxBins.
	desc := New(WithRelativeAccuracy(0.05), WithMaxBins(64))
	for i := 50; i >= 1; i-- {
		desc.Add(float64(i))
	}
	if desc.Count() != 50 {
		t.Fatalf("desc Count = %d, want 50", desc.Count())
	}
	if p50, ok := desc.Quantile(0.5); !ok || math.Abs(p50-25)/25 > 0.06 {
		t.Fatalf("desc p50 = %v, ok=%v", p50, ok)
	}

	// Verify valueOf clamps +Inf at extreme alpha=0.5 and MaxFloat64.
	extreme := New(WithRelativeAccuracy(MaxRelativeAccuracy), WithMaxBins(16))
	extreme.Add(math.MaxFloat64)
	extreme.Add(math.MaxFloat64 / 2)
	if q, ok := extreme.Quantile(0.5); !ok || math.IsInf(q, 0) || q > math.MaxFloat64 {
		t.Fatalf("extreme Quantile(0.5) = %v, ok=%v", q, ok)
	}
}
