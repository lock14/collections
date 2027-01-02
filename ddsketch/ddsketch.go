// Package ddsketch provides a signed, bounded-memory DDSketch for streaming
// and distributed quantile estimation with provable relative-error guarantees.
//
// [Sketch] tracks positive and negative values using separate collapsing-lowest
// logarithmic bin stores plus an exact zero counter, exact minimum, and exact
// maximum. It implements [fmt.Stringer], [encoding.BinaryMarshaler],
// [encoding.BinaryUnmarshaler], and [encoding.BinaryAppender], supports
// lossless, associative, commutative [Sketch.Union] merges across compatible
// sketches, and encodes to a canonical portable binary format.
//
// # Complexity
//
// Let B be the configured maximum bins per sign store ([Sketch.MaxBins]):
//
//   - Add, AddN: amortized O(1), 0 allocs/op in steady state; O(B) time and
//     allocation when collapsing on strictly ascending inserts past B bins
//     (O(k*B) over k ascending inserts), and O(B^2) total shift work cap on
//     strictly descending inserts before folding into bins[0] at O(1)
//   - AddAll: amortized O(k) in steady state (O(k*B) if collapsing on every
//     step)
//   - Quantile: O(B), 0 allocs/op
//   - Min, Max, Count, RelativeAccuracy, MaxBins, Compatible: O(1),
//     0 allocs/op
//   - Union, Clone, MarshalBinary, AppendBinary, UnmarshalBinary: O(B)
//   - Clear: O(1), 0 allocs/op
//
// # Construction and behavior
//
// The zero value of [Sketch] is an empty sketch ready to use at
// [DefaultRelativeAccuracy] and [DefaultMaxBins]. Construct a sketch with
// explicit parameters using [New], [WithRelativeAccuracy], and [WithMaxBins],
// or decode a serialized sketch with [Sketch.UnmarshalBinary].
//
// Values with absolute value below 2^-1022 are recorded in the zero bucket.
// Counts saturate at math.MaxUint64; once saturated, interior quantiles may
// skew toward lower bins. [Sketch.Add] and [Sketch.AddN] panic on NaN or
// infinite values. [Sketch.Quantile] returns (0, false) on an empty sketch and
// panics if q is NaN or outside [0, 1]. [New] panics on nil options or
// out-of-range parameters. [Sketch.Union] panics if the sketches are
// incompatible.
//
// # Concurrency
//
// [Sketch] is not safe for concurrent use without external synchronization.
// Read-only methods do not mutate internal state, even on a zero-value sketch.
package ddsketch

import (
	"encoding"
	"encoding/binary"
	"errors"
	"fmt"
	"iter"
	"math"
	"slices"
)

const (
	// DefaultRelativeAccuracy is the default relative-error bound (1%).
	DefaultRelativeAccuracy = 0.01
	// MinRelativeAccuracy is the minimum supported relative-error bound.
	MinRelativeAccuracy = 1e-5
	// MaxRelativeAccuracy is the maximum supported relative-error bound.
	MaxRelativeAccuracy = 0.5

	// DefaultMaxBins is the default maximum number of bins per sign store.
	DefaultMaxBins = 2048
	// MinMaxBins is the minimum supported maximum bins per sign store.
	MinMaxBins = 2
	// MaxMaxBins is the maximum supported maximum bins per sign store.
	MaxMaxBins = 1 << 20

	minNormalFloat64 = 0x1p-1022
	negZeroBits      = uint64(1) << 63

	wireMagic      = "DDS1"
	wireVersion    = 1
	wireHeaderSize = 44
)

var (
	_ fmt.Stringer               = (*Sketch)(nil)
	_ encoding.BinaryMarshaler   = (*Sketch)(nil)
	_ encoding.BinaryUnmarshaler = (*Sketch)(nil)
	_ encoding.BinaryAppender    = (*Sketch)(nil)
)

type config struct {
	alpha   float64
	maxBins int
}

// Option configures a DDSketch Sketch.
type Option func(*config)

// WithRelativeAccuracy sets the relative-error bound alpha in
// [MinRelativeAccuracy, MaxRelativeAccuracy].
func WithRelativeAccuracy(alpha float64) Option {
	return func(c *config) {
		c.alpha = alpha
	}
}

