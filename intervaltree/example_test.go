package intervaltree_test

import (
	"cmp"
	"fmt"
	"time"

	"github.com/lock14/collections/intervaltree"
)

func ExampleTree_meetingScheduler() {
	// Store meetings as half-open [start, end) hour intervals so back-to-back
	// bookings like [9, 10) and [10, 11) do not conflict.
	cal := intervaltree.New[int, string]()
	cal.Set(9, 10, "standup")
	cal.Set(10, 12, "design-review")
	cal.Set(13, 14, "lunch")

	fmt.Println("conflict [12,13):", cal.HasOverlap(12, 13))
	fmt.Println("conflict [11,13):", cal.HasOverlap(11, 13))

	// List all meetings active at 11:00.
	for e := range cal.Containing(11) {
		fmt.Printf("at 11: %s [%d,%d)\n", e.Value, e.Start, e.End)
	}

	// Cancel the overlapping meeting and re-check.
	cal.Delete(10, 12)
	fmt.Println("conflict [11,13) after cancel:", cal.HasOverlap(11, 13))
	// Output:
	// conflict [12,13): false
	// conflict [11,13): true
	// at 11: design-review [10,12)
	// conflict [11,13) after cancel: false
}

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

func ExampleNew() {
	tr := intervaltree.New[int, string]()
	tr.Set(1, 5, "a")
	fmt.Println(tr)
	// Output:
	// [[1,5):a]
}

func ExampleNewFunc() {
	tr := intervaltree.NewFunc[time.Time, string](func(a, b time.Time) int {
		return cmp.Compare(a.UnixNano(), b.UnixNano())
	})
	base := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	tr.Set(base, base.Add(time.Hour), "morning-sync")

	overlap := tr.HasOverlap(base.Add(30*time.Minute), base.Add(2*time.Hour))
	fmt.Println("overlap 09:30-11:00:", overlap)
	// Output:
	// overlap 09:30-11:00: true
}

func ExampleTree_Set() {
	tr := intervaltree.New[int, string]()
	tr.Set(1, 5, "old")
	tr.Set(1, 5, "new")
	fmt.Println(tr.Get(1, 5))
	// Output:
	// new true
}

func ExampleTree_Get() {
	tr := intervaltree.New[int, string]()
	tr.Set(1, 5, "slot")
	fmt.Println(tr.Get(1, 5))
	// Output:
	// slot true
}

func ExampleTree_Has() {
	tr := intervaltree.New[int, string]()
	tr.Set(1, 5, "slot")
	fmt.Printf("[1,5): %v, [1,6): %v\n", tr.Has(1, 5), tr.Has(1, 6))
	// Output:
	// [1,5): true, [1,6): false
}

func ExampleTree_Delete() {
	tr := intervaltree.New[int, string]()
	tr.Set(1, 5, "a")
	tr.Set(3, 8, "b")
	tr.Delete(1, 5)

	fmt.Println(tr.Has(1, 5), tr.Len())
	// Output:
	// false 1
}

func ExampleTree_Overlapping() {
	tr := intervaltree.New[int, string]()
	tr.Set(1, 5, "a")
	tr.Set(5, 10, "b")
	tr.Set(3, 7, "c")

	for entry := range tr.Overlapping(4, 6) {
		fmt.Println(entry.Value)
	}
	// Output:
	// a
	// c
	// b
}

func ExampleTree_HasOverlap() {
	tr := intervaltree.New[int, string]()
	tr.Set(10, 20, "busy")

	fmt.Printf("[5,10): %v, [15,25): %v\n", tr.HasOverlap(5, 10), tr.HasOverlap(15, 25))
	// Output:
	// [5,10): false, [15,25): true
}

func ExampleTree_Containing() {
	tr := intervaltree.New[int, string]()
	tr.Set(0, 10, "outer")
	tr.Set(5, 15, "inner")

	for entry := range tr.Containing(7) {
		fmt.Println(entry.Value)
	}
	// Output:
	// outer
	// inner
}

func ExampleTree_Len() {
	tr := intervaltree.New[int, string]()
	tr.Set(1, 5, "a")
	fmt.Println(tr.Len())
	// Output:
	// 1
}

func ExampleTree_Clear() {
	tr := intervaltree.New[int, string]()
	tr.Set(1, 5, "a")
	tr.Clear()
	fmt.Println(tr.Len(), tr)
	// Output:
	// 0 []
}

func ExampleTree_All() {
	tr := intervaltree.New[int, string]()
	tr.Set(10, 20, "second")
	tr.Set(1, 5, "first")

	for entry := range tr.All() {
		fmt.Printf("[%d,%d):%s\n", entry.Start, entry.End, entry.Value)
	}
	// Output:
	// [1,5):first
	// [10,20):second
}

func ExampleTree_String() {
	tr := intervaltree.New[int, string]()
	tr.Set(1, 5, "a")
	fmt.Println(tr.String())
	// Output:
	// [[1,5):a]
}
