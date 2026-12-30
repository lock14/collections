package proptest

import (
	"testing"

	"pgregory.net/rapid"
)

// AlgebraSpec configures algebraic-law property suites for a binary operation
// and its identity element. Combine must be pure and must not mutate inputs.
type AlgebraSpec[T any] struct {
	// Gen generates values for the law checks.
	Gen *rapid.Generator[T]
	// Identity returns a fresh identity element.
	Identity func() T
	// Combine applies the binary operation without mutating a or b.
	Combine func(a, b T) T
	// Equal reports semantic equality between two elements.
	Equal func(a, b T) bool
	// CheckInternal optionally verifies white-box invariants on results.
	CheckInternal func(t *rapid.T, v T)
}

func checkAlgebraInternal[T any](t *rapid.T, spec AlgebraSpec[T], vals ...T) {
	t.Helper()
	if spec.CheckInternal == nil {
		return
	}
	for _, v := range vals {
		spec.CheckInternal(t, v)
	}
}

// Monoid verifies associativity and left/right identity laws for spec.
func Monoid[T any](t *testing.T, name string, spec AlgebraSpec[T]) {
	t.Helper()

	Check(t, name+"/Monoid/Associativity", func(t *rapid.T) {
		a := spec.Gen.Draw(t, "a")
		b := spec.Gen.Draw(t, "b")
		c := spec.Gen.Draw(t, "c")
		lhs := spec.Combine(spec.Combine(a, b), c)
		rhs := spec.Combine(a, spec.Combine(b, c))
		checkAlgebraInternal(t, spec, lhs, rhs)
		EqualFunc(t, "(a*b)*c == a*(b*c)", lhs, rhs, spec.Equal)
	})

	Check(t, name+"/Monoid/Left_and_Right_Identity", func(t *rapid.T) {
		a := spec.Gen.Draw(t, "a")
		left := spec.Combine(spec.Identity(), a)
		right := spec.Combine(a, spec.Identity())
		checkAlgebraInternal(t, spec, left, right)
		EqualFunc(t, "e*a == a", left, a, spec.Equal)
		EqualFunc(t, "a*e == a", right, a, spec.Equal)
	})
}

// CommutativeMonoid verifies the Monoid laws plus commutativity.
func CommutativeMonoid[T any](t *testing.T, name string, spec AlgebraSpec[T]) {
	t.Helper()
	Monoid(t, name, spec)

	Check(t, name+"/CommutativeMonoid/Commutativity", func(t *rapid.T) {
		a := spec.Gen.Draw(t, "a")
		b := spec.Gen.Draw(t, "b")
		ab := spec.Combine(a, b)
		ba := spec.Combine(b, a)
		checkAlgebraInternal(t, spec, ab, ba)
		EqualFunc(t, "a*b == b*a", ab, ba, spec.Equal)
	})
}

// JoinSemilattice verifies the CommutativeMonoid laws plus idempotence,
// absorption, and monotonicity of the induced partial order.
func JoinSemilattice[T any](t *testing.T, name string, spec AlgebraSpec[T]) {
	t.Helper()
	CommutativeMonoid(t, name, spec)

	le := func(x, y T) bool {
		return spec.Equal(spec.Combine(x, y), y)
	}

	Check(t, name+"/JoinSemilattice/Idempotence", func(t *rapid.T) {
		a := spec.Gen.Draw(t, "a")
		aa := spec.Combine(a, a)
		checkAlgebraInternal(t, spec, aa)
		EqualFunc(t, "a|a == a", aa, a, spec.Equal)
	})

	Check(t, name+"/JoinSemilattice/Absorption_and_Monotonicity", func(t *rapid.T) {
		a := spec.Gen.Draw(t, "a")
		b := spec.Gen.Draw(t, "b")
		d := spec.Gen.Draw(t, "d")
		ab := spec.Combine(a, b)
		ee := spec.Combine(spec.Identity(), spec.Identity())
		checkAlgebraInternal(t, spec, ab, ee)
		EqualFunc(t, "e|e == e", ee, spec.Identity(), spec.Equal)
		EqualFunc(t, "a|(a|b) == a|b", spec.Combine(a, ab), ab, spec.Equal)
		EqualFunc(t, "b|(a|b) == a|b", spec.Combine(b, ab), ab, spec.Equal)
		c := spec.Combine(ab, d)
		True(t, "a <= c", le(a, c))
		True(t, "b <= c", le(b, c))
		True(t, "a|b <= c", le(ab, c))
	})
}