// WithMaxBins sets the maximum number of bins per sign store (positive and
// negative) in [MinMaxBins, MaxMaxBins].
func WithMaxBins(maxBins int) Option {
	return func(c *config) {
		c.maxBins = maxBins
	}
}

type collapsingStore struct {
	bins   []uint64
	offset int32
	count  uint64
}

// Sketch is a signed, collapsing-lowest DDSketch quantile estimator. Its zero
// value is an empty sketch ready to use at DefaultRelativeAccuracy and
// DefaultMaxBins.
type Sketch struct {
	alpha        float64
	logGamma     float64
	invLogGamma  float64
	logMidOffset float64
	maxBins      int
	zeroCount    uint64
	pos          collapsingStore
	neg          collapsingStore
	minVal       float64
	maxVal       float64
}

func computeMapping(alpha float64) (logGamma, invLogGamma, logMidOffset float64) {
	logGamma = math.Log1p(2 * alpha / (1 - alpha))
	invLogGamma = 1.0 / logGamma
	logMidOffset = math.Log1p(-alpha)
	return logGamma, invLogGamma, logMidOffset
}

func bucketIndexBounds(invLogGamma float64) (minIdx, maxIdx int32) {
	lo := int64(math.Ceil(math.Log(minNormalFloat64)*invLogGamma)) - 1
	hi := int64(math.Ceil(math.Log(math.MaxFloat64)*invLogGamma)) + 1
	return int32(lo), int32(hi)
}

