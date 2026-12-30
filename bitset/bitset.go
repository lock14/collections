// Package bitset provides a compact, dynamically growing set of non-negative
// integers backed by 64-bit words.
//
// [BitSet] implements [collections.SortedSet] (for int elements) and
// [fmt.Stringer]. Choose bitset for dense non-negative integer domains, bitwise
// bulk operations ([BitSet.Flip], [BitSet.FlipRange], [BitSet.DeleteAll],
// [BitSet.RetainAll]), or compact serialization via [FromBytes] and
// [BitSet.ToBytes]. For sparse or arbitrary integer sets, prefer package
// hashset or package treeset.
//
// # Complexity
//
// Let n be s.Len() and w = maxBit/64 + 1 be the number of active 64-bit words:
//
//   - SetBit, Add: O(1) within capacity; O(bit/64) when growing capacity
//   - ClearBit, Delete: O(1), or O(w) when clearing the highest set bit
//   - GetBit, Has, Last, BitLen, Capacity: O(1)
//   - Len: O(1) when cached; O(w) on the first call after Flip, FlipRange,
//     DeleteAll, RetainAll, or Union
//   - First, PopFirst, PopLast, Lower, Floor, Ceiling, Higher: O(w) worst case
//   - FlipRange, Clear, ToBytes: O(w)
//   - SetBits, All, Backward, From, To, Between, String: O(w + n)
//   - Flip: O(Capacity/64)
//   - DeleteAll, RetainAll, HasAll: O(w) for *BitSet; O(m) or O(w + n) for
//     other Set implementations of size m
//   - Union, Intersects, Clone: O(w)
//
// # Construction and behavior
//
// Construct a set with [New] and optional [WithCapacity] (default
// [DefaultCapacity] bits), or decode little-endian bytes with [FromBytes]. The
// zero value of [BitSet] is an empty set ready to use.
//
// [New] panics if capacity is negative or an option is nil. Bit-index
// primitives ([BitSet.SetBit], [BitSet.ClearBit], [BitSet.GetBit],
// [BitSet.Add], and [BitSet.FlipRange]) panic on negative indices, and
// [BitSet.FlipRange] panics if end is less than start. Set lookups and
// deletions ([BitSet.Has], [BitSet.Delete], [BitSet.HasAll],
// [BitSet.DeleteAll], and [BitSet.RetainAll]) treat negative integers as
// absent. [BitSet.First], [BitSet.Last], [BitSet.PopFirst], and
// [BitSet.PopLast] return (0, false) when empty.
//
// # Concurrency
//
// [BitSet] is not safe for concurrent use without external synchronization.
package bitset

import (
	"fmt"
	"iter"
	"math"
	"math/bits"
	"slices"
	"strconv"
	"strings"

	"github.com/lock14/collections"
)

var (
	_ collections.SortedSet[int] = (*BitSet)(nil)
	_ fmt.Stringer               = (*BitSet)(nil)
)

const (
	// DefaultCapacity is the default initial bit capacity of a BitSet.
	DefaultCapacity = 64
	wordSize        = 64
)

// config holds configuration options for constructing a BitSet.
type config struct {
	capacity int
}

// Option configures a BitSet.
type Option func(*config)

// WithCapacity sets the initial bit capacity of a BitSet.
// Passing a negative capacity causes New to panic.
func WithCapacity(capacity int) Option {
	return func(c *config) {
		c.capacity = capacity
	}
}

// BitSet represents a dynamically growing vector of bits implementing
// collections.SortedSet[int]. The zero value of BitSet is an empty set ready
// to use.
type BitSet struct {
	bits         []uint64
	maxWordInUse int
	size         int
}

// New creates a BitSet whose initial capacity holds bits in [0, capacity)
// without resizing. It panics if capacity is negative or an option is nil.
func New(opts ...Option) *BitSet {
	cfg := defaultConfig()
	for _, option := range opts {
		if option == nil {
			panic("bitset: option cannot be nil")
		}
		option(cfg)
	}
	if cfg.capacity < 0 {
		panic(fmt.Sprintf("bitset: capacity cannot be negative: %d", cfg.capacity))
	}
	return &BitSet{
		bits: make([]uint64, (cfg.capacity/wordSize)+min(1, cfg.capacity%wordSize)),
	}
}

