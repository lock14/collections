package treemap_test

import (
	"fmt"

	"github.com/lock14/collections/comparator"
	"github.com/lock14/collections/treemap"
)

func ExampleTreeMap_timeSeries() {
	// Query a timestamp-indexed telemetry stream using Floor for
	// point-in-time lookup and Between for half-open window scans.
	metrics := treemap.New[int, string]()
	metrics.Set(10, "ok")
	metrics.Set(20, "warn")
	metrics.Set(30, "ok")
	metrics.Set(40, "crit")

	ts, state, _ := metrics.Floor(25)
	fmt.Printf("at t=25: %s (from t=%d)\n", state, ts)

	for k, v := range metrics.Between(15, 35) {
		fmt.Printf("window %d: %s\n", k, v)
	}
	// Output:
	// at t=25: warn (from t=20)
	// window 20: warn
	// window 30: ok
}

func ExampleTreeMap() {
	m := treemap.New[int, string]()

	m.Set(10, "A")
	m.Set(20, "B")
	m.Set(30, "C")
	m.Set(40, "D")
	m.Set(50, "E")

	fmt.Println("Entries:")
	for k, v := range m.All() {
		fmt.Printf("- %d: %s\n", k, v)
	}

	k, v, _ := m.Floor(25)
	fmt.Printf("Floor(25): %d -> %s\n", k, v)

	k, v, _ = m.Ceiling(25)
	fmt.Printf("Ceiling(25): %d -> %s\n", k, v)

	// Output:
	// Entries:
	// - 10: A
	// - 20: B
	// - 30: C
	// - 40: D
	// - 50: E
	// Floor(25): 20 -> B
	// Ceiling(25): 30 -> C
}

func ExampleNew() {
	m := treemap.New[string, int](treemap.WithDegree(8))
	m.Set("b", 2)
	m.Set("a", 1)
	fmt.Println(m.String())
	// Output:
	// map[a:1 b:2]
}

func ExampleWithDegree() {
	m := treemap.New[int, string](treemap.WithDegree(16))
	m.Set(2, "two")
	m.Set(1, "one")
	fmt.Println(m.String())
	// Output:
	// map[1:one 2:two]
}

func ExampleNewFunc() {
	m := treemap.NewFunc[int, string](
		comparator.Reverse(comparator.NaturalOrder[int]()),
		treemap.WithDegree(16),
	)
	m.Set(1, "one")
	m.Set(2, "two")
	m.Set(3, "three")
	fmt.Println(m.String())
	// Output:
	// map[3:three 2:two 1:one]
}

func ExampleTreeMap_Get() {
	m := treemap.New[int, string]()
	m.Set(1, "A")

	v, ok := m.Get(1)
	fmt.Printf("Get(1): %s, %t\n", v, ok)

	v, ok = m.Get(2)
	fmt.Printf("Get(2): %s, %t\n", v, ok)

	// Output:
	// Get(1): A, true
	// Get(2): , false
}

func ExampleTreeMap_Set() {
	m := treemap.New[int, string]()
	m.Set(1, "A")
	m.Set(2, "B")

	fmt.Println(m.Len())

	// Output:
	// 2
}

func ExampleTreeMap_SetAll() {
	src := treemap.New[int, string]()
	src.Set(3, "C")
	src.Set(1, "A")

	dst := treemap.New[int, string]()
	dst.Set(2, "B")
	dst.SetAll(src.All())

	for k, v := range dst.All() {
		fmt.Printf("%d: %s\n", k, v)
	}

	// Output:
	// 1: A
	// 2: B
	// 3: C
}

func ExampleTreeMap_Delete() {
	m := treemap.New[int, string]()
	m.Set(1, "A")
	m.Set(2, "B")

	m.Delete(1)
	fmt.Println(m.Has(1))
	fmt.Println(m.Len())

	// Output:
	// false
	// 1
}