func satAdd(a, b uint64) uint64 {
	if a > math.MaxUint64-b {
		return math.MaxUint64
	}
	return a + b
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// New creates an empty Sketch configured by opts without allocating bin slices
// upfront. It panics if an option is nil, alpha is non-finite or outside
// [MinRelativeAccuracy, MaxRelativeAccuracy], or maxBins is outside
// [MinMaxBins, MaxMaxBins].
func New(opts ...Option) *Sketch {
	cfg := &config{
		alpha:   DefaultRelativeAccuracy,
		maxBins: DefaultMaxBins,
	}
	for _, opt := range opts {
		if opt == nil {
			panic("ddsketch: option cannot be nil")
		}
		opt(cfg)
	}
	if math.IsNaN(cfg.alpha) || math.IsInf(cfg.alpha, 0) ||
		cfg.alpha < MinRelativeAccuracy || cfg.alpha > MaxRelativeAccuracy {
		panic("ddsketch: relative accuracy must be finite and in [1e-5, 0.5]")
	}
	if cfg.maxBins < MinMaxBins || cfg.maxBins > MaxMaxBins {
		panic("ddsketch: max bins must be in [2, 1048576]")
	}
	lg, inv, mid := computeMapping(cfg.alpha)
	return &Sketch{
		alpha:        cfg.alpha,
		logGamma:     lg,
		invLogGamma:  inv,
		logMidOffset: mid,
		maxBins:      cfg.maxBins,
	}
}

func (s *Sketch) effectiveAlpha() float64 {
	if s.alpha == 0 {
		return DefaultRelativeAccuracy
	}
	return s.alpha
}

func (s *Sketch) effectiveMaxBins() int {
	if s.maxBins == 0 {
		return DefaultMaxBins
	}
	return s.maxBins
}

func (s *Sketch) effectiveMapping() (logGamma, invLogGamma, logMidOffset float64) {
	if s.alpha == 0 {
		return computeMapping(DefaultRelativeAccuracy)
	}
	return s.logGamma, s.invLogGamma, s.logMidOffset
}

func (s *Sketch) ensureParams() {
	if s.alpha == 0 {
		s.alpha = DefaultRelativeAccuracy
		s.logGamma, s.invLogGamma, s.logMidOffset = computeMapping(DefaultRelativeAccuracy)
	}
	if s.maxBins == 0 {
		s.maxBins = DefaultMaxBins
	}
}

func (s *Sketch) indexOf(v float64) int32 {
	idx := int64(math.Ceil(math.Log(v) * s.invLogGamma))
	lo, hi := bucketIndexBounds(s.invLogGamma)
	if idx < int64(lo) {
		return lo
	}
	if idx > int64(hi) {
		return hi
	}
	return int32(idx)
}

func (s *Sketch) valueOf(idx int32, logGamma, logMidOffset float64) float64 {
	v := math.Exp(float64(idx)*logGamma + logMidOffset)
	if math.IsInf(v, 1) {
		return math.MaxFloat64
	}
	return v
}

func (st *collapsingStore) add(idx int32, n uint64, maxBins int) {
	if st.count == 0 {
		st.bins = make([]uint64, 1)
		st.bins[0] = n
		st.offset = idx
		st.count = n
		return
	}
	curLen := int64(len(st.bins))
	curOff := int64(st.offset)
	rel := int64(idx) - curOff
	if rel >= 0 && rel < curLen {
		st.bins[rel] = satAdd(st.bins[rel], n)
		st.count = satAdd(st.count, n)
		return
	}
	if int64(idx) < curOff {
		maxIdx := curOff + curLen - 1
		minAllowed := maxIdx - int64(maxBins) + 1
		target := max(int64(idx), minAllowed)
		if target == curOff {
			st.bins[0] = satAdd(st.bins[0], n)
			st.count = satAdd(st.count, n)
			return
		}
		shift := int(curOff - target)
		oldLen := len(st.bins)
		newLen := oldLen + shift
		if newLen <= cap(st.bins) {
			st.bins = st.bins[:newLen]
			copy(st.bins[shift:], st.bins[:oldLen])
			clear(st.bins[:shift])
		} else {
			newCap := min(max(newLen, cap(st.bins)*2), maxBins)
			newBins := make([]uint64, newLen, newCap)
			copy(newBins[shift:], st.bins)
			st.bins = newBins
		}
		st.bins[0] = n
		st.offset = int32(target)
		st.count = satAdd(st.count, n)
		return
	}
	// idx >= curOff + curLen
	span := int64(idx) - curOff + 1
	if span <= int64(maxBins) {
		newLen := int(span)
		if newLen <= cap(st.bins) {
			oldLen := len(st.bins)
			st.bins = st.bins[:newLen]
			clear(st.bins[oldLen:])
		} else {
			newCap := min(max(newLen, cap(st.bins)*2), maxBins)
			newBins := make([]uint64, newLen, newCap)
			copy(newBins, st.bins)
			st.bins = newBins
		}
		st.bins[newLen-1] = n
		st.count = satAdd(st.count, n)
		return
	}
	// Collapse lowest bins so the window covers [idx-maxBins+1, idx].
	newOff := int64(idx) - int64(maxBins) + 1
	newBins := make([]uint64, maxBins)
	var collapsed uint64
	for i, c := range st.bins {
		if c == 0 {
			continue
		}
		oldIdx := curOff + int64(i)
		if oldIdx <= newOff {
			collapsed = satAdd(collapsed, c)
		} else {
			newBins[oldIdx-newOff] = c
		}
	}
	newBins[0] = collapsed
	newBins[maxBins-1] = n
	st.bins = newBins
	st.offset = int32(newOff)
	st.count = satAdd(st.count, n)
}

func (st *collapsingStore) merge(other *collapsingStore, maxBins int) {
	if other.count == 0 {
		return
	}
	if other == st {
		for i, c := range st.bins {
			st.bins[i] = satAdd(c, c)
		}
		st.count = satAdd(st.count, st.count)
		return
	}
	if st.count == 0 {
		st.bins = slices.Clone(other.bins)
		st.offset = other.offset
		st.count = other.count
		return
	}
	aMin := int64(st.offset)
	aMax := aMin + int64(len(st.bins)) - 1
	bMin := int64(other.offset)
	bMax := bMin + int64(len(other.bins)) - 1
	newMax := max(aMax, bMax)
	minAllowed := newMax - int64(maxBins) + 1
	newMin := max(min(aMin, bMin), minAllowed)
	newLen := int(newMax - newMin + 1)

	merged := make([]uint64, newLen)
	for i, c := range st.bins {
		if c == 0 {
			continue
		}
		dst := max(aMin+int64(i), newMin) - newMin
		merged[dst] = satAdd(merged[dst], c)
	}
	for i, c := range other.bins {
		if c == 0 {
			continue
		}
		dst := max(bMin+int64(i), newMin) - newMin
		merged[dst] = satAdd(merged[dst], c)
	}
	st.bins = merged
	st.offset = int32(newMin)
	st.count = satAdd(st.count, other.count)
}

// Add records a single observation v. It panics if v is NaN or infinite.
func (s *Sketch) Add(v float64) {
	s.AddN(v, 1)
}

// AddN records n observations of v with saturating uint64 counts. It panics
// if v is NaN or infinite. If n == 0, it is a no-op after validating v.
func (s *Sketch) AddN(v float64, n uint64) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		panic("ddsketch: value must be finite")
	}
	if n == 0 {
		return
	}
	if v == 0 {
		v = 0
	}
	s.ensureParams()
	if s.Count() == 0 {
		s.minVal = v
		s.maxVal = v
	} else {
		if v < s.minVal {
			s.minVal = v
		}
		if v > s.maxVal {
			s.maxVal = v
		}
	}
	switch {
	case v >= minNormalFloat64:
		s.pos.add(s.indexOf(v), n, s.maxBins)
	case v <= -minNormalFloat64:
		s.neg.add(s.indexOf(-v), n, s.maxBins)
	default:
		s.zeroCount = satAdd(s.zeroCount, n)
	}
}

