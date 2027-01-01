package bitset_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/bitset"
)

func Example_sieveOfEratosthenes() {
	// Find all prime numbers less than 30 using the Sieve of Eratosthenes.
	n := 30
	sieve := bitset.New(bitset.WithCapacity(n))

	// Mark 0 and 1 as non-prime.
	sieve.SetBit(0)
	sieve.SetBit(1)

	// Mark even numbers > 2.
	for i := 4; i < n; i += 2 {
		sieve.SetBit(i)
	}

	// Sieve odd composite numbers.
	for i := 3; i*i < n; i += 2 {
		if !sieve.GetBit(i) {
			for j := i * i; j < n; j += i {
				sieve.SetBit(j)
			}
		}
	}

	// Flip bits in range [0, n) so set bits represent prime numbers.
	sieve.FlipRange(0, n)

	// Iterate and print all discovered primes.
	for p := range sieve.SetBits() {
		fmt.Printf("%d ", p)
	}
	fmt.Println()

	// Output:
	// 2 3 5 7 11 13 17 19 23 29
}

func ExampleBitSet_setOperations() {
	// BitSet provides a compact set of non-negative integers with fast
	// word-level range operations.
	b := bitset.New()

	// Set bits.
	b.SetBit(1)
	b.SetBit(2)
	b.SetBit(3)

	fmt.Println("Has 2:", b.GetBit(2))
	fmt.Println("Has 5:", b.GetBit(5))

	// Flip a range of bits (inclusive start, exclusive end).
	// This flips bits 2, 3, and 4 (2 and 3 become false, 4 becomes true).
	b.FlipRange(2, 5)

	fmt.Println("After flip:")
	fmt.Println("Has 2:", b.GetBit(2))
	fmt.Println("Has 4:", b.GetBit(4))

	// Print all set bits.
	fmt.Println("Set bits:")
	for bit := range b.All() {
		fmt.Println("-", bit)
	}

	// Output:
	// Has 2: true
	// Has 5: false
	// After flip:
	// Has 2: false
	// Has 4: true
	// Set bits:
	// - 1
	// - 4
}

func ExampleNew() {
	s := bitset.New()
	s.Add(1)
	s.Add(5)
	s.Add(10)
	fmt.Println(s, "Len:", s.Len(), "BitLen:", s.BitLen())
	// Output:
	// [1 5 10] Len: 3 BitLen: 11
}

func ExampleWithCapacity() {
	s := bitset.New(bitset.WithCapacity(128))
	s.SetBit(100)
	fmt.Printf("capacity: %d, bits: %s\n", s.Capacity(), s)
	// Output:
	// capacity: 128, bits: [100]
}

func ExampleBitSet_Add() {
	s := bitset.New()
	s.Add(3)
	s.Add(1)
	fmt.Println(s)
	// Output:
	// [1 3]
}

func ExampleBitSet_AddAll() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{4, 2, 6}))
	fmt.Println(s)
	// Output:
	// [2 4 6]
}

func ExampleBitSet_Delete() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	s.Delete(2)
	fmt.Println(s)
	// Output:
	// [1 3]
}

func ExampleBitSet_DeleteAll() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 2, 3, 4}))
	s.DeleteAll(slices.Values([]int{2, 4}))
	fmt.Println(s)
	// Output:
	// [1 3]
}

func ExampleBitSet_DeleteFunc() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 2, 3, 4}))
	s.DeleteFunc(func(v int) bool { return v%2 == 0 })
	fmt.Println(s)
	// Output:
	// [1 3]
}

func ExampleBitSet_RetainFunc() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 2, 3, 4}))
	s.RetainFunc(func(v int) bool { return v >= 3 })
	fmt.Println(s)
	// Output:
	// [3 4]
}

func ExampleBitSet_Intersect() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 2, 3, 4}))
	keep := bitset.New()
	keep.AddAll(slices.Values([]int{2, 4}))
	s.Intersect(keep)
	fmt.Println(s)
	// Output:
	// [2 4]
}

func ExampleBitSet_Difference() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 2, 3, 4}))
	rem := bitset.New()
	rem.AddAll(slices.Values([]int{2, 4}))
	s.Difference(rem)
	fmt.Println(s)
	// Output:
	// [1 3]
}

func ExampleBitSet_Equal() {
	a := bitset.New()
	a.AddAll(slices.Values([]int{1, 3}))
	b := bitset.New()
	b.AddAll(slices.Values([]int{3, 1}))
	c := bitset.New()
	c.AddAll(slices.Values([]int{1, 4}))
	fmt.Printf("a==b: %v, a==c: %v\n", a.Equal(b), a.Equal(c))
	// Output:
	// a==b: true, a==c: false
}

func ExampleBitSet_Has() {
	s := bitset.New()
	s.Add(5)
	fmt.Printf("has 5: %v, has 6: %v\n", s.Has(5), s.Has(6))
	// Output:
	// has 5: true, has 6: false
}

func ExampleBitSet_HasAll() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	fmt.Printf("has {1,3}: %v, has {1,4}: %v\n",
		s.HasAll(slices.Values([]int{1, 3})),
		s.HasAll(slices.Values([]int{1, 4})))
	// Output:
	// has {1,3}: true, has {1,4}: false
}

func ExampleBitSet_SetBit() {
	s := bitset.New()
	s.SetBit(7)
	fmt.Printf("bit 7: %v, bits: %s\n", s.GetBit(7), s)
	// Output:
	// bit 7: true, bits: [7]
}

func ExampleBitSet_ClearBit() {
	s := bitset.New()
	s.SetBit(7)
	s.ClearBit(7)
	fmt.Printf("bit 7: %v, bits: %s\n", s.GetBit(7), s)
	// Output:
	// bit 7: false, bits: []
}