func ExampleTreeMap_Len() {
	m := treemap.New[int, string]()
	fmt.Println(m.Len())
	m.Set(1, "A")
	fmt.Println(m.Len())

	// Output:
	// 0
	// 1
}

func ExampleTreeMap_Clear() {
	m := treemap.New[int, string]()
	m.Set(1, "A")
	m.Set(2, "B")
	m.Clear()

	fmt.Println(m.Len())

	// Output:
	// 0
}

func ExampleTreeMap_Has() {
	m := treemap.New[int, string]()
	m.Set(1, "A")

	fmt.Println(m.Has(1))
	fmt.Println(m.Has(2))

	// Output:
	// true
	// false
}

func ExampleTreeMap_All() {
	m := treemap.New[int, string]()
	m.Set(1, "A")
	m.Set(2, "B")
	m.Set(3, "C")

	for k, v := range m.All() {
		fmt.Printf("%d: %s\n", k, v)
	}

	// Output:
	// 1: A
	// 2: B
	// 3: C
}

func ExampleTreeMap_Keys() {
	m := treemap.New[int, string]()
	m.Set(1, "A")
	m.Set(2, "B")
	m.Set(3, "C")

	for k := range m.Keys() {
		fmt.Println(k)
	}

	// Output:
	// 1
	// 2
	// 3
}

func ExampleTreeMap_Values() {
	m := treemap.New[int, string]()
	m.Set(1, "A")
	m.Set(2, "B")
	m.Set(3, "C")

	for v := range m.Values() {
		fmt.Println(v)
	}

	// Output:
	// A
	// B
	// C
}

func ExampleTreeMap_First() {
	m := treemap.New[int, string]()
	m.Set(2, "B")
	m.Set(1, "A")
	m.Set(3, "C")

	k, v, ok := m.First()
	fmt.Printf("%d: %s (%t)\n", k, v, ok)

	// Output:
	// 1: A (true)
}

func ExampleTreeMap_Last() {
	m := treemap.New[int, string]()
	m.Set(2, "B")
	m.Set(1, "A")
	m.Set(3, "C")

	k, v, ok := m.Last()
	fmt.Printf("%d: %s (%t)\n", k, v, ok)

	// Output:
	// 3: C (true)
}

func ExampleTreeMap_PopFirst() {
	m := treemap.New[int, string]()
	m.Set(2, "B")
	m.Set(1, "A")
	m.Set(3, "C")

	k, v, ok := m.PopFirst()
	fmt.Printf("Popped %d: %s (%t)\n", k, v, ok)
	nextK, _, _ := m.First()
	fmt.Printf("New First: %d\n", nextK)

	// Output:
	// Popped 1: A (true)
	// New First: 2
}

func ExampleTreeMap_PopLast() {
	m := treemap.New[int, string]()
	m.Set(2, "B")
	m.Set(1, "A")
	m.Set(3, "C")

	k, v, ok := m.PopLast()
	fmt.Printf("Popped %d: %s (%t)\n", k, v, ok)
	nextK, _, _ := m.Last()
	fmt.Printf("New Last: %d\n", nextK)

	// Output:
	// Popped 3: C (true)
	// New Last: 2
}

func ExampleTreeMap_Lower() {
	m := treemap.New[int, string]()
	m.Set(10, "A")
	m.Set(20, "B")
	m.Set(30, "C")

	k, v, ok := m.Lower(20)
	fmt.Printf("Lower(20): %d -> %s, %t\n", k, v, ok)

	k, v, ok = m.Lower(10)
	fmt.Printf("Lower(10): %d -> %s, %t\n", k, v, ok)

	// Output:
	// Lower(20): 10 -> A, true
	// Lower(10): 0 -> , false
}