// AddAll records all values yielded by seq.
func (s *Sketch) AddAll(seq iter.Seq[float64]) {
	for v := range seq {
		s.Add(v)
	}
}

// Union merges other into s losslessly. It panics if s and other are not
// compatible. Self-union (s.Union(s)) doubles all counts.
func (s *Sketch) Union(other *Sketch) {
	if !s.Compatible(other) {
		panic("ddsketch: cannot union incompatible sketches")
	}
	if other.Count() == 0 {
		return
	}
	s.ensureParams()
	if other == s {
		s.zeroCount = satAdd(s.zeroCount, s.zeroCount)
		s.pos.merge(&s.pos, s.maxBins)
		s.neg.merge(&s.neg, s.maxBins)
		return
	}
	if s.Count() == 0 {
		s.minVal = other.minVal
		s.maxVal = other.maxVal
	} else {
		if other.minVal < s.minVal {
			s.minVal = other.minVal
		}
		if other.maxVal > s.maxVal {
			s.maxVal = other.maxVal
		}
	}
	s.zeroCount = satAdd(s.zeroCount, other.zeroCount)
	s.pos.merge(&other.pos, s.maxBins)
	s.neg.merge(&other.neg, s.maxBins)
}

// Quantile returns the estimated value at quantile q in [0, 1] and true, or
// (0, false) if the sketch is empty. It panics if q is NaN or outside [0, 1].
func (s *Sketch) Quantile(q float64) (float64, bool) {
	if math.IsNaN(q) || q < 0 || q > 1 {
		panic("ddsketch: quantile must be in [0, 1]")
	}
	total := s.Count()
	if total == 0 {
		return 0, false
	}
	if q == 0 {
		return s.minVal, true
	}
	if q == 1 {
		return s.maxVal, true
	}
	rankFloat := q * float64(total-1)
	var targetRank uint64
	if rankFloat >= float64(total-1) {
		targetRank = total - 1
	} else {
		targetRank = uint64(rankFloat)
	}
	logGamma, _, logMidOffset := s.effectiveMapping()
	var cum uint64
	for i := len(s.neg.bins) - 1; i >= 0; i-- {
		c := s.neg.bins[i]
		if c == 0 {
			continue
		}
		if targetRank-cum < c {
			est := -s.valueOf(s.neg.offset+int32(i), logGamma, logMidOffset)
			return clampFloat(est, s.minVal, s.maxVal), true
		}
		cum += c
	}
	if s.zeroCount > 0 {
		if targetRank-cum < s.zeroCount {
			return clampFloat(0, s.minVal, s.maxVal), true
		}
		cum += s.zeroCount
	}
	for i, c := range s.pos.bins {
		if c == 0 {
			continue
		}
		if targetRank-cum < c {
			est := s.valueOf(s.pos.offset+int32(i), logGamma, logMidOffset)
			return clampFloat(est, s.minVal, s.maxVal), true
		}
		cum += c
	}
	return s.maxVal, true
}

// Min returns the exact minimum observed value and true, or (0, false) if the
// sketch is empty.
func (s *Sketch) Min() (float64, bool) {
	if s.Count() == 0 {
		return 0, false
	}
	return s.minVal, true
}

