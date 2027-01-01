// Package hll provides a HyperLogLog cardinality estimator for streaming and
// distributed distinct-element counting.
//
// [Sketch] uses a sparse-to-dense hybrid register representation paired with
// Ertl's (2017) maximum-likelihood-inspired estimator and deterministic
// fixed-seed MurmurHash3-x64-128 hashing. Sparse mode stores packed 32-bit
// entries in a compact open-addressed table until cardinality exceeds
// 2^(p-4), then promotes transparently to 2^p single-byte dense registers. It
// implements [fmt.Stringer], [encoding.BinaryMarshaler],
// [encoding.BinaryUnmarshaler], and [encoding.BinaryAppender], supports
// lossless [Sketch.Union] merges across independent sketches of matching
// precision, and encodes to a compact 6-bit packed binary format (v2).
//
// # Complexity
//
// Let m = 2^p be the number of registers (default p = 14, m = 16,384 bytes)
// and s be the sparse entry count:
//
//   - Add, AddString, AddHash: amortized O(1), 0 allocs/op in steady state
//   - Precision, Clear: O(1), 0 allocs/op
//   - AddAll: amortized O(k) for k input elements
//   - Count, Clone, UnmarshalBinary: O(s) in sparse mode, O(m) in dense mode
//   - MarshalBinary, AppendBinary: O(s log s) in sparse mode, O(m) in dense mode
//   - Union: O(s) in sparse mode (O(s + m) when promoting to dense), O(m) in
//     dense mode
//
// # Construction and behavior
//
// The zero value of [Sketch] is an empty sketch ready to use at
// [DefaultPrecision]. Construct a sketch with explicit precision using [New]
// and [WithPrecision] (between [MinPrecision] and [MaxPrecision]), or decode
// a serialized sketch with [Sketch.UnmarshalBinary].
//
// [New] panics if an option is nil or precision is outside
// [MinPrecision, MaxPrecision]. [Sketch.Union] panics if the sketches are
// incompatible.
//
// # Concurrency
//
// [Sketch] is not safe for concurrent use without external synchronization.
package hll

import (
	"encoding"
	"errors"
	"fmt"
	"iter"
	"math"
	"math/bits"
	"slices"

	"github.com/lock14/collections/internal/dethash"
)

const (
	// MinPrecision is the minimum supported HyperLogLog precision (p).
	MinPrecision = 4
	// MaxPrecision is the maximum supported HyperLogLog precision (p).
	MaxPrecision = 18
	// DefaultPrecision is the default HyperLogLog precision (p = 14, 16 KiB).
	DefaultPrecision = 14

	wireMagic      = "HLL1"
	wireVersion    = 2
	wireHeaderSize = 8
	wireModeSparse = 0
	wireModeDense  = 1

	alphaInf = 0.5 / math.Ln2
)

var (
	_ fmt.Stringer               = (*Sketch)(nil)
	_ encoding.BinaryMarshaler   = (*Sketch)(nil)
	_ encoding.BinaryUnmarshaler = (*Sketch)(nil)
	_ encoding.BinaryAppender    = (*Sketch)(nil)

	pow2Neg = func() [62]float64 {
		var t [62]float64
		for i := range t {
			t[i] = math.Ldexp(1, -i)
		}
		return t
	}()
)

type config struct {
	precision int
}

// Option configures a HyperLogLog Sketch.
type Option func(*config)

// WithPrecision sets the HyperLogLog precision p. New panics if p is outside
// [MinPrecision, MaxPrecision].
func WithPrecision(precision int) Option {
	return func(c *config) {
		c.precision = precision
	}
}

// Sketch is a HyperLogLog cardinality estimator. Its zero value is an empty
// sketch ready to use at DefaultPrecision.
type Sketch struct {
	p           uint8
	sparseCount int
	sparse      []uint32 // open-addressed table; entry = (idx<<6)|rank (0 = empty)
	regs        []uint8  // dense 2^p registers when promoted; nil in sparse mode
}

// New creates a new empty HyperLogLog Sketch configured by opts without
// upfront register allocation. It panics if an option is nil or precision is
// outside [MinPrecision, MaxPrecision].
func New(opts ...Option) *Sketch {
	cfg := &config{precision: DefaultPrecision}
	for _, opt := range opts {
		if opt == nil {
			panic("hll: option cannot be nil")
		}
		opt(cfg)
	}
	if cfg.precision < MinPrecision || cfg.precision > MaxPrecision {
		panic("hll: precision must be in [4, 18]")
	}
	return &Sketch{p: uint8(cfg.precision)}
}