// DistributiveLattice verifies JoinSemilattice laws on joinSpec, meet
// associativity/commutativity/idempotence, absorption, and distributivity.
func DistributiveLattice[T any](t *testing.T, name string, joinSpec AlgebraSpec[T], meet func(a, b T) T) {
	t.Helper()
	JoinSemilattice(t, name, joinSpec)
	join := joinSpec.Combine

	Check(t, name+"/DistributiveLattice/Meet_ACI", func(t *rapid.T) {
		a := joinSpec.Gen.Draw(t, "a")
		b := joinSpec.Gen.Draw(t, "b")
		c := joinSpec.Gen.Draw(t, "c")
		lhs := meet(meet(a, b), c)
		rhs := meet(a, meet(b, c))
		checkAlgebraInternal(t, joinSpec, lhs, rhs)
		EqualFunc(t, "(a&b)&c == a&(b&c)", lhs, rhs, joinSpec.Equal)
		EqualFunc(t, "a&b == b&a", meet(a, b), meet(b, a), joinSpec.Equal)
		EqualFunc(t, "a&a == a", meet(a, a), a, joinSpec.Equal)
	})

	Check(t, name+"/DistributiveLattice/Absorption", func(t *rapid.T) {
		a := joinSpec.Gen.Draw(t, "a")
		b := joinSpec.Gen.Draw(t, "b")
		jm := join(a, meet(a, b))
		mj := meet(a, join(a, b))
		checkAlgebraInternal(t, joinSpec, jm, mj)
		EqualFunc(t, "a|(a&b) == a", jm, a, joinSpec.Equal)
		EqualFunc(t, "a&(a|b) == a", mj, a, joinSpec.Equal)
	})

	Check(t, name+"/DistributiveLattice/Distributivity", func(t *rapid.T) {
		a := joinSpec.Gen.Draw(t, "a")
		b := joinSpec.Gen.Draw(t, "b")
		c := joinSpec.Gen.Draw(t, "c")
		jL := join(a, meet(b, c))
		jR := meet(join(a, b), join(a, c))
		mL := meet(a, join(b, c))
		mR := join(meet(a, b), meet(a, c))
		checkAlgebraInternal(t, joinSpec, jL, jR, mL, mR)
		EqualFunc(t, "a|(b&c) == (a|b)&(a|c)", jL, jR, joinSpec.Equal)
		EqualFunc(t, "a&(b|c) == (a&b)|(a&c)", mL, mR, joinSpec.Equal)
	})
}

// MonoidHomomorphism verifies that f preserves identity and binary combine:
// f(idA()) == idB() and f(opA(x, y)) == opB(f(x), f(y)).
func MonoidHomomorphism[A, B any](
	t *testing.T,
	name string,
	genA *rapid.Generator[A],
	idA func() A,
	opA func(A, A) A,
	idB func() B,
	opB func(B, B) B,
	f func(A) B,
	eqB func(B, B) bool,
) {
	t.Helper()

	Check(t, name+"/Homomorphism/Identity_and_Combine", func(t *rapid.T) {
		EqualFunc(t, "f(idA) == idB", f(idA()), idB(), eqB)
		x := genA.Draw(t, "x")
		y := genA.Draw(t, "y")
		EqualFunc(t, "f(x*y) == f(x)*f(y)", f(opA(x, y)), opB(f(x), f(y)), eqB)
	})
}
