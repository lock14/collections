// Package bitset provides a compact, dynamically growing set of non-negative
// integers backed by 64-bit words.
//
// [BitSet] implements [fmt.Stringer], [encoding.BinaryMarshaler],
// [encoding.BinaryUnmarshaler], and [encoding.BinaryAppender]. Choose bitset
// for dense non-negative integer domains, bitwise bulk operations
// ([BitSet.Flip], [BitSet.FlipRange], [BitSet.Union], [BitSet.Intersect],
// [BitSet.Difference]), or compact serialization via [BitSet.MarshalBinary],
// [BitSet.UnmarshalBinary], and [BitSet.AppendBinary]. For sparse or arbitrary
// integer sets, prefer package hashset or package treeset.
//
// # Complexity
//
// Let n be s.Len() and w = maxBit/64 + 1 be the number of active 64-bit words:
//
//   - SetBit, Add: O(1) within capacity; O(bit/64) when growing capacity
//   - ClearBit, Delete: O(1), or O(w) when clearing the highest set bit
//   - GetBit, Has, Last, BitLen, Capacity, Len: O(1)
//   - First, PopFirst, PopLast, Lower, Floor, Ceiling, Higher: O(w) worst case
//   - FlipRange, Clear, MarshalBinary, AppendBinary, UnmarshalBinary: O(w)
//   - SetBits, All, Backward, From, To, Between, DeleteFunc, RetainFunc,
//     String: O(w + n)
//   - Flip: O(Capacity/64)
//   - Union, Intersect, Difference, Equal, Intersects: O(w)
//   - HasAll: O(m) for input sequence of size m
//   - DeleteAll: O(m + w) worst case for input sequence of size m
//   - Clone: O(w)
//
// # Construction and behavior
//
// Construct a set with [New] and optional [WithCapacity] (default
// [DefaultCapacity] bits), or decode little-endian bytes with
// [BitSet.UnmarshalBinary]. The zero value of [BitSet] is an empty set ready
// to use.
//
// [New] panics if capacity is negative or an option is nil. Bit-index
// primitives ([BitSet.SetBit], [BitSet.ClearBit], [BitSet.GetBit],
// [BitSet.Add], and [BitSet.FlipRange]) panic on negative indices, and
// [BitSet.FlipRange] panics if end is less than start. Set lookups and
// deletions ([BitSet.Has], [BitSet.Delete], [BitSet.HasAll], and
// [BitSet.DeleteAll]) treat negative integers as absent. [BitSet.First],
// [BitSet.Last], [BitSet.PopFirst], and [BitSet.PopLast] return (0, false)
// when empty.
//
// # Concurrency
//
// [BitSet] is not safe for concurrent use without external synchronization.
package bitset

import (
	"encoding"
	"encoding/binary"
	"errors"
	"fmt"
	"iter"
	"math"
	"math/bits"
	"slices"
	"strconv"
	"strings"
)

var (
	_ fmt.Stringer               = (*BitSet)(nil)
	_ encoding.BinaryMarshaler   = (*BitSet)(nil)
	_ encoding.BinaryUnmarshaler = (*BitSet)(nil)
	_ encoding.BinaryAppender    = (*BitSet)(nil)
)

const (
	// DefaultCapacity is the default initial bit capacity of a BitSet.
	DefaultCapacity = 64
	wordSize        = 64
)

func exceedsBitLimit(n, maxInt int, inclusive bool) bool {
	maxCapacity := (maxInt / wordSize) * wordSize
	if inclusive {
		return n >= maxCapacity
	}
	return n > maxCapacity
}

func exceedsByteLimit(n, maxInt int) bool {
	return n > (maxInt/wordSize)*8
}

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

// BitSet represents a dynamically growing vector of bits. The zero value of
// BitSet is an empty set ready to use.
type BitSet struct {
	bits         []uint64
	maxWordInUse int
	size         int
}

// New creates a BitSet whose initial capacity holds bits in [0, capacity)
// without resizing. It panics if capacity is negative, exceeds the maximum
// representable bit capacity, or if an option is nil.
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
	if exceedsBitLimit(cfg.capacity, math.MaxInt, false) {
		panic("bitset: capacity overflows int")
	}
	return &BitSet{
		bits: make([]uint64, (cfg.capacity/wordSize)+min(1, cfg.capacity%wordSize)),
	}
}

