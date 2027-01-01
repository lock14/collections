package bitset

import (
	"math"
	"slices"
	"testing"

	"github.com/lock14/collections/hashset"
)

func TestBitSet_NewAndBytes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		setup     func() *BitSet
		wantCap   int
		wantPanic bool
	}{
		{name: "default", setup: func() *BitSet { return New() }, wantCap: DefaultCapacity},
		{name: "custom_capacity", setup: func() *BitSet { return New(WithCapacity(130)) }, wantCap: 192},
		{name: "zero_capacity", setup: func() *BitSet { return New(WithCapacity(0)) }, wantCap: 0},
		{name: "nil_option_panics", setup: func() *BitSet { return New(nil) }, wantPanic: true},
		{name: "negative_capacity_panics", setup: func() *BitSet { return New(WithCapacity(-1)) }, wantPanic: true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.wantPanic {
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("expected panic")
					}
				}()
				_ = tc.setup()
				return
			}
			s := tc.setup()
			if s.Capacity() != tc.wantCap {
				t.Fatalf("Capacity() = %d, want %d", s.Capacity(), tc.wantCap)
			}
		})
	}
}

func TestBitSet_Operations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T)
	}{
		{
			name: "zero_value_and_empty_comma_ok",
			check: func(t *testing.T) {
				var s BitSet
				if s.Len() != 0 || s.BitLen() != 0 || s.String() != "[]" || s.Has(-1) || s.Has(5) {
					t.Fatalf("unexpected zero state")
				}
				if _, ok := s.First(); ok {
					t.Fatal("expected First false")
				}
				if _, ok := s.Last(); ok {
					t.Fatal("expected Last false")
				}
				if _, ok := s.PopFirst(); ok {
					t.Fatal("expected PopFirst false")
				}
				if _, ok := s.PopLast(); ok {
					t.Fatal("expected PopLast false")
				}
				s.Delete(-1)
				s.ClearBit(10)
				if b, err := s.MarshalBinary(); err != nil || len(b) != 0 {
					t.Fatalf("MarshalBinary() = (%v, %v), want empty", b, err)
				}
				if b, err := s.AppendBinary([]byte("hdr:")); err != nil || string(b) != "hdr:" {
					t.Fatalf("AppendBinary() = (%q, %v), want hdr:", b, err)
				}
				s.Add(5)
				if s.Len() != 1 || s.BitLen() != 6 || s.String() != "[5]" {
					t.Fatalf("unexpected state: len=%d bitLen=%d str=%q", s.Len(), s.BitLen(), s.String())
				}
			},
		},
		{
			name: "bits_flip_range_bytes_and_bulk",
			check: func(t *testing.T) {
				s := New(WithCapacity(128))
				s.AddAll(slices.Values([]int{0, 64, 127}))
				s.Flip()
				if s.Has(0) || s.Has(64) || s.Has(127) || !s.Has(1) {
					t.Fatalf("Flip failed")
				}
				s.FlipRange(10, 10)
				s.FlipRange(10, 20)
				s.FlipRange(50, 200)
				// [0,128)\{0,64,127} flipped on [10,20) and [50,200):
				// - [1,10): 9 bits set (1..9)
				// - [10,20): cleared
				// - [20,50): 30 bits set (20..49)
				// - [50,128): only 64 and 127 set (2 bits)
				// - [128,200): all 72 bits set
				const wantLen = 9 + 30 + 2 + 72
				if s.Len() != wantLen {
					t.Fatalf("Len after FlipRange = %d, want %d", s.Len(), wantLen)
				}
				if s.Has(10) || s.Has(19) || !s.Has(20) || s.Has(50) || !s.Has(64) || !s.Has(127) || !s.Has(128) || !s.Has(199) || s.Has(200) {
					t.Fatalf("FlipRange bit pattern mismatch")
				}
				raw, err := s.MarshalBinary()
				if err != nil {
					t.Fatalf("MarshalBinary failed: %v", err)
				}
				var decoded BitSet
				if err := decoded.UnmarshalBinary(raw); err != nil {
					t.Fatalf("UnmarshalBinary failed: %v", err)
				}
				if decoded.Len() != s.Len() || !decoded.Equal(s) {
					t.Fatalf("UnmarshalBinary roundtrip mismatch")
				}
				// Re-unmarshal into already-populated BitSet (smaller & empty).
				if err := decoded.UnmarshalBinary([]byte{0b00000101}); err != nil || decoded.Len() != 2 || !decoded.Has(0) || !decoded.Has(2) {
					t.Fatalf("UnmarshalBinary overwrite failed: err=%v s=%s", err, decoded.String())
				}
				if err := decoded.UnmarshalBinary(nil); err != nil || decoded.Len() != 0 {
					t.Fatalf("UnmarshalBinary(nil) failed: err=%v len=%d", err, decoded.Len())
				}
				// DeleteAll/HasAll with iter.Seq and Intersect/Difference/Equal with *BitSet.
				other := New(WithCapacity(256))
				other.Add(1)
				other.Add(200)
				if s.HasAll(other.All()) {
					t.Fatal("expected HasAll false")
				}
				other.Delete(200)
				if !s.HasAll(other.All()) {
					t.Fatal("expected HasAll true")
				}
				hs := hashset.New[int]()
				hs.Add(1)
				hs.Add(999)
				if s.HasAll(hs.All()) {
					t.Fatal("expected HasAll(hs) false")
				}
				s.Intersect(s)
				s.Intersect(other)
				if s.Len() != 1 || !s.Has(1) {
					t.Fatalf("Intersect(other) = %s", s.String())
				}
				s.Add(200)
				s.Intersect(New(WithCapacity(64)))
				if s.Len() != 0 {
					t.Fatalf("Intersect(smaller) = %s", s.String())
				}
				s.AddAll(slices.Values([]int{1, 2, 3}))
				hs2 := hashset.New[int]()
				hs2.Add(2)
				s.DeleteAll(hs2.All())
				if s.Len() != 2 || s.Has(2) {
					t.Fatalf("DeleteAll(hs2) = %s", s.String())
				}
				s.DeleteFunc(func(v int) bool { return v == 3 })
				if s.Len() != 1 || !s.Has(1) {
					t.Fatalf("DeleteFunc = %s", s.String())
				}
				s.AddAll(slices.Values([]int{4, 5}))
				s.RetainFunc(func(v int) bool { return v >= 4 })
				if s.Len() != 2 || !s.Has(4) || !s.Has(5) {
					t.Fatalf("RetainFunc = %s", s.String())
				}
				s.Difference(New(WithCapacity(64)))
				s.Add(10)
				s.Add(70)
				s.ClearBit(70)
				if s.Len() != 3 || !s.Has(10) || s.Has(70) {
					t.Fatalf("ClearBit failed: %s", s.String())
				}
				s.Clear()
				if s.Len() != 0 || s.String() != "[]" {
					t.Fatalf("Clear failed")
				}
			},
		},
		{
			name: "proximity_range_and_iter_early_breaks",
			check: func(t *testing.T) {
				s := New()
				s.AddAll(slices.Values([]int{10, 70, 140}))
				if v, ok := s.Lower(0); ok || v != 0 {
					t.Fatalf("Lower(0) = (%d, %v)", v, ok)
				}
				if v, ok := s.Floor(-1); ok || v != 0 {
					t.Fatalf("Floor(-1) = (%d, %v)", v, ok)
				}
				if v, ok := s.Floor(5); ok || v != 0 {
					t.Fatalf("Floor(5) = (%d, %v)", v, ok)
				}
				if v, ok := s.Floor(200); !ok || v != 140 {
					t.Fatalf("Floor(200) = (%d, %v)", v, ok)
				}
				if v, ok := s.Floor(100); !ok || v != 70 {
					t.Fatalf("Floor(100) = (%d, %v)", v, ok)
				}
				if v, ok := s.Ceiling(-5); !ok || v != 10 {
					t.Fatalf("Ceiling(-5) = (%d, %v)", v, ok)
				}
				if v, ok := s.Ceiling(200); ok || v != 0 {
					t.Fatalf("Ceiling(200) = (%d, %v)", v, ok)
				}
				if v, ok := s.Ceiling(30); !ok || v != 70 {
					t.Fatalf("Ceiling(30) = (%d, %v)", v, ok)
				}
				if v, ok := s.Higher(-1); !ok || v != 10 {
					t.Fatalf("Higher(-1) = (%d, %v)", v, ok)
				}
				if v, ok := s.Higher(math.MaxInt); ok || v != 0 {
					t.Fatalf("Higher(MaxInt) = (%d, %v)", v, ok)
				}
				// First skips leading zero word.
				s.Delete(10)
				if v, ok := s.First(); !ok || v != 70 {
					t.Fatalf("First() = (%d, %v)", v, ok)
				}
				if got := slices.Collect(s.From(-5)); !slices.Equal(got, []int{70, 140}) {
					t.Fatalf("From(-5) = %v", got)
				}
				if got := slices.Collect(s.From(200)); got != nil {
					t.Fatalf("From(200) = %v", got)
				}
				if got := slices.Collect(s.To(0)); got != nil {
					t.Fatalf("To(0) = %v", got)
				}
				if got := slices.Collect(s.Between(-5, 100)); !slices.Equal(got, []int{70}) {
					t.Fatalf("Between(-5, 100) = %v", got)
				}
				if got := slices.Collect(s.Between(200, 300)); got != nil {
					t.Fatalf("Between(200, 300) = %v", got)
				}
				if got := slices.Collect(s.Between(10, 0)); got != nil {
					t.Fatalf("Between(10, 0) = %v", got)
				}
				c := 0
				for range s.All() {
					c++
					break
				}
				for range s.Backward() {
					c++
					break
				}
				for range s.From(70) {
					c++
					break
				}
				for range s.From(10) {
					c++
					break
				}
				for range s.To(150) {
					c++
					break
				}
				for range s.Between(70, 150) {
					c++
					break
				}
				if c != 6 {
					t.Fatalf("early break count = %d, want 6", c)
				}
				// Hit From inner loop early break (i > index).
				s.Add(200)
				c = 0
				for range s.From(80) {
					c++
					break
				}
				if c != 1 {
					t.Fatalf("From second-word break = %d", c)
				}
			},
		},
		{
			name: "flip_range_invalid_panics",
			check: func(t *testing.T) {
				s := New()
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("expected panic on FlipRange(10, 5)")
					}
				}()
				s.FlipRange(10, 5)
			},
		},
		{
			name: "negative_bit_panics",
			check: func(t *testing.T) {
				s := New()
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("expected panic on SetBit(-1)")
					}
				}()
				s.SetBit(-1)
			},
		},
		{
			name: "union_intersects_clone",
			check: func(t *testing.T) {
				var empty BitSet
				if c := empty.Clone(); c.Len() != 0 || c.Capacity() != 0 {
					t.Fatalf("empty Clone unexpected: len=%d cap=%d", c.Len(), c.Capacity())
				}
				a := New()
				a.AddAll(slices.Values([]int{1, 5, 65}))
				b := New()
				b.AddAll(slices.Values([]int{2, 65, 200}))
				if a.Intersects(nil) {
					t.Fatal("expected Intersects(nil) false")
				}
				var typedNil *BitSet
				if !a.Equal(a) || a.Equal(typedNil) {
					t.Fatal("unexpected Equal result")
				}
				a.Difference(typedNil)
				emptyCopy := a.Clone()
				emptyCopy.Intersect(typedNil)
				if emptyCopy.Len() != 0 {
					t.Fatalf("Intersect(typedNil) len = %d, want 0", emptyCopy.Len())
				}
				diffSelf := a.Clone()
				diffSelf.Difference(diffSelf)
				if diffSelf.Len() != 0 {
					t.Fatalf("Difference(self) len = %d, want 0", diffSelf.Len())
				}
				if !a.Intersects(b) || !b.Intersects(a) {
					t.Fatal("expected Intersects true on 65")
				}
				c := New()
				c.Add(3)
				if a.Intersects(c) {
					t.Fatal("expected Intersects false")
				}
				cloned := a.Clone()
				a.Union(nil)
				a.Union(a)
				a.Union(&empty)
				a.Union(b)
				if a.Len() != 5 || !a.Has(2) || !a.Has(200) {
					t.Fatalf("Union failed: %s", a.String())
				}
				if cloned.Len() != 3 || cloned.Has(200) {
					t.Fatalf("Clone mutated by Union: %s", cloned.String())
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.check(t)
		})
	}
}

