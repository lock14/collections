package proptest

import (
	"testing"

	"pgregory.net/rapid"
)

func TestAlgebraSuites(t *testing.T) {
	t.Parallel()

	// String concatenation monoid + length homomorphism to (int, +).
	strGen := rapid.StringMatching(`[a-z]{0,8}`)
	Monoid(t, "StringConcat", AlgebraSpec[string]{
		Gen:           strGen,
		Identity:      func() string { return "" },
		Combine:       func(a, b string) string { return a + b },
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
	CommutativeMonoid(t, "IntAdd", AlgebraSpec[int]{
		Gen:      rapid.IntRange(-100, 100),
		Identity: func() int { return 0 },
		Combine:  func(a, b int) int { return a + b },
		Equal:    func(a, b int) bool { return a == b },
	})

	// Bitmask distributive lattice with Clone purity check.
	DistributiveLattice(t, "Uint64Bitmask", AlgebraSpec[uint64]{
		Gen:      rapid.Uint64Range(0, 0xFFFF),
		Identity: func() uint64 { return 0 },
		Combine:  func(a, b uint64) uint64 { return a | b },
		Equal:    func(a, b uint64) bool { return a == b },
		Clone:    func(v uint64) uint64 { return v },
	}, func(a, b uint64) uint64 { return a & b })
}
