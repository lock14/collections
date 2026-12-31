package proptest

import (
	"testing"

	"pgregory.net/rapid"
)

func TestAlgebraSuites(t *testing.T) {
	t.Parallel()

	// String concatenation monoid + length homomorphism to (int, +).
	strGen := rapid.StringMatching(`[a-z]{0,8}`)
	Monoid(t, "StringConcat", AlgebraSpec[string, string]{
		Gen:           strGen,
		Identity:      func() string { return "" },
		Combine:       func(a, b string) string { return a + b },
		Observe:       func(v string) string { return v },
		Equal:         func(a, b string) bool { return a == b },
		CheckInternal: func(_ *rapid.T, _ string) {},
	})
	MonoidHomomorphism(
		t,
		"StringLen",
		strGen,
		func() string { return "" },
		func(a, b string) string { return a + b },
		func() int { return 0 },
		func(a, b int) int { return a + b },
		func(s string) int { return len(s) },
		func(a, b int) bool { return a == b },
	)

	// Integer addition commutative monoid.
	CommutativeMonoid(t, "IntAdd", AlgebraSpec[int, int]{
		Gen:      rapid.IntRange(-100, 100),
		Identity: func() int { return 0 },
		Combine:  func(a, b int) int { return a + b },
		Observe:  func(v int) int { return v },
		Equal:    func(a, b int) bool { return a == b },
	})

	// Bitmask distributive lattice with snapshot purity check.
	DistributiveLattice(t, "Uint64Bitmask", AlgebraSpec[uint64, uint64]{
		Gen:      rapid.Uint64Range(0, 0xFFFF),
		Identity: func() uint64 { return 0 },
		Combine:  func(a, b uint64) uint64 { return a | b },
		Observe:  func(v uint64) uint64 { return v },
		Equal:    func(a, b uint64) bool { return a == b },
	}, func(a, b uint64) uint64 { return a & b })

	// Negative tests proving algebraic suites catch broken laws and input mutation.
	mustFail(t, "Monoid_rejects_non_associative", func(ft *testing.T) {
		Monoid(ft, "IntSub", AlgebraSpec[int, int]{
			Gen:      rapid.IntRange(-50, 50),
			Identity: func() int { return 0 },
			Combine:  func(a, b int) int { return a - b },
			Observe:  func(v int) int { return v },
			Equal:    func(a, b int) bool { return a == b },
		})
	})
	mustFail(t, "Monoid_rejects_bad_identity", func(ft *testing.T) {
		Monoid(ft, "IntAddBadID", AlgebraSpec[int, int]{
			Gen:      rapid.IntRange(-50, 50),
			Identity: func() int { return 1 },
			Combine:  func(a, b int) int { return a + b },
			Observe:  func(v int) int { return v },
			Equal:    func(a, b int) bool { return a == b },
		})
	})
	mustFail(t, "CommutativeMonoid_rejects_non_commutative", func(ft *testing.T) {
		CommutativeMonoid(ft, "StrConcat", AlgebraSpec[string, string]{
			Gen:      strGen,
			Identity: func() string { return "" },
			Combine:  func(a, b string) string { return a + b },
			Observe:  func(v string) string { return v },
			Equal:    func(a, b string) bool { return a == b },
		})
	})
	mustFail(t, "JoinSemilattice_rejects_non_idempotent", func(ft *testing.T) {
		JoinSemilattice(ft, "IntAdd", AlgebraSpec[int, int]{
			Gen:      rapid.IntRange(-50, 50),
			Identity: func() int { return 0 },
			Combine:  func(a, b int) int { return a + b },
			Observe:  func(v int) int { return v },
			Equal:    func(a, b int) bool { return a == b },
		})
	})
	mustFail(t, "DistributiveLattice_rejects_non_distributive_meet", func(ft *testing.T) {
		DistributiveLattice(ft, "BadMeet", AlgebraSpec[uint64, uint64]{
			Gen:      rapid.Uint64Range(0, 0xFF),
			Identity: func() uint64 { return 0 },
			Combine:  func(a, b uint64) uint64 { return a | b },
			Observe:  func(v uint64) uint64 { return v },
			Equal:    func(a, b uint64) bool { return a == b },
		}, func(a, b uint64) uint64 { return a ^ b })
	})
	mustFail(t, "Monoid_rejects_input_mutation", func(ft *testing.T) {
		Monoid(ft, "MutatingSlice", AlgebraSpec[[]int, []int]{
			Gen: rapid.Custom(func(t *rapid.T) []int {
				return []int{rapid.IntRange(0, 10).Draw(t, "x")}
			}),
			Identity: func() []int { return []int{0} },
			Combine: func(a, b []int) []int {
				a[0] |= b[0]
				return a
			},
			Observe: func(v []int) []int { return append([]int(nil), v...) },
			Equal: func(a, b []int) bool {
				return len(a) == len(b) && (len(a) == 0 || a[0] == b[0])
			},
		})
	})
	mustFail(t, "MonoidHomomorphism_rejects_bad_identity", func(ft *testing.T) {
		MonoidHomomorphism(
			ft,
			"BadID",
			strGen,
			func() string { return "" },
			func(a, b string) string { return a + b },
			func() int { return 1 },
			func(a, b int) int { return a + b },
			func(s string) int { return len(s) },
			func(a, b int) bool { return a == b },
		)
	})
	mustFail(t, "MonoidHomomorphism_rejects_bad_combine", func(ft *testing.T) {
		MonoidHomomorphism(
			ft,
			"BadCombine",
			strGen,
			func() string { return "" },
			func(a, b string) string { return a + b },
			func() int { return 0 },
			func(a, b int) int { return a * b },
			func(s string) int { return len(s) },
			func(a, b int) bool { return a == b },
		)
	})
}