func TestBitSet_UnmarshalBinaryEdges(t *testing.T) {
	t.Parallel()
	var s BitSet
	// 1-byte payload exercises (len(data)+7)/8 and trailing byte loop.
	if err := s.UnmarshalBinary([]byte{0x05}); err != nil {
		t.Fatalf("UnmarshalBinary 1B: %v", err)
	}
	if s.Len() != 2 || !s.Has(0) || !s.Has(2) {
		t.Fatalf("1B decode = %s, want [0 2]", s.String())
	}
	// 2-byte payload kills 8*j arithmetic mutation.
	if err := s.UnmarshalBinary([]byte{0x01, 0x02}); err != nil {
		t.Fatalf("UnmarshalBinary 2B: %v", err)
	}
	if s.Len() != 2 || !s.Has(0) || !s.Has(9) {
		t.Fatalf("2B decode = %s, want [0 9]", s.String())
	}
	// Exact 8-byte payload kills i < len(data) boundary mutation.
	if err := s.UnmarshalBinary([]byte{0x01, 0, 0, 0, 0, 0, 0, 0x80}); err != nil {
		t.Fatalf("UnmarshalBinary 8B: %v", err)
	}
	if s.Len() != 2 || !s.Has(0) || !s.Has(63) {
		t.Fatalf("8B decode = %s, want [0 63]", s.String())
	}
	// Intersect & Difference clearing high word kills maxWordInUse-1 / limit-1 mutations.
	a, b := New(), New()
	a.SetBit(100)
	b.SetBit(2)
	a.Intersect(b)
	if a.Len() != 0 || a.maxWordInUse != 0 {
		t.Fatalf("Intersect disjoint = len %d maxWord %d, want 0/0", a.Len(), a.maxWordInUse)
	}
	a.SetBit(100)
	b.Clear()
	b.SetBit(100)
	a.Difference(b)
	if a.Len() != 0 || a.maxWordInUse != 0 {
		t.Fatalf("Difference equal = len %d maxWord %d, want 0/0", a.Len(), a.maxWordInUse)
	}
}

