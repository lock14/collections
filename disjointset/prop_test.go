package disjointset

import (
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertDisjointSetInvariants[T comparable](t *rapid.T, d *DisjointSet[T]) {
	t.Helper()
	proptest.Equal(t, "len(elems) == len(index)", len(d.elems), len(d.index))
	proptest.Equal(t, "len(parent) == len(elems)", len(d.parent), len(d.elems))
	proptest.Equal(t, "len(size) == len(elems)", len(d.size), len(d.elems))

	rootCount := 0
	totalSize := 0
	for i, e := range d.elems {
		id, ok := d.index[e]
		proptest.True(t, "elem in index", ok)
		proptest.Equal(t, "index bijection", id, i)
		if d.parent[i] == i {
			rootCount++
			totalSize += d.size[i]
		}
	}
	proptest.Equal(t, "SetCount == rootCount", d.sets, rootCount)
	proptest.Equal(t, "sum(root sizes) == Len", totalSize, len(d.elems))
}

func TestDisjointSet_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "DisjointSet/Equivalence_relation_model", func(t *rapid.T) {
		d := New[int]()
		// Model maps each element to a component ID.
		model := make(map[int]int)
		nextComp := 1

		steps := rapid.IntRange(0, 120).Draw(t, "steps")
		for range steps {
			op := rapid.IntRange(0, 4).Draw(t, "op")
			switch op {
			case 0: // Add
				x := rapid.IntRange(0, 25).Draw(t, "x")
				_, existed := model[x]
				added := d.Add(x)
				proptest.Equal(t, "Add return", added, !existed)
				if !existed {
					model[x] = nextComp
					nextComp++
				}
			case 1, 2: // Union
				a := rapid.IntRange(0, 25).Draw(t, "a")
				b := rapid.IntRange(0, 25).Draw(t, "b")
				if _, ok := model[a]; !ok {
					model[a] = nextComp
					nextComp++
				}
				if _, ok := model[b]; !ok {
					model[b] = nextComp
					nextComp++
				}
				ca, cb := model[a], model[b]
				merged := d.Union(a, b)
				proptest.Equal(t, "Union return", merged, ca != cb)
				if ca != cb {
					for k, c := range model {
						if c == cb {
							model[k] = ca
						}
					}
				}
			case 3: // Connected & Find & SetSize
				a := rapid.IntRange(0, 25).Draw(t, "a")
				b := rapid.IntRange(0, 25).Draw(t, "b")
				ca, okA := model[a]
				cb, okB := model[b]
				proptest.Equal(t, "Connected matches", d.Connected(a, b), okA && okB && ca == cb)
				ra, fOkA := d.Find(a)
				proptest.Equal(t, "Find ok matches", fOkA, okA)
				if fOkA {
					proptest.Equal(t, "Find rep in same component", model[ra], ca)
				}
				sz, sOk := d.SetSize(a)
				proptest.Equal(t, "SetSize ok matches", sOk, okA)
				if sOk {
					want := 0
					for _, c := range model {
						if c == ca {
							want++
						}
					}
					proptest.Equal(t, "SetSize value matches", sz, want)
				}
			case 4: // Clear (rare)
				if rapid.IntRange(0, 14).Draw(t, "clearChance") == 0 {
					d.Clear()
					clear(model)
				}
			}
			proptest.Equal(t, "Len matches", d.Len(), len(model))
			assertDisjointSetInvariants(t, d)
		}
	})
}

func TestDisjointSet_Complexity(t *testing.T) {
	const n = 4096
	d := New[int](WithCapacity(n))
	for i := range n - 1 {
		d.Union(i, i+1)
	}

	if allocs := testing.AllocsPerRun(200, func() {
		_, _ = d.Find(n / 2)
	}); allocs != 0 {
		t.Fatalf("Find allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		_ = d.Connected(0, n-1)
	}); allocs != 0 {
		t.Fatalf("Connected allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		_ = d.Has(n / 2)
	}); allocs != 0 {
		t.Fatalf("Has allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		_, _ = d.SetSize(n / 2)
	}); allocs != 0 {
		t.Fatalf("SetSize allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		for range d.All() {
			break
		}
	}); allocs != 0 {
		t.Fatalf("All early break allocated %.2f allocs/op, want 0", allocs)
	}
}

func TestDisjointSet_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	proptest.AssertBigO(t, "DisjointSet.Connected", proptest.BigO1, []int{1024, 4096, 16384, 65536}, func(n int) func(iters int) {
		d := New[int](WithCapacity(n))
		for i := range n - 1 {
			d.Union(i, i+1)
		}
		return func(iters int) {
			for i := range iters {
				_ = d.Connected(i%n, (i*31)%n)
			}
		}
	})
}
