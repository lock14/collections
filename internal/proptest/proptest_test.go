package proptest

import (
	"iter"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

func mustFail(t *testing.T, name string, fn func(t *testing.T)) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		t.Helper()
		t.Cleanup(func() {
			matches, _ := filepath.Glob(filepath.Join("testdata", "rapid", "ExpectFail_"+name+"*"))
			for _, m := range matches {
				_ = os.RemoveAll(m)
			}
			_ = os.Remove(filepath.Join("testdata", "rapid"))
			_ = os.Remove("testdata")
		})
		ok := testing.RunTests(func(_, _ string) (bool, error) { return true, nil }, []testing.InternalTest{
			{Name: "ExpectFail_" + name, F: fn},
		})
		if ok {
			t.Fatalf("%s: expected failure on invalid input, got pass", name)
		}
	})
}

func mustFailRapid(t *testing.T, name string, fn func(t *rapid.T)) {
	t.Helper()
	mustFail(t, name, func(ft *testing.T) {
		rapid.Check(ft, fn)
	})
}

func TestCollectSeqAndPrefix(t *testing.T) {
	t.Parallel()
	src := slices.Values([]int{10, 20, 30, 40})

	if got := CollectSeq(src); !slices.Equal(got, []int{10, 20, 30, 40}) {
		t.Fatalf("CollectSeq = %v, want [10 20 30 40]", got)
	}

	cases := []struct {
		name  string
		limit int
		want  []int
	}{
		{name: "zero limit", limit: 0, want: nil},
		{name: "negative limit", limit: -3, want: nil},
		{name: "partial limit", limit: 2, want: []int{10, 20}},
		{name: "exceeds length", limit: 10, want: []int{10, 20, 30, 40}},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := CollectSeqPrefix(src, tc.limit); !slices.Equal(got, tc.want) {
				t.Errorf("CollectSeqPrefix(%d) = %v, want %v", tc.limit, got, tc.want)
			}
		})
	}

	t.Run("panics when iter.Seq ignores yield false", func(t *testing.T) {
		t.Parallel()
		buggy := iter.Seq[int](func(yield func(int) bool) {
			_ = yield(1)
			_ = yield(2)
		})
		for _, limit := range []int{0, 1} {
			func() {
				defer func() {
					if r := recover(); r == nil {
						t.Errorf("limit=%d: expected panic on buggy iter.Seq", limit)
					}
				}()
				_ = CollectSeqPrefix(buggy, limit)
			}()
		}
	})
}

func TestCollectSeq2AndPrefix(t *testing.T) {
	t.Parallel()
	src := iter.Seq2[string, int](func(yield func(string, int) bool) {
		for _, kv := range []struct {
			k string
			v int
		}{{"a", 1}, {"b", 2}, {"c", 3}} {
			if !yield(kv.k, kv.v) {
				return
			}
		}
	})

	ks, vs := CollectSeq2(src)
	if !slices.Equal(ks, []string{"a", "b", "c"}) || !slices.Equal(vs, []int{1, 2, 3}) {
		t.Fatalf("CollectSeq2 = (%v, %v)", ks, vs)
	}

	cases := []struct {
		name  string
		limit int
		wantK []string
		wantV []int
	}{
		{name: "zero limit", limit: 0, wantK: nil, wantV: nil},
		{name: "partial limit", limit: 2, wantK: []string{"a", "b"}, wantV: []int{1, 2}},
		{name: "exceeds length", limit: 9, wantK: []string{"a", "b", "c"}, wantV: []int{1, 2, 3}},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			gotK, gotV := CollectSeq2Prefix(src, tc.limit)
			if !slices.Equal(gotK, tc.wantK) || !slices.Equal(gotV, tc.wantV) {
				t.Errorf("CollectSeq2Prefix(%d) = (%v, %v), want (%v, %v)", tc.limit, gotK, gotV, tc.wantK, tc.wantV)
			}
		})
	}

	t.Run("panics when iter.Seq2 ignores yield false", func(t *testing.T) {
		t.Parallel()
		buggy := iter.Seq2[int, int](func(yield func(int, int) bool) {
			_ = yield(1, 1)
			_ = yield(2, 2)
		})
		for _, limit := range []int{0, 1} {
			func() {
				defer func() {
					if r := recover(); r == nil {
						t.Errorf("limit=%d: expected panic on buggy iter.Seq2", limit)
					}
				}()
				_, _ = CollectSeq2Prefix(buggy, limit)
			}()
		}
	})
}

