package bitset

import (
	"cmp"
	"iter"
	"math"
	"math/bits"
	"slices"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

type intSliceCol struct {
	items []int
}

func (c intSliceCol) All() iter.Seq[int] { return slices.Values(c.items) }
func (c intSliceCol) Size() int          { return len(c.items) }
func (c intSliceCol) Empty() bool        { return len(c.items) == 0 }

func assertBitSetInvariants(t *rapid.T, s *BitSet) {
	t.Helper()
	proptest.True(t, "0 <= maxWordInUse <= len(bits)", s.maxWordInUse >= 0 && s.maxWordInUse <= len(s.bits))
	if s.maxWordInUse > 0 {
		proptest.True(t, "top active word non-zero", s.bits[s.maxWordInUse-1] != 0)
	}
	for i := s.maxWordInUse; i < len(s.bits); i++ {
		proptest.Equal(t, "trailing word zero", s.bits[i], uint64(0))
	}

	popcount := 0
	for i := range s.maxWordInUse {
		popcount += bits.OnesCount64(s.bits[i])
	}
	if s.size != -1 {
		proptest.Equal(t, "cached size == popcount", s.size, popcount)
	}
	proptest.Equal(t, "Empty == (maxWordInUse==0)", s.Empty(), s.maxWordInUse == 0)
	proptest.Equal(t, "Size == popcount", s.Size(), popcount)
	proptest.Equal(t, "size cached after Size()", s.size, popcount)
	proptest.Equal(t, "Capacity == len(bits)*64", s.Capacity(), len(s.bits)*wordSize)

	if popcount == 0 {
		proptest.Equal(t, "empty Length", s.Length(), 0)
	} else {
		proptest.Equal(t, "Length == Last()+1", s.Length(), s.Last()+1)
		proptest.True(t, "Length <= Capacity", s.Length() <= s.Capacity())
	}
}

func TestBitSet_Properties(t *testing.T) {
	t.Parallel()

	proptest.MutableNavigableSet(t, proptest.NavigableSetSpec[int]{
		New:     func() collections.MutableNavigableSet[int] { return New() },
		Elem:    rapid.IntRange(0, 260),
		Query:   rapid.IntRange(-20, 280),
		Compare: cmp.Compare[int],
		CheckInternal: func(t *rapid.T, s collections.MutableNavigableSet[int]) {
			assertBitSetInvariants(t, s.(*BitSet))
		},
	})

	proptest.Check(t, "BitOps/Flip_involution_and_complement", func(t *rapid.T) {
		capVal := rapid.IntRange(0, 200).Draw(t, "capacity")
		xs := rapid.SliceOfN(rapid.IntRange(0, 200), 0, 40).Draw(t, "xs")
		s := New(WithCapacity(capVal))
		s.AddAll(slices.Values(xs))
		before := proptest.CollectSeq(s.All())
		capBefore := s.Capacity()
		sizeBefore := s.Size()

		s.Flip()
		assertBitSetInvariants(t, s)
		proptest.Equal(t, "Flip complement size", s.Size(), capBefore-sizeBefore)
		for i := range capBefore {
			proptest.Equal(t, "Flip bit complement", s.GetBit(i), !slices.Contains(before, i))
		}

		// Flip twice is the identity.
		s.Flip()
		assertBitSetInvariants(t, s)
		proptest.SliceEqual(t, "Flip involution", proptest.CollectSeq(s.All()), before)
	})

	proptest.Check(t, "BitOps/FlipRange_word_boundaries_involution_and_panics", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(0, 200), 0, 30).Draw(t, "xs")
		s := New()
		s.AddAll(slices.Values(xs))
		before := proptest.CollectSeq(s.All())

		// Empty range FlipRange(a, a) is always a no-op.
		eqIdx := rapid.IntRange(0, 300).Draw(t, "eqIdx")
		s.FlipRange(eqIdx, eqIdx)
		assertBitSetInvariants(t, s)
		proptest.SliceEqual(t, "FlipRange(a,a) noop", proptest.CollectSeq(s.All()), before)

		// Valid range flips exactly [start, end).
		a := rapid.IntRange(0, 260).Draw(t, "a")
		b := rapid.IntRange(a, 260).Draw(t, "b")
		s.FlipRange(a, b)
		assertBitSetInvariants(t, s)
		limit := max(s.Length(), b)
		for i := range limit {
			wasSet := slices.Contains(before, i)
			inRange := i >= a && i < b
			proptest.Equal(t, "FlipRange bit", s.GetBit(i), wasSet != inRange)
		}

		// FlipRange twice is the identity.
		s.FlipRange(a, b)
		assertBitSetInvariants(t, s)
		proptest.SliceEqual(t, "FlipRange involution", proptest.CollectSeq(s.All()), before)

		// Invalid ranges panic.
		negStart := rapid.IntRange(-100, -1).Draw(t, "negStart")
		proptest.Panics(t, "FlipRange(neg, 0)", func() { s.FlipRange(negStart, 0) })
		if b > a {
			proptest.Panics(t, "FlipRange(b, a)", func() { s.FlipRange(b, a) })
		}
	})

	proptest.Check(t, "Bytes/ToBytes_FromBytes_roundtrip_and_trailing_zeros", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(0, 260), 0, 40).Draw(t, "xs")
		s := New()
		s.AddAll(slices.Values(xs))

		raw := s.ToBytes()
		if s.Empty() {
			proptest.Equal(t, "empty ToBytes len", len(raw), 0)
		} else {
			proptest.True(t, "ToBytes has no trailing zero byte", raw[len(raw)-1] != 0)
		}

		decoded := FromBytes(raw)
		assertBitSetInvariants(t, decoded)
		proptest.SliceEqual(t, "roundtrip bits", proptest.CollectSeq(decoded.All()), proptest.CollectSeq(s.All()))
		proptest.SliceEqual(t, "roundtrip bytes", decoded.ToBytes(), raw)

		// Appending arbitrary trailing zero bytes decodes identically.
		padCount := rapid.IntRange(1, 10).Draw(t, "padCount")
		padded := append(slices.Clone(raw), make([]byte, padCount)...)
		fromPadded := FromBytes(padded)
		assertBitSetInvariants(t, fromPadded)
		proptest.SliceEqual(t, "padded FromBytes bits", proptest.CollectSeq(fromPadded.All()), proptest.CollectSeq(s.All()))
	})

	proptest.Check(t, "Bounds/Negative_indices_panic_and_MaxInt_queries_safe", func(t *rapid.T) {
		s := New()
		xs := rapid.SliceOfN(rapid.IntRange(0, 150), 0, 20).Draw(t, "xs")
		s.AddAll(slices.Values(xs))
		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")

		proptest.Panics(t, "SetBit(neg)", func() { s.SetBit(neg) })
		proptest.Panics(t, "ClearBit(neg)", func() { s.ClearBit(neg) })
		proptest.Panics(t, "GetBit(neg)", func() { s.GetBit(neg) })
		proptest.Panics(t, "Add(neg)", func() { s.Add(neg) })
		proptest.Panics(t, "RemoveElement(neg)", func() { s.RemoveElement(neg) })
		proptest.Panics(t, "Contains(neg)", func() { s.Contains(neg) })

		// Extreme bounds on navigable/range methods never panic.
		_, ok := s.Higher(math.MaxInt)
		proptest.False(t, "Higher(MaxInt)", ok)
		_, ok = s.Ceiling(math.MaxInt)
		proptest.False(t, "Ceiling(MaxInt)", ok)
		if !s.Empty() {
			fl, okFl := s.Floor(math.MaxInt)
			proptest.True(t, "Floor(MaxInt) ok", okFl)
			proptest.Equal(t, "Floor(MaxInt) == Last", fl, s.Last())
			lo, okLo := s.Lower(math.MaxInt)
			proptest.True(t, "Lower(MaxInt) ok", okLo)
			proptest.Equal(t, "Lower(MaxInt) == Last", lo, s.Last())
		}
		proptest.SliceEqual(t, "To(neg) empty", proptest.CollectSeq(s.To(neg)), nil)
		proptest.SliceEqual(t, "From(neg) == All", proptest.CollectSeq(s.From(neg)), proptest.CollectSeq(s.All()))
	})

	proptest.Check(t, "BitSet/Extended_stateful_model", func(t *rapid.T) {
		capVal := rapid.IntRange(0, 130).Draw(t, "capacity")
		s := New(WithCapacity(capVal))
		model := make(map[int]bool)
		bitGen := rapid.IntRange(0, 200)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertBitSetInvariants(t, s)
				var want []int
				for b, on := range model {
					if on {
						want = append(want, b)
					}
				}
				slices.Sort(want)
				proptest.SliceEqual(t, "SetBits", proptest.CollectSeq(s.SetBits()), want)
			},
			"SetBit": func(t *rapid.T) {
				b := bitGen.Draw(t, "b")
				s.SetBit(b)
				model[b] = true
			},
			"ClearBit": func(t *rapid.T) {
				b := bitGen.Draw(t, "b")
				s.ClearBit(b)
				delete(model, b)
			},
			"Flip": func(_ *rapid.T) {
				capNow := s.Capacity()
				s.Flip()
				for i := range capNow {
					if model[i] {
						delete(model, i)
					} else {
						model[i] = true
					}
				}
			},
			"FlipRange": func(t *rapid.T) {
				a := bitGen.Draw(t, "a")
				b := rapid.IntRange(a, 200).Draw(t, "b")
				s.FlipRange(a, b)
				for i := a; i < b; i++ {
					if model[i] {
						delete(model, i)
					} else {
						model[i] = true
					}
				}
			},
			"RemoveAll_BitSet": func(t *rapid.T) {
				xs := rapid.SliceOfN(bitGen, 0, 12).Draw(t, "xs")
				other := New()
				other.AddAll(slices.Values(xs))
				s.RemoveAll(other)
				for _, x := range xs {
					delete(model, x)
				}
			},
			"RetainAll_Mixed": func(t *rapid.T) {
				xs := rapid.SliceOfN(bitGen, 0, 12).Draw(t, "xs")
				if rapid.Bool().Draw(t, "asBitSet") {
					other := New()
					other.AddAll(slices.Values(xs))
					s.RetainAll(other)
				} else {
					s.RetainAll(intSliceCol{items: xs})
				}
				keep := make(map[int]bool, len(xs))
				for _, x := range xs {
					keep[x] = true
				}
				for b := range model {
					if !keep[b] {
						delete(model, b)
					}
				}
			},
			"Clear": func(_ *rapid.T) {
				s.Clear()
				clear(model)
			},
		})
	})

	proptest.Check(t, "ZeroValue_and_Options/ZeroValue_usable_and_neg_cap_panics", func(t *rapid.T) {
		var z BitSet
		assertBitSetInvariants(t, &z)
		z.Flip()
		assertBitSetInvariants(t, &z)
		b := rapid.IntRange(0, 130).Draw(t, "b")
		z.SetBit(b)
		assertBitSetInvariants(t, &z)
		proptest.True(t, "GetBit", z.GetBit(b))

		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New(WithCapacity(neg))
		})
	})
}
