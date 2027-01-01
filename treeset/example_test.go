package treeset_test

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/lock14/collections/treeset"
)

func ExampleTreeSet_leaderboard() {
	// Maintain sorted player scores supporting range bands (Between),
	// nearest-rank lookups (Ceiling/Floor), and descending top-N iteration.
	scores := treeset.New[int]()
	scores.AddAll(slices.Values([]int{120, 350, 210, 480, 290}))

	floor, _ := scores.Floor(300)
	ceil, _ := scores.Ceiling(300)
	fmt.Println("bracket around 300:", floor, ceil)

	fmt.Print("top 3:")
	count := 0
	for s := range scores.Backward() {
		fmt.Printf(" %d", s)
		count++
		if count == 3 {
			break
		}
	}
	fmt.Println()
	// Output:
	// bracket around 300: 290 350
	// top 3: 480 350 290
}

func ExampleTreeSet() {
	set := treeset.New[int]()

	set.Add(10)
	set.Add(20)
	set.Add(30)
	set.Add(40)
	set.Add(50)

	first, _ := set.First()
	last, _ := set.Last()
	fmt.Println("First element:", first)
	fmt.Println("Last element:", last)

	floor, _ := set.Floor(25)
	fmt.Println("Floor(25):", floor)

	ceiling, _ := set.Ceiling(25)
	fmt.Println("Ceiling(25):", ceiling)

	fmt.Println("Elements between 20 and 50:")
	for v := range set.Between(20, 50) {
		fmt.Println("-", v)
	}

	// Output:
	// First element: 10
	// Last element: 50
	// Floor(25): 20
	// Ceiling(25): 30
	// Elements between 20 and 50:
	// - 20
	// - 30
	// - 40
}

func ExampleNew() {
	set := treeset.New[string]()
	set.Add("banana")
	set.Add("apple")
	fmt.Println(set.String())
	// Output:
	// [apple banana]
}

func ExampleNewFunc() {
	set := treeset.NewFunc[int](
		func(a, b int) int { return cmp.Compare(b, a) },
	)
	set.AddAll(slices.Values([]int{1, 2, 3}))
	fmt.Println(set.String())
	// Output:
	// [3 2 1]
}

func ExampleTreeSet_Add() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(2)
	fmt.Printf("set: %s, has 1: %v, has 3: %v\n", set, set.Has(1), set.Has(3))
	// Output:
	// set: [1 2], has 1: true, has 3: false
}

func ExampleTreeSet_Delete() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(2)
	set.Delete(1)
	fmt.Printf("set: %s, has 1: %v, has 2: %v\n", set, set.Has(1), set.Has(2))
	// Output:
	// set: [2], has 1: false, has 2: true
}

func ExampleTreeSet_Has() {
	set := treeset.New[int]()
	set.Add(1)
	fmt.Printf("has 1: %v, has 2: %v\n", set.Has(1), set.Has(2))
	// Output:
	// has 1: true, has 2: false
}

func ExampleTreeSet_HasAll() {
	set1 := treeset.New[int]()
	set1.Add(1)
	set1.Add(2)
	set1.Add(3)

	fmt.Printf("has {1,2}: %v, has {1,4}: %v\n",
		set1.HasAll(slices.Values([]int{1, 2})),
		set1.HasAll(slices.Values([]int{1, 4})))
	// Output:
	// has {1,2}: true, has {1,4}: false
}

func ExampleTreeSet_AddAll() {
	set := treeset.New[int]()
	set.AddAll(slices.Values([]int{1, 2, 3}))
	fmt.Printf("set: %s, len: %d\n", set, set.Len())
	// Output:
	// set: [1 2 3], len: 3
}

func ExampleTreeSet_DeleteAll() {
	set1 := treeset.New[int]()
	set1.Add(1)
	set1.Add(2)
	set1.Add(3)

	set1.DeleteAll(slices.Values([]int{2, 3}))
	fmt.Printf("set: %s, has 1: %v, has 2: %v\n", set1, set1.Has(1), set1.Has(2))
	// Output:
	// set: [1], has 1: true, has 2: false
}

func ExampleTreeSet_DeleteFunc() {
	set := treeset.New[int]()
	set.AddAll(slices.Values([]int{1, 2, 3, 4}))
	set.DeleteFunc(func(v int) bool { return v%2 == 0 })
	fmt.Println(set)
	// Output:
	// [1 3]
}

func ExampleTreeSet_RetainFunc() {
	set := treeset.New[int]()
	set.AddAll(slices.Values([]int{1, 2, 3, 4}))
	set.RetainFunc(func(v int) bool { return v >= 3 })
	fmt.Println(set)
	// Output:
	// [3 4]
}

func ExampleTreeSet_Union() {
	a := treeset.New[int]()
	a.AddAll(slices.Values([]int{1, 2}))
	b := treeset.New[int]()
	b.AddAll(slices.Values([]int{2, 3}))
	a.Union(b)
	fmt.Println(a)
	// Output:
	// [1 2 3]
}

