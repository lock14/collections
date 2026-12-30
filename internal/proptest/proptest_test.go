package proptest

import (
	"iter"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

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
	Check(t, "Assertions/Helpers_and_Contracts", func(t *rapid.T) {
		Equal(t, "Equal", 1, 1)
		SliceEqual(t, "SliceEqual", []int{1, 2}, []int{1, 2})
		EqualFunc(t, "EqualFunc", []int{1, 2}, []int{1, 2}, slices.Equal[[]int])
		True(t, "True", true)
		False(t, "False", false)
		Panics(t, "Panics", func() { panic("expected") })

		seq := slices.Values([]int{1, 2, 3, 4})
		AssertSeqContract(t, "ordered seq", seq, true)
		AssertSeqContract(t, "unordered seq", seq, false)
		AssertSeqEarlyBreak(t, "seq break", seq, []int{1, 2, 3, 4}, 2)

		seq2 := iter.Seq2[string, int](func(yield func(string, int) bool) {
			if !yield("a", 1) {
				return
			}
			if !yield("b", 2) {
				return
			}
			if !yield("c", 3) {
				return
			}
			_ = yield("d", 4)
		})
		AssertSeq2Contract(t, "ordered seq2", seq2, true)
		AssertSeq2Contract(t, "unordered seq2", seq2, false)
		AssertSeq2EarlyBreak(t, "seq2 break", seq2, []string{"a", "b", "c", "d"}, []int{1, 2, 3, 4}, 2)

		AssertUnorderedCollectionString(t, "empty", "[]", []int(nil))
		AssertUnorderedCollectionString(t, "single", "[7]", []int{7})
		AssertUnorderedCollectionString(t, "multi", "[2 1]", []int{1, 2})

		AssertUnorderedMapString(t, "empty", "map[]", map[string]int{})
		AssertUnorderedMapString(t, "single", "map[a:1]", map[string]int{"a": 1})
		AssertUnorderedMapString(t, "multi", "map[b:2 a:1]", map[string]int{"a": 1, "b": 2})
	})
}
