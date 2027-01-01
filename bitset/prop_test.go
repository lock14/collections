package bitset

import (
	"cmp"
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertBitSetInvariants(t *rapid.T, s *BitSet) {
	t.Helper()
	proptest.True(t, "maxWordInUse in range", s.maxWordInUse >= 0 && s.maxWordInUse <= len(s.bits))
	if s.maxWordInUse > 0 {
		proptest.True(t, "top active word non-zero", s.bits[s.maxWordInUse-1] != 0)
	}
	for i := s.maxWordInUse; i < len(s.bits); i++ {
		proptest.Equal(t, "inactive word zeroed", s.bits[i], uint64(0))
	}
}

func TestBitSet_Properties(t *testing.T) {
	t.Parallel()

	proptest.SortedSet(t, proptest.SortedSetSpec[*BitSet, int]{
		New:     func() *BitSet { return New() },
		Elem:    rapid.IntRange(0, 300),
		Query:   rapid.IntRange(-20, 350),
		Compare: cmp.Compare[int],
		CheckInternal: func(t *rapid.T, s *BitSet) {
			assertBitSetInvariants(t, s)
		},
	})

	proptest.Check(t, "BitSet/ZeroValue_safe", func(t *rapid.T) {
		var s BitSet
		assertBitSetInvariants(t, &s)
		proptest.Equal(t, "zero Len", s.Len(), 0)
		proptest.Equal(t, "zero BitLen", s.BitLen(), 0)
		proptest.Equal(t, "zero String", s.String(), "[]")
		x := rapid.IntRange(0, 200).Draw(t, "x")
		s.Add(x)
		assertBitSetInvariants(t, &s)
		proptest.True(t, "Has(x)", s.Has(x))
		s.Delete(x)
		assertBitSetInvariants(t, &s)
		proptest.False(t, "Has(x) after Delete", s.Has(x))
	})

	proptest.Check(t, "BitSet/Union_Intersects_Clone_laws", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(0, 300), 0, 25).Draw(t, "xs")
		ys := rapid.SliceOfN(rapid.IntRange(0, 300), 0, 25).Draw(t, "ys")
		a, b := New(), New()
		for _, x := range xs {
			a.Add(x)
		}
		for _, y := range ys {
			b.Add(y)
		}
		wantIntersect := false
		for _, x := range xs {
			if b.Has(x) {
				wantIntersect = true
				break
			}
		}
		proptest.Equal(t, "Intersects", a.Intersects(b), wantIntersect)
		proptest.Equal(t, "Intersects symmetric", b.Intersects(a), wantIntersect)

		origA := slices.Collect(a.All())
		ab := a.Clone()
		ab.Union(b)
		ba := b.Clone()
		ba.Union(a)
		assertBitSetInvariants(t, ab)
		assertBitSetInvariants(t, ba)
		proptest.Equal(t, "Union commutative String", ab.String(), ba.String())
		proptest.SliceEqual(t, "Clone independent", slices.Collect(a.All()), origA)
	})

	bsGen := rapid.Custom(func(t *rapid.T) *BitSet {
		s := New()
		for _, x := range rapid.SliceOfN(rapid.IntRange(0, 200), 0, 20).Draw(t, "elems") {
			s.Add(x)
		}
		return s
	})
	proptest.DistributiveLattice(t, "BitSet", proptest.AlgebraSpec[*BitSet, []uint64]{
		Gen:      bsGen,
		Identity: func() *BitSet { return &BitSet{} },
		Combine: func(a, b *BitSet) *BitSet {
			out := a.Clone()
			out.Union(b)
			return out
		},
		Observe: func(s *BitSet) []uint64 {
			return slices.Clone(s.bits[:s.maxWordInUse])
		},
		Equal:         slices.Equal[[]uint64],
		CheckInternal: assertBitSetInvariants,
	}, func(a, b *BitSet) *BitSet {
		out := a.Clone()
		out.Intersect(b)
		return out
	})
}

