package bitset

import (
	"cmp"
	"iter"
	"math"
	"math/bits"
	"slices"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/hashset"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

type intSliceCol struct {
	items []int
}

func (c intSliceCol) All() iter.Seq[int] { return slices.Values(c.items) }
func (c intSliceCol) Size() int          { return len(c.items) }
func (c intSliceCol) Empty() bool        { return len(c.items) == 0 }

// assertBitSetStructure checks word-slice and popcount invariants WITHOUT
// calling Size() first so dirty s.size == -1 states are preserved across steps.
func assertBitSetStructure(t *rapid.T, s *BitSet) {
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
	proptest.Equal(t, "Capacity == len(bits)*64", s.Capacity(), len(s.bits)*wordSize)

	if popcount == 0 {
		proptest.Equal(t, "empty Length", s.Length(), 0)
	} else {
		proptest.Equal(t, "Length == Last()+1", s.Length(), s.Last()+1)
		proptest.True(t, "Length <= Capacity", s.Length() <= s.Capacity())
	}
}

func assertBitSetInvariants(t *rapid.T, s *BitSet) {
	t.Helper()
	assertBitSetStructure(t, s)
	popcount := 0
	for i := range s.maxWordInUse {
		popcount += bits.OnesCount64(s.bits[i])
	}
	proptest.Equal(t, "Size == popcount", s.Size(), popcount)
	proptest.Equal(t, "size cached after Size()", s.size, popcount)
}

func wordBoundaryGen() *rapid.Generator[int] {
	edges := rapid.SampledFrom([]int{
		0, 1, 62, 63, 64, 65, 126, 127, 128, 129, 190, 191, 192, 255, 256,
	})
	return rapid.OneOf(edges, rapid.IntRange(0, 260))
}

func TestBitSet_Properties(t *testing.T) {
	t.Parallel()

	proptest.MutableNavigableSet(t, proptest.NavigableSetSpec[int]{
		New:     func() collections.MutableNavigableSet[int] { return New() },
		Elem:    wordBoundaryGen(),
		Query:   rapid.IntRange(-20, 280),
		Compare: cmp.Compare[int],
		CheckInternal: func(t *rapid.T, s collections.MutableNavigableSet[int]) {
			assertBitSetInvariants(t, s.(*BitSet))
		},
	})

	proptest.Check(t, "BitOps/Flip_involution_and_complement", func(t *rapid.T) {
		capVal := rapid.IntRange(0, 200).Draw(t, "capacity")
		xs := rapid.SliceOfN(wordBoundaryGen(), 0, 35).Draw(t, "xs")
		s := New(WithCapacity(capVal))
		s.AddAll(slices.Values(xs))
		before := proptest.CollectSeq(s.All())
		capBefore := s.Capacity()
		sizeBefore := s.Size()

		s.Flip()
		assertBitSetStructure(t, s)
		proptest.Equal(t, "Flip complement size", s.Size(), capBefore-sizeBefore)
		for i := range capBefore {
			proptest.Equal(t, "Flip bit complement", s.GetBit(i), !slices.Contains(before, i))
		}

		s.Flip()
		assertBitSetInvariants(t, s)
		proptest.SliceEqual(t, "Flip involution", proptest.CollectSeq(s.All()), before)
	})

	proptest.Check(t, "BitOps/FlipRange_word_boundaries_involution_and_panics", func(t *rapid.T) {
		xs := rapid.SliceOfN(wordBoundaryGen(), 0, 30).Draw(t, "xs")
		s := New()
		s.AddAll(slices.Values(xs))
		before := proptest.CollectSeq(s.All())

		eqIdx := rapid.IntRange(0, 300).Draw(t, "eqIdx")
		s.FlipRange(eqIdx, eqIdx)
		assertBitSetInvariants(t, s)
		proptest.SliceEqual(t, "FlipRange(a,a) noop", proptest.CollectSeq(s.All()), before)

		a := wordBoundaryGen().Draw(t, "a")
		b := rapid.IntRange(a, 260).Draw(t, "b")
		s.FlipRange(a, b)
		assertBitSetStructure(t, s)
		if b > a {
			proptest.True(t, "Capacity >= end", s.Capacity() >= b)
		}
		limit := max(s.Length(), b)
		for i := range limit {
			wasSet := slices.Contains(before, i)
			inRange := i >= a && i < b
			proptest.Equal(t, "FlipRange bit", s.GetBit(i), wasSet != inRange)
		}

		s.FlipRange(a, b)
		assertBitSetInvariants(t, s)
		proptest.SliceEqual(t, "FlipRange involution", proptest.CollectSeq(s.All()), before)

		negStart := rapid.IntRange(-100, -1).Draw(t, "negStart")
		proptest.Panics(t, "FlipRange(neg, 0)", func() { s.FlipRange(negStart, 0) })
		if b > a {
			proptest.Panics(t, "FlipRange(b, a)", func() { s.FlipRange(b, a) })
		}
	})

	proptest.Check(t, "IteratorsAndRanges/SetBits_identities_and_Capacity_non_shrinking", func(t *rapid.T) {
		xs := rapid.SliceOfN(wordBoundaryGen(), 0, 35).Draw(t, "xs")
		s := New()
		s.AddAll(slices.Values(xs))
		all := proptest.CollectSeq(s.All())

		// SetBits() == All() and obeys full iterator contract.
		proptest.SliceEqual(t, "SetBits == All", proptest.CollectSeq(s.SetBits()), all)
		proptest.AssertSeqContract(t, "SetBits", s.SetBits(), true)
		proptest.AssertSeqContract(t, "Backward", s.Backward(), true)

		// Canonical range identities around 0 and Length().
		length := s.Length()
		proptest.SliceEqual(t, "From(0) == All", proptest.CollectSeq(s.From(0)), all)
		proptest.SliceEqual(t, "To(Length) == All", proptest.CollectSeq(s.To(length)), all)
		proptest.SliceEqual(t, "Between(0, Length) == All", proptest.CollectSeq(s.Between(0, length)), all)
		proptest.SliceEqual(t, "From(Length) empty", proptest.CollectSeq(s.From(length)), nil)
		toIdx := wordBoundaryGen().Draw(t, "toIdx")
		neg := rapid.IntRange(-100, -1).Draw(t, "neg")
		proptest.SliceEqual(t, "Between(neg, to) == To(to)", proptest.CollectSeq(s.Between(neg, toIdx)), proptest.CollectSeq(s.To(toIdx)))

		// Removals and Clear never shrink Capacity().
		capBefore := s.Capacity()
		if !s.Empty() {
			_ = s.PollFirst()
		}
		if !s.Empty() {
			_ = s.PollLast()
		}
		proptest.Equal(t, "Capacity unchanged by Poll", s.Capacity(), capBefore)
		s.Clear()
		proptest.Equal(t, "Capacity unchanged by Clear", s.Capacity(), capBefore)
	})

	proptest.Check(t, "Bytes/Arbitrary_raw_bytes_FromBytes_ToBytes_canonicalization", func(t *rapid.T) {
		// Nil and empty slices produce empty cap-0 BitSets.
		sNil := FromBytes(nil)
		assertBitSetInvariants(t, sNil)
		proptest.True(t, "FromBytes(nil) empty", sNil.Empty())
		proptest.Equal(t, "FromBytes(nil) cap", sNil.Capacity(), 0)
		proptest.Equal(t, "FromBytes(nil) ToBytes len", len(sNil.ToBytes()), 0)

		sEmpty := FromBytes([]byte{})
		proptest.True(t, "FromBytes([]) empty", sEmpty.Empty())

		// Arbitrary byte slices of any length (not necessarily multiples of 8)
		// canonicalize by stripping trailing zero bytes.
		raw := rapid.SliceOfN(rapid.Byte(), 0, 35).Draw(t, "raw")
		s := FromBytes(raw)
		assertBitSetInvariants(t, s)

		trimmed := slices.Clone(raw)
		for len(trimmed) > 0 && trimmed[len(trimmed)-1] == 0 {
			trimmed = trimmed[:len(trimmed)-1]
		}
		proptest.SliceEqual(t, "FromBytes(raw).ToBytes() == trimZeros(raw)", s.ToBytes(), trimmed)
	})

	proptest.Check(t, "Bounds/Negative_indices_and_negative_AddAll_panic", func(t *rapid.T) {
		s := New()
		xs := rapid.SliceOfN(wordBoundaryGen(), 0, 20).Draw(t, "xs")
		s.AddAll(slices.Values(xs))
		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")

		proptest.Panics(t, "SetBit(neg)", func() { s.SetBit(neg) })
		proptest.Panics(t, "ClearBit(neg)", func() { s.ClearBit(neg) })
		proptest.Panics(t, "GetBit(neg)", func() { s.GetBit(neg) })
		proptest.Panics(t, "Add(neg)", func() { s.Add(neg) })
		proptest.Panics(t, "AddAll with neg", func() { s.AddAll(slices.Values([]int{1, neg, 2})) })

		// Set-interface lookups and removals treat negative integers as absent.
		sizeBefore := s.Size()
		proptest.False(t, "Contains(neg)", s.Contains(neg))
		s.RemoveElement(neg)
		proptest.Equal(t, "RemoveElement(neg) preserves Size", s.Size(), sizeBefore)

		negCol := intSliceCol{items: []int{neg}}
		proptest.False(t, "ContainsAll(negCol)", s.ContainsAll(negCol))
		s.RemoveAll(negCol)
		proptest.Equal(t, "RemoveAll(negCol) preserves Size", s.Size(), sizeBefore)

		hs := hashset.New[int]()
		hs.Add(neg)
		if !s.Empty() {
			hs.Add(s.First())
		}
		hs.RetainAll(s)
		proptest.False(t, "hashset.RetainAll(bitset) drops negative", hs.Contains(neg))

		_, ok := s.Higher(math.MaxInt)
		proptest.False(t, "Higher(MaxInt)", ok)
		_, ok = s.Ceiling(math.MaxInt)
		proptest.False(t, "Ceiling(MaxInt)", ok)
	})

	proptest.Check(t, "BitSet/Extended_stateful_model_including_dirty_size_mutations", func(t *rapid.T) {
		capVal := rapid.IntRange(0, 130).Draw(t, "capacity")
		s := New(WithCapacity(capVal))
		model := make(map[int]bool)
		bitGen := wordBoundaryGen()

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				// Do NOT call s.Size() unconditionally so s.size == -1 persists
				// into subsequent SetBit, ClearBit, PollFirst, and PollLast.
				assertBitSetStructure(t, s)
				var want []int
				for b, on := range model {
					if on {
						want = append(want, b)
					}
				}
				slices.Sort(want)
				proptest.SliceEqual(t, "SetBits", proptest.CollectSeq(s.SetBits()), want)
			},
			"CheckSize": func(t *rapid.T) {
				proptest.Equal(t, "Size", s.Size(), len(model))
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
				b := rapid.IntRange(a, 260).Draw(t, "b")
				s.FlipRange(a, b)
				for i := a; i < b; i++ {
					if model[i] {
						delete(model, i)
					} else {
						model[i] = true
					}
				}
			},
			"RemoveAll_AllDispatchKinds": func(t *rapid.T) {
				xs := rapid.SliceOfN(bitGen, 0, 12).Draw(t, "xs")
				switch rapid.IntRange(0, 2).Draw(t, "kind") {
				case 0:
					other := New()
					other.AddAll(slices.Values(xs))
					s.RemoveAll(other)
				case 1:
					other := hashset.New[int]()
					other.AddAll(slices.Values(xs))
					s.RemoveAll(other)
				default:
					s.RemoveAll(intSliceCol{items: xs})
				}
				for _, x := range xs {
					delete(model, x)
				}
			},
			"RetainAll_AllDispatchKinds": func(t *rapid.T) {
				xs := rapid.SliceOfN(bitGen, 0, 12).Draw(t, "xs")
				switch rapid.IntRange(0, 2).Draw(t, "kind") {
				case 0:
					other := New()
					other.AddAll(slices.Values(xs))
					s.RetainAll(other)
				case 1:
					other := hashset.New[int]()
					other.AddAll(slices.Values(xs))
					s.RetainAll(other)
				default:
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

	proptest.Check(t, "ZeroValue_and_Options/ZeroValue_usable_and_precedence", func(t *rapid.T) {
		var z BitSet
		assertBitSetInvariants(t, &z)
		z.Flip()
		assertBitSetInvariants(t, &z)
		b := wordBoundaryGen().Draw(t, "b")
		z.SetBit(b)
		assertBitSetInvariants(t, &z)
		proptest.True(t, "GetBit", z.GetBit(b))

		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")
		pos := rapid.IntRange(0, 130).Draw(t, "pos")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New(WithCapacity(neg))
		})
		s := New(WithCapacity(neg), WithCapacity(pos))
		proptest.True(t, "last option wins", s.Capacity() >= pos)
	})
}

func TestBitSet_Complexity(t *testing.T) {
	s := New(WithCapacity(10_000))
	for i := 0; i < 10_000; i += 3 {
		s.SetBit(i)
	}
	_ = s.Size() // populate cached size

	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "GetBit_and_Contains", func() {
		sinkBool = s.GetBit(300) && s.Contains(300)
	})
	proptest.AssertZeroAllocs(t, "CachedSize_First_Last", func() {
		sink = s.Size() + s.First() + s.Last()
	})
	proptest.AssertZeroAllocs(t, "Floor_and_Higher", func() {
		f, _ := s.Floor(500)
		h, _ := s.Higher(500)
		sink = f + h
	})
	proptest.AssertZeroAllocsIter(t, "All_EarlyBreak", func() {
		for v := range s.All() {
			sink = v
			break
		}
	})
	proptest.AssertZeroAllocsIter(t, "Between_EarlyBreak", func() {
		for v := range s.Between(100, 500) {
			sink = v
			break
		}
	})
	_, _ = sink, sinkBool

	// Sparse high-capacity bitset keeps maxWordInUse == 1 (O(w)).
	huge := New(WithCapacity(10_000_000))
	huge.SetBit(5)
	if huge.maxWordInUse != 1 {
		t.Fatalf("maxWordInUse = %d, want 1", huge.maxWordInUse)
	}
	huge.ClearBit(5)
	if huge.maxWordInUse != 0 || huge.Size() != 0 {
		t.Fatalf("after ClearBit(5): maxWordInUse=%d, Size=%d", huge.maxWordInUse, huge.Size())
	}
}

func TestBitSet_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sink int
	var sinkBool bool

	// Toggling bit 5 must stay O(1) even as allocated capacity grows 256x.
	proptest.AssertBigO(t, "SetBit_ClearBit_SparseHighCapacity", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		s := New(WithCapacity(n * 64))
		return func(iters int) {
			for range iters {
				s.SetBit(5)
				s.ClearBit(5)
			}
		}
	})

	proptest.AssertBigO(t, "GetBit_and_Last", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		s := New(WithCapacity(n))
		s.SetBit(0)
		s.SetBit(n - 1)
		return func(iters int) {
			for i := range iters {
				sinkBool = s.GetBit(i % n)
				sink = s.Last()
			}
		}
	})

	proptest.AssertBigO(t, "All_ByActiveWords", proptest.BigON, proptest.StandardSizes, func(n int) func(int) {
		s := New(WithCapacity(n * 8))
		for i := 0; i < n*8; i += 8 {
			s.SetBit(i)
		}
		return func(iters int) {
			for range iters {
				sum := 0
				for v := range s.All() {
					sum += v
				}
				sink = sum
			}
		}
	})

	proptest.AssertBigOBatch(t, "Clear_SparseHighCapacity", proptest.BigO1, proptest.StandardSizes, 32, func(n, batch int) func() {
		sets := make([]*BitSet, batch)
		for b := range sets {
			bs := New(WithCapacity(n * 64))
			bs.SetBit(5)
			sets[b] = bs
		}
		return func() {
			for _, bs := range sets {
				bs.Clear()
			}
		}
	})
	_, _ = sink, sinkBool
}
