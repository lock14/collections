package bloom

import (
	"encoding"
	"encoding/binary"
	"errors"
	"fmt"
	"iter"
	"math"
	"math/bits"
	"slices"

	"github.com/lock14/collections/internal/dethash"
)

const (
	bytesMagic      = "BLMF"
	bytesVersion    = 1
	bytesHeaderSize = 24
)

var (
	_ fmt.Stringer               = (*BytesFilter)(nil)
	_ encoding.BinaryMarshaler   = (*BytesFilter)(nil)
	_ encoding.BinaryUnmarshaler = (*BytesFilter)(nil)
	_ encoding.BinaryAppender    = (*BytesFilter)(nil)
)

// BytesFilter is a deterministic, serializable Bloom filter for byte-slice and
// string keys. It uses fixed-seed MurmurHash3-x64-128 with Kirsch-Mitzenmacher
// double hashing so filters encoded with MarshalBinary or AppendBinary can be
// decoded via UnmarshalBinary and merged with Union across processes.
// Zero-value reads behave safely as an empty filter; construct with NewBytes,
// NewBytesWithParams, or UnmarshalBinary before adding items.
type BytesFilter struct {
	words     []uint64
	numBits   uint64
	numHashes int
}

// NewBytes creates a BytesFilter sized for expectedItems and target
// falsePositiveRate in (0, 1). It panics if expectedItems <= 0,
// falsePositiveRate is NaN or outside (0, 1), or the computed bit count
// overflows int.
func NewBytes(expectedItems int, falsePositiveRate float64) *BytesFilter {
	numBits, numHashes := optimalParams(expectedItems, falsePositiveRate)
	return NewBytesWithParams(numBits, numHashes)
}

// NewBytesWithParams creates a BytesFilter with exactly numBits bits and
// numHashes hash probes per item. It panics if numBits <= 0, numBits overflows
// int word alignment, numHashes <= 0, or numHashes overflows uint32.
func NewBytesWithParams(numBits, numHashes int) *BytesFilter {
	if numBits <= 0 {
		panic("bloom: numBits must be positive")
	}
	if numBits > math.MaxInt-63 {
		panic("bloom: bit count overflows int")
	}
	if numHashes <= 0 {
		panic("bloom: numHashes must be positive")
	}
	if uint64(numHashes) > math.MaxUint32 {
		panic("bloom: numHashes overflows uint32")
	}
	return &BytesFilter{
		words:     make([]uint64, (uint64(numBits)+63)/64),
		numBits:   uint64(numBits),
		numHashes: numHashes,
	}
}

// UnmarshalBinary decodes a BytesFilter previously encoded by MarshalBinary or
// AppendBinary into f. It validates the magic bytes, format version, reserved
// header bytes, dimensions, payload length, and trailing unused padding bits.
// If decoding fails, f is left unchanged.
func (f *BytesFilter) UnmarshalBinary(data []byte) error {
	if len(data) < bytesHeaderSize {
		return errors.New("bloom: truncated header")
	}
	if string(data[0:4]) != bytesMagic {
		return errors.New("bloom: invalid magic bytes")
	}
	if data[4] != bytesVersion {
		return fmt.Errorf("bloom: unsupported version %d", data[4])
	}
	if data[5] != 0 || data[6] != 0 || data[7] != 0 {
		return errors.New("bloom: non-zero reserved header bytes")
	}
	numBits := binary.LittleEndian.Uint64(data[8:16])
	numHashes := binary.LittleEndian.Uint32(data[16:20])
	reserved := binary.LittleEndian.Uint32(data[20:24])
	if reserved != 0 {
		return errors.New("bloom: non-zero reserved header bytes")
	}
	if numBits == 0 || numBits > uint64(math.MaxInt-63) {
		return errors.New("bloom: invalid bit count")
	}
	if numHashes == 0 || uint64(numHashes) > uint64(math.MaxInt) {
		return errors.New("bloom: invalid hash count")
	}
	wordCount := (numBits + 63) / 64
	wantLen := uint64(bytesHeaderSize) + wordCount*8
	if uint64(len(data)) != wantLen {
		return fmt.Errorf("bloom: invalid payload length %d, want %d", len(data), wantLen)
	}
	words := make([]uint64, wordCount)
	for i := range words {
		off := bytesHeaderSize + i*8
		words[i] = binary.LittleEndian.Uint64(data[off : off+8])
	}
	if rem := numBits & 63; rem != 0 {
		if words[len(words)-1]>>rem != 0 {
			return errors.New("bloom: non-zero trailing padding bits")
		}
	}
	f.words = words
	f.numBits = numBits
	f.numHashes = int(numHashes)
	return nil
}

// AppendBinary appends the deterministic, little-endian binary encoding of f
// to b and returns the extended buffer. It returns an error if f is
// uninitialized.
func (f *BytesFilter) AppendBinary(b []byte) ([]byte, error) {
	if f.numBits == 0 {
		return nil, errors.New("bloom: cannot marshal uninitialized filter")
	}
	size := bytesHeaderSize + len(f.words)*8
	b = slices.Grow(b, size)
	b = append(b, bytesMagic...)
	b = append(b, bytesVersion, 0, 0, 0)
	b = binary.LittleEndian.AppendUint64(b, f.numBits)
	b = binary.LittleEndian.AppendUint32(b, uint32(f.numHashes))
	b = binary.LittleEndian.AppendUint32(b, 0)
	for _, w := range f.words {
		b = binary.LittleEndian.AppendUint64(b, w)
	}
	return b, nil
}

