// Package proptest provides declarative property-based testing suites and
// assertion helpers built on pgregory.net/rapid for collections in this
// repository.
//
// Each suite maps directly to a generic interface in package collections and
// runs every mathematical law as a named subtest so go test -v reads like a
// specification. White-box packages can attach a CheckInternal callback to
// verify private structural invariants after every state-machine step.
package proptest

import (
	"iter"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// Check runs prop as a named subtest backed by rapid.Check. Subtests are not
// marked parallel because rapid.Generator instances shared via Spec structs are
// not safe for concurrent use; parallelism happens at the top-level Test* and
// package level.
func Check(t *testing.T, name string, prop func(t *rapid.T)) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		rapid.Check(t, prop)
	})
}

// Equal fails the test if got does not equal want.
func Equal[T comparable](t *rapid.T, label string, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: got %v, want %v", label, got, want)
	}
}

// SliceEqual fails the test if got and want do not have identical elements.
func SliceEqual[T comparable](t *rapid.T, label string, got, want []T) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("%s: got %v, want %v", label, got, want)
	}
}

// EqualFunc fails the test if eq(got, want) returns false.
func EqualFunc[T any](t *rapid.T, label string, got, want T, eq func(T, T) bool) {
	t.Helper()
	if !eq(got, want) {
		t.Fatalf("%s: got %v, want %v", label, got, want)
	}
}

// True fails the test if cond is false.
func True(t *rapid.T, label string, cond bool) {
	t.Helper()
	if !cond {
		t.Fatalf("%s: expected true, got false", label)
	}
}

// False fails the test if cond is true.
func False(t *rapid.T, label string, cond bool) {
	t.Helper()
	if cond {
		t.Fatalf("%s: expected false, got true", label)
	}
}

// Panics fails the test if fn returns normally without panicking.
func Panics(t *rapid.T, label string, fn func()) {
	t.Helper()
	panicked := false
	func() {
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		fn()
	}()
	if !panicked {
		t.Fatalf("%s: expected panic, got none", label)
	}
}

// CollectSeq collects all elements yielded by seq into a slice.
func CollectSeq[T any](seq iter.Seq[T]) []T {
	var out []T
	for v := range seq {
		out = append(out, v)
	}
	return out
}

// CollectSeqPrefix collects at most limit elements from seq to verify early
// iterator termination when yield returns false.
func CollectSeqPrefix[T any](seq iter.Seq[T], limit int) []T {
	if limit <= 0 {
		for range seq {
			break
		}
		return nil
	}
	out := make([]T, 0, limit)
	for v := range seq {
		out = append(out, v)
		if len(out) == limit {
			break
		}
	}
	return out
}

// CollectSeq2 collects all key-value pairs yielded by seq into parallel slices.
func CollectSeq2[K, V any](seq iter.Seq2[K, V]) ([]K, []V) {
	var keys []K
	var vals []V
	for k, v := range seq {
		keys = append(keys, k)
		vals = append(vals, v)
	}
	return keys, vals
}

// CollectSeq2Prefix collects at most limit key-value pairs from seq to verify
// early iterator termination when yield returns false.
func CollectSeq2Prefix[K, V any](seq iter.Seq2[K, V], limit int) ([]K, []V) {
	if limit <= 0 {
		for range seq {
			break
		}
		return nil, nil
	}
	keys := make([]K, 0, limit)
	vals := make([]V, 0, limit)
	for k, v := range seq {
		keys = append(keys, k)
		vals = append(vals, v)
		if len(keys) == limit {
			break
		}
	}
	return keys, vals
}

// AssertSeqEarlyBreak verifies that stopping iteration at limit yields the
// exact prefix of expected elements.
func AssertSeqEarlyBreak[T comparable](t *rapid.T, label string, seq iter.Seq[T], expected []T, limit int) {
	t.Helper()
	wantLen := limit
	if wantLen < 0 {
		wantLen = 0
	}
	if wantLen > len(expected) {
		wantLen = len(expected)
	}
	got := CollectSeqPrefix(seq, limit)
	SliceEqual(t, label, got, expected[:wantLen])
}

// AssertSeq2EarlyBreak verifies that stopping key-value iteration at limit
// yields the exact prefix of expected keys and values.
func AssertSeq2EarlyBreak[K, V comparable](
	t *rapid.T,
	label string,
	seq iter.Seq2[K, V],
	wantKeys []K,
	wantVals []V,
	limit int,
) {
	t.Helper()
	wantLen := limit
	if wantLen < 0 {
		wantLen = 0
	}
	if wantLen > len(wantKeys) {
		wantLen = len(wantKeys)
	}
	gotK, gotV := CollectSeq2Prefix(seq, limit)
	SliceEqual(t, label+" keys", gotK, wantKeys[:wantLen])
	SliceEqual(t, label+" values", gotV, wantVals[:wantLen])
}