// FromBytes creates a BitSet containing all set bits from data interpreted in
// little-endian byte order.
func FromBytes(data []byte) *BitSet {
	s := New(WithCapacity(len(data) * 8))
	k := 0
	for i := 0; i < len(data); i += 8 {
		var word uint64
		for j := 0; i+j < len(data) && j < 8; j++ {
			word |= uint64(data[i+j]) << (8 * j)
		}
		s.bits[k] = word
		k++
	}
	s.maxWordInUse = s.lastNonZeroWordFrom(len(s.bits)-1) + 1
	s.recomputeSize()
	return s
}

// SetBit sets the bit at the specified non-negative index to true.
// It panics if bit is negative.
func (s *BitSet) SetBit(bit int) {
	index, shift := convert(bit)
	s.ensureSize(index)
	if s.bits[index]&(1<<shift) == 0 {
		if s.size != -1 {
			s.size++
		}
		s.bits[index] |= 1 << shift
		if index+1 > s.maxWordInUse {
			s.maxWordInUse = index + 1
		}
	}
}

// ClearBit sets the bit at the specified non-negative index to false.
// It panics if bit is negative.
func (s *BitSet) ClearBit(bit int) {
	index, shift := convert(bit)
	if index >= s.maxWordInUse {
		return
	}
	if s.bits[index]&(1<<shift) != 0 {
		if s.size != -1 {
			s.size--
		}
		s.bits[index] &= ^(1 << shift)
		if index == s.maxWordInUse-1 && s.bits[index] == 0 {
			s.maxWordInUse = s.lastNonZeroWordFrom(index-1) + 1
			if s.maxWordInUse == 0 {
				s.size = 0
			}
		}
	}
}

// Flip sets each bit in [0, s.Capacity()) to the complement of its current
// value.
func (s *BitSet) Flip() {
	for i := 0; i < len(s.bits); i++ {
		s.bits[i] = ^s.bits[i]
	}
	s.invalidateSizeFrom(len(s.bits) - 1)
}

// FlipRange sets each bit in the half-open range [start, end) to the
// complement of its current value. It panics if start is negative or if
// end < start.
func (s *BitSet) FlipRange(start, end int) {
	ensureNonNegative(start)
	if end < start {
		panic(fmt.Sprintf("bitset: start index %d greater than end index %d", start, end))
	}
	if start == end {
		return
	}
	startIndex, startShift := convert(start)
	lastIndex, lastShift := convert(end - 1)
	s.ensureSize(lastIndex)

	firstMask := ^uint64(0) << startShift
	lastMask := ^uint64(0) >> (wordSize - 1 - lastShift)
	if startIndex == lastIndex {
		s.bits[startIndex] ^= firstMask & lastMask
	} else {
		s.bits[startIndex] ^= firstMask
		for i := startIndex + 1; i < lastIndex; i++ {
			s.bits[i] = ^s.bits[i]
		}
		s.bits[lastIndex] ^= lastMask
	}
	s.invalidateSizeFrom(max(s.maxWordInUse-1, lastIndex))
}

// Add inserts the specified non-negative integer into the set.
// It panics if t is negative.
func (s *BitSet) Add(t int) {
	s.SetBit(t)
}

// AddAll inserts all elements from seq into the set. It panics if any element
// is negative.
func (s *BitSet) AddAll(seq iter.Seq[int]) {
	for v := range seq {
		s.SetBit(v)
	}
}

// Delete removes t from the set if present. Negative integers are ignored.
func (s *BitSet) Delete(t int) {
	if t < 0 {
		return
	}
	s.ClearBit(t)
}

// DeleteAll removes every element in other from this set.
func (s *BitSet) DeleteAll(other collections.Set[int]) {
	if otherSet, ok := other.(*BitSet); ok {
		if otherSet == nil {
			return
		}
		for i := 0; i < s.maxWordInUse && i < otherSet.maxWordInUse; i++ {
			s.bits[i] &= ^otherSet.bits[i]
		}
		s.invalidateSizeFrom(s.maxWordInUse - 1)
		return
	}
	for v := range other.All() {
		s.Delete(v)
	}
}

