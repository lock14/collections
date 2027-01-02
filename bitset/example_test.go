package bitset_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/bitset"
)

func ExampleBitSet_permissions() {
	// Model compact feature flags / role permissions with word-level set ops.
	const (
		permRead = iota
		permWrite
		permDelete
		permExport
		permAudit
	)

	base := bitset.New(bitset.WithCapacity(64))
	base.Add(permRead)
	base.AddAll(slices.Values([]int{permWrite, permExport}))

	editor := base.Clone()
	editor.SetBit(permAudit)
	editor.ClearBit(permExport)

	revoked := bitset.New()
	revoked.Add(permWrite)
	revoked.AddAll(slices.Values([]int{permDelete}))

	effective := editor.Clone()
	effective.Difference(revoked)
	effective.Union(revoked)
	effective.Intersect(editor)

	fmt.Printf("cap=%d len=%d bitlen=%d bits=%s\n",
		base.Capacity(), effective.Len(), effective.BitLen(), effective.String())
	fmt.Printf("has read=%v hasAll{read,audit}=%v getBit(audit)=%v\n",
		effective.Has(permRead),
		effective.HasAll(slices.Values([]int{permRead, permAudit})),
		effective.GetBit(permAudit))
	fmt.Printf("intersects revoked=%v equal editor=%v\n",
		effective.Intersects(revoked), effective.Equal(editor))

	effective.Delete(permAudit)
	effective.DeleteAll(slices.Values([]int{permWrite}))
	effective.AddAll(slices.Values([]int{2, 4, 6}))
	effective.DeleteFunc(func(v int) bool { return v == 6 })
	effective.RetainFunc(func(v int) bool { return v <= 2 })
	fmt.Printf("trimmed=%s\n", effective)

	effective.Clear()
	fmt.Printf("cleared=%s len=%d\n", effective, effective.Len())
	// Output:
	// cap=64 len=3 bitlen=5 bits=[0 1 4]
	// has read=true hasAll{read,audit}=true getBit(audit)=true
	// intersects revoked=true equal editor=true
	// trimmed=[0 2]
	// cleared=[] len=0
}

func ExampleBitSet_sieveOfEratosthenes() {
	// Find all primes less than 30 using word-level FlipRange.
	n := 30
	sieve := bitset.New(bitset.WithCapacity(n))
	sieve.SetBit(0)
	sieve.SetBit(1)
	for i := 4; i < n; i += 2 {
		sieve.SetBit(i)
	}
	for i := 3; i*i < n; i += 2 {
		if !sieve.GetBit(i) {
			for j := i * i; j < n; j += i {
				sieve.SetBit(j)
			}
		}
	}
	sieve.FlipRange(0, n)

	primes := slices.Collect(sieve.SetBits())
	fmt.Printf("primes=%v\n", primes)
	// Output:
	// primes=[2 3 5 7 11 13 17 19 23 29]
}

func ExampleBitSet_flipAndBinaryRoundTrip() {
	// Invert active bits, serialize to little-endian bytes, and restore into
	// a zero-value BitSet.
	flags := bitset.New()
	flags.AddAll(slices.Values([]int{0, 2, 3}))
	flags.Flip()
	fmt.Printf("after flip: bit0=%v bit1=%v bit2=%v len=%d\n",
		flags.Has(0), flags.Has(1), flags.Has(2), flags.Len())

	// Flip back to the compact original mask before binary serialization.
	flags.Flip()
	raw, _ := flags.MarshalBinary()
	prefixed, _ := flags.AppendBinary([]byte("flags:"))

	var restored bitset.BitSet
	_ = restored.UnmarshalBinary(raw)
	fmt.Printf("raw=%08b prefix=%s restored=%s\n",
		raw[0], prefixed[:6], &restored)
	// Output:
	// after flip: bit0=false bit1=true bit2=false len=61
	// raw=00001101 prefix=flags: restored=[0 2 3]
}

func ExampleBitSet_scheduledSlots() {
	// Navigate sorted integer maintenance windows with neighbor and range APIs.
	slots := bitset.New()
	slots.AddAll(slices.Values([]int{10, 20, 30, 40, 50}))

	first, _ := slots.First()
	last, _ := slots.Last()
	lower, _ := slots.Lower(30)
	floor, _ := slots.Floor(30)
	ceiling, _ := slots.Ceiling(25)
	higher, _ := slots.Higher(30)
	fmt.Printf("first=%d last=%d lower=%d floor=%d ceiling=%d higher=%d\n",
		first, last, lower, floor, ceiling, higher)

	fmt.Printf("from(30)=%v\n", slices.Collect(slots.From(30)))
	fmt.Printf("to(30)=%v\n", slices.Collect(slots.To(30)))
	fmt.Printf("between(15,45)=%v\n", slices.Collect(slots.Between(15, 45)))
	fmt.Printf("all=%v\n", slices.Collect(slots.All()))
	fmt.Printf("backward=%v\n", slices.Collect(slots.Backward()))

	pf, _ := slots.PopFirst()
	pl, _ := slots.PopLast()
	fmt.Printf("popped first=%d last=%d remaining=%s\n", pf, pl, slots)
	// Output:
	// first=10 last=50 lower=20 floor=30 ceiling=30 higher=40
	// from(30)=[30 40 50]
	// to(30)=[10 20]
	// between(15,45)=[20 30 40]
	// all=[10 20 30 40 50]
	// backward=[50 40 30 20 10]
	// popped first=10 last=50 remaining=[20 30 40]
}
