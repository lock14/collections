// Package countmin provides a Count-Min Sketch for sublinear-space frequency
// estimation over data streams.
//
// [Sketch] tracks approximate item frequencies using a depth-by-width table of
// saturating uint64 counters and deterministic fixed-seed MurmurHash3-x64-128
// double hashing. Estimates never undercount (Estimate(x) >= true count). It
// implements [fmt.Stringer], [encoding.BinaryMarshaler],
// [encoding.BinaryUnmarshaler], and [encoding.BinaryAppender], supports
// lossless [Sketch.Union] merges across compatible sketches, and encodes to a
// portable binary format.
//
// # Complexity
//
// Let d be depth ([Sketch.Depth]) and w be width ([Sketch.Width]):
//
//   - Add, AddString, Estimate, EstimateString: O(d), 0 allocs/op
//   - Total, Width, Depth, Compatible: O(1)
//   - Clear, Union, Clone, MarshalBinary, AppendBinary, UnmarshalBinary:
//     O(d * w)
//
// # Construction and behavior
//
// Construct a sketch with [New] from error bounds (epsilon, delta) in (0, 1),
// with [NewWithParams] for explicit dimensions, or decode with
// [Sketch.UnmarshalBinary].
//
// Zero-value reads (Estimate, EstimateString, Total, Width, Depth, Compatible,
// Clone, Clear, String) behave safely as an empty sketch. Unlike
// bloom.BytesFilter, two zero-value [Sketch] instances report Compatible ==
// false and Union panics on them. Calling MarshalBinary or AppendBinary on a
// zero-value [Sketch] returns an error. Calling Add or AddString on a
// zero-value [Sketch] panics. [New] and [NewWithParams] panic on invalid
// bounds or overflow. [Sketch.Union] panics if the sketches are incompatible.
//
// # Concurrency
//
// [Sketch] is not safe for concurrent use without external synchronization.
package countmin

import (
	"encoding"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"slices"

	"github.com/lock14/collections/internal/dethash"
)

const (
	wireMagic      = "CMS1"
	wireVersion    = 1
	wireHeaderSize = 24
)

var (
	_ fmt.Stringer               = (*Sketch)(nil)
	_ encoding.BinaryMarshaler   = (*Sketch)(nil)
	_ encoding.BinaryUnmarshaler = (*Sketch)(nil)
	_ encoding.BinaryAppender    = (*Sketch)(nil)
)

// Sketch is a Count-Min Sketch frequency estimator. Zero-value reads behave
// safely as an empty sketch; construct with New, NewWithParams, or
// UnmarshalBinary before calling Add or AddString.
type Sketch struct {
	width int
	depth int
	total uint64
	table []uint64
}

// New creates a Sketch sized for relative error bound epsilon and failure
// probability delta, both in (0, 1). It panics if either parameter is NaN,
// outside (0, 1), or if the resulting table overflows int.
func New(epsilon, delta float64) *Sketch {
	if math.IsNaN(epsilon) || epsilon <= 0 || epsilon >= 1 {
		panic("countmin: epsilon must be in (0, 1)")
	}
	if math.IsNaN(delta) || delta <= 0 || delta >= 1 {
		panic("countmin: delta must be in (0, 1)")
	}
	wFloat := math.Ceil(math.E / epsilon)
	dFloat := math.Ceil(math.Log(1 / delta))
	maxDim := float64(min(uint64(math.MaxUint32), uint64(math.MaxInt)))
	if math.IsInf(wFloat, 0) || math.IsInf(dFloat, 0) ||
		wFloat > maxDim || dFloat > maxDim {
		panic("countmin: required dimensions overflow")
	}
	w := int(wFloat)
	d := int(dFloat)
	return NewWithParams(w, d)
}

func validateDims(width, depth int) {
	if width <= 0 || depth <= 0 {
		panic("countmin: width and depth must be positive")
	}
	if uint64(width) > math.MaxUint32 || uint64(depth) > math.MaxUint32 {
		panic("countmin: width and depth must fit in uint32")
	}
	if uint64(width)*uint64(depth) > uint64(math.MaxInt)/8 {
		panic("countmin: table size overflows int")
	}
}

// NewWithParams creates a Sketch with explicit width and depth. It panics if
// width <= 0, depth <= 0, either dimension exceeds math.MaxUint32, or
// width*depth overflows int.
func NewWithParams(width, depth int) *Sketch {
	validateDims(width, depth)
	return &Sketch{
		width: width,
		depth: depth,
		table: make([]uint64, width*depth),
	}
}

// UnmarshalBinary decodes a Sketch previously encoded by MarshalBinary or
// AppendBinary into s. It validates the magic bytes, version, reserved header
// bytes, dimensions, payload length, and cell invariants. If decoding fails, s
// is left unchanged.
func (s *Sketch) UnmarshalBinary(data []byte) error {
	if len(data) < wireHeaderSize {
		return errors.New("countmin: truncated header")
	}
	if string(data[0:4]) != wireMagic {
		return errors.New("countmin: invalid magic bytes")
	}
	if data[4] != wireVersion {
		return fmt.Errorf("countmin: unsupported version %d", data[4])
	}
	if data[5] != 0 || data[6] != 0 || data[7] != 0 {
		return errors.New("countmin: non-zero reserved header bytes")
	}
	w := binary.LittleEndian.Uint32(data[8:12])
	d := binary.LittleEndian.Uint32(data[12:16])
	total := binary.LittleEndian.Uint64(data[16:24])
	if w == 0 || d == 0 {
		return errors.New("countmin: width and depth must be positive")
	}
	cells := uint64(w) * uint64(d)
	if cells > uint64(math.MaxInt)/8 {
		return errors.New("countmin: table size overflows int")
	}
	wantLen := uint64(wireHeaderSize) + cells*8
	if uint64(len(data)) != wantLen {
		return fmt.Errorf("countmin: invalid payload length %d, want %d", len(data), wantLen)
	}
	table := make([]uint64, cells)
	for i := range table {
		off := wireHeaderSize + i*8
		v := binary.LittleEndian.Uint64(data[off : off+8])
		if v > total {
			return fmt.Errorf("countmin: cell value %d exceeds total %d", v, total)
		}
		table[i] = v
	}
	for row := range int(d) {
		var rowSum uint64
		base := row * int(w)
		for col := range int(w) {
			rowSum = satAdd(rowSum, table[base+col])
		}
		if rowSum != total {
			return fmt.Errorf("countmin: row %d sum %d does not match total %d", row, rowSum, total)
		}
	}
	s.width = int(w)
	s.depth = int(d)
	s.total = total
	s.table = table
	return nil
}