// UnmarshalBinary replaces s with the set bits encoded in data interpreted in
// little-endian byte order. An empty data slice clears s.
func (s *BitSet) UnmarshalBinary(data []byte) error {
	if len(data) == 0 {
		s.Clear()
		return nil
	}
	if exceedsByteLimit(len(data), math.MaxInt) {
		return errors.New("bitset: input exceeds maximum bitset capacity")
	}
	numWords := (len(data) + 7) / 8
	var words []uint64
	if cap(s.bits) >= numWords {
		words = s.bits[:numWords]
		clear(words)
	} else {
		words = make([]uint64, numWords)
	}
	k := 0
	i := 0
	for ; i+8 <= len(data); i += 8 {
		words[k] = binary.LittleEndian.Uint64(data[i : i+8])
		k++
	}
	if i < len(data) {
		var word uint64
		for j := 0; i+j < len(data); j++ {
			word |= uint64(data[i+j]) << (8 * j)
		}
		words[k] = word
	}
	s.bits = words
	s.maxWordInUse = s.lastNonZeroWordFrom(len(words)-1) + 1
	count := 0
	for i := range s.maxWordInUse {
		count += bits.OnesCount64(s.bits[i])
	}
	s.size = count
	return nil
}

// SetBit sets the bit at the specified non-negative index to true.
// It panics if bit is negative or exceeds the maximum representable index.
func (s *BitSet) SetBit(bit int) {
	ensureNonNegative(bit)
	if exceedsBitLimit(bit, math.MaxInt, true) {
		panic("bitset: bit index overflows int")
	}
	index, shift := convert(bit)
	s.ensureSize(index)
	if s.bits[index]&(1<<shift) == 0 {
		s.size++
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
		s.size--
		s.bits[index] &= ^(1 << shift)
		if index == s.maxWordInUse-1 && s.bits[index] == 0 {
			s.maxWordInUse = s.lastNonZeroWordFrom(index-1) + 1
		}
	}
}

// Flip sets each bit in [0, s.Capacity()) to the complement of its current
// value.
func (s *BitSet) Flip() {
	lastNonZero := -1
	count := 0
	for i := range s.bits {
		w := ^s.bits[i]
		s.bits[i] = w
		if w != 0 {
			lastNonZero = i
			count += bits.OnesCount64(w)
		}
	}
	s.maxWordInUse = lastNonZero + 1
	s.size = count
}

