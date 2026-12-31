package bloom

import (
	"slices"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func TestFilter_Properties(t *testing.T) {
	t.Parallel()

	wBloom := proptest.NewWitness(t, "true_positive", "true_negative")
	proptest.Check(t, "NoFalseNegatives_and_monotonic_SetBits", func(t *rapid.T) {
		f := New[int](100, 0.01)
		seen := make(map[int]struct{})
		prevBits := 0

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				cur := f.SetBits()
				proptest.True(t, "SetBits monotonic", cur >= prevBits)
				prevBits = cur
				for x := range seen {
					proptest.True(t, "Has(inserted)", f.Has(x))
					wBloom.Hit("true_positive")
				}
				if !f.Has(999999) {
					wBloom.Hit("true_negative")
				}
			},
			"Add": func(t *rapid.T) {
				x := rapid.IntRange(-500, 500).Draw(t, "x")
				f.Add(x)
				seen[x] = struct{}{}
			},
			"Clear": func(t *rapid.T) {
				f.Clear()
				clear(seen)
				prevBits = 0
				proptest.Equal(t, "SetBits after Clear", f.SetBits(), 0)
			},
		})
	})
	wBloom.Verify()

	proptest.Check(t, "Union_commutative_and_preserves_membership", func(t *rapid.T) {
		base := New[string](128, 0.01)
		a := base.Clone()
		b := base.Clone()
		xs := rapid.SliceOfN(rapid.String(), 0, 20).Draw(t, "xs")
		ys := rapid.SliceOfN(rapid.String(), 0, 20).Draw(t, "ys")
		for _, x := range xs {
			a.Add(x)
		}
		for _, y := range ys {
			b.Add(y)
		}

		ab := a.Clone()
		ab.Union(b)
		ba := b.Clone()
		ba.Union(a)

		proptest.Equal(t, "Union SetBits commutative", ab.SetBits(), ba.SetBits())
		for _, x := range xs {
			proptest.True(t, "ab Has x", ab.Has(x))
		}
		for _, y := range ys {
			proptest.True(t, "ab Has y", ab.Has(y))
		}
	})

	proptest.Check(t, "Union_associative_and_idempotent", func(t *rapid.T) {
		base := New[int](128, 0.01)
		a := base.Clone()
		b := base.Clone()
		c := base.Clone()
		a.AddAll(slices.Values(rapid.SliceOfN(rapid.IntRange(-100, 100), 0, 15).Draw(t, "a")))
		b.AddAll(slices.Values(rapid.SliceOfN(rapid.IntRange(-100, 100), 0, 15).Draw(t, "b")))
		c.AddAll(slices.Values(rapid.SliceOfN(rapid.IntRange(-100, 100), 0, 15).Draw(t, "c")))

		// Idempotence: a U a == a.
		aa := a.Clone()
		aa.Union(a)
		proptest.Equal(t, "idempotent SetBits", aa.SetBits(), a.SetBits())

		// Associativity: (a U b) U c == a U (b U c).
		lhs := a.Clone()
		lhs.Union(b)
		lhs.Union(c)

		bc := b.Clone()
		bc.Union(c)
		rhs := a.Clone()
		rhs.Union(bc)

		proptest.Equal(t, "associative SetBits", lhs.SetBits(), rhs.SetBits())
		proptest.True(t, "associative words equal", slices.Equal(lhs.words, rhs.words))
	})

	proptest.Check(t, "Clone_independence", func(t *rapid.T) {
		a := New[int](128, 0.01)
		xs := rapid.SliceOfN(rapid.IntRange(0, 100), 0, 20).Draw(t, "xs")
		ys := rapid.SliceOfN(rapid.IntRange(101, 200), 0, 20).Draw(t, "ys")
		a.AddAll(slices.Values(xs))
		b := a.Clone()
		bitsBefore := a.SetBits()
		b.AddAll(slices.Values(ys))
		proptest.Equal(t, "original SetBits unchanged", a.SetBits(), bitsBefore)
		for _, x := range xs {
			proptest.True(t, "clone has original", b.Has(x))
		}
	})

	proptest.Check(t, "ComparableStructKeys_zero_false_negatives", func(t *rapid.T) {
		type key struct {
			tenant string
			id     int64
			flag   bool
		}
		f := New[key](128, 0.01)
		n := rapid.IntRange(0, 30).Draw(t, "n")
		keys := make([]key, n)
		for i := range n {
			k := key{
				tenant: rapid.StringOfN(rapid.RuneFrom([]rune("abcde")), 1, 8, 8).Draw(t, "tenant"),
				id:     rapid.Int64Range(-1000, 1000).Draw(t, "id"),
				flag:   rapid.Bool().Draw(t, "flag"),
			}
			keys[i] = k
			f.Add(k)
		}
		for _, k := range keys {
			proptest.True(t, "struct key present", f.Has(k))
		}
	})

	proptest.Check(t, "AddAll_matches_Add", func(t *rapid.T) {
		xs := rapid.SliceOfN(rapid.IntRange(-200, 200), 0, 40).Draw(t, "xs")
		a := New[int](128, 0.01)
		b := a.Clone()
		for _, x := range xs {
			a.Add(x)
		}
		b.AddAll(slices.Values(xs))
		proptest.True(t, "words identical", slices.Equal(a.words, b.words))
	})

	t.Run("EmpiricalFPR_within_budget", func(t *testing.T) {
		t.Parallel()
		const n = 2000
		f := New[int](n, 0.01)
		for i := range n {
			f.Add(i)
		}
		for i := range n {
			if !f.Has(i) {
				t.Fatalf("false negative for %d", i)
			}
		}
		fps := 0
		const probes = 5000
		for i := n; i < n+probes; i++ {
			if f.Has(i) {
				fps++
			}
		}
		fpr := float64(fps) / float64(probes)
		if fpr >= 0.05 {
			t.Fatalf("empirical FPR %.4f exceeds 0.05 sanity ceiling", fpr)
		}
	})

	proptest.Check(t, "BytesFilter/RoundTrip_Union_and_StringEquivalence", func(t *rapid.T) {
		a := NewBytes(128, 0.01)
		b := NewBytes(128, 0.01)
		xs := rapid.SliceOfN(rapid.String(), 0, 20).Draw(t, "xs")
		ys := rapid.SliceOfN(rapid.String(), 0, 20).Draw(t, "ys")
		for _, x := range xs {
			a.AddString(x)
		}
		for _, y := range ys {
			b.Add([]byte(y))
		}

		raw, err := a.MarshalBinary()
		proptest.True(t, "MarshalBinary ok", err == nil)
		var decoded BytesFilter
		err = decoded.UnmarshalBinary(raw)
		proptest.True(t, "UnmarshalBinary ok", err == nil)
		proptest.True(t, "Compatible", decoded.Compatible(a))
		proptest.Equal(t, "SetBits roundtrip", decoded.SetBits(), a.SetBits())
		proptest.True(t, "words roundtrip", slices.Equal(decoded.words, a.words))

		ab := decoded.Clone()
		ab.Union(b)
		ba := b.Clone()
		ba.Union(a)
		proptest.True(t, "Union commutative", slices.Equal(ab.words, ba.words))
		for _, x := range xs {
			proptest.True(t, "Has([]byte(x))", ab.Has([]byte(x)))
			proptest.True(t, "HasString(x)", ab.HasString(x))
		}
		for _, y := range ys {
			proptest.True(t, "Has([]byte(y))", ab.Has([]byte(y)))
			proptest.True(t, "HasString(y)", ab.HasString(y))
		}
		aa := a.Clone()
		aa.Union(a)
		proptest.True(t, "Union idempotent", slices.Equal(aa.words, a.words))
	})

	proto := New[int](128, 0.01)
	freshFilter := func() *Filter[int] {
		return &Filter[int]{
			words:     make([]uint64, len(proto.words)),
			numBits:   proto.numBits,
			numHashes: proto.numHashes,
			seed1:     proto.seed1,
			seed2:     proto.seed2,
		}
	}
	filterGen := rapid.Custom(func(t *rapid.T) *Filter[int] {
		f := freshFilter()
		for _, x := range rapid.SliceOfN(rapid.IntRange(-200, 200), 0, 20).Draw(t, "xs") {
			f.Add(x)
		}
		return f
	})
	type filterSnap struct {
		numBits   uint64
		numHashes int
		words     []uint64
	}
	snapFilter := func(f *Filter[int]) filterSnap {
		return filterSnap{
			numBits:   f.numBits,
			numHashes: f.numHashes,
			words:     slices.Clone(f.words),
		}
	}
	eqSnap := func(a, b filterSnap) bool {
		return a.numBits == b.numBits && a.numHashes == b.numHashes && slices.Equal(a.words, b.words)
	}
	proptest.JoinSemilattice(t, "Filter", proptest.AlgebraSpec[*Filter[int], filterSnap]{
		Gen:      filterGen,
		Identity: freshFilter,
		Combine: func(a, b *Filter[int]) *Filter[int] {
			out := a.Clone()
			out.Union(b)
			return out
		},
		Observe: snapFilter,
		Equal:   eqSnap,
	})

	bytesGen := rapid.Custom(func(t *rapid.T) *BytesFilter {
		f := NewBytesWithParams(128, 3)
		for _, x := range rapid.SliceOfN(rapid.String(), 0, 20).Draw(t, "xs") {
			f.AddString(x)
		}
		return f
	})
	bytesUnion := func(a, b *BytesFilter) *BytesFilter {
		out := a.Clone()
		out.Union(b)
		return out
	}
	bytesEq := func(a, b *BytesFilter) bool {
		return a.Compatible(b) && slices.Equal(a.words, b.words)
	}
	proptest.JoinSemilattice(t, "BytesFilter", proptest.AlgebraSpec[*BytesFilter, filterSnap]{
		Gen:      bytesGen,
		Identity: func() *BytesFilter { return NewBytesWithParams(128, 3) },
		Combine:  bytesUnion,
		Observe: func(f *BytesFilter) filterSnap {
			return filterSnap{
				numBits:   f.numBits,
				numHashes: f.numHashes,
				words:     slices.Clone(f.words),
			}
		},
		Equal: eqSnap,
	})
	proptest.Check(t, "BytesFilter/Clone_independence", func(t *rapid.T) {
		orig := bytesGen.Draw(t, "orig")
		before, err := orig.MarshalBinary()
		proptest.True(t, "MarshalBinary ok", err == nil)
		cloned := orig.Clone()
		cloned.AddString("mutated-only-in-clone")
		after, err := orig.MarshalBinary()
		proptest.True(t, "MarshalBinary ok", err == nil)
		proptest.True(t, "orig unchanged after mutating clone", slices.Equal(after, before))
	})
	proptest.MonoidHomomorphism(
		t,
		"BytesFilter_Serialization",
		bytesGen,
		func() *BytesFilter { return NewBytesWithParams(128, 3) },
		bytesUnion,
		func() *BytesFilter { return NewBytesWithParams(128, 3) },
		bytesUnion,
		func(f *BytesFilter) *BytesFilter {
			raw, err := f.MarshalBinary()
			if err != nil {
				panic(err)
			}
			var dec BytesFilter
			if err := dec.UnmarshalBinary(raw); err != nil {
				panic(err)
			}
			return &dec
		},
		bytesEq,
	)
}