func (h *Sketch) effectivePrecision() uint8 {
	if h.p == 0 {
		return DefaultPrecision
	}
	return h.p
}

func maxSparseCount(p uint8) int {
	return 1 << (uint(p) - 4)
}

func initialSparseCap(p uint8) int {
	limit := maxSparseCount(p) * 2
	if limit < 4 {
		return 4
	}
	if limit > 16 {
		return 16
	}
	return limit
}

// UnmarshalBinary decodes a Sketch previously encoded by MarshalBinary or
// AppendBinary into h. It validates the magic bytes, version, precision,
// encoding mode, reserved header byte, payload length, and register bounds. If
// decoding fails, h is left unchanged.
func (h *Sketch) UnmarshalBinary(data []byte) error {
	if len(data) < wireHeaderSize {
		return errors.New("hll: truncated header")
	}
	if string(data[0:4]) != wireMagic {
		return errors.New("hll: invalid magic bytes")
	}
	if data[4] != wireVersion {
		return fmt.Errorf("hll: unsupported version %d", data[4])
	}
	p := int(data[5])
	if p < MinPrecision || p > MaxPrecision {
		return fmt.Errorf("hll: invalid precision %d", p)
	}
	if data[7] != 0 {
		return errors.New("hll: non-zero reserved header byte")
	}
	m := 1 << uint(p)
	maxRank := uint8(64 - p + 1)

	switch data[6] {
	case wireModeSparse:
		return h.unmarshalSparse(uint8(p), m, maxRank, data[wireHeaderSize:])
	case wireModeDense:
		return h.unmarshalDense(uint8(p), m, maxRank, data[wireHeaderSize:])
	default:
		return fmt.Errorf("hll: invalid encoding mode %d", data[6])
	}
}

func (h *Sketch) unmarshalSparse(p uint8, m int, maxRank uint8, pay []byte) error {
	if len(pay)%3 != 0 {
		return fmt.Errorf("hll: invalid sparse payload length %d", len(pay))
	}
	k := len(pay) / 3
	if k > maxSparseCount(p) {
		return fmt.Errorf("hll: sparse entry count %d exceeds max %d", k, maxSparseCount(p))
	}
	if k == 0 {
		h.p = p
		h.regs = nil
		h.sparse = nil
		h.sparseCount = 0
		return nil
	}
	tableCap := 4
	for tableCap < k*2 {
		tableCap <<= 1
	}
	sparse := make([]uint32, tableCap)
	mask := uint32(tableCap - 1)
	var prevIdx uint32
	for i := range k {
		off := i * 3
		e := uint32(pay[off]) | uint32(pay[off+1])<<8 | uint32(pay[off+2])<<16
		idx := e >> 6
		rank := uint8(e & 0x3f)
		if idx >= uint32(m) {
			return fmt.Errorf("hll: sparse index %d out of range", idx)
		}
		if rank == 0 || rank > maxRank {
			return fmt.Errorf("hll: sparse register value %d out of [1, %d]", rank, maxRank)
		}
		if i > 0 && idx <= prevIdx {
			return errors.New("hll: sparse entries not strictly sorted")
		}
		prevIdx = idx
		slot := idx & mask
		for sparse[slot] != 0 {
			slot = (slot + 1) & mask
		}
		sparse[slot] = e
	}
	h.p = p
	h.regs = nil
	h.sparse = sparse
	h.sparseCount = k
	return nil
}

func (h *Sketch) unmarshalDense(p uint8, m int, maxRank uint8, pay []byte) error {
	want := (m * 3) / 4
	if len(pay) != want {
		return fmt.Errorf("hll: invalid dense payload length %d, want %d", len(pay), want)
	}
	regs := make([]uint8, m)
	for i := 0; i < m; i += 4 {
		off := (i * 3) / 4
		b0, b1, b2 := pay[off], pay[off+1], pay[off+2]
		r0 := b0 & 0x3f
		r1 := (b0 >> 6) | ((b1 & 0x0f) << 2)
		r2 := (b1 >> 4) | ((b2 & 0x03) << 4)
		r3 := b2 >> 2
		if r0 > maxRank || r1 > maxRank || r2 > maxRank || r3 > maxRank {
			return fmt.Errorf("hll: dense register value exceeds max %d", maxRank)
		}
		regs[i] = r0
		regs[i+1] = r1
		regs[i+2] = r2
		regs[i+3] = r3
	}
	h.p = p
	h.regs = regs
	h.sparse = nil
	h.sparseCount = 0
	return nil
}

