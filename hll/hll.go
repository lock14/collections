// Package hll provides a HyperLogLog cardinality estimator for streaming and
// distributed distinct-element counting.
//
// [Sketch] estimates the number of distinct elements in fixed memory using
// 2^p single-byte registers and deterministic fixed-seed MurmurHash3-x64-128
// hashing. It implements [fmt.Stringer], [encoding.BinaryMarshaler],
// [encoding.BinaryUnmarshaler], and [encoding.BinaryAppender], supports
// lossless [Sketch.Union] merges across independent sketches of matching
// precision, and encodes to a compact portable binary format.
//
// # Complexity
//
// Let m = 2^p be the number of registers (default p = 14, m = 16,384 bytes):
//
//   - Add, AddString, AddHash, Precision: O(1), 0 allocs/op
//   - AddAll: O(k) for k input elements
//   - Count, Clear, Union, Clone, MarshalBinary, AppendBinary,
//     UnmarshalBinary: O(m)
//
// # Construction and behavior
//
// Construct a sketch with [New] and optional [WithPrecision] (between
// [MinPrecision] and [MaxPrecision], default [DefaultPrecision]), or decode a
// serialized sketch with [Sketch.UnmarshalBinary].
//
// Zero-value reads (Count, Precision, Compatible, Clone, Clear, String) behave
// safely as an empty sketch. Calling MarshalBinary or AppendBinary on a
// zero-value [Sketch] returns an error. Calling Add, AddString, AddHash, or
// non-empty AddAll on a zero-value [Sketch] panics. [New] panics if an option
// is nil or precision is outside [MinPrecision, MaxPrecision]. [Sketch.Union]
// panics if the sketches are incompatible.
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
	wireVersion    = 1
	wireHeaderSize = 8
)

var (
	_ fmt.Stringer               = (*Sketch)(nil)
	_ encoding.BinaryMarshaler   = (*Sketch)(nil)
	_ encoding.BinaryUnmarshaler = (*Sketch)(nil)
	_ encoding.BinaryAppender    = (*Sketch)(nil)
)

type config struct {
	precision int
}

// Option configures a HyperLogLog Sketch.
type Option func(*config)

// WithPrecision sets the HyperLogLog precision p, allocating 2^p register
// bytes. New panics if p is outside [MinPrecision, MaxPrecision].
func WithPrecision(precision int) Option {
	return func(c *config) {
		c.precision = precision
	}
}

// Sketch is a HyperLogLog cardinality estimator. Zero-value reads behave
// safely as an empty sketch; construct with New or UnmarshalBinary before
// adding elements.
type Sketch struct {
	p    uint8
	regs []uint8
}

// New creates a new empty HyperLogLog Sketch configured by opts. It panics if
// an option is nil or precision is outside [MinPrecision, MaxPrecision].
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
	return &Sketch{
		p:    uint8(cfg.precision),
		regs: make([]uint8, 1<<uint(cfg.precision)),
	}
}

// UnmarshalBinary decodes a Sketch previously encoded by MarshalBinary or
// AppendBinary into h. It validates the magic bytes, version, precision,
// reserved header bytes, payload length, and register bounds. If decoding
// fails, h is left unchanged.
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
	if data[6] != 0 || data[7] != 0 {
		return errors.New("hll: non-zero reserved header bytes")
	}
	m := 1 << uint(p)
	if len(data) != wireHeaderSize+m {
		return fmt.Errorf("hll: invalid payload length %d, want %d", len(data), wireHeaderSize+m)
	}
	maxRank := uint8(64 - p + 1)
	regs := make([]uint8, m)
	copy(regs, data[wireHeaderSize:])
	for _, r := range regs {
		if r > maxRank {
			return fmt.Errorf("hll: register value %d exceeds max %d", r, maxRank)
		}
	}
	h.p = uint8(p)
	h.regs = regs
	return nil
}

