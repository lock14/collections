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
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"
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

// Witness tracks named branch or regime hits across a property test run and
// fails the test if any required event was never observed.
type Witness struct {
	t        testing.TB
	counts   map[string]int
	order    []string
	verified bool
}

// NewWitness registers required event names that must each be observed at least
// once before Verify is called. It also registers a cleanup check so forgetting
// to call Verify fails the test.
func NewWitness(t testing.TB, events ...string) *Witness {
	t.Helper()
	w := &Witness{
		t:      t,
		counts: make(map[string]int, len(events)),
		order:  make([]string, 0, len(events)),
	}
	for _, e := range events {
		if _, exists := w.counts[e]; !exists {
			w.counts[e] = 0
			w.order = append(w.order, e)
		}
	}
	t.Cleanup(func() {
		if !w.verified && !t.Failed() {
			t.Errorf("proptest.Witness: Verify() was never called")
		}
	})
	return w
}

// Hit records one observation of a registered event name. It panics if event
// was not passed to NewWitness so typos fail immediately.
func (w *Witness) Hit(event string) {
	if _, ok := w.counts[event]; !ok {
		panic(fmt.Sprintf("proptest.Witness: unregistered event %q", event))
	}
	w.counts[event]++
}

// Verify logs all event counts and fails the test if any registered event was
// never observed.
func (w *Witness) Verify() {
	w.t.Helper()
	w.verified = true
	if w.t.Failed() {
		return
	}
	var summary strings.Builder
	var missing []string
	for i, e := range w.order {
		if i > 0 {
			summary.WriteByte(' ')
		}
		c := w.counts[e]
		fmt.Fprintf(&summary, "%s=%d", e, c)
		if c == 0 {
			missing = append(missing, e)
		}
	}
	w.t.Logf("[Witness] %s", summary.String())
	if len(missing) > 0 {
		w.t.Fatalf("proptest.Witness: required event(s) never observed: %s", strings.Join(missing, ", "))
	}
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

// CollectSeqPrefix collects at most limit elements from seq using raw yield
// invocation and fails if seq invokes yield again after yield returns false.
func CollectSeqPrefix[T any](seq iter.Seq[T], limit int) []T {
	if limit <= 0 {
		stopped := false
		seq(func(_ T) bool {
			if stopped {
				panic("proptest: iter.Seq invoked yield after returning false")
			}
			stopped = true
			return false
		})
		return nil
	}
	out := make([]T, 0, limit)
	stopped := false
	seq(func(v T) bool {
		if stopped {
			panic("proptest: iter.Seq invoked yield after returning false")
		}
		out = append(out, v)
		if len(out) == limit {
			stopped = true
			return false
		}
		return true
	})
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

// CollectSeq2Prefix collects at most limit key-value pairs from seq using raw
// yield invocation and panics if seq invokes yield after false.
func CollectSeq2Prefix[K, V any](seq iter.Seq2[K, V], limit int) ([]K, []V) {
	if limit <= 0 {
		stopped := false
		seq(func(_ K, _ V) bool {
			if stopped {
				panic("proptest: iter.Seq2 invoked yield after returning false")
			}
			stopped = true
			return false
		})
		return nil, nil
	}
	keys := make([]K, 0, limit)
	vals := make([]V, 0, limit)
	stopped := false
	seq(func(k K, v V) bool {
		if stopped {
			panic("proptest: iter.Seq2 invoked yield after returning false")
		}
		keys = append(keys, k)
		vals = append(vals, v)
		if len(keys) == limit {
			stopped = true
			return false
		}
		return true
	})
	return keys, vals
}

// AssertSeqEarlyBreak verifies that stopping iteration at limit yields the
// exact prefix of expected elements without invoking yield after false.
func AssertSeqEarlyBreak[T comparable](t *rapid.T, label string, seq iter.Seq[T], expected []T, limit int) {
	t.Helper()
	wantLen := max(0, min(limit, len(expected)))
	got := CollectSeqPrefix(seq, limit)
	SliceEqual(t, label, got, expected[:wantLen])
}

// AssertSeq2EarlyBreak verifies that stopping key-value iteration at limit
// yields the exact prefix of expected keys and values without invoking yield
// after false.
func AssertSeq2EarlyBreak[K, V comparable](
	t *rapid.T,
	label string,
	seq iter.Seq2[K, V],
	wantKeys []K,
	wantVals []V,
	limit int,
) {
	t.Helper()
	wantLen := max(0, min(limit, len(wantKeys)))
	gotK, gotV := CollectSeq2Prefix(seq, limit)
	SliceEqual(t, label+" keys", gotK, wantKeys[:wantLen])
	SliceEqual(t, label+" values", gotV, wantVals[:wantLen])
}

// AssertSeqContract verifies iterator repeatability (re-ranging the same
// iter.Seq twice), strict stop-after-false at 0 and 1, and nested simultaneous
// re-entrant iteration. If ordered is true, element order must also match
// across passes; otherwise multiset frequencies must match.
func AssertSeqContract[T comparable](t *rapid.T, label string, seq iter.Seq[T], ordered bool) {
	t.Helper()
	first := CollectSeq(seq)
	second := CollectSeq(seq)
	if ordered {
		SliceEqual(t, label+" repeatable order", second, first)
	} else {
		True(t, label+" repeatable multiset", SameMultiset(first, second))
	}

	// Strict stop on 0 and 1 elements.
	_ = CollectSeqPrefix(seq, 0)
	one := CollectSeqPrefix(seq, 1)
	Equal(t, label+" prefix(1) len", len(one), min(1, len(first)))

	// Nested re-entrant iteration with inner early break.
	outerSeen := 0
	for range seq {
		outerSeen++
		inner := CollectSeqPrefix(seq, 2)
		Equal(t, label+" nested inner len", len(inner), min(2, len(first)))
		if outerSeen == 3 {
			break
		}
	}
	Equal(t, label+" nested outer count", outerSeen, min(3, len(first)))
}

// AssertSeq2Contract verifies repeatability, strict stop-after-false, and
// nested re-entrancy on an iter.Seq2[K, V].
func AssertSeq2Contract[K, V comparable](t *rapid.T, label string, seq iter.Seq2[K, V], ordered bool) {
	t.Helper()
	k1, v1 := CollectSeq2(seq)
	k2, v2 := CollectSeq2(seq)
	if ordered {
		SliceEqual(t, label+" repeatable keys", k2, k1)
		SliceEqual(t, label+" repeatable vals", v2, v1)
	} else {
		Equal(t, label+" repeatable len", len(k2), len(k1))
		m1 := make(map[K]V, len(k1))
		for i := range k1 {
			if _, dup := m1[k1[i]]; dup {
				t.Fatalf("%s: duplicate key %v in first iteration", label, k1[i])
			}
			m1[k1[i]] = v1[i]
		}
		m2 := make(map[K]V, len(k2))
		for i := range k2 {
			if _, dup := m2[k2[i]]; dup {
				t.Fatalf("%s: duplicate key %v in second iteration", label, k2[i])
			}
			m2[k2[i]] = v2[i]
		}
		True(t, label+" repeatable map", maps.Equal(m1, m2))
	}

	_, _ = CollectSeq2Prefix(seq, 0)
	pk, _ := CollectSeq2Prefix(seq, 1)
	Equal(t, label+" prefix(1) len", len(pk), min(1, len(k1)))

	outerSeen := 0
	for range seq {
		outerSeen++
		ik, _ := CollectSeq2Prefix(seq, 2)
		Equal(t, label+" nested inner len", len(ik), min(2, len(k1)))
		if outerSeen == 3 {
			break
		}
	}
	Equal(t, label+" nested outer count", outerSeen, min(3, len(k1)))
}

// SameMultiset reports whether a and b contain identical element frequencies.
func SameMultiset[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	fa := make(map[T]int, len(a))
	for _, x := range a {
		fa[x]++
	}
	fb := make(map[T]int, len(b))
	for _, x := range b {
		fb[x]++
	}
	return maps.Equal(fa, fb)
}

// AssertUnorderedCollectionString verifies that got matches Go slice-style
// formatting "[e1 e2 ...]" for the given unordered elements (assuming formatted
// elements contain no whitespace).
func AssertUnorderedCollectionString[T any](t *rapid.T, label, got string, elems []T) {
	t.Helper()
	if len(elems) == 0 {
		Equal(t, label+" empty String", got, "[]")
		return
	}
	if len(elems) == 1 {
		Equal(t, label+" singleton String", got, fmt.Sprintf("[%v]", elems[0]))
		return
	}
	True(t, label+" String brackets", strings.HasPrefix(got, "[") && strings.HasSuffix(got, "]"))
	inner := strings.TrimSuffix(strings.TrimPrefix(got, "["), "]")
	gotTokens := strings.Split(inner, " ")
	wantTokens := make([]string, len(elems))
	for i, e := range elems {
		wantTokens[i] = fmt.Sprint(e)
	}
	True(t, label+" String token multiset", SameMultiset(gotTokens, wantTokens))
}

// AssertUnorderedMapString verifies that got matches Go map-style formatting
// "map[k1:v1 k2:v2 ...]" for the given unordered map (assuming formatted keys
// and values contain no whitespace).
func AssertUnorderedMapString[K comparable, V any](t *rapid.T, label, got string, model map[K]V) {
	t.Helper()
	if len(model) == 0 {
		Equal(t, label+" empty String", got, "map[]")
		return
	}
	if len(model) == 1 {
		for k, v := range model {
			Equal(t, label+" singleton String", got, fmt.Sprintf("map[%v:%v]", k, v))
		}
		return
	}
	True(t, label+" String map brackets", strings.HasPrefix(got, "map[") && strings.HasSuffix(got, "]"))
	inner := strings.TrimSuffix(strings.TrimPrefix(got, "map["), "]")
	gotTokens := strings.Split(inner, " ")
	wantTokens := make([]string, 0, len(model))
	for k, v := range model {
		wantTokens = append(wantTokens, fmt.Sprintf("%v:%v", k, v))
	}
	True(t, label+" String token multiset", SameMultiset(gotTokens, wantTokens))
}
