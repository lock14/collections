// Package bloom provides a generic Bloom filter for probabilistic set
// membership tests.
//
// [Filter] uses Go 1.24's [maphash.Comparable] with single-pass hashing,
// SplitMix64 enhanced double hashing, and Lemire range reduction to hash any
// comparable type T with zero heap allocations. Choose bloom when a compact
// prefilter can cheaply reject definitely absent keys before a disk, database,
// or network lookup. False positives occur at a bounded rate; false negatives
// never occur.
//
// # Complexity
//
// Let k be the number of hash probes ([Filter.HashCount]) and w be the number
// of 64-bit words backing the bit array:
//
//   - Add, Has: O(k), 0 allocs/op
//   - AddAll: O(m * k) for m input elements
//   - BitLen, HashCount, Compatible: O(1)
//   - Clear, SetBits, EstimatedCount, EstimatedFalsePositiveRate, Union,
//     Clone: O(w)
//
// # Construction and behavior
//
// Construct a filter with [New] from an expected item count and target false
// positive rate in (0, 1), or with [NewWithParams] for explicit bit and hash
// counts. Each [Filter] generates independent random hash seeds; derive
// compatible filters for [Filter.Union] using [Filter.Clone].
//
// For deterministic, cross-process serializable filters over []byte and string
// keys, use [BytesFilter] ([NewBytes], [NewBytesWithParams],
// [BytesFilter.MarshalBinary], [BytesFilter.UnmarshalBinary], and
// [BytesFilter.AppendBinary]).
//
// Zero-value reads (Has, BitLen, HashCount, SetBits, EstimatedCount,
// EstimatedFalsePositiveRate, Compatible, Clone, Clear, String) behave safely
// as an empty filter. Two zero-value filters report Compatible == true because
// their bit and hash counts match. Calling Add or non-empty AddAll on a
// zero-value [Filter] panics. [Filter.Add] panics if item is NaN. [New] and
// [NewWithParams] panic on non-positive counts, rates outside (0, 1), or
// bit-count overflow. [Filter.Union] panics if the two filters are
// incompatible.
//
// # Concurrency
//
// [Filter] is not safe for concurrent use without external synchronization.
package bloom

import (
	"fmt"
	"hash/maphash"
	"iter"
	"math"
	"math/bits"
	"slices"
)

var _ fmt.Stringer = (*Filter[int])(nil)

const goldenRatio64 = 0x9e3779b97f4a7c15