func TestBitSet_EagerLen(t *testing.T) {
	t.Parallel()
	s := New(WithCapacity(128))
	s.SetBit(1)
	s.SetBit(65)
	if s.size != 2 || s.Len() != 2 {
		t.Fatalf("after SetBit size=%d Len=%d, want 2", s.size, s.Len())
	}

	s.Flip()
	if s.size != 126 || s.Len() != 126 {
		t.Fatalf("after Flip size=%d Len=%d, want 126", s.size, s.Len())
	}

	s.FlipRange(0, 10)
	// Bits 0..9 flipped: bit 1 was 0->1, other 9 were 1->0 => delta -8.
	if s.size != 118 || s.Len() != 118 {
		t.Fatalf("after FlipRange single-word size=%d Len=%d, want 118", s.size, s.Len())
	}

	s.FlipRange(0, 128)
	// Now only bits 0..9 minus bit 1 (i.e. 9 bits? wait: 128-118=10).
	if s.size != 10 || s.Len() != 10 {
		t.Fatalf("after FlipRange multi-word size=%d Len=%d, want 10", s.size, s.Len())
	}

	other := New()
	other.SetBit(0)
	other.SetBit(200)
	s.Union(other)
	if s.size != 11 || s.Len() != 11 {
		t.Fatalf("after Union size=%d Len=%d, want 11", s.size, s.Len())
	}

	s.Difference(other)
	if s.size != 9 || s.Len() != 9 {
		t.Fatalf("after Difference size=%d Len=%d, want 9", s.size, s.Len())
	}

	keep := New()
	keep.SetBit(2)
	keep.SetBit(3)
	s.Intersect(keep)
	if s.size != 2 || s.Len() != 2 {
		t.Fatalf("after Intersect size=%d Len=%d, want 2", s.size, s.Len())
	}

	if err := s.UnmarshalBinary([]byte{0x0f}); err != nil {
		t.Fatalf("UnmarshalBinary: %v", err)
	}
	if s.size != 4 || s.Len() != 4 {
		t.Fatalf("after UnmarshalBinary size=%d Len=%d, want 4", s.size, s.Len())
	}
}