// RetainAll retains only elements in this set that are also in other.
func (s *BitSet) RetainAll(other collections.Set[int]) {
	if otherSet, ok := other.(*BitSet); ok {
		if otherSet == s {
			return
		}
		if otherSet == nil {
			s.Clear()
			return
		}
		for i := 0; i < s.maxWordInUse; i++ {
			if i < otherSet.maxWordInUse {
				s.bits[i] &= otherSet.bits[i]
			} else {
				s.bits[i] = 0
			}
		}
		s.invalidateSizeFrom(min(s.maxWordInUse, otherSet.maxWordInUse) - 1)
		return
	}
	for v := range s.All() {
		if !other.Has(v) {
			s.ClearBit(v)
		}
	}
}

// Union adds every element present in other to s using word-level bitwise OR.
// It is a no-op if other is nil, equal to s, or empty.
func (s *BitSet) Union(other *BitSet) {
	if other == nil || other == s || other.maxWordInUse == 0 {
		return
	}
	s.ensureSize(other.maxWordInUse - 1)
	for i := range other.maxWordInUse {
		s.bits[i] |= other.bits[i]
	}
	s.invalidateSizeFrom(max(s.maxWordInUse, other.maxWordInUse) - 1)
}

// Intersects reports whether s and other share at least one element using
// word-level bitwise AND without allocating.
func (s *BitSet) Intersects(other *BitSet) bool {
	if other == nil {
		return false
	}
	limit := min(s.maxWordInUse, other.maxWordInUse)
	for i := range limit {
		if s.bits[i]&other.bits[i] != 0 {
			return true
		}
	}
	return false
}

// Clone returns an independent copy of s containing only its active words.
func (s *BitSet) Clone() *BitSet {
	if s.maxWordInUse == 0 {
		return &BitSet{}
	}
	return &BitSet{
		bits:         slices.Clone(s.bits[:s.maxWordInUse]),
		maxWordInUse: s.maxWordInUse,
		size:         s.size,
	}
}

// PopFirst removes and returns the smallest element and reports whether the
// set was non-empty.
func (s *BitSet) PopFirst() (int, bool) {
	val, ok := s.First()
	if !ok {
		return 0, false
	}
	s.ClearBit(val)
	return val, true
}

// PopLast removes and returns the largest element and reports whether the set
// was non-empty.
func (s *BitSet) PopLast() (int, bool) {
	val, ok := s.Last()
	if !ok {
		return 0, false
	}
	s.ClearBit(val)
	return val, true
}

// Clear sets all bits in the set to false while retaining allocated capacity.
func (s *BitSet) Clear() {
	clear(s.bits[:s.maxWordInUse])
	s.maxWordInUse = 0
	s.size = 0
}

// GetBit returns the value of the bit at the specified non-negative index.
// It panics if bit is negative.
func (s *BitSet) GetBit(bit int) bool {
	index, shift := convert(bit)
	if index >= s.maxWordInUse {
		return false
	}
	return (s.bits[index]>>shift)&1 == 1
}

// Has reports whether this set contains t. Negative integers return false.
func (s *BitSet) Has(t int) bool {
	if t < 0 {
		return false
	}
	return s.GetBit(t)
}

// HasAll reports whether this set contains every element of other.
func (s *BitSet) HasAll(other collections.Set[int]) bool {
	if otherSet, ok := other.(*BitSet); ok {
		if otherSet == nil {
			return true
		}
		for i := 0; i < otherSet.maxWordInUse; i++ {
			if i >= s.maxWordInUse {
				if otherSet.bits[i] != 0 {
					return false
				}
			} else if (s.bits[i] & otherSet.bits[i]) != otherSet.bits[i] {
				return false
			}
		}
		return true
	}
	for v := range other.All() {
		if !s.Has(v) {
			return false
		}
	}
	return true
}

// Capacity returns the number of bits this BitSet can hold in its active word
// slice without growing.
func (s *BitSet) Capacity() int {
	return len(s.bits) * wordSize
}

// Len returns the number of set bits (population count) in the BitSet.
func (s *BitSet) Len() int {
	if s.size == -1 {
		s.recomputeSize()
	}
	return s.size
}

// BitLen returns the logical bit width of the BitSet: the index of the highest
// set bit plus one, or zero if the BitSet is empty.
func (s *BitSet) BitLen() int {
	if s.maxWordInUse == 0 {
		return 0
	}
	return wordSize*(s.maxWordInUse-1) + (wordSize - bits.LeadingZeros64(s.bits[s.maxWordInUse-1]))
}