func splitMix64(x uint64) uint64 {
	x += goldenRatio64
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

func addProbeHashes(words []uint64, numBits uint64, numHashes int, h1, h2 uint64) {
	h, step := h1, h2
	for range numHashes {
		idx, _ := bits.Mul64(h, numBits)
		words[idx>>6] |= 1 << (idx & 63)
		h += step
		step += goldenRatio64
	}
}

func hasProbeHashes(words []uint64, numBits uint64, numHashes int, h1, h2 uint64) bool {
	h, step := h1, h2
	for range numHashes {
		idx, _ := bits.Mul64(h, numBits)
		if words[idx>>6]&(1<<(idx&63)) == 0 {
			return false
		}
		h += step
		step += goldenRatio64
	}
	return true
}

// Filter is a probabilistic set membership structure backed by a bit array.
// Zero-value reads behave safely as an empty filter; construct with New or
// NewWithParams before adding items.
type Filter[T comparable] struct {
	words     []uint64
	numBits   uint64
	numHashes int
	seed      maphash.Seed
}

// New creates a Filter sized for expectedItems and target falsePositiveRate in
// (0, 1). It panics if expectedItems <= 0, falsePositiveRate is NaN or outside
// (0, 1), or the computed bit count overflows int.
func New[T comparable](expectedItems int, falsePositiveRate float64) *Filter[T] {
	numBits, numHashes := optimalParams(expectedItems, falsePositiveRate)
	return NewWithParams[T](numBits, numHashes)
}

func optimalParams(expectedItems int, falsePositiveRate float64) (int, int) {
	if expectedItems <= 0 {
		panic("bloom: expectedItems must be positive")
	}
	if math.IsNaN(falsePositiveRate) || falsePositiveRate <= 0 || falsePositiveRate >= 1 {
		panic("bloom: falsePositiveRate must be in (0, 1)")
	}
	mFloat := math.Ceil(-float64(expectedItems) * math.Log(falsePositiveRate) / (math.Ln2 * math.Ln2))
	if math.IsInf(mFloat, 0) || mFloat >= float64(math.MaxInt-63) {
		panic("bloom: required bit count overflows int")
	}
	k := int(math.Round((mFloat / float64(expectedItems)) * math.Ln2))
	if k < 1 {
		k = 1
	}
	return int(mFloat), k
}

// NewWithParams creates a Filter with exactly numBits bits and numHashes hash
// probes per item. It panics if numBits <= 0, numBits overflows int word
// alignment, or numHashes <= 0.
func NewWithParams[T comparable](numBits, numHashes int) *Filter[T] {
	if numBits <= 0 {
		panic("bloom: numBits must be positive")
	}
	if numBits > math.MaxInt-63 {
		panic("bloom: bit count overflows int")
	}
	if numHashes <= 0 {
		panic("bloom: numHashes must be positive")
	}
	return &Filter[T]{
		words:     make([]uint64, (uint64(numBits)+63)/64),
		numBits:   uint64(numBits),
		numHashes: numHashes,
		seed:      maphash.MakeSeed(),
	}
}

func isNaN[T comparable](v T) bool {
	w := v
	return v != w
}

// Add inserts item into the filter. It panics if the filter is uninitialized
// or if item is NaN.
func (f *Filter[T]) Add(item T) {
	if f.numBits == 0 {
		panic("bloom: filter is uninitialized; construct with New or NewWithParams")
	}
	if isNaN(item) {
		panic("bloom: element cannot be NaN")
	}
	h1 := maphash.Comparable(f.seed, item)
	addProbeHashes(f.words, f.numBits, f.numHashes, h1, splitMix64(h1))
}

// AddAll inserts all items from seq into the filter. It panics if the filter
// is uninitialized and seq is non-empty.
func (f *Filter[T]) AddAll(seq iter.Seq[T]) {
	for item := range seq {
		f.Add(item)
	}
}

// Union merges other into f via bitwise OR. It panics if the filters are not
// compatible.
func (f *Filter[T]) Union(other *Filter[T]) {
	if !f.Compatible(other) {
		panic("bloom: cannot union incompatible filters; derive compatible filters with Clone")
	}
	for i, w := range other.words {
		f.words[i] |= w
	}
}

// Clear resets all bits in the filter to zero without releasing backing
// storage.
func (f *Filter[T]) Clear() {
	clear(f.words)
}

// Has reports whether item may be a member of the filter. A false result
// guarantees absence; a true result may be a false positive. NaN always
// returns false.
func (f *Filter[T]) Has(item T) bool {
	if f.numBits == 0 || isNaN(item) {
		return false
	}
	h1 := maphash.Comparable(f.seed, item)
	return hasProbeHashes(f.words, f.numBits, f.numHashes, h1, splitMix64(h1))
}

// BitLen returns the configured number of bits in the filter.
func (f *Filter[T]) BitLen() int {
	return int(f.numBits)
}

// HashCount returns the number of hash probes computed per item.
func (f *Filter[T]) HashCount() int {
	return f.numHashes
}

// SetBits returns the total number of bits currently set to 1.
func (f *Filter[T]) SetBits() int {
	total := 0
	for _, w := range f.words {
		total += bits.OnesCount64(w)
	}
	return total
}

// EstimatedCount estimates the number of distinct items inserted using the
// standard Bloom filter cardinality formula, capped at BitLen() near or at
// saturation.
func (f *Filter[T]) EstimatedCount() int {
	return estimateCount(f.numBits, f.numHashes, f.SetBits())
}

func estimateCount(numBits uint64, numHashes, set int) int {
	if numBits == 0 {
		return 0
	}
	if set == 0 {
		return 0
	}
	if uint64(set) == numBits {
		return int(numBits)
	}
	n := -float64(numBits) / float64(numHashes) * math.Log(1-float64(set)/float64(numBits))
	if n >= float64(numBits) {
		return int(numBits)
	}
	return int(math.Round(n))
}

// EstimatedFalsePositiveRate returns the theoretical false positive rate for
// the filter's current fill ratio.
func (f *Filter[T]) EstimatedFalsePositiveRate() float64 {
	if f.numBits == 0 {
		return 0
	}
	set := f.SetBits()
	if set == 0 {
		return 0
	}
	return math.Pow(float64(set)/float64(f.numBits), float64(f.numHashes))
}

// Compatible reports whether f and other share identical size, hash count, and
// hash seeds and can be merged with Union.
func (f *Filter[T]) Compatible(other *Filter[T]) bool {
	return other != nil &&
		f.numBits == other.numBits &&
		f.numHashes == other.numHashes &&
		f.seed == other.seed
}

// Clone returns an independent copy of f sharing its size, hash count, and
// seed so the two filters can later be merged with Union.
func (f *Filter[T]) Clone() *Filter[T] {
	return &Filter[T]{
		words:     slices.Clone(f.words),
		numBits:   f.numBits,
		numHashes: f.numHashes,
		seed:      f.seed,
	}
}

// String returns a compact summary of the filter's dimensions.
func (f *Filter[T]) String() string {
	return fmt.Sprintf("bloom[bits=%d hashes=%d]", f.numBits, f.numHashes)
}