func TestBitSet_Complexity(t *testing.T) {
	s := New(WithCapacity(2048))
	for i := 0; i < 2000; i += 2 {
		s.Add(i)
	}
	var sink int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "GetBit_and_Has", func() {
		sinkBool = s.GetBit(500) && s.Has(500)
	})
	other := New(WithCapacity(2048))
	other.Add(1500)
	proptest.AssertZeroAllocs(t, "Intersects", func() {
		sinkBool = s.Intersects(other)
	})
	proptest.AssertZeroAllocs(t, "Equal", func() {
		sinkBool = s.Equal(other)
	})
	proptest.AssertZeroAllocs(t, "Intersect", func() {
		s.Intersect(s)
	})
	proptest.AssertZeroAllocs(t, "Difference_Empty", func() {
		s.Difference(nil)
	})
	proptest.AssertZeroAllocs(t, "DeleteFunc_NoMatch", func() {
		s.DeleteFunc(func(int) bool { return false })
	})
	proptest.AssertZeroAllocs(t, "RetainFunc_AllMatch", func() {
		s.RetainFunc(func(int) bool { return true })
	})
	proptest.AssertZeroAllocs(t, "CachedLen_First_Last", func() {
		sink = s.Len()
		f, ok := s.First()
		sink += f
		sinkBool = ok
		l, ok := s.Last()
		sink += l
		sinkBool = ok
	})
	proptest.AssertZeroAllocs(t, "Floor_and_Higher", func() {
		v, ok := s.Floor(501)
		sink = v
		sinkBool = ok
		v, ok = s.Higher(501)
		sink = v
		sinkBool = ok
	})
	proptest.AssertZeroAllocsIter(t, "All_EarlyBreak", func() int {
		n := 0
		for v := range s.All() {
			sink = v
			n++
			break
		}
		return n
	})
	proptest.AssertZeroAllocsIter(t, "Between_EarlyBreak", func() int {
		n := 0
		for v := range s.Between(100, 1000) {
			sink = v
			n++
			break
		}
		return n
	})
	_, _ = sink, sinkBool
}

func TestBitSet_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sinkBool bool
	proptest.AssertBigO(t, "Has", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		s := New(WithCapacity(n))
		for i := 0; i < n; i += 2 {
			s.Add(i)
		}
		return func(iters int) {
			for i := range iters {
				sinkBool = s.Has(i % n)
			}
		}
	})
	_ = sinkBool
}

func FuzzUnmarshalBinary(f *testing.F) {
	pop := New()
	pop.Add(0)
	pop.Add(63)
	pop.Add(130)
	popRaw, err := pop.MarshalBinary()
	if err != nil {
		f.Fatal(err)
	}
	f.Add([]byte{})
	f.Add([]byte{0})
	f.Add([]byte{0xff, 0x01})
	f.Add(popRaw)
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 4096 {
			data = data[:4096]
		}
		var s BitSet
		if err := s.UnmarshalBinary(data); err != nil {
			t.Fatalf("UnmarshalBinary failed: %v", err)
		}
		if s.maxWordInUse < 0 || s.maxWordInUse > len(s.bits) {
			t.Fatalf("maxWordInUse=%d out of range [0,%d]", s.maxWordInUse, len(s.bits))
		}
		if s.maxWordInUse > 0 && s.bits[s.maxWordInUse-1] == 0 {
			t.Fatal("top active word is zero")
		}
		for i := s.maxWordInUse; i < len(s.bits); i++ {
			if s.bits[i] != 0 {
				t.Fatalf("inactive word %d non-zero", i)
			}
		}
		elems := slices.Collect(s.All())
		var want []int
		for i, b := range data {
			for bit := range 8 {
				if (b>>bit)&1 != 0 {
					want = append(want, i*8+bit)
				}
			}
		}
		if !slices.Equal(elems, want) || s.Len() != len(want) {
			t.Fatalf("UnmarshalBinary decoded %v (len=%d), want %v (len=%d)", elems, s.Len(), want, len(want))
		}
		if len(elems) > 0 {
			last, ok := s.Last()
			if !ok || last != elems[len(elems)-1] || s.BitLen() != last+1 {
				t.Fatalf("Last/BitLen mismatch: last=%d ok=%v BitLen=%d", last, ok, s.BitLen())
			}
		}
		raw, err := s.MarshalBinary()
		if err != nil {
			t.Fatalf("MarshalBinary failed: %v", err)
		}
		var round BitSet
		if err := round.UnmarshalBinary(raw); err != nil {
			t.Fatalf("roundtrip UnmarshalBinary failed: %v", err)
		}
		if !round.Equal(&s) {
			t.Fatal("UnmarshalBinary(MarshalBinary) roundtrip mismatch")
		}
	})
}

func TestFuzzUnmarshalBinary_SeedReachability(t *testing.T) {
	t.Parallel()

	pop := New()
	pop.Add(0)
	pop.Add(63)
	pop.Add(130)
	raw, err := pop.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	var dst BitSet
	if err := dst.UnmarshalBinary(raw); err != nil {
		t.Fatalf("UnmarshalBinary: %v", err)
	}
	if !dst.Equal(pop) || dst.Len() != 3 || dst.BitLen() != 131 {
		t.Fatalf("seed roundtrip mismatch: got %s (len=%d bitlen=%d), want %s", dst.String(), dst.Len(), dst.BitLen(), pop.String())
	}
	if err := dst.UnmarshalBinary(nil); err != nil {
		t.Fatalf("UnmarshalBinary(nil): %v", err)
	}
	if dst.Len() != 0 {
		t.Fatalf("expected empty set after empty seed, got len=%d", dst.Len())
	}
}