// First returns the smallest element and reports whether the set is non-empty.
func (s *BitSet) First() (int, bool) {
	if s.maxWordInUse == 0 {
		return 0, false
	}
	i := 0
	for s.bits[i] == 0 {
		i++
	}
	return i*wordSize + bits.TrailingZeros64(s.bits[i]), true
}

// Last returns the largest element and reports whether the set is non-empty.
func (s *BitSet) Last() (int, bool) {
	if s.maxWordInUse == 0 {
		return 0, false
	}
	i := s.maxWordInUse - 1
	return i*wordSize + (wordSize - 1 - bits.LeadingZeros64(s.bits[i])), true
}

// Lower returns the greatest element strictly less than t, or (0, false) if no
// such element exists.
func (s *BitSet) Lower(t int) (int, bool) {
	if t <= 0 {
		return 0, false
	}
	return s.Floor(t - 1)
}

// Floor returns the greatest element less than or equal to t, or (0, false) if
// no such element exists.
func (s *BitSet) Floor(t int) (int, bool) {
	if t < 0 || s.maxWordInUse == 0 {
		return 0, false
	}
	index, shift := convert(t)
	if index >= s.maxWordInUse {
		return s.Last()
	}

	mask := ^uint64(0) >> (wordSize - 1 - shift)
	if w := s.bits[index] & mask; w != 0 {
		return index*wordSize + (wordSize - 1 - bits.LeadingZeros64(w)), true
	}

	for i := index - 1; i >= 0; i-- {
		if s.bits[i] != 0 {
			return i*wordSize + (wordSize - 1 - bits.LeadingZeros64(s.bits[i])), true
		}
	}
	return 0, false
}

// Ceiling returns the least element greater than or equal to t, or (0, false)
// if no such element exists.
func (s *BitSet) Ceiling(t int) (int, bool) {
	if s.maxWordInUse == 0 {
		return 0, false
	}
	if t <= 0 {
		return s.First()
	}
	index, shift := convert(t)
	if index >= s.maxWordInUse {
		return 0, false
	}

	if w := s.bits[index] & (^uint64(0) << shift); w != 0 {
		return index*wordSize + bits.TrailingZeros64(w), true
	}

	for i := index + 1; i < s.maxWordInUse; i++ {
		if s.bits[i] != 0 {
			return i*wordSize + bits.TrailingZeros64(s.bits[i]), true
		}
	}
	return 0, false
}

// Higher returns the least element strictly greater than t, or (0, false) if
// no such element exists.
func (s *BitSet) Higher(t int) (int, bool) {
	if t == math.MaxInt {
		return 0, false
	}
	if t < 0 {
		return s.Ceiling(0)
	}
	return s.Ceiling(t + 1)
}

// ToBytes returns a minimal little-endian byte slice representing all set bits
// in the BitSet.
func (s *BitSet) ToBytes() []byte {
	n := s.maxWordInUse
	if n == 0 {
		return []byte{}
	}
	length := 8 * (n - 1)
	for word := s.bits[n-1]; word != 0; word >>= 8 {
		length++
	}
	out := make([]byte, length)
	k := 0
	for i := 0; i < n-1; i++ {
		for j := 0; j < 8; j++ {
			out[k] = byte(0xFF & (s.bits[i] >> (j * 8)))
			k++
		}
	}
	for word := s.bits[n-1]; word != 0; word >>= 8 {
		out[k] = byte(word & 0xFF)
		k++
	}
	return out
}

// SetBits returns an iterator over all set bit indices in ascending order.
func (s *BitSet) SetBits() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; i < s.maxWordInUse; i++ {
			word := s.bits[i]
			for word != 0 {
				tz := bits.TrailingZeros64(word)
				if !yield(i*wordSize + tz) {
					return
				}
				word &= word - 1
			}
		}
	}
}

// All returns an iterator over all set bit indices in ascending order.
func (s *BitSet) All() iter.Seq[int] {
	return s.SetBits()
}

// Backward returns an iterator over all set bit indices in descending order.
func (s *BitSet) Backward() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := s.maxWordInUse - 1; i >= 0; i-- {
			w := s.bits[i]
			for w != 0 {
				bit := wordSize - 1 - bits.LeadingZeros64(w)
				if !yield(i*wordSize + bit) {
					return
				}
				w &= ^(1 << bit)
			}
		}
	}
}