func TestBitSet_FuncPanicRecoveryAndNegativeIndices(t *testing.T) {
	t.Parallel()

	// DeleteFunc mid-iteration panic keeps size and maxWordInUse consistent.
	s := New()
	for _, v := range []int{1, 65, 130} {
		s.SetBit(v)
	}
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected DeleteFunc panic")
			}
		}()
		s.DeleteFunc(func(v int) bool {
			if v == 130 {
				panic("stop")
			}
			return v == 65
		})
	}()
	if s.Len() != 2 || s.BitLen() != 131 {
		t.Fatalf("after DeleteFunc panic: Len=%d BitLen=%d, want 2, 131", s.Len(), s.BitLen())
	}

	// RetainFunc mid-iteration panic keeps size and maxWordInUse consistent.
	s2 := New()
	for _, v := range []int{1, 65, 130} {
		s2.SetBit(v)
	}
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected RetainFunc panic")
			}
		}()
		s2.RetainFunc(func(v int) bool {
			if v == 65 {
				panic("stop")
			}
			return v != 1
		})
	}()
	if s2.Len() != 2 || s2.BitLen() != 131 {
		t.Fatalf("after RetainFunc panic: Len=%d BitLen=%d, want 2, 131", s2.Len(), s2.BitLen())
	}

	// Negative bit indices panic in GetBit, ClearBit, and FlipRange.
	for _, tc := range []struct {
		name string
		fn   func()
	}{
		{"GetBit(-1)", func() { _ = s.GetBit(-1) }},
		{"ClearBit(-1)", func() { s.ClearBit(-1) }},
		{"FlipRange(-1,5)", func() { s.FlipRange(-1, 5) }},
		{"New(MaxInt)", func() { _ = New(WithCapacity(math.MaxInt)) }},
		{"SetBit(MaxInt)", func() { s.SetBit(math.MaxInt) }},
		{"FlipRange(0,MaxInt)", func() { s.FlipRange(0, math.MaxInt) }},
	} {
		func() {
			defer func() {
				if r := recover(); r == nil {
					t.Fatalf("expected panic for %s", tc.name)
				}
			}()
			tc.fn()
		}()
	}
}

