package intervaltree_test

import (
	"fmt"

	"github.com/lock14/collections/intervaltree"
)

func Example() {
	tr := intervaltree.New[int, string]()
	tr.Set(9, 11, "standup")
	tr.Set(10, 12, "design-review")
	tr.Set(13, 14, "lunch")

	for entry := range tr.Overlapping(10, 11) {
		fmt.Printf("[%d,%d) %s\n", entry.Start, entry.End, entry.Value)
	}
	// Output:
	// [9,11) standup
	// [10,12) design-review
}