func TestSameMultiset(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		a, b []int
		want bool
	}{
		{name: "both empty", a: nil, b: []int{}, want: true},
		{name: "different lengths", a: []int{1}, b: []int{1, 1}, want: false},
		{name: "same frequencies", a: []int{1, 2, 1}, b: []int{2, 1, 1}, want: true},
		{name: "different frequencies", a: []int{1, 2, 2}, b: []int{1, 1, 2}, want: false},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := SameMultiset(tc.a, tc.b); got != tc.want {
				t.Errorf("SameMultiset(%v, %v) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestAssertionsAndContracts(t *testing.T) {
	t.Parallel()

	seq := slices.Values([]int{1, 2, 3, 4})
	seq2 := iter.Seq2[string, int](func(yield func(string, int) bool) {
		for _, kv := range []struct {
			k string
			v int
		}{{"a", 1}, {"b", 2}, {"c", 3}, {"d", 4}} {
			if !yield(kv.k, kv.v) {
				return
			}
		}
	})

	rapid.Check(t, func(t *rapid.T) {
		Equal(t, "Equal", 1, 1)
		SliceEqual(t, "SliceEqual", []int{1, 2}, []int{1, 2})
		EqualFunc(t, "EqualFunc", []int{1, 2}, []int{1, 2}, slices.Equal[[]int])
		True(t, "True", true)
		False(t, "False", false)
		Panics(t, "Panics", func() { panic("expected") })

		AssertSeqContract(t, "ordered seq", seq, true)
		AssertSeqContract(t, "unordered seq", seq, false)
		AssertSeqEarlyBreak(t, "seq break", seq, []int{1, 2, 3, 4}, 2)

		AssertSeq2Contract(t, "ordered seq2", seq2, true)
		AssertSeq2Contract(t, "unordered seq2", seq2, false)
		AssertSeq2EarlyBreak(t, "seq2 break", seq2, []string{"a", "b", "c", "d"}, []int{1, 2, 3, 4}, 2)

		AssertUnorderedCollectionString(t, "empty", "[]", []int(nil))
		AssertUnorderedCollectionString(t, "single", "[7]", []int{7})
		AssertUnorderedCollectionString(t, "multi", "[2 1]", []int{1, 2})

		AssertUnorderedMapString(t, "empty", "map[]", map[string]int{})
		AssertUnorderedMapString(t, "single", "map[a:1]", map[string]int{"a": 1})
		AssertUnorderedMapString(t, "multi", "map[b:2 a:1]", map[string]int{"a": 1, "b": 2})
		_ = rapid.Bool().Draw(t, "tick")
	})

	// Negative tests proving every assertion helper actually fails on invalid inputs.
	mustFailRapid(t, "Equal_rejects_mismatch", func(t *rapid.T) {
		Equal(t, "mismatch", 1, 2)
	})
	mustFailRapid(t, "SliceEqual_rejects_mismatch", func(t *rapid.T) {
		SliceEqual(t, "mismatch", []int{1, 2}, []int{2, 1})
	})
	mustFailRapid(t, "EqualFunc_rejects_false", func(t *rapid.T) {
		EqualFunc(t, "mismatch", []int{1}, []int{2}, slices.Equal[[]int])
	})
	mustFailRapid(t, "True_rejects_false", func(t *rapid.T) {
		True(t, "false", false)
	})
	mustFailRapid(t, "False_rejects_true", func(t *rapid.T) {
		False(t, "true", true)
	})
	mustFailRapid(t, "Panics_rejects_no_panic", func(t *rapid.T) {
		Panics(t, "no panic", func() {})
	})
	mustFailRapid(t, "AssertSeqEarlyBreak_rejects_wrong_prefix", func(t *rapid.T) {
		AssertSeqEarlyBreak(t, "wrong prefix", seq, []int{9, 8, 7}, 2)
	})
	mustFailRapid(t, "AssertSeq2EarlyBreak_rejects_wrong_prefix", func(t *rapid.T) {
		AssertSeq2EarlyBreak(t, "wrong prefix", seq2, []string{"a", "x"}, []int{1, 2}, 2)
	})
	mustFailRapid(t, "AssertSeqContract_rejects_non_repeatable", func(t *rapid.T) {
		calls := 0
		bad := func(yield func(int) bool) {
			calls++
			if calls == 1 {
				yield(1)
				return
			}
			yield(2)
		}
		AssertSeqContract(t, "non-repeatable", bad, false)
	})
	mustFailRapid(t, "AssertSeq2Contract_rejects_duplicate_key", func(t *rapid.T) {
		dup := func(yield func(string, int) bool) {
			if !yield("a", 1) {
				return
			}
			_ = yield("a", 2)
		}
		AssertSeq2Contract(t, "dup key", dup, false)
	})
	mustFailRapid(t, "AssertUnorderedCollectionString_rejects_bad_format", func(t *rapid.T) {
		AssertUnorderedCollectionString(t, "bad", "[1 3]", []int{1, 2})
	})
	mustFailRapid(t, "AssertUnorderedMapString_rejects_bad_format", func(t *rapid.T) {
		AssertUnorderedMapString(t, "bad", "map[a:2]", map[string]int{"a": 1})
	})
}

type badHasAllSet struct {
	m map[int]struct{}
}

func (s *badHasAllSet) Len() int           { return len(s.m) }
func (s *badHasAllSet) Clear()             { clear(s.m) }
func (s *badHasAllSet) All() iter.Seq[int] { return maps.Keys(s.m) }
func (s *badHasAllSet) Add(v int)          { s.m[v] = struct{}{} }
func (s *badHasAllSet) Delete(v int)       { delete(s.m, v) }
func (s *badHasAllSet) Has(v int) bool     { _, ok := s.m[v]; return ok }
func (s *badHasAllSet) AddAll(seq iter.Seq[int]) {
	for v := range seq {
		s.m[v] = struct{}{}
	}
}
func (s *badHasAllSet) HasAll(seq iter.Seq[int]) bool {
	cnt := 0
	for range seq {
		cnt++
	}
	return len(s.m) >= cnt
}
func (s *badHasAllSet) DeleteAll(seq iter.Seq[int]) {
	for v := range seq {
		delete(s.m, v)
	}
}
func (s *badHasAllSet) DeleteFunc(del func(int) bool) {
	if del == nil {
		panic("badHasAllSet: predicate cannot be nil")
	}
	for v := range s.m {
		if del(v) {
			delete(s.m, v)
		}
	}
}
func (s *badHasAllSet) RetainFunc(keep func(int) bool) {
	if keep == nil {
		panic("badHasAllSet: predicate cannot be nil")
	}
	for v := range s.m {
		if !keep(v) {
			delete(s.m, v)
		}
	}
}
func (s *badHasAllSet) Union(o *badHasAllSet) {
	if o == nil || o == s {
		return
	}
	for v := range o.m {
		s.m[v] = struct{}{}
	}
}
func (s *badHasAllSet) Intersect(o *badHasAllSet) {
	if o == s {
		return
	}
	if o == nil {
		clear(s.m)
		return
	}
	for v := range s.m {
		if !o.Has(v) {
			delete(s.m, v)
		}
	}
}
func (s *badHasAllSet) Difference(o *badHasAllSet) {
	if o == nil {
		return
	}
	if o == s {
		clear(s.m)
		return
	}
	for v := range o.m {
		delete(s.m, v)
	}
}
func (s *badHasAllSet) Equal(o *badHasAllSet) bool {
	if s == o {
		return true
	}
	if o == nil {
		return len(s.m) == 0
	}
	return maps.Equal(s.m, o.m)
}

type badClearSet struct {
	mapSet[int]
}

func (s *badClearSet) Clear() {}
func (s *badClearSet) Union(o *badClearSet) {
	if o == nil || o == s {
		return
	}
	s.mapSet.Union(&o.mapSet)
}
func (s *badClearSet) Intersect(o *badClearSet) {
	if o == s {
		return
	}
	if o == nil {
		s.mapSet.Intersect(nil)
		return
	}
	s.mapSet.Intersect(&o.mapSet)
}
func (s *badClearSet) Difference(o *badClearSet) {
	if o == nil {
		return
	}
	if o == s {
		s.mapSet.Difference(&s.mapSet)
		return
	}
	s.mapSet.Difference(&o.mapSet)
}
func (s *badClearSet) Equal(o *badClearSet) bool {
	if s == o {
		return true
	}
	if o == nil {
		return s.Len() == 0
	}
	return s.mapSet.Equal(&o.mapSet)
}

func TestSetSuite_CanaryMutants(t *testing.T) {
	t.Parallel()

	mustFail(t, "rejects_length_only_HasAll", func(ft *testing.T) {
		Set(ft, SetSpec[*badHasAllSet, int]{
			New:  func() *badHasAllSet { return &badHasAllSet{m: make(map[int]struct{})} },
			Elem: rapid.IntRange(0, 10),
		})
	})
	mustFail(t, "rejects_noop_Clear", func(ft *testing.T) {
		Set(ft, SetSpec[*badClearSet, int]{
			New:  func() *badClearSet { return &badClearSet{mapSet: mapSet[int]{m: make(map[int]struct{})}} },
			Elem: rapid.IntRange(0, 10),
		})
	})
}

func TestWitness(t *testing.T) {
	t.Parallel()

	t.Run("passes_when_all_events_hit", func(t *testing.T) {
		t.Parallel()
		w := NewWitness(t, "a", "b")
		w.Hit("a")
		w.Hit("b")
		w.Hit("a")
		w.Verify()
	})

	mustFail(t, "fails_on_unhit_event", func(ft *testing.T) {
		w := NewWitness(ft, "seen", "missed")
		w.Hit("seen")
		w.Verify()
	})

	mustFail(t, "fails_when_Verify_not_called", func(ft *testing.T) {
		w := NewWitness(ft, "a")
		w.Hit("a")
	})

	t.Run("panics_on_unregistered_event", func(t *testing.T) {
		t.Parallel()
		w := NewWitness(t, "known")
		w.Hit("known")
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected panic on unregistered event")
			}
			w.Verify()
		}()
		w.Hit("typo")
	})
}
