package bimap_test

import (
	"fmt"
	"maps"

	"github.com/lock14/collections/bimap"
)

func Example() {
	// Intern SQL keywords with O(1) lookup in both directions.
	intern := bimap.New[int, string](bimap.WithCapacity(16))
	intern.Set(1, "SELECT")
	intern.Set(2, "FROM")
	intern.Set(3, "WHERE")

	sym, _ := intern.Get(2)
	id, _ := intern.GetKey("WHERE")
	_, missing := intern.Get(99)

	fmt.Printf("id=2 -> %s, WHERE -> %d\n", sym, id)
	fmt.Printf("has id 1=%v, has value FROM=%v, missing 99=%v\n",
		intern.Has(1), intern.HasValue("FROM"), missing)
	// Output:
	// id=2 -> FROM, WHERE -> 3
	// has id 1=true, has value FROM=true, missing 99=false
}

func ExampleBiMap_Set() {
	// Enforcing the 1-to-1 bijection atomically displaces any conflicting
	// key or value entry.
	m := bimap.New[int, string]()
	m.Set(1, "alpha")
	m.Set(2, "beta")

	// Reassigning "alpha" to key 10 removes (1, "alpha").
	m.Set(10, "alpha")
	fmt.Printf("after value reassign: len=%d has1=%v has10=%v\n",
		m.Len(), m.Has(1), m.Has(10))

	// Delete removes by key; DeleteValue removes by value. Absent entries
	// are silent no-ops.
	m.Delete(999)
	m.Delete(10)
	m.DeleteValue("beta")
	fmt.Printf("after deletes: %s (len=%d)\n", m, m.Len())

	m.Set(3, "gamma")
	m.Clear()
	fmt.Printf("after clear: %s (len=%d)\n", m.String(), m.Len())
	// Output:
	// after value reassign: len=2 has1=false has10=true
	// after deletes: map[] (len=0)
	// after clear: map[] (len=0)
}

func ExampleBiMap_Clone() {
	base := bimap.New[string, int]()
	base.SetAll(maps.All(map[string]int{"http": 80, "https": 443}))

	staged := base.Clone()
	staged.Set("metrics", 9090)

	fmt.Printf("base=%d staged=%d\n", base.Len(), staged.Len())
	fmt.Printf("base has metrics=%v, staged has metrics=%v\n",
		base.Has("metrics"), staged.Has("metrics"))
	// Output:
	// base=2 staged=3
	// base has metrics=false, staged has metrics=true
}

func ExampleBiMap_All() {
	codes := bimap.New[string, int]()
	codes.Set("ok", 200)
	codes.Set("not_found", 404)

	for k, v := range codes.All() {
		fmt.Printf("pair %s=%d\n", k, v)
	}
	for k := range codes.Keys() {
		fmt.Printf("key %s\n", k)
	}
	for v := range codes.Values() {
		fmt.Printf("val %d\n", v)
	}
	// Unordered output:
	// pair ok=200
	// pair not_found=404
	// key ok
	// key not_found
	// val 200
	// val 404
}
