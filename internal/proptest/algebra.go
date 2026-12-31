package proptest

import (
	"testing"

	"pgregory.net/rapid"
)

// AlgebraSpec configures algebraic-law property suites for a binary operation
// and its identity element. Combine must be pure and must not mutate inputs.
// Observe must return an independent snapshot S (not aliasing internal mutable
// state of T) so law and non-mutation checks cannot rely on the SUT's own
// Clone or equality methods.
type AlgebraSpec[T, S any] struct {
	// Gen generates values for the law checks.
	Gen *rapid.Generator[T]
	// Identity returns a fresh identity element.
	Identity func() T
	// Combine applies the binary operation without mutating a or b.
	Combine func(a, b T) T
	// Observe extracts an independent snapshot of v for equality and
	// non-mutation assertions.
	Observe func(v T) S
	// Equal reports semantic equality between two snapshots.
	Equal func(a, b S) bool
	// CheckInternal optionally verifies white-box invariants on results.
	CheckInternal func(t *rapid.T, v T)
}

func checkAlgebraInternal[T, S any](t *rapid.T, spec AlgebraSpec[T, S], vals ...T) {
	t.Helper()
	if spec.CheckInternal == nil {
		return
	}
	for _, v := range vals {
		spec.CheckInternal(t, v)
	}
}

func applyPure[T, S any](t *rapid.T, label string, spec AlgebraSpec[T, S], op func(T, T) T, a, b T) T {
	t.Helper()
	snapA := spec.Observe(a)
	snapB := spec.Observe(b)
	res := op(a, b)
	checkAlgebraInternal(t, spec, res)
	EqualFunc(t, label+" must not mutate left input", spec.Observe(a), snapA, spec.Equal)
	EqualFunc(t, label+" must not mutate right input", spec.Observe(b), snapB, spec.Equal)
	return res
}

// Monoid verifies associativity and left/right identity laws for spec.
func Monoid[T, S any](t *testing.T, name string, spec AlgebraSpec[T, S]) {
	t.Helper()

	Check(t, name+"/Monoid/Associativity", func(t *rapid.T) {
		a := spec.Gen.Draw(t, "a")
		b := spec.Gen.Draw(t, "b")
		c := spec.Gen.Draw(t, "c")
		ab := applyPure(t, "Combine(a,b)", spec, spec.Combine, a, b)
		bc := applyPure(t, "Combine(b,c)", spec, spec.Combine, b, c)
		lhs := applyPure(t, "Combine(ab,c)", spec, spec.Combine, ab, c)
		rhs := applyPure(t, "Combine(a,bc)", spec, spec.Combine, a, bc)
		EqualFunc(t, "(a*b)*c == a*(b*c)", spec.Observe(lhs), spec.Observe(rhs), spec.Equal)
	})

	Check(t, name+"/Monoid/Left_and_Right_Identity", func(t *rapid.T) {
		a := spec.Gen.Draw(t, "a")
		id := spec.Identity()
		checkAlgebraInternal(t, spec, id)
		left := applyPure(t, "Combine(e,a)", spec, spec.Combine, id, a)
		right := applyPure(t, "Combine(a,e)", spec, spec.Combine, a, id)
		EqualFunc(t, "e*a == a", spec.Observe(left), spec.Observe(a), spec.Equal)
		EqualFunc(t, "a*e == a", spec.Observe(right), spec.Observe(a), spec.Equal)
	})
}

// CommutativeMonoid verifies the Monoid laws plus commutativity.
func CommutativeMonoid[T, S any](t *testing.T, name string, spec AlgebraSpec[T, S]) {
	t.Helper()
	Monoid(t, name, spec)

	Check(t, name+"/CommutativeMonoid/Commutativity", func(t *rapid.T) {
		a := spec.Gen.Draw(t, "a")
		b := spec.Gen.Draw(t, "b")
		ab := applyPure(t, "Combine(a,b)", spec, spec.Combine, a, b)
		ba := applyPure(t, "Combine(b,a)", spec, spec.Combine, b, a)
		EqualFunc(t, "a*b == b*a", spec.Observe(ab), spec.Observe(ba), spec.Equal)
	})
}

// JoinSemilattice verifies the CommutativeMonoid laws plus idempotence,
// absorption, and monotonicity of the induced partial order.
func JoinSemilattice[T, S any](t *testing.T, name string, spec AlgebraSpec[T, S]) {
	t.Helper()
	CommutativeMonoid(t, name, spec)

	le := func(x, y T) bool {
		return spec.Equal(spec.Observe(spec.Combine(x, y)), spec.Observe(y))
	}

	Check(t, name+"/JoinSemilattice/Idempotence", func(t *rapid.T) {
		a := spec.Gen.Draw(t, "a")
		aa := applyPure(t, "Combine(a,a)", spec, spec.Combine, a, a)
		EqualFunc(t, "a|a == a", spec.Observe(aa), spec.Observe(a), spec.Equal)
	})

	Check(t, name+"/JoinSemilattice/Absorption_and_Monotonicity", func(t *rapid.T) {
		a := spec.Gen.Draw(t, "a")
		b := spec.Gen.Draw(t, "b")
		d := spec.Gen.Draw(t, "d")
		ab := applyPure(t, "Combine(a,b)", spec, spec.Combine, a, b)
		id := spec.Identity()
		ee := applyPure(t, "Combine(e,e)", spec, spec.Combine, id, id)
		EqualFunc(t, "e|e == e", spec.Observe(ee), spec.Observe(id), spec.Equal)
		EqualFunc(t, "a|(a|b) == a|b", spec.Observe(applyPure(t, "Combine(a,ab)", spec, spec.Combine, a, ab)), spec.Observe(ab), spec.Equal)
		EqualFunc(t, "b|(a|b) == a|b", spec.Observe(applyPure(t, "Combine(b,ab)", spec, spec.Combine, b, ab)), spec.Observe(ab), spec.Equal)
		c := applyPure(t, "Combine(ab,d)", spec, spec.Combine, ab, d)
		True(t, "a <= c", le(a, c))
		True(t, "b <= c", le(b, c))
		True(t, "a|b <= c", le(ab, c))
	})
}

