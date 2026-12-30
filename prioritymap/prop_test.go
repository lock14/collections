package prioritymap

import (
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func assertPriorityMapInvariants[K comparable, P comparable](t *rapid.T, p *PriorityMap[K, P]) {
	t.Helper()
	proptest.True(t, "bulk flags quiescent", !p.inBulk && !p.selfIter)
	proptest.Equal(t, "len(entries) == len(index)", len(p.entries), len(p.index))

	for i, e := range p.entries {
		idx, ok := p.index[e.key]
		proptest.True(t, "entry key present in index", ok)
		proptest.Equal(t, "index bijection", idx, i)
		if i > 0 {
			parent := (i - 1) >> 1
			proptest.True(t, "parent <= child", p.cmp(p.entries[parent].priority, e.priority) <= 0)
		}
	}

	var zero entry[K, P]
	full := p.entries[:cap(p.entries)]
	for i := len(p.entries); i < len(full); i++ {
		proptest.Equal(t, "spare slot zeroed", full[i], zero)
	}
}

func TestPriorityMap_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "PriorityMap/Stateful_model_and_bijection", func(t *rapid.T) {
		p := New[int, int]()
		model := make(map[int]int)
		assertPriorityMapInvariants(t, p)

		steps := rapid.IntRange(0, 120).Draw(t, "steps")
		for range steps {
			op := rapid.IntRange(0, 5).Draw(t, "op")
			switch op {
			case 0, 1: // Set / update
				k := rapid.IntRange(0, 30).Draw(t, "k")
				pr := rapid.IntRange(-50, 50).Draw(t, "pr")
				p.Set(k, pr)
				model[k] = pr
			case 2: // Delete
				k := rapid.IntRange(0, 30).Draw(t, "k")
				p.Delete(k)
				delete(model, k)
			case 3: // Pop
				k, pr, ok := p.Pop()
				if len(model) == 0 {
					proptest.True(t, "Pop empty", !ok)
				} else {
					proptest.True(t, "Pop non-empty", ok)
					mpr, exists := model[k]
					proptest.True(t, "popped key in model", exists)
					proptest.Equal(t, "popped priority matches", pr, mpr)
					for _, other := range model {
						proptest.True(t, "popped is minimum", pr <= other)
					}
					delete(model, k)
				}
			case 4: // Peek & Get
				k := rapid.IntRange(0, 30).Draw(t, "k")
				pr, ok := p.Get(k)
				mpr, mOk := model[k]
				proptest.Equal(t, "Get ok matches", ok, mOk)
				proptest.Equal(t, "Get value matches", pr, mpr)
				proptest.Equal(t, "Has matches", p.Has(k), mOk)
				_, ppr, pOk := p.Peek()
				proptest.Equal(t, "Peek ok matches", pOk, len(model) > 0)
				if pOk {
					for _, other := range model {
						proptest.True(t, "Peek is minimum", ppr <= other)
					}
				}
			case 5: // Clear (rare)
				if rapid.IntRange(0, 12).Draw(t, "clearChance") == 0 {
					p.Clear()
					clear(model)
				}
			}
			proptest.Equal(t, "Len matches model", p.Len(), len(model))
			assertPriorityMapInvariants(t, p)
		}
	})
}

func TestPriorityMap_Complexity(t *testing.T) {
	const n = 2048
	p := New[int, int](WithCapacity(n))
	for i := range n {
		p.Set(i, i)
	}

	if allocs := testing.AllocsPerRun(200, func() {
		_, _ = p.Get(n / 2)
	}); allocs != 0 {
		t.Fatalf("Get allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		_ = p.Has(n / 2)
	}); allocs != 0 {
		t.Fatalf("Has allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		_, _, _ = p.Peek()
	}); allocs != 0 {
		t.Fatalf("Peek allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		for range p.All() {
			break
		}
	}); allocs != 0 {
		t.Fatalf("All early break allocated %.2f allocs/op, want 0", allocs)
	}
	i := 0
	if allocs := testing.AllocsPerRun(200, func() {
		p.Set(i%n, (i*17)%n)
		i++
	}); allocs != 0 {
		t.Fatalf("Set update allocated %.2f allocs/op, want 0", allocs)
	}
}

func TestPriorityMap_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	proptest.AssertBigO(t, "PriorityMap.PushPop", proptest.BigOLogN, []int{1024, 4096, 16384, 65536}, func(n int) func(iters int) {
		p := New[int, int](WithCapacity(n))
		for i := range n {
			p.Set(i, i)
		}
		return func(iters int) {
			for i := range iters {
				k, _, _ := p.Pop()
				p.Set(k, (i*97)%n)
			}
		}
	})
}