// AppendBinary appends the portable little-endian binary encoding of s to b
// and returns the extended buffer. It returns an error if s is uninitialized.
func (s *Sketch) AppendBinary(b []byte) ([]byte, error) {
	if len(s.table) == 0 {
		return nil, errors.New("countmin: cannot marshal uninitialized sketch")
	}
	size := wireHeaderSize + len(s.table)*8
	b = slices.Grow(b, size)
	b = append(b, wireMagic...)
	b = append(b, wireVersion, 0, 0, 0)
	b = binary.LittleEndian.AppendUint32(b, uint32(s.width))
	b = binary.LittleEndian.AppendUint32(b, uint32(s.depth))
	b = binary.LittleEndian.AppendUint64(b, s.total)
	for _, v := range s.table {
		b = binary.LittleEndian.AppendUint64(b, v)
	}
	return b, nil
}

// MarshalBinary encodes the sketch into a portable little-endian byte slice.
// It returns an error if s is uninitialized.
func (s *Sketch) MarshalBinary() ([]byte, error) {
	return s.AppendBinary(nil)
}

// Add increments the estimated count of item by count using saturating uint64
// addition. It panics if the sketch is uninitialized.
func (s *Sketch) Add(item []byte, count uint64) {
	if len(s.table) == 0 {
		panic("countmin: sketch is uninitialized; construct with New, NewWithParams, or UnmarshalBinary")
	}
	h1, h2 := dethash.Sum128(item)
	s.addHashes(h1, h2|1, count)
}

// AddString increments the estimated count of item by count without allocating.
// It panics if the sketch is uninitialized.
func (s *Sketch) AddString(item string, count uint64) {
	if len(s.table) == 0 {
		panic("countmin: sketch is uninitialized; construct with New, NewWithParams, or UnmarshalBinary")
	}
	h1, h2 := dethash.Sum128String(item)
	s.addHashes(h1, h2|1, count)
}

func (s *Sketch) addHashes(h1, h2, count uint64) {
	s.total = satAdd(s.total, count)
	w := uint64(s.width)
	for row := range s.depth {
		col, _ := bits.Mul64(h1+uint64(row)*h2, w)
		idx := row*s.width + int(col)
		s.table[idx] = satAdd(s.table[idx], count)
	}
}

// Estimate returns the upper-bound frequency estimate for item.
func (s *Sketch) Estimate(item []byte) uint64 {
	if len(s.table) == 0 {
		return 0
	}
	h1, h2 := dethash.Sum128(item)
	return s.estimateHashes(h1, h2|1)
}

// EstimateString returns the upper-bound frequency estimate for item without
// allocating.
func (s *Sketch) EstimateString(item string) uint64 {
	if len(s.table) == 0 {
		return 0
	}
	h1, h2 := dethash.Sum128String(item)
	return s.estimateHashes(h1, h2|1)
}

func (s *Sketch) estimateHashes(h1, h2 uint64) uint64 {
	w := uint64(s.width)
	best := uint64(math.MaxUint64)
	for row := range s.depth {
		col, _ := bits.Mul64(h1+uint64(row)*h2, w)
		val := s.table[row*s.width+int(col)]
		if val < best {
			best = val
		}
	}
	return best
}

// Total returns the saturating sum of all counts added to the sketch.
func (s *Sketch) Total() uint64 {
	return s.total
}

// Width returns the number of counters per row.
func (s *Sketch) Width() int {
	return s.width
}

// Depth returns the number of hash rows.
func (s *Sketch) Depth() int {
	return s.depth
}

// Union merges other into s via saturating element-wise addition. It panics if
// the sketches are not compatible.
func (s *Sketch) Union(other *Sketch) {
	if !s.Compatible(other) {
		panic("countmin: cannot union incompatible sketches")
	}
	s.total = satAdd(s.total, other.total)
	for i, v := range other.table {
		s.table[i] = satAdd(s.table[i], v)
	}
}

// Compatible reports whether s and other share identical dimensions and are
// both initialized.
func (s *Sketch) Compatible(other *Sketch) bool {
	return other != nil && len(s.table) > 0 && s.width == other.width && s.depth == other.depth
}

// Clear resets all counters and Total to zero without releasing storage.
func (s *Sketch) Clear() {
	clear(s.table)
	s.total = 0
}

// Clone returns an independent copy of s.
func (s *Sketch) Clone() *Sketch {
	return &Sketch{
		width: s.width,
		depth: s.depth,
		total: s.total,
		table: slices.Clone(s.table),
	}
}

// String returns a compact summary of the sketch.
func (s *Sketch) String() string {
	return fmt.Sprintf("countmin[width=%d depth=%d total=%d]", s.width, s.depth, s.total)
}

func satAdd(a, b uint64) uint64 {
	sum, carry := bits.Add64(a, b, 0)
	if carry != 0 {
		return math.MaxUint64
	}
	return sum
}