// Max returns the exact maximum observed value and true, or (0, false) if the
// sketch is empty.
func (s *Sketch) Max() (float64, bool) {
	if s.Count() == 0 {
		return 0, false
	}
	return s.maxVal, true
}

// Count returns the total number of recorded observations (saturating at
// math.MaxUint64).
func (s *Sketch) Count() uint64 {
	return satAdd(s.neg.count, satAdd(s.zeroCount, s.pos.count))
}

// RelativeAccuracy returns the configured relative-error bound alpha, or
// DefaultRelativeAccuracy for a zero-value sketch.
func (s *Sketch) RelativeAccuracy() float64 {
	return s.effectiveAlpha()
}

// MaxBins returns the configured maximum bins per sign store, or
// DefaultMaxBins for a zero-value sketch.
func (s *Sketch) MaxBins() int {
	return s.effectiveMaxBins()
}

// Compatible reports whether s and other have identical relative accuracy and
// max bin limits.
func (s *Sketch) Compatible(other *Sketch) bool {
	if other == nil {
		return false
	}
	return math.Float64bits(s.effectiveAlpha()) == math.Float64bits(other.effectiveAlpha()) &&
		s.effectiveMaxBins() == other.effectiveMaxBins()
}

// Clear resets the sketch to an empty state while preserving its configured
// relative accuracy and max bin limits.
func (s *Sketch) Clear() {
	s.zeroCount = 0
	s.pos = collapsingStore{}
	s.neg = collapsingStore{}
	s.minVal = 0
	s.maxVal = 0
}

// Clone returns an independent copy of s.
func (s *Sketch) Clone() *Sketch {
	alpha := s.effectiveAlpha()
	lg, inv, mid := computeMapping(alpha)
	return &Sketch{
		alpha:        alpha,
		logGamma:     lg,
		invLogGamma:  inv,
		logMidOffset: mid,
		maxBins:      s.effectiveMaxBins(),
		zeroCount:    s.zeroCount,
		pos: collapsingStore{
			bins:   slices.Clone(s.pos.bins),
			offset: s.pos.offset,
			count:  s.pos.count,
		},
		neg: collapsingStore{
			bins:   slices.Clone(s.neg.bins),
			offset: s.neg.offset,
			count:  s.neg.count,
		},
		minVal: s.minVal,
		maxVal: s.maxVal,
	}
}

// String returns a compact summary of the sketch.
func (s *Sketch) String() string {
	return fmt.Sprintf("ddsketch[alpha=%g maxBins=%d count=%d]",
		s.effectiveAlpha(), s.effectiveMaxBins(), s.Count())
}

// AppendBinary appends the canonical portable v1 binary encoding of s to b
// and returns the extended buffer.
func (s *Sketch) AppendBinary(b []byte) ([]byte, error) {
	alpha := s.effectiveAlpha()
	maxBins := s.effectiveMaxBins()
	var hdr [wireHeaderSize]byte
	copy(hdr[0:4], wireMagic)
	hdr[4] = wireVersion
	// hdr[5:8] reserved = 0
	binary.LittleEndian.PutUint64(hdr[8:16], math.Float64bits(alpha))
	binary.LittleEndian.PutUint32(hdr[16:20], uint32(maxBins))
	binary.LittleEndian.PutUint64(hdr[20:28], s.zeroCount)
	if s.Count() > 0 {
		binary.LittleEndian.PutUint64(hdr[28:36], math.Float64bits(s.minVal))
		binary.LittleEndian.PutUint64(hdr[36:44], math.Float64bits(s.maxVal))
	}

	b = slices.Grow(b, wireHeaderSize+16+len(s.pos.bins)+len(s.neg.bins))
	b = append(b, hdr[:]...)
	b = appendStore(b, &s.pos)
	b = appendStore(b, &s.neg)
	return b, nil
}

func appendStore(b []byte, st *collapsingStore) []byte {
	var sh [8]byte
	binary.LittleEndian.PutUint32(sh[0:4], uint32(st.offset))
	binary.LittleEndian.PutUint32(sh[4:8], uint32(len(st.bins)))
	b = append(b, sh[:]...)
	for _, c := range st.bins {
		b = binary.AppendUvarint(b, c)
	}
	return b
}

