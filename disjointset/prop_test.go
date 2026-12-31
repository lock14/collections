package disjointset

import (
	"slices"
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
		model := make(map[int]int)
		nextComp := 1
		elemGen := rapid.IntRange(0, 25)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				assertDisjointSetInvariants(t, d)
				proptest.Equal(t, "Len matches", d.Len(), len(model))
			},
			"Add": func(t *rapid.T) {
				x := elemGen.Draw(t, "x")
				_, existed := model[x]
				added := d.Add(x)
				proptest.Equal(t, "Add return", added, !existed)
				if !existed {
					model[x] = nextComp
					nextComp++
				}
			},
			"Union": func(t *rapid.T) {
				a := elemGen.Draw(t, "a")
				b := elemGen.Draw(t, "b")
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
			},
			"Connected_Find_SetSize": func(t *rapid.T) {
				a := elemGen.Draw(t, "a")
				b := elemGen.Draw(t, "b")
				ca, okA := model[a]
				cb, okB := model[b]
				// Reflexivity and symmetry.
				proptest.Equal(t, "reflexive Connected", d.Connected(a, a), okA)
				proptest.Equal(t, "symmetric Connected", d.Connected(a, b), d.Connected(b, a))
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
			},
			"AddAll_Self": func(t *rapid.T) {
				d.AddAll(d.All())
				assertDisjointSetInvariants(t, d)
				proptest.Equal(t, "Len unchanged after self AddAll", d.Len(), len(model))
			},
			"Clear": func(_ *rapid.T) {
				d.Clear()
				clear(model)
			},
		})
	})

	proptest.Check(t, "DisjointSet/Stateful_pointer_GC_zeroing_on_Clear", func(t *rapid.T) {
		d := New[*int]()
		var ptrs []*int
		t.Repeat(map[string]func(*rapid.T){
			"Add": func(t *rapid.T) {
				v := rapid.Int().Draw(t, "v")
				p := &v
				ptrs = append(ptrs, p)
				d.Add(p)
			},
			"Union": func(t *rapid.T) {
				if len(ptrs) < 2 {
					return
				}
				i := rapid.IntRange(0, len(ptrs)-1).Draw(t, "i")
				j := rapid.IntRange(0, len(ptrs)-1).Draw(t, "j")
				d.Union(ptrs[i], ptrs[j])
			},
			"Clear": func(t *rapid.T) {
				d.Clear()
				ptrs = nil
				full := d.elems[:cap(d.elems)]
				for i, p := range full {
					proptest.True(t, "cleared elem slot is nil", p == nil)
					_ = i
				}
			},
		})
	})

	proptest.Check(t, "DisjointSet/ZeroValue_usable", func(t *rapid.T) {
		var d DisjointSet[int]
		proptest.Equal(t, "zero Len", d.Len(), 0)
		proptest.Equal(t, "zero SetCount", d.SetCount(), 0)
		proptest.Equal(t, "zero String", d.String(), "[]")
		a := rapid.IntRange(-20, 20).Draw(t, "a")
		b := rapid.IntRange(-20, 20).Draw(t, "b")
		proptest.Equal(t, "Union distinct", d.Union(a, b), a != b)
		proptest.True(t, "Connected after Union", d.Connected(a, b))
		assertDisjointSetInvariants(t, &d)
	})

	proptest.Check(t, "DisjointSet/Union_batch_permutation_invariance", func(t *rapid.T) {
		type pair struct{ a, b int }
		n := rapid.IntRange(1, 20).Draw(t, "n")
		pairs := make([]pair, n)
		for i := range pairs {
			pairs[i] = pair{
				a: rapid.IntRange(0, 12).Draw(t, "a"),
				b: rapid.IntRange(0, 12).Draw(t, "b"),
			}
		}
		d1, d2 := New[int](), New[int]()
		for _, p := range pairs {
			d1.Union(p.a, p.b)
		}
		rev := slices.Clone(pairs)
		slices.Reverse(rev)
		for _, p := range rev {
			d2.Union(p.b, p.a)
		}
		proptest.Equal(t, "SetCount invariant", d1.SetCount(), d2.SetCount())
		proptest.Equal(t, "Len invariant", d1.Len(), d2.Len())
		for i := range 13 {
			s1, ok1 := d1.SetSize(i)
			s2, ok2 := d2.SetSize(i)
			proptest.Equal(t, "SetSize ok", ok1, ok2)
			proptest.Equal(t, "SetSize val", s1, s2)
			for j := range 13 {
				proptest.Equal(t, "Connected invariant", d1.Connected(i, j), d2.Connected(i, j))
			}
		}
	})
}

func TestDisjointSet_Complexity(t *testing.T) {
	const n = 4096
	d := New[int](WithCapacity(n))
	for i := range n - 1 {
		d.Union(i, i+1)
	}

	var sinkInt int
	var sinkBool bool
	proptest.AssertZeroAllocs(t, "Find", func() { sinkInt, sinkBool = d.Find(n / 2) })
	proptest.AssertZeroAllocs(t, "Connected", func() { sinkBool = d.Connected(0, n-1) })
	proptest.AssertZeroAllocs(t, "Has", func() { sinkBool = d.Has(n / 2) })
	proptest.AssertZeroAllocs(t, "SetSize", func() { sinkInt, sinkBool = d.SetSize(n / 2) })
	proptest.AssertZeroAllocs(t, "Union_AlreadyConnected", func() { sinkBool = d.Union(0, n-1) })
	proptest.AssertZeroAllocsIter(t, "All_FullScan", func() int {
		sum, cnt := 0, 0
		for v := range d.All() {
			sum += v
			cnt++
		}
		sinkInt = sum
		return cnt
	})
	proptest.AssertMaxAllocs(t, "Growth_10k", 160, func() {
		g := New[int]()
		for i := range 10_000 {
			g.Add(i)
		}
	})
	_, _ = sinkInt, sinkBool
}

func TestDisjointSet_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sinkInt int
	var sinkBool bool
	proptest.AssertBigO(t, "Connected", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		d := New[int](WithCapacity(n))
		for i := range n - 1 {
			d.Union(i, i+1)
		}
		return func(iters int) {
			for i := range iters {
				sinkBool = d.Connected(i%n, (i*31)%n)
			}
		}
	})

	proptest.AssertBigO(t, "Find", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		d := New[int](WithCapacity(n))
		for i := range n - 1 {
			d.Union(i, i+1)
		}
		return func(iters int) {
			for i := range iters {
				sinkInt, sinkBool = d.Find(i % n)
			}
		}
	})
	_, _ = sinkInt, sinkBool
}