// AppendBinary appends the portable v2 binary encoding of h to b and returns
// the extended buffer.
func (h *Sketch) AppendBinary(b []byte) ([]byte, error) {
	p := h.effectivePrecision()
	if h.regs != nil {
		b = slices.Grow(b, wireHeaderSize+(len(h.regs)*3)/4)
		b = append(b, wireMagic...)
		b = append(b, wireVersion, p, wireModeDense, 0)
		for i := 0; i < len(h.regs); i += 4 {
			r0, r1, r2, r3 := h.regs[i], h.regs[i+1], h.regs[i+2], h.regs[i+3]
			b = append(b,
				r0|(r1<<6),
				(r1>>2)|(r2<<4),
				(r2>>4)|(r3<<2),
			)
		}
		return b, nil
	}

	var stackBuf [256]uint32
	var entries []uint32
	if h.sparseCount <= len(stackBuf) {
		entries = stackBuf[:0]
	} else {
		entries = make([]uint32, 0, h.sparseCount)
	}
	for _, e := range h.sparse {
		if e != 0 {
			entries = append(entries, e)
		}
	}
	slices.Sort(entries)

	b = slices.Grow(b, wireHeaderSize+len(entries)*3)
	b = append(b, wireMagic...)
	b = append(b, wireVersion, p, wireModeSparse, 0)
	for _, e := range entries {
		b = append(b, byte(e), byte(e>>8), byte(e>>16))
	}
	return b, nil
}

// MarshalBinary encodes the sketch into a portable v2 byte slice.
func (h *Sketch) MarshalBinary() ([]byte, error) {
	return h.AppendBinary(nil)
}

// Add inserts item into the sketch.
func (h *Sketch) Add(item []byte) {
	h.addHash(dethash.Sum64(item))
}

// AddString inserts item into the sketch without allocating.
func (h *Sketch) AddString(item string) {
	h.addHash(dethash.Sum64String(item))
}

// AddHash inserts a precomputed 64-bit hash into the sketch.
func (h *Sketch) AddHash(hash uint64) {
	h.addHash(hash)
}

func (h *Sketch) addHash(hash uint64) {
	p := h.effectivePrecision()
	pu := uint(p)
	idx := uint32(hash >> (64 - pu))
	rem := (hash << pu) | (1 << (pu - 1))
	rank := uint8(bits.LeadingZeros64(rem) + 1)
	h.addRegister(p, idx, rank)
}

func (h *Sketch) addRegister(p uint8, idx uint32, rank uint8) {
	if h.regs != nil {
		if rank > h.regs[idx] {
			h.regs[idx] = rank
		}
		return
	}
	h.p = p
	entry := (idx << 6) | uint32(rank)
	if len(h.sparse) == 0 {
		h.sparse = make([]uint32, initialSparseCap(p))
		h.sparse[idx&uint32(len(h.sparse)-1)] = entry
		h.sparseCount = 1
		return
	}
	mask := uint32(len(h.sparse) - 1)
	slot := idx & mask
	for {
		e := h.sparse[slot]
		if e == 0 {
			break
		}
		if e>>6 == idx {
			if rank > uint8(e&0x3f) {
				h.sparse[slot] = entry
			}
			return
		}
		slot = (slot + 1) & mask
	}
	if h.sparseCount >= maxSparseCount(p) {
		h.promoteToDense(p)
		h.regs[idx] = rank
		return
	}
	if (h.sparseCount+1)*2 > len(h.sparse) {
		h.growSparse(len(h.sparse) * 2)
		mask = uint32(len(h.sparse) - 1)
		slot = idx & mask
		for h.sparse[slot] != 0 {
			slot = (slot + 1) & mask
		}
	}
	h.sparse[slot] = entry
	h.sparseCount++
}

func (h *Sketch) promoteToDense(p uint8) {
	regs := make([]uint8, 1<<uint(p))
	for _, e := range h.sparse {
		if e != 0 {
			regs[e>>6] = uint8(e & 0x3f)
		}
	}
	h.regs = regs
	h.sparse = nil
	h.sparseCount = 0
}

func (h *Sketch) growSparse(newCap int) {
	next := make([]uint32, newCap)
	mask := uint32(newCap - 1)
	for _, e := range h.sparse {
		if e == 0 {
			continue
		}
		slot := (e >> 6) & mask
		for next[slot] != 0 {
			slot = (slot + 1) & mask
		}
		next[slot] = e
	}
	h.sparse = next
}