func TestFilter_Complexity(t *testing.T) {
	fi := New[int](1000, 0.01)
	fs := New[string](1000, 0.01)
	for i := range 500 {
		fi.Add(i)
		fs.Add("present")
	}

	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Add_int", func() { fi.Add(42) })
	proptest.AssertZeroAllocs(t, "Has_int_hit", func() { sinkBool = fi.Has(42) })
	proptest.AssertZeroAllocs(t, "Has_int_miss", func() { sinkBool = fi.Has(99999) })
	proptest.AssertZeroAllocs(t, "Add_string", func() { fs.Add("hello") })
	proptest.AssertZeroAllocs(t, "Has_string_hit", func() { sinkBool = fs.Has("present") })
	proptest.AssertZeroAllocs(t, "Has_string_miss", func() { sinkBool = fs.Has("absent") })
	proptest.AssertZeroAllocs(t, "Clear", func() { fi.Clear() })

	bf := NewBytes(1000, 0.01)
	key := []byte("alpha-key")
	bf.Add(key)
	proptest.AssertZeroAllocs(t, "Bytes_Add", func() { bf.Add(key) })
	proptest.AssertZeroAllocs(t, "Bytes_AddString", func() { bf.AddString("alpha-key") })
	proptest.AssertZeroAllocs(t, "Bytes_Has", func() { sinkBool = bf.Has(key) })
	proptest.AssertZeroAllocs(t, "Bytes_HasString", func() { sinkBool = bf.HasString("alpha-key") })
	_ = sinkBool
}