// DistributiveLattice verifies JoinSemilattice laws on joinSpec, meet
// associativity/commutativity/idempotence, absorption, and distributivity.
func DistributiveLattice[T, S any](t *testing.T, name string, joinSpec AlgebraSpec[T, S], meet func(a, b T) T) {
	t.Helper()
	JoinSemilattice(t, name, joinSpec)
	join := joinSpec.Combine

	Check(t, name+"/DistributiveLattice/Meet_ACI", func(t *rapid.T) {
		a := joinSpec.Gen.Draw(t, "a")
		b := joinSpec.Gen.Draw(t, "b")
		c := joinSpec.Gen.Draw(t, "c")
		ab := applyPure(t, "meet(a,b)", joinSpec, meet, a, b)
		bc := applyPure(t, "meet(b,c)", joinSpec, meet, b, c)
		lhs := applyPure(t, "meet(ab,c)", joinSpec, meet, ab, c)
		rhs := applyPure(t, "meet(a,bc)", joinSpec, meet, a, bc)
		ba := applyPure(t, "meet(b,a)", joinSpec, meet, b, a)
		aa := applyPure(t, "meet(a,a)", joinSpec, meet, a, a)
		EqualFunc(t, "(a&b)&c == a&(b&c)", joinSpec.Observe(lhs), joinSpec.Observe(rhs), joinSpec.Equal)
		EqualFunc(t, "a&b == b&a", joinSpec.Observe(ab), joinSpec.Observe(ba), joinSpec.Equal)
		EqualFunc(t, "a&a == a", joinSpec.Observe(aa), joinSpec.Observe(a), joinSpec.Equal)
	})

	Check(t, name+"/DistributiveLattice/Absorption", func(t *rapid.T) {
		a := joinSpec.Gen.Draw(t, "a")
		b := joinSpec.Gen.Draw(t, "b")
		mab := applyPure(t, "meet(a,b)", joinSpec, meet, a, b)
		jab := applyPure(t, "join(a,b)", joinSpec, join, a, b)
		jm := applyPure(t, "join(a,mab)", joinSpec, join, a, mab)
		mj := applyPure(t, "meet(a,jab)", joinSpec, meet, a, jab)
		EqualFunc(t, "a|(a&b) == a", joinSpec.Observe(jm), joinSpec.Observe(a), joinSpec.Equal)
		EqualFunc(t, "a&(a|b) == a", joinSpec.Observe(mj), joinSpec.Observe(a), joinSpec.Equal)
	})

	Check(t, name+"/DistributiveLattice/Distributivity", func(t *rapid.T) {
		a := joinSpec.Gen.Draw(t, "a")
		b := joinSpec.Gen.Draw(t, "b")
		c := joinSpec.Gen.Draw(t, "c")
		mbc := applyPure(t, "meet(b,c)", joinSpec, meet, b, c)
		jL := applyPure(t, "join(a,mbc)", joinSpec, join, a, mbc)
		jab := applyPure(t, "join(a,b)", joinSpec, join, a, b)
		jac := applyPure(t, "join(a,c)", joinSpec, join, a, c)
		jR := applyPure(t, "meet(jab,jac)", joinSpec, meet, jab, jac)

		jbc := applyPure(t, "join(b,c)", joinSpec, join, b, c)
		mL := applyPure(t, "meet(a,jbc)", joinSpec, meet, a, jbc)
		mab := applyPure(t, "meet(a,b)", joinSpec, meet, a, b)
		mac := applyPure(t, "meet(a,c)", joinSpec, meet, a, c)
		mR := applyPure(t, "join(mab,mac)", joinSpec, join, mab, mac)
		EqualFunc(t, "a|(b&c) == (a|b)&(a|c)", joinSpec.Observe(jL), joinSpec.Observe(jR), joinSpec.Equal)
		EqualFunc(t, "a&(b|c) == (a&b)|(a&c)", joinSpec.Observe(mL), joinSpec.Observe(mR), joinSpec.Equal)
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

	if got, want := f(idA()), idB(); !eqB(got, want) {
		t.Fatalf("%s/Homomorphism/Identity: got %v, want %v", name, got, want)
	}
	Check(t, name+"/Homomorphism/Combine", func(t *rapid.T) {
		x := genA.Draw(t, "x")
		y := genA.Draw(t, "y")
		EqualFunc(t, "f(x*y) == f(x)*f(y)", f(opA(x, y)), opB(f(x), f(y)), eqB)
	})
}