// AddAll inserts all byte slices from seq into the sketch.
func (h *Sketch) AddAll(seq iter.Seq[[]byte]) {
	for item := range seq {
		h.Add(item)
	}
}

// Count returns the estimated number of distinct elements inserted using
// Ertl's (2017) estimator.
func (h *Sketch) Count() uint64 {
	if h.regs == nil && h.sparseCount == 0 {
		return 0
	}
	p := h.effectivePrecision()
	m := 1 << uint(p)
	q := 64 - int(p)

	var counts [64]uint32
	if h.regs != nil {
		for _, r := range h.regs {
			counts[r&63]++
		}
	} else {
		for _, e := range h.sparse {
			if e != 0 {
				counts[e&0x3f]++
			}
		}
		counts[0] = uint32(m - h.sparseCount)
	}

	mf := float64(m)
	z := mf * hllTau(1-float64(counts[q+1])/mf) * pow2Neg[q]
	for k := q; k >= 1; k-- {
		if c := counts[k]; c != 0 {
			z += float64(c) * pow2Neg[k]
		}
	}
	z += mf * hllSigma(float64(counts[0])/mf)
	est := alphaInf * mf * mf / z
	if est >= math.Ldexp(1, 64) {
		return math.MaxUint64
	}
	return uint64(math.Round(est))
}

func hllSigma(x float64) float64 {
	if x == 1 {
		return math.Inf(1)
	}
	z := x
	y := 1.0
	for {
		x *= x
		zPrime := z
		z += x * y
		y += y
		if zPrime == z {
			return z
		}
	}
}

func hllTau(x float64) float64 {
	if x == 0 || x == 1 {
		return 0
	}
	z := 1 - x
	y := 1.0
	for {
		x = math.Sqrt(x)
		zPrime := z
		y *= 0.5
		d := 1 - x
		z -= d * d * y
		if zPrime == z {
			return z / 3
		}
	}
}

// Union merges other into h by taking the element-wise maximum of registers.
// It panics if the sketches are not compatible.
func (h *Sketch) Union(other *Sketch) {
	if !h.Compatible(other) {
		panic("hll: cannot union incompatible sketches")
	}
	if other == h || (other.regs == nil && other.sparseCount == 0) {
		return
	}
	p := h.effectivePrecision()
	h.p = p
	switch {
	case h.regs != nil && other.regs != nil:
		for i, r := range other.regs {
			if r > h.regs[i] {
				h.regs[i] = r
			}
		}
	case h.regs != nil:
		for _, e := range other.sparse {
			if e == 0 {
				continue
			}
			idx := e >> 6
			rank := uint8(e & 0x3f)
			if rank > h.regs[idx] {
				h.regs[idx] = rank
			}
		}
	case other.regs != nil:
		regs := slices.Clone(other.regs)
		for _, e := range h.sparse {
			if e == 0 {
				continue
			}
			idx := e >> 6
			rank := uint8(e & 0x3f)
			if rank > regs[idx] {
				regs[idx] = rank
			}
		}
		h.regs = regs
		h.sparse = nil
		h.sparseCount = 0
	default:
		for _, e := range other.sparse {
			if e != 0 {
				h.addRegister(p, e>>6, uint8(e&0x3f))
			}
		}
	}
}

// Compatible reports whether h and other have the same effective precision.
func (h *Sketch) Compatible(other *Sketch) bool {
	return other != nil && h.effectivePrecision() == other.effectivePrecision()
}

// Precision returns the configured precision p, or DefaultPrecision for a
// zero-value sketch.
func (h *Sketch) Precision() int {
	return int(h.effectivePrecision())
}

// Clear resets the sketch to an empty sparse state while preserving its
// precision.
func (h *Sketch) Clear() {
	h.regs = nil
	h.sparse = nil
	h.sparseCount = 0
}

// Clone returns an independent copy of h.
func (h *Sketch) Clone() *Sketch {
	return &Sketch{
		p:           h.effectivePrecision(),
		sparseCount: h.sparseCount,
		sparse:      slices.Clone(h.sparse),
		regs:        slices.Clone(h.regs),
	}
}

// String returns a compact summary of the sketch.
func (h *Sketch) String() string {
	return fmt.Sprintf("hll[p=%d count=%d]", h.effectivePrecision(), h.Count())
}