func TestBitSet_OverflowLimits(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		got  bool
		want bool
	}{
		{"bit_130_excl_at_cap", exceedsBitLimit(128, 130, false), false},
		{"bit_130_excl_over_cap", exceedsBitLimit(129, 130, false), true},
		{"bit_130_incl_at_last", exceedsBitLimit(127, 130, true), false},
		{"bit_130_incl_at_cap", exceedsBitLimit(128, 130, true), true},
		{"byte_130_at_limit", exceedsByteLimit(16, 130), false},
		{"byte_130_over_limit", exceedsByteLimit(17, 130), true},
		{"bit_i32_excl_at_cap", exceedsBitLimit((math.MaxInt32/64)*64, math.MaxInt32, false), false},
		{"bit_i32_excl_over_cap", exceedsBitLimit((math.MaxInt32/64)*64+1, math.MaxInt32, false), true},
		{"bit_i32_incl_at_last", exceedsBitLimit((math.MaxInt32/64)*64-1, math.MaxInt32, true), false},
		{"bit_i32_incl_at_cap", exceedsBitLimit((math.MaxInt32/64)*64, math.MaxInt32, true), true},
		{"byte_i32_at_limit", exceedsByteLimit((math.MaxInt32/64)*8, math.MaxInt32), false},
		{"byte_i32_over_limit", exceedsByteLimit((math.MaxInt32/64)*8+1, math.MaxInt32), true},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, tc.got, tc.want)
		}
	}
}