func ExampleTreeSet_Intersect() {
	set1 := treeset.New[int]()
	set1.Add(1)
	set1.Add(2)
	set1.Add(3)

	set2 := treeset.New[int]()
	set2.Add(2)
	set2.Add(3)
	set2.Add(4)

	set1.Intersect(set2)
	fmt.Println(set1)
	// Output:
	// [2 3]
}

func ExampleTreeSet_Difference() {
	a := treeset.New[int]()
	a.AddAll(slices.Values([]int{1, 2, 3}))
	b := treeset.New[int]()
	b.AddAll(slices.Values([]int{2, 4}))
	a.Difference(b)
	fmt.Println(a)
	// Output:
	// [1 3]
}

func ExampleTreeSet_Equal() {
	a := treeset.New[int]()
	a.AddAll(slices.Values([]int{1, 2}))
	b := treeset.New[int]()
	b.AddAll(slices.Values([]int{2, 1}))
	c := treeset.New[int]()
	c.Add(1)
	fmt.Printf("a==b: %v, a==c: %v\n", a.Equal(b), a.Equal(c))
	// Output:
	// a==b: true, a==c: false
}

func ExampleTreeSet_Clear() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(2)
	set.Clear()
	fmt.Println(set.Len())
	// Output:
	// 0
}

func ExampleTreeSet_Len() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(2)
	fmt.Println(set.Len())
	// Output:
	// 2
}

func ExampleTreeSet_All() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(2)
	set.Add(3)
	for v := range set.All() {
		fmt.Println(v)
	}
	// Output:
	// 1
	// 2
	// 3
}

func ExampleTreeSet_First() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(2)
	set.Add(3)
	v, ok := set.First()
	fmt.Println(v, ok)
	// Output:
	// 1 true
}

func ExampleTreeSet_Last() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(2)
	set.Add(3)
	v, ok := set.Last()
	fmt.Println(v, ok)
	// Output:
	// 3 true
}

func ExampleTreeSet_PopFirst() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(2)
	set.Add(3)
	v, ok := set.PopFirst()
	fmt.Println(v, ok)
	fmt.Println(set.Len())
	// Output:
	// 1 true
	// 2
}

func ExampleTreeSet_PopLast() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(2)
	set.Add(3)
	v, ok := set.PopLast()
	fmt.Println(v, ok)
	fmt.Println(set.Len())
	// Output:
	// 3 true
	// 2
}

func ExampleTreeSet_Lower() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(3)
	set.Add(5)

	val, ok := set.Lower(4)
	fmt.Println(val, ok)

	val, ok = set.Lower(1)
	fmt.Println(val, ok)
	// Output:
	// 3 true
	// 0 false
}

func ExampleTreeSet_Floor() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(3)
	set.Add(5)

	val, ok := set.Floor(4)
	fmt.Println(val, ok)

	val, ok = set.Floor(3)
	fmt.Println(val, ok)

	val, ok = set.Floor(0)
	fmt.Println(val, ok)
	// Output:
	// 3 true
	// 3 true
	// 0 false
}

func ExampleTreeSet_Ceiling() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(3)
	set.Add(5)

	val, ok := set.Ceiling(2)
	fmt.Println(val, ok)

	val, ok = set.Ceiling(3)
	fmt.Println(val, ok)

	val, ok = set.Ceiling(6)
	fmt.Println(val, ok)
	// Output:
	// 3 true
	// 3 true
	// 0 false
}

func ExampleTreeSet_Higher() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(3)
	set.Add(5)

	val, ok := set.Higher(2)
	fmt.Println(val, ok)

	val, ok = set.Higher(5)
	fmt.Println(val, ok)
	// Output:
	// 3 true
	// 0 false
}

func ExampleTreeSet_Backward() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(2)
	set.Add(3)
	for v := range set.Backward() {
		fmt.Println(v)
	}
	// Output:
	// 3
	// 2
	// 1
}

func ExampleTreeSet_From() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(2)
	set.Add(3)
	set.Add(4)
	set.Add(5)

	for v := range set.From(3) {
		fmt.Println(v)
	}
	// Output:
	// 3
	// 4
	// 5
}

func ExampleTreeSet_To() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(2)
	set.Add(3)
	set.Add(4)
	set.Add(5)

	for v := range set.To(4) {
		fmt.Println(v)
	}
	// Output:
	// 1
	// 2
	// 3
}

func ExampleTreeSet_Between() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(2)
	set.Add(3)
	set.Add(4)
	set.Add(5)

	for v := range set.Between(2, 5) {
		fmt.Println(v)
	}
	// Output:
	// 2
	// 3
	// 4
}

func ExampleTreeSet_String() {
	set := treeset.New[int]()
	set.Add(1)
	set.Add(2)
	set.Add(3)
	fmt.Println(set.String())
	// Output:
	// [1 2 3]
}
