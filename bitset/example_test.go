package bitset_test

import (
	"fmt"

	"github.com/lock14/collections/bitset"
)

func ExampleNew() {
	s := bitset.New()
	s.Add(1)
	s.Add(5)
	s.Add(10)

	fmt.Println(s, "Len:", s.Len(), "BitLen:", s.BitLen())
	// Output:
	// [1 5 10] Len: 3 BitLen: 11
}