// FlipRange sets each bit in the half-open range [start, end) to the
// complement of its current value. It panics if start is negative, if
// end < start, or if end exceeds the maximum representable bit capacity.
func (s *BitSet) FlipRange(start, end int) {
	ensureNonNegative(start)
	if end < start {
		panic(fmt.Sprintf("bitset: start index %d greater than end index %d", start, end))
	}
	if exceedsBitLimit(end, math.MaxInt, false) {
		panic("bitset: range end overflows int")
	}
	if start == end {
		return
	}
	startIndex, startShift := convert(start)
	lastIndex, lastShift := convert(end - 1)
	s.ensureSize(lastIndex)

	firstMask := ^uint64(0) << startShift
	lastMask := ^uint64(0) >> (wordSize - 1 - lastShift)
	delta := 0
	if startIndex == lastIndex {
		old := s.bits[startIndex]
		updated := old ^ (firstMask & lastMask)
		s.bits[startIndex] = updated
		delta = bits.OnesCount64(updated) - bits.OnesCount64(old)
	} else {
		old := s.bits[startIndex]
		updated := old ^ firstMask
		s.bits[startIndex] = updated
		delta += bits.OnesCount64(updated) - bits.OnesCount64(old)
		for i := startIndex + 1; i < lastIndex; i++ {
			old = s.bits[i]
			updated = ^old
			s.bits[i] = updated
			delta += bits.OnesCount64(updated) - bits.OnesCount64(old)
		}
		old = s.bits[lastIndex]
		updated = old ^ lastMask
		s.bits[lastIndex] = updated
		delta += bits.OnesCount64(updated) - bits.OnesCount64(old)
	}
	s.size += delta
	s.maxWordInUse = s.lastNonZeroWordFrom(max(s.maxWordInUse-1, lastIndex)) + 1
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

// DeleteAll removes every element yielded by seq from this set. Negative
// integers are ignored.
func (s *BitSet) DeleteAll(seq iter.Seq[int]) {
	for v := range seq {
		s.Delete(v)
	}
}

// DeleteFunc removes every element for which del returns true. It panics if
// del is nil.
func (s *BitSet) DeleteFunc(del func(int) bool) {
	if del == nil {
		panic("bitset: predicate cannot be nil")
	}
	completed := false
	defer func() {
		if !completed {
			s.recomputeStats()
		}
	}()
	lastNonZero := -1
	count := 0
	for i := range s.maxWordInUse {
		word := s.bits[i]
		rem := word
		for word != 0 {
			tz := bits.TrailingZeros64(word)
			if del(i*wordSize + tz) {
				rem &^= 1 << tz
			}
			word &= word - 1
		}
		s.bits[i] = rem
		if rem != 0 {
			lastNonZero = i
			count += bits.OnesCount64(rem)
		}
	}
	s.maxWordInUse = lastNonZero + 1
	s.size = count
	completed = true
}

// RetainFunc retains only elements for which keep returns true. It panics if
// keep is nil.
func (s *BitSet) RetainFunc(keep func(int) bool) {
	if keep == nil {
		panic("bitset: predicate cannot be nil")
	}
	completed := false
	defer func() {
		if !completed {
			s.recomputeStats()
		}
	}()
	lastNonZero := -1
	count := 0
	for i := range s.maxWordInUse {
		word := s.bits[i]
		rem := word
		for word != 0 {
			tz := bits.TrailingZeros64(word)
			if !keep(i*wordSize + tz) {
				rem &^= 1 << tz
			}
			word &= word - 1
		}
		s.bits[i] = rem
		if rem != 0 {
			lastNonZero = i
			count += bits.OnesCount64(rem)
		}
	}
	s.maxWordInUse = lastNonZero + 1
	s.size = count
	completed = true
}

func (s *BitSet) recomputeStats() {
	maxWord := 0
	count := 0
	for i := range s.maxWordInUse {
		w := s.bits[i]
		if w != 0 {
			maxWord = i + 1
			count += bits.OnesCount64(w)
		}
	}
	s.maxWordInUse = maxWord
	s.size = count
}

// Intersect retains only elements in s that are also present in other using
// word-level bitwise AND. A nil other set clears s.
func (s *BitSet) Intersect(other *BitSet) {
	if s.maxWordInUse == 0 || other == s {
		return
	}
	if other == nil || other.maxWordInUse == 0 {
		s.Clear()
		return
	}
	limit := min(s.maxWordInUse, other.maxWordInUse)
	lastNonZero := -1
	count := 0
	for i := range limit {
		w := s.bits[i] & other.bits[i]
		s.bits[i] = w
		if w != 0 {
			lastNonZero = i
			count += bits.OnesCount64(w)
		}
	}
	clear(s.bits[limit:s.maxWordInUse])
	s.maxWordInUse = lastNonZero + 1
	s.size = count
}

// Difference removes every element present in other from s using word-level
// bitwise AND NOT. A nil other set is treated as empty.
func (s *BitSet) Difference(other *BitSet) {
	if s.maxWordInUse == 0 || other == nil || other.maxWordInUse == 0 {
		return
	}
	if other == s {
		s.Clear()
		return
	}
	limit := min(s.maxWordInUse, other.maxWordInUse)
	removed := 0
	for i := range limit {
		old := s.bits[i]
		masked := old & other.bits[i]
		if masked != 0 {
			s.bits[i] = old &^ masked
			removed += bits.OnesCount64(masked)
		}
	}
	s.size -= removed
	s.maxWordInUse = s.lastNonZeroWordFrom(s.maxWordInUse-1) + 1
}

// Equal reports whether s and other contain the exact same elements. A nil
// other set is treated as empty.
func (s *BitSet) Equal(other *BitSet) bool {
	if s == other {
		return true
	}
	if other == nil {
		return s.maxWordInUse == 0
	}
	if s.maxWordInUse != other.maxWordInUse {
		return false
	}
	return slices.Equal(s.bits[:s.maxWordInUse], other.bits[:other.maxWordInUse])
}

// Union adds every element present in other to s using word-level bitwise OR.
// It is a no-op if other is nil, equal to s, or empty.
func (s *BitSet) Union(other *BitSet) {
	if other == nil || other == s || other.maxWordInUse == 0 {
		return
	}
	s.ensureSize(other.maxWordInUse - 1)
	added := 0
	for i := range other.maxWordInUse {
		old := s.bits[i]
		diff := other.bits[i] &^ old
		if diff != 0 {
			s.bits[i] = old | diff
			added += bits.OnesCount64(diff)
		}
	}
	s.size += added
	s.maxWordInUse = max(s.maxWordInUse, other.maxWordInUse)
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

// HasAll reports whether this set contains every element yielded by seq.
func (s *BitSet) HasAll(seq iter.Seq[int]) bool {
	for v := range seq {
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

// AppendBinary appends the minimal little-endian binary representation of the
// set bits in s to b and returns the extended buffer.
func (s *BitSet) AppendBinary(b []byte) ([]byte, error) {
	n := s.maxWordInUse
	if n == 0 {
		return b, nil
	}
	length := 8 * (n - 1)
	for word := s.bits[n-1]; word != 0; word >>= 8 {
		length++
	}
	b = slices.Grow(b, length)
	for i := range n - 1 {
		b = binary.LittleEndian.AppendUint64(b, s.bits[i])
	}
	for word := s.bits[n-1]; word != 0; word >>= 8 {
		b = append(b, byte(word))
	}
	return b, nil
}

// MarshalBinary returns the minimal little-endian binary representation of the
// set bits in s.
func (s *BitSet) MarshalBinary() ([]byte, error) {
	return s.AppendBinary(nil)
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