func ExampleBitSet_GetBit() {
	s := bitset.New()
	s.SetBit(4)
	fmt.Printf("bit 4: %v, bit 5: %v\n", s.GetBit(4), s.GetBit(5))
	// Output:
	// bit 4: true, bit 5: false
}

func ExampleBitSet_Flip() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{0, 2}))
	s.Flip()
	fmt.Printf("0: %v, 1: %v, 2: %v\n", s.Has(0), s.Has(1), s.Has(2))
	// Output:
	// 0: false, 1: true, 2: false
}

func ExampleBitSet_FlipRange() {
	s := bitset.New()
	s.FlipRange(2, 5)
	fmt.Println(s)
	// Output:
	// [2 3 4]
}

func ExampleBitSet_BitLen() {
	s := bitset.New()
	s.SetBit(10)
	fmt.Println(s.BitLen())
	// Output:
	// 11
}

func ExampleBitSet_Capacity() {
	s := bitset.New(bitset.WithCapacity(64))
	fmt.Printf("capacity: %d\n", s.Capacity())
	// Output:
	// capacity: 64
}

func ExampleBitSet_SetBits() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 5, 9}))
	for bit := range s.SetBits() {
		fmt.Println(bit)
	}
	// Output:
	// 1
	// 5
	// 9
}

func ExampleBitSet_MarshalBinary() {
	s := bitset.New()
	s.Add(1)
	s.Add(3)
	raw, _ := s.MarshalBinary()
	fmt.Printf("%08b\n", raw[0])
	// Output:
	// 00001010
}

func ExampleBitSet_UnmarshalBinary() {
	var s bitset.BitSet
	_ = s.UnmarshalBinary([]byte{0b00001010})
	fmt.Println(&s)
	// Output:
	// [1 3]
}

func ExampleBitSet_AppendBinary() {
	s := bitset.New()
	s.Add(1)
	s.Add(3)
	out, _ := s.AppendBinary([]byte("bits:"))
	fmt.Printf("%s%08b\n", out[:5], out[5])
	// Output:
	// bits:00001010
}

func ExampleBitSet_First() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{5, 2, 9}))
	v, ok := s.First()
	fmt.Println(v, ok)
	// Output:
	// 2 true
}

func ExampleBitSet_Last() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{5, 2, 9}))
	v, ok := s.Last()
	fmt.Println(v, ok)
	// Output:
	// 9 true
}

func ExampleBitSet_PopFirst() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{5, 2, 9}))
	v, ok := s.PopFirst()
	fmt.Println(v, ok, s)
	// Output:
	// 2 true [5 9]
}

func ExampleBitSet_PopLast() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{5, 2, 9}))
	v, ok := s.PopLast()
	fmt.Println(v, ok, s)
	// Output:
	// 9 true [2 5]
}

func ExampleBitSet_Lower() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{10, 20, 30}))
	fmt.Println(s.Lower(20))
	// Output:
	// 10 true
}

func ExampleBitSet_Floor() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{10, 20, 30}))
	fmt.Println(s.Floor(20))
	// Output:
	// 20 true
}

func ExampleBitSet_Ceiling() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{10, 20, 30}))
	fmt.Println(s.Ceiling(15))
	// Output:
	// 20 true
}

func ExampleBitSet_Higher() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{10, 20, 30}))
	fmt.Println(s.Higher(20))
	// Output:
	// 30 true
}

func ExampleBitSet_From() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 3, 5, 7}))
	for v := range s.From(4) {
		fmt.Println(v)
	}
	// Output:
	// 5
	// 7
}

func ExampleBitSet_To() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 3, 5, 7}))
	for v := range s.To(5) {
		fmt.Println(v)
	}
	// Output:
	// 1
	// 3
}

func ExampleBitSet_Between() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 3, 5, 7}))
	for v := range s.Between(2, 6) {
		fmt.Println(v)
	}
	// Output:
	// 3
	// 5
}

func ExampleBitSet_Len() {
	s := bitset.New()
	s.Add(1)
	s.Add(4)
	fmt.Println(s.Len())
	// Output:
	// 2
}

func ExampleBitSet_Clear() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	s.Clear()
	fmt.Println(s.Len(), s)
	// Output:
	// 0 []
}

func ExampleBitSet_All() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 3, 5}))
	for v := range s.All() {
		fmt.Println(v)
	}
	// Output:
	// 1
	// 3
	// 5
}

func ExampleBitSet_Backward() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 3, 5}))
	for v := range s.Backward() {
		fmt.Println(v)
	}
	// Output:
	// 5
	// 3
	// 1
}

func ExampleBitSet_String() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{2, 4}))
	fmt.Println(s.String())
	// Output:
	// [2 4]
}

func ExampleBitSet_Union() {
	a := bitset.New()
	a.AddAll(slices.Values([]int{1, 2}))
	b := bitset.New()
	b.AddAll(slices.Values([]int{2, 3}))
	a.Union(b)
	fmt.Println(a)
	// Output:
	// [1 2 3]
}

func ExampleBitSet_Intersects() {
	a := bitset.New()
	a.AddAll(slices.Values([]int{1, 2}))
	b := bitset.New()
	b.AddAll(slices.Values([]int{2, 3}))
	c := bitset.New()
	c.Add(4)
	fmt.Printf("a∩b: %v, a∩c: %v\n", a.Intersects(b), a.Intersects(c))
	// Output:
	// a∩b: true, a∩c: false
}

func ExampleBitSet_Clone() {
	a := bitset.New()
	a.Add(1)
	b := a.Clone()
	b.Add(2)
	fmt.Println(a, b)
	// Output:
	// [1] [1 2]
}