// MarshalBinary encodes the sketch into a canonical portable v1 byte slice.
func (s *Sketch) MarshalBinary() ([]byte, error) {
	return s.AppendBinary(nil)
}

// UnmarshalBinary decodes a Sketch encoded by MarshalBinary or AppendBinary
// into s. If decoding fails, s is left unchanged.
func (s *Sketch) UnmarshalBinary(data []byte) error {
	if len(data) < wireHeaderSize+16 {
		return errors.New("ddsketch: truncated header")
	}
	if string(data[0:4]) != wireMagic {
		return errors.New("ddsketch: invalid magic bytes")
	}
	if data[4] != wireVersion {
		return fmt.Errorf("ddsketch: unsupported version %d", data[4])
	}
	if data[5] != 0 || data[6] != 0 || data[7] != 0 {
		return errors.New("ddsketch: non-zero reserved header bytes")
	}
	alphaBits := binary.LittleEndian.Uint64(data[8:16])
	alpha := math.Float64frombits(alphaBits)
	if math.IsNaN(alpha) || math.IsInf(alpha, 0) ||
		alpha < MinRelativeAccuracy || alpha > MaxRelativeAccuracy {
		return fmt.Errorf("ddsketch: invalid relative accuracy %g", alpha)
	}
	maxBinsU := binary.LittleEndian.Uint32(data[16:20])
	if maxBinsU < MinMaxBins || maxBinsU > MaxMaxBins {
		return fmt.Errorf("ddsketch: invalid max bins %d", maxBinsU)
	}
	maxBins := int(maxBinsU)
	zeroCount := binary.LittleEndian.Uint64(data[20:28])
	minBits := binary.LittleEndian.Uint64(data[28:36])
	maxBits := binary.LittleEndian.Uint64(data[36:44])
	minVal := math.Float64frombits(minBits)
	maxVal := math.Float64frombits(maxBits)

	lg, inv, mid := computeMapping(alpha)
	loIdx, hiIdx := bucketIndexBounds(inv)

	rest := data[wireHeaderSize:]
	pos, rest, err := decodeStore(rest, maxBins, loIdx, hiIdx)
	if err != nil {
		return fmt.Errorf("ddsketch: positive store: %w", err)
	}
	neg, rest, err := decodeStore(rest, maxBins, loIdx, hiIdx)
	if err != nil {
		return fmt.Errorf("ddsketch: negative store: %w", err)
	}
	if len(rest) != 0 {
		return fmt.Errorf("ddsketch: %d trailing bytes", len(rest))
	}

	if err := validateDecodedBounds(minVal, maxVal, minBits, maxBits, zeroCount, pos, neg, inv); err != nil {
		return err
	}

	*s = Sketch{
		alpha:        alpha,
		logGamma:     lg,
		invLogGamma:  inv,
		logMidOffset: mid,
		maxBins:      maxBins,
		zeroCount:    zeroCount,
		pos:          pos,
		neg:          neg,
		minVal:       minVal,
		maxVal:       maxVal,
	}
	return nil
}

func validateDecodedBounds(minVal, maxVal float64, minBits, maxBits, zeroCount uint64, pos, neg collapsingStore, invLogGamma float64) error {
	posCount, negCount := pos.count, neg.count
	total := satAdd(negCount, satAdd(zeroCount, posCount))
	if total == 0 {
		if minBits != 0 || maxBits != 0 {
			return errors.New("ddsketch: empty sketch must have zero min/max")
		}
		return nil
	}
	if math.IsNaN(minVal) || math.IsInf(minVal, 0) ||
		math.IsNaN(maxVal) || math.IsInf(maxVal, 0) {
		return errors.New("ddsketch: non-finite min/max")
	}
	if minBits == negZeroBits || maxBits == negZeroBits {
		return errors.New("ddsketch: non-canonical negative zero min/max")
	}
	if minVal > maxVal {
		return errors.New("ddsketch: min exceeds max")
	}
	if posCount > 0 && maxVal < minNormalFloat64 {
		return errors.New("ddsketch: max inconsistent with non-empty positive store")
	}
	if negCount > 0 && minVal > -minNormalFloat64 {
		return errors.New("ddsketch: min inconsistent with non-empty negative store")
	}
	if posCount == 0 && maxVal >= minNormalFloat64 {
		return errors.New("ddsketch: max inconsistent with empty positive store")
	}
	if negCount == 0 && minVal <= -minNormalFloat64 {
		return errors.New("ddsketch: min inconsistent with empty negative store")
	}
	if posCount == 0 && zeroCount == 0 && maxVal > -minNormalFloat64 {
		return errors.New("ddsketch: max inconsistent with negative-only sketch")
	}
	if negCount == 0 && zeroCount == 0 && minVal < minNormalFloat64 {
		return errors.New("ddsketch: min inconsistent with positive-only sketch")
	}
	if zeroCount > 0 && (minVal >= minNormalFloat64 || maxVal <= -minNormalFloat64) {
		return errors.New("ddsketch: min/max inconsistent with non-zero zero bucket")
	}
	if total == 1 && minVal != maxVal {
		return errors.New("ddsketch: single observation must have min equal to max")
	}
	return validateStoreMaxBin(pos, neg, minVal, maxVal, invLogGamma)
}