// AppendBinary appends the portable binary encoding of h to b and returns the
// extended buffer. It returns an error if h is uninitialized.
func (h *Sketch) AppendBinary(b []byte) ([]byte, error) {
	if len(h.regs) == 0 {
		return nil, errors.New("hll: cannot marshal uninitialized sketch")
	}
	b = slices.Grow(b, wireHeaderSize+len(h.regs))
	b = append(b, wireMagic...)
	b = append(b, wireVersion, h.p, 0, 0)
	b = append(b, h.regs...)
	return b, nil
}

// MarshalBinary encodes the sketch into a portable byte slice. It returns an
// error if h is uninitialized.
func (h *Sketch) MarshalBinary() ([]byte, error) {
	return h.AppendBinary(nil)
}

// Add inserts item into the sketch. It panics if the sketch is uninitialized.
func (h *Sketch) Add(item []byte) {
	if len(h.regs) == 0 {
		panic("hll: sketch is uninitialized; construct with New or UnmarshalBinary")
	}
	h.addHash(dethash.Sum64(item))
}

// AddString inserts item into the sketch without allocating. It panics if the
// sketch is uninitialized.
func (h *Sketch) AddString(item string) {
	if len(h.regs) == 0 {
		panic("hll: sketch is uninitialized; construct with New or UnmarshalBinary")
	}
	h.addHash(dethash.Sum64String(item))
}

// AddHash inserts a precomputed 64-bit hash into the sketch. It panics if the
// sketch is uninitialized.
func (h *Sketch) AddHash(hash uint64) {
	if len(h.regs) == 0 {
		panic("hll: sketch is uninitialized; construct with New or UnmarshalBinary")
	}
	h.addHash(hash)
}

func (h *Sketch) addHash(hash uint64) {
	p := uint(h.p)
	idx := hash >> (64 - p)
	rem := (hash << p) | (1 << (p - 1))
	rank := uint8(bits.LeadingZeros64(rem) + 1)
	if rank > h.regs[idx] {
		h.regs[idx] = rank
	}
}

// AddAll inserts all byte slices from seq into the sketch. It panics if the
// sketch is uninitialized and seq is non-empty.
func (h *Sketch) AddAll(seq iter.Seq[[]byte]) {
	for item := range seq {
		h.Add(item)
	}
}

// Count returns the estimated number of distinct elements inserted.
func (h *Sketch) Count() uint64 {
	m := len(h.regs)
	if m == 0 {
		return 0
	}
	var sum float64
	zeros := 0
	for _, r := range h.regs {
		sum += math.Ldexp(1, -int(r))
		if r == 0 {
			zeros++
		}
	}
	mf := float64(m)
	est := alpha(m) * mf * mf / sum
	if est <= 2.5*mf && zeros > 0 {
		est = mf * math.Log(mf/float64(zeros))
	}
	if est >= math.Ldexp(1, 64) {
		return math.MaxUint64
	}
	return uint64(math.Round(est))
}

func alpha(m int) float64 {
	switch m {
	case 16:
		return 0.673
	case 32:
		return 0.697
	case 64:
		return 0.709
	default:
		return 0.7213 / (1 + 1.079/float64(m))
	}
}

// Union merges other into h by taking the element-wise maximum of registers.
// It panics if the sketches are not compatible.
func (h *Sketch) Union(other *Sketch) {
	if !h.Compatible(other) {
		panic("hll: cannot union incompatible sketches")
	}
	for i, r := range other.regs {
		if r > h.regs[i] {
			h.regs[i] = r
		}
	}
}

// Compatible reports whether h and other have the same precision and are both
// initialized.
func (h *Sketch) Compatible(other *Sketch) bool {
	return other != nil && len(h.regs) > 0 && h.p == other.p && len(h.regs) == len(other.regs)
}

// Precision returns the configured precision p, or 0 for a zero-value sketch.
func (h *Sketch) Precision() int {
	return int(h.p)
}

// Clear resets all registers to zero without releasing backing storage.
func (h *Sketch) Clear() {
	clear(h.regs)
}

// Clone returns an independent copy of h.
func (h *Sketch) Clone() *Sketch {
	return &Sketch{
		p:    h.p,
		regs: slices.Clone(h.regs),
	}
}

// String returns a compact summary of the sketch.
func (h *Sketch) String() string {
	return fmt.Sprintf("hll[p=%d count=%d]", h.p, h.Count())
}