// From returns an iterator over all elements greater than or equal to from in
// ascending order.
func (s *BitSet) From(from int) iter.Seq[int] {
	return func(yield func(int) bool) {
		if from < 0 {
			from = 0
		}
		index, shift := convert(from)
		if index >= s.maxWordInUse {
			return
		}

		w := s.bits[index] & (^uint64(0) << shift)
		for w != 0 {
			tz := bits.TrailingZeros64(w)
			if !yield(index*wordSize + tz) {
				return
			}
			w &= w - 1
		}

		for i := index + 1; i < s.maxWordInUse; i++ {
			w = s.bits[i]
			for w != 0 {
				tz := bits.TrailingZeros64(w)
				if !yield(i*wordSize + tz) {
					return
				}
				w &= w - 1
			}
		}
	}
}

// To returns an iterator over all elements strictly less than to in ascending
// order.
func (s *BitSet) To(to int) iter.Seq[int] {
	return func(yield func(int) bool) {
		if to <= 0 {
			return
		}
		lastIndex, lastShift := convert(to - 1)
		for i := 0; i < s.maxWordInUse && i <= lastIndex; i++ {
			w := s.bits[i]
			if i == lastIndex {
				w &= ^uint64(0) >> (wordSize - 1 - lastShift)
			}
			for w != 0 {
				tz := bits.TrailingZeros64(w)
				if !yield(i*wordSize + tz) {
					return
				}
				w &= w - 1
			}
		}
	}
}

// Between returns an iterator over all elements in the half-open range
// [from, to) in ascending order.
func (s *BitSet) Between(from, to int) iter.Seq[int] {
	return func(yield func(int) bool) {
		if from >= to || to <= 0 {
			return
		}
		if from < 0 {
			from = 0
		}
		index, shift := convert(from)
		if index >= s.maxWordInUse {
			return
		}
		lastIndex, lastShift := convert(to - 1)

		for i := index; i < s.maxWordInUse && i <= lastIndex; i++ {
			w := s.bits[i]
			if i == index {
				w &= ^uint64(0) << shift
			}
			if i == lastIndex {
				w &= ^uint64(0) >> (wordSize - 1 - lastShift)
			}
			for w != 0 {
				tz := bits.TrailingZeros64(w)
				if !yield(i*wordSize + tz) {
					return
				}
				w &= w - 1
			}
		}
	}
}

// String returns a string representation of the BitSet matching Go slice
// formatting.
func (s *BitSet) String() string {
	if s.maxWordInUse == 0 {
		return "[]"
	}
	var sb strings.Builder
	sb.WriteByte('[')
	first := true
	var buf [20]byte
	for bit := range s.All() {
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		sb.Write(strconv.AppendInt(buf[:0], int64(bit), 10))
	}
	sb.WriteByte(']')
	return sb.String()
}

func defaultConfig() *config {
	return &config{
		capacity: DefaultCapacity,
	}
}

func ensureNonNegative(i int) {
	if i < 0 {
		panic(fmt.Sprintf("bitset: negative bit index: %d", i))
	}
}

func convert(bit int) (int, int) {
	ensureNonNegative(bit)
	return bit / wordSize, bit % wordSize
}

func (s *BitSet) ensureSize(index int) {
	if index >= len(s.bits) {
		oldLen := len(s.bits)
		s.bits = slices.Grow(s.bits, index+1-oldLen)
		s.bits = s.bits[:index+1]
		clear(s.bits[oldLen:])
	}
}

func (s *BitSet) lastNonZeroWordFrom(top int) int {
	for i := min(top, len(s.bits)-1); i >= 0; i-- {
		if s.bits[i] != 0 {
			return i
		}
	}
	return -1
}

func (s *BitSet) invalidateSizeFrom(top int) {
	s.maxWordInUse = s.lastNonZeroWordFrom(top) + 1
	if s.maxWordInUse == 0 {
		s.size = 0
	} else {
		s.size = -1
	}
}

func (s *BitSet) recomputeSize() {
	size := 0
	for i := 0; i < s.maxWordInUse; i++ {
		size += bits.OnesCount64(s.bits[i])
	}
	s.size = size
}