func validateStoreMaxBin(pos, neg collapsingStore, minVal, maxVal, invLogGamma float64) error {
	loIdx, hiIdx := bucketIndexBounds(invLogGamma)
	if pos.count > 0 {
		posMax := int64(pos.offset) + int64(len(pos.bins)) - 1
		wantMax := int64(indexForValue(maxVal, invLogGamma, loIdx, hiIdx))
		if posMax-wantMax > 1 || wantMax-posMax > 1 {
			return errors.New("ddsketch: positive store max bin inconsistent with max")
		}
	}
	if neg.count > 0 {
		negMax := int64(neg.offset) + int64(len(neg.bins)) - 1
		wantMax := int64(indexForValue(-minVal, invLogGamma, loIdx, hiIdx))
		if negMax-wantMax > 1 || wantMax-negMax > 1 {
			return errors.New("ddsketch: negative store max bin inconsistent with min")
		}
	}
	return nil
}

func indexForValue(v, invLogGamma float64, loIdx, hiIdx int32) int32 {
	idx := int64(math.Ceil(math.Log(v) * invLogGamma))
	if idx < int64(loIdx) {
		return loIdx
	}
	if idx > int64(hiIdx) {
		return hiIdx
	}
	return int32(idx)
}

func decodeStore(data []byte, maxBins int, loIdx, hiIdx int32) (collapsingStore, []byte, error) {
	if len(data) < 8 {
		return collapsingStore{}, nil, errors.New("truncated store header")
	}
	offset := int32(binary.LittleEndian.Uint32(data[0:4]))
	lengthU := binary.LittleEndian.Uint32(data[4:8])
	rest := data[8:]
	if lengthU == 0 {
		if offset != 0 {
			return collapsingStore{}, nil, errors.New("empty store must have zero offset")
		}
		return collapsingStore{}, rest, nil
	}
	if uint64(lengthU) > uint64(maxBins) {
		return collapsingStore{}, nil, fmt.Errorf("store length %d exceeds maxBins %d", lengthU, maxBins)
	}
	length := int(lengthU)
	maxIdx := int64(offset) + int64(length) - 1
	if int64(offset) < int64(loIdx) || maxIdx > int64(hiIdx) {
		return collapsingStore{}, nil, errors.New("store index range out of bounds")
	}
	if uint64(lengthU) > uint64(len(rest)) {
		return collapsingStore{}, nil, errors.New("truncated store bins")
	}
	bins := make([]uint64, length)
	var count uint64
	for i := range length {
		v, n := binary.Uvarint(rest)
		if n <= 0 {
			return collapsingStore{}, nil, errors.New("invalid uvarint bin count")
		}
		if n > 1 && rest[n-1] == 0 {
			return collapsingStore{}, nil, errors.New("non-canonical uvarint encoding")
		}
		bins[i] = v
		count = satAdd(count, v)
		rest = rest[n:]
	}
	if bins[0] == 0 || bins[length-1] == 0 {
		return collapsingStore{}, nil, errors.New("store boundary bin cannot be zero")
	}
	return collapsingStore{
		bins:   bins,
		offset: offset,
		count:  count,
	}, rest, nil
}
