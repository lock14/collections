package intervaltree_test

import (
	"cmp"
	"fmt"
	"time"

	"github.com/lock14/collections/intervaltree"
)

func ExampleTree() {
	// Store room bookings as half-open [start, end) hour intervals so
	// back-to-back meetings like [9, 10) and [10, 12) do not conflict.
	cal := intervaltree.New[int, string]()
	cal.Set(9, 10, "standup")
	cal.Set(10, 12, "design-review")
	cal.Set(13, 14, "lunch")

	meeting, ok := cal.Get(10, 12)
	fmt.Printf("get [10,12): %s (found=%t)\n", meeting, ok)
	fmt.Printf("has [9,10): %t, len: %d\n", cal.Has(9, 10), cal.Len())
	fmt.Printf("conflict [12,13): %t\n", cal.HasOverlap(12, 13))
	fmt.Printf("conflict [11,13): %t\n", cal.HasOverlap(11, 13))
	fmt.Printf("schedule: %s\n", cal.String())

	cal.Delete(10, 12)
	fmt.Printf("conflict [11,13) after cancel: %t\n", cal.HasOverlap(11, 13))

	cal.Clear()
	fmt.Printf("after clear len: %d\n", cal.Len())
	// Output:
	// get [10,12): design-review (found=true)
	// has [9,10): true, len: 3
	// conflict [12,13): false
	// conflict [11,13): true
	// schedule: [[9,10):standup [10,12):design-review [13,14):lunch]
	// conflict [11,13) after cancel: false
	// after clear len: 0
}

func ExampleNewFunc() {
	// Track maintenance windows using time.Time keys and a custom comparator.
	windows := intervaltree.NewFunc[time.Time, string](func(a, b time.Time) int {
		return cmp.Compare(a.UnixNano(), b.UnixNano())
	})
	base := time.Date(2026, 1, 15, 2, 0, 0, 0, time.UTC)
	windows.Set(base, base.Add(90*time.Minute), "db-vacuum")
	windows.Set(base.Add(3*time.Hour), base.Add(4*time.Hour), "index-rebuild")

	probe := base.Add(45 * time.Minute)
	fmt.Printf("overlap 02:30-03:00: %t\n",
		windows.HasOverlap(base.Add(30*time.Minute), base.Add(time.Hour)))
	for entry := range windows.Containing(probe) {
		fmt.Printf("active at 02:45: %s\n", entry.Value)
	}
	// Output:
	// overlap 02:30-03:00: true
	// active at 02:45: db-vacuum
}

func ExampleTree_Overlapping() {
	// Detect every reservation overlapping a requested [4, 6) slot.
	slots := intervaltree.New[int, string]()
	slots.Set(1, 5, "job-a")
	slots.Set(3, 7, "job-b")
	slots.Set(5, 10, "job-c")
	slots.Set(10, 12, "job-d")

	for entry := range slots.Overlapping(4, 6) {
		fmt.Printf("overlap: [%d,%d) %s\n", entry.Start, entry.End, entry.Value)
	}
	// Output:
	// overlap: [1,5) job-a
	// overlap: [3,7) job-b
	// overlap: [5,10) job-c
}

func ExampleTree_Containing() {
	// Inspect active feature-flag rollout windows at a specific timestamp.
	rollouts := intervaltree.New[int, string]()
	rollouts.Set(0, 24, "dark-mode")
	rollouts.Set(8, 18, "new-checkout")
	rollouts.Set(18, 22, "promo-banner")

	fmt.Print("all:")
	for entry := range rollouts.All() {
		fmt.Printf(" [%d,%d):%s", entry.Start, entry.End, entry.Value)
	}
	fmt.Println()

	for entry := range rollouts.Containing(12) {
		fmt.Printf("active at 12: %s [%d,%d)\n", entry.Value, entry.Start, entry.End)
	}
	// Output:
	// all: [0,24):dark-mode [8,18):new-checkout [18,22):promo-banner
	// active at 12: dark-mode [0,24)
	// active at 12: new-checkout [8,18)
}