// MarshalBinary encodes the filter into a deterministic, little-endian byte
// slice suitable for persistence or cross-process transfer. It returns an
// error if f is uninitialized.
func (f *BytesFilter) MarshalBinary() ([]byte, error) {
	return f.AppendBinary(nil)
}

// Add inserts item into the filter. It panics if the filter is uninitialized.
func (f *BytesFilter) Add(item []byte) {
	if f.numBits == 0 {
		panic("bloom: filter is uninitialized; construct with NewBytes, NewBytesWithParams, or UnmarshalBinary")
	}
	h1, h2 := dethash.Sum128(item)
	f.addHashes(h1, h2|1)
}

// AddString inserts item into the filter without allocating. It panics if the
// filter is uninitialized.
func (f *BytesFilter) AddString(item string) {
	if f.numBits == 0 {
		panic("bloom: filter is uninitialized; construct with NewBytes, NewBytesWithParams, or UnmarshalBinary")
	}
	h1, h2 := dethash.Sum128String(item)
	f.addHashes(h1, h2|1)
}

func (f *BytesFilter) addHashes(h1, h2 uint64) {
	for i := range f.numHashes {
		idx, _ := bits.Mul64(h1+uint64(i)*h2, f.numBits)
		f.words[idx>>6] |= 1 << (idx & 63)
	}
}

// AddAll inserts all byte slices from seq into the filter. It panics if the
// filter is uninitialized and seq is non-empty.
func (f *BytesFilter) AddAll(seq iter.Seq[[]byte]) {
	for item := range seq {
		f.Add(item)
	}
}

// Has reports whether item may be a member of the filter. A false result
// guarantees absence; a true result may be a false positive.
func (f *BytesFilter) Has(item []byte) bool {
	if f.numBits == 0 {
		return false
	}
	h1, h2 := dethash.Sum128(item)
	return f.hasHashes(h1, h2|1)
}

// HasString reports whether item may be a member of the filter without
// allocating. A false result guarantees absence; a true result may be a false
// positive.
func (f *BytesFilter) HasString(item string) bool {
	if f.numBits == 0 {
		return false
	}
	h1, h2 := dethash.Sum128String(item)
	return f.hasHashes(h1, h2|1)
}

func (f *BytesFilter) hasHashes(h1, h2 uint64) bool {
	for i := range f.numHashes {
		idx, _ := bits.Mul64(h1+uint64(i)*h2, f.numBits)
		if f.words[idx>>6]&(1<<(idx&63)) == 0 {
			return false
		}
	}
	return true
}

// Union merges other into f via bitwise OR. It panics if the filters are not
// compatible.
func (f *BytesFilter) Union(other *BytesFilter) {
	if !f.Compatible(other) {
		panic("bloom: cannot union incompatible filters")
	}
	for i, w := range other.words {
		f.words[i] |= w
	}
}

// Clear resets all bits in the filter to zero without releasing backing
// storage.
func (f *BytesFilter) Clear() {
	clear(f.words)
}

// BitLen returns the configured number of bits in the filter.
func (f *BytesFilter) BitLen() int {
	return int(f.numBits)
}

// HashCount returns the number of hash probes computed per item.
func (f *BytesFilter) HashCount() int {
	return f.numHashes
}

// SetBits returns the total number of bits currently set to 1.
func (f *BytesFilter) SetBits() int {
	total := 0
	for _, w := range f.words {
		total += bits.OnesCount64(w)
	}
	return total
}

// EstimatedCount estimates the number of distinct items inserted using the
// standard Bloom filter cardinality formula.
func (f *BytesFilter) EstimatedCount() int {
	if f.numBits == 0 {
		return 0
	}
	set := f.SetBits()
	if set == 0 {
		return 0
	}
	if uint64(set) == f.numBits {
		return int(f.numBits)
	}
	n := -float64(f.numBits) / float64(f.numHashes) * math.Log(1-float64(set)/float64(f.numBits))
	return int(math.Round(n))
}

// EstimatedFalsePositiveRate returns the theoretical false positive rate for
// the filter's current fill ratio.
func (f *BytesFilter) EstimatedFalsePositiveRate() float64 {
	if f.numBits == 0 {
		return 0
	}
	set := f.SetBits()
	if set == 0 {
		return 0
	}
	return math.Pow(float64(set)/float64(f.numBits), float64(f.numHashes))
}

// Compatible reports whether f and other share identical size and hash count
// and can be merged with Union. Two zero-value filters report true because
// their dimensions match.
func (f *BytesFilter) Compatible(other *BytesFilter) bool {
	return other != nil &&
		f.numBits == other.numBits &&
		f.numHashes == other.numHashes
}

// Clone returns an independent copy of f.
func (f *BytesFilter) Clone() *BytesFilter {
	return &BytesFilter{
		words:     slices.Clone(f.words),
		numBits:   f.numBits,
		numHashes: f.numHashes,
	}
}

// String returns a compact summary of the filter's dimensions.
func (f *BytesFilter) String() string {
	return fmt.Sprintf("bloom[bits=%d hashes=%d]", f.numBits, f.numHashes)
}