func TestFilter_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sinkBool bool
	proptest.AssertBigO(t, "Has_FixedFPR", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		f := New[int](n, 0.01)
		for i := range n {
			f.Add(i)
		}
		return func(iters int) {
			for i := range iters {
				sinkBool = f.Has(i % n)
			}
		}
	})

	proptest.AssertBigO(t, "Add_FixedFPR", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		f := New[int](n, 0.01)
		return func(iters int) {
			for i := range iters {
				f.Add(i % n)
			}
		}
	})
	_ = sinkBool
}

func bloomFuzzSeeds() [][]byte {
	empty := NewBytes(64, 0.01)
	pop := NewBytes(128, 0.01)
	pop.AddString("alpha")
	pop.Add([]byte("beta"))
	emptyRaw, err := empty.MarshalBinary()
	if err != nil {
		panic(err)
	}
	popRaw, err := pop.MarshalBinary()
	if err != nil {
		panic(err)
	}
	return [][]byte{
		emptyRaw,
		popRaw,
		{},
		[]byte("BLMF"),
	}
}

func FuzzUnmarshalBinary(f *testing.F) {
	for _, s := range bloomFuzzSeeds() {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		var dec BytesFilter
		if err := dec.UnmarshalBinary(data); err != nil {
			return
		}
		if dec.BitLen() <= 0 || dec.HashCount() <= 0 || dec.SetBits() > dec.BitLen() {
			t.Fatalf("invalid decoded dimensions: bits=%d hashes=%d set=%d",
				dec.BitLen(), dec.HashCount(), dec.SetBits())
		}
		if !dec.Compatible(&dec) {
			t.Fatal("decoded filter not self-compatible")
		}
		round, err := dec.MarshalBinary()
		if err != nil || !slices.Equal(round, data) {
			t.Fatalf("MarshalBinary roundtrip mismatch: err=%v", err)
		}
		_ = dec.Has([]byte("probe"))
		_ = dec.HasString("probe")
	})
}

func TestFuzzUnmarshalBinary_SeedReachability(t *testing.T) {
	t.Parallel()
	sawValid, sawInvalid := false, false
	for _, data := range bloomFuzzSeeds() {
		var dec BytesFilter
		if err := dec.UnmarshalBinary(data); err != nil {
			sawInvalid = true
			continue
		}
		if dec.SetBits() > 0 {
			sawValid = true
		}
	}
	if !sawValid || !sawInvalid {
		t.Fatalf("seed corpus missing branch: sawValid=%v sawInvalid=%v", sawValid, sawInvalid)
	}
}
