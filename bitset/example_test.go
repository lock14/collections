package bitset_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/bitset"
)

func Example_sieveOfEratosthenes() {
	const limit = 20
	primes := bitset.New(bitset.WithCapacity(limit + 1))
	for i := 2; i <= limit; i++ {
		primes.SetBit(i)
	}
	for i := 2; i*i <= limit; i++ {
		if primes.GetBit(i) {
			for j := i * i; j <= limit; j += i {
				primes.ClearBit(j)
			}
		}
	}
	fmt.Println(primes)
	// Output:
	// [2 3 5 7 11 13 17 19]
}

func ExampleBitSet_setOperations() {
	a := bitset.New()
	a.AddAll(slices.Values([]int{1, 2, 3, 4}))
	b := bitset.New()
	b.AddAll(slices.Values([]int{3, 4, 5, 6}))

	diff := bitset.New()
	diff.AddAll(a.All())
	diff.DeleteAll(b)

	inter := bitset.New()
	inter.AddAll(a.All())
	inter.RetainAll(b)

	fmt.Println("diff:", diff, "inter:", inter)
	// Output:
	// diff: [1 2] inter: [3 4]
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

func ExampleFromBytes() {
	s := bitset.FromBytes([]byte{0b00001010})
	fmt.Println(s)
	// Output:
	// [1 3]
}

func ExampleWithCapacity() {
	s := bitset.New(bitset.WithCapacity(128))
	s.SetBit(100)
	fmt.Println(s.Capacity() >= 128, s.Has(100))
	// Output:
	// true true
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
	rem := bitset.New()
	rem.AddAll(slices.Values([]int{2, 4}))
	s.DeleteAll(rem)
	fmt.Println(s)
	// Output:
	// [1 3]
}

func ExampleBitSet_RetainAll() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 2, 3, 4}))
	keep := bitset.New()
	keep.AddAll(slices.Values([]int{2, 4}))
	s.RetainAll(keep)
	fmt.Println(s)
	// Output:
	// [2 4]
}

func ExampleBitSet_Has() {
	s := bitset.New()
	s.Add(5)
	fmt.Println(s.Has(5), s.Has(6))
	// Output:
	// true false
}

func ExampleBitSet_HasAll() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{1, 2, 3}))
	sub := bitset.New()
	sub.AddAll(slices.Values([]int{1, 3}))
	fmt.Println(s.HasAll(sub))
	// Output:
	// true
}

func ExampleBitSet_SetBit() {
	s := bitset.New()
	s.SetBit(7)
	fmt.Println(s.GetBit(7))
	// Output:
	// true
}

func ExampleBitSet_ClearBit() {
	s := bitset.New()
	s.SetBit(7)
	s.ClearBit(7)
	fmt.Println(s.GetBit(7))
	// Output:
	// false
}

func ExampleBitSet_GetBit() {
	s := bitset.New()
	s.SetBit(4)
	fmt.Println(s.GetBit(4), s.GetBit(5))
	// Output:
	// true false
}

func ExampleBitSet_Flip() {
	s := bitset.New()
	s.AddAll(slices.Values([]int{0, 2}))
	s.Flip()
	fmt.Println(s.Has(0), s.Has(1), s.Has(2))
	// Output:
	// false true false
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
	fmt.Println(s.Capacity() >= 64)
	// Output:
	// true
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

func ExampleBitSet_ToBytes() {
	s := bitset.New()
	s.Add(1)
	s.Add(3)
	fmt.Printf("%08b\n", s.ToBytes()[0])
	// Output:
	// 00001010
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