func ExampleTreeMap_Floor() {
	m := treemap.New[int, string]()
	m.Set(10, "A")
	m.Set(20, "B")
	m.Set(30, "C")

	k, v, ok := m.Floor(25)
	fmt.Printf("Floor(25): %d -> %s, %t\n", k, v, ok)

	k, v, ok = m.Floor(20)
	fmt.Printf("Floor(20): %d -> %s, %t\n", k, v, ok)

	// Output:
	// Floor(25): 20 -> B, true
	// Floor(20): 20 -> B, true
}

func ExampleTreeMap_Ceiling() {
	m := treemap.New[int, string]()
	m.Set(10, "A")
	m.Set(20, "B")
	m.Set(30, "C")

	k, v, ok := m.Ceiling(25)
	fmt.Printf("Ceiling(25): %d -> %s, %t\n", k, v, ok)

	k, v, ok = m.Ceiling(30)
	fmt.Printf("Ceiling(30): %d -> %s, %t\n", k, v, ok)

	// Output:
	// Ceiling(25): 30 -> C, true
	// Ceiling(30): 30 -> C, true
}

func ExampleTreeMap_Higher() {
	m := treemap.New[int, string]()
	m.Set(10, "A")
	m.Set(20, "B")
	m.Set(30, "C")

	k, v, ok := m.Higher(20)
	fmt.Printf("Higher(20): %d -> %s, %t\n", k, v, ok)

	k, v, ok = m.Higher(30)
	fmt.Printf("Higher(30): %d -> %s, %t\n", k, v, ok)

	// Output:
	// Higher(20): 30 -> C, true
	// Higher(30): 0 -> , false
}

func ExampleTreeMap_Backward() {
	m := treemap.New[int, string]()
	m.Set(1, "A")
	m.Set(2, "B")
	m.Set(3, "C")

	for k, v := range m.Backward() {
		fmt.Printf("%d: %s\n", k, v)
	}

	// Output:
	// 3: C
	// 2: B
	// 1: A
}

func ExampleTreeMap_BackwardKeys() {
	m := treemap.New[int, string]()
	m.Set(1, "A")
	m.Set(2, "B")
	m.Set(3, "C")

	for k := range m.BackwardKeys() {
		fmt.Println(k)
	}

	// Output:
	// 3
	// 2
	// 1
}

func ExampleTreeMap_BackwardValues() {
	m := treemap.New[int, string]()
	m.Set(1, "A")
	m.Set(2, "B")
	m.Set(3, "C")

	for v := range m.BackwardValues() {
		fmt.Println(v)
	}

	// Output:
	// C
	// B
	// A
}

func ExampleTreeMap_From() {
	m := treemap.New[int, string]()
	m.Set(10, "A")
	m.Set(20, "B")
	m.Set(30, "C")
	m.Set(40, "D")

	for k, v := range m.From(20) {
		fmt.Printf("%d: %s\n", k, v)
	}

	// Output:
	// 20: B
	// 30: C
	// 40: D
}

func ExampleTreeMap_To() {
	m := treemap.New[int, string]()
	m.Set(10, "A")
	m.Set(20, "B")
	m.Set(30, "C")
	m.Set(40, "D")

	for k, v := range m.To(30) {
		fmt.Printf("%d: %s\n", k, v)
	}

	// Output:
	// 10: A
	// 20: B
}

func ExampleTreeMap_Between() {
	m := treemap.New[int, string]()
	m.Set(10, "A")
	m.Set(20, "B")
	m.Set(30, "C")
	m.Set(40, "D")
	m.Set(50, "E")

	for k, v := range m.Between(20, 40) {
		fmt.Printf("%d: %s\n", k, v)
	}

	// Output:
	// 20: B
	// 30: C
}

func ExampleTreeMap_String() {
	m := treemap.New[int, string]()
	fmt.Println(m.String())

	m.Set(10, "A")
	m.Set(20, "B")
	m.Set(30, "C")
	fmt.Println(m.String())

	// Output:
	// map[]
	// map[10:A 20:B 30:C]
}
