package ahocorasick

import (
	"slices"
	"testing"
)

func TestMatcher_EmptyAndPanics(t *testing.T) {
	t.Parallel()
	var zero Matcher
	if zero.PatternCount() != 0 || zero.Contains([]byte("abc")) || zero.ContainsString("abc") {
		t.Fatal("unexpected zero matcher match")
	}
	if zero.Count([]byte("abc")) != 0 || zero.CountString("abc") != 0 {
		t.Fatal("unexpected zero matcher count")
	}
	if got := slices.Collect(zero.FindAll([]byte("abc"))); got != nil {
		t.Fatalf("zero FindAll = %v", got)
	}
	if got := slices.Collect(zero.FindAllString("abc")); got != nil {
		t.Fatalf("zero FindAllString = %v", got)
	}
	if zero.String() != "ahocorasick[patterns=0 states=0]" {
		t.Fatalf("String() = %q", zero.String())
	}

	empty := New(nil)
	if empty.PatternCount() != 0 || empty.ContainsString("x") {
		t.Fatal("unexpected empty matcher match")
	}

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on empty pattern")
		}
	}()
	_ = New([]string{"ok", ""})
}

func TestMatcher_OverlappingAndDenseStates(t *testing.T) {
	t.Parallel()
	// Classic overlapping dictionary plus duplicate pattern.
	m := New([]string{"he", "she", "his", "hers", "she"})
	text := "ushers"
	wantCount := 4 // "she" (x2), "he", "hers"
	if got := m.CountString(text); got != wantCount {
		t.Fatalf("CountString = %d, want %d", got, wantCount)
	}
	if got := m.Count([]byte(text)); got != wantCount {
		t.Fatalf("Count = %d, want %d", got, wantCount)
	}
	if !m.Contains([]byte(text)) || !m.ContainsString(text) {
		t.Fatal("expected Contains true")
	}
	if m.Contains([]byte("xyz")) || m.ContainsString("xyz") {
		t.Fatal("expected Contains false")
	}

	// Early break on both iterators.
	c := 0
	for range m.FindAll([]byte(text)) {
		c++
		break
	}
	for range m.FindAllString(text) {
		c++
		break
	}
	if c != 2 {
		t.Fatalf("early break count = %d, want 2", c)
	}

	// Force dense transition table (> 8 outgoing edges from root).
	densePats := []string{
		"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l",
		"ab", "ac", "ad", "ae", "af", "ag", "ah", "ai", "aj", "ak",
	}
	dm := New(densePats)
	if dm.PatternCount() != len(densePats) {
		t.Fatalf("PatternCount = %d, want %d", dm.PatternCount(), len(densePats))
	}
	if !dm.ContainsString("ak") || dm.CountString("aj") != 3 {
		t.Fatalf("dense matcher mismatch: count(aj)=%d", dm.CountString("aj"))
	}
}

func TestMatcher_SparseFallbackAndFullAlphabet(t *testing.T) {
	t.Parallel()

	// Out-of-order shared prefix edges force CSR insertion sort and
	// binary search branches in findSparse/stepSparse.
	pats := []string{"az", "ab", "aa", "am", "aba", "b", "abac", "cd"}
	m := buildMatcher(pats, 0)
	if m.dfa != nil {
		t.Fatal("expected sparse CSR mode when dfaLimit=0")
	}
	text := "xabaccdz"
	want := naiveMatches(pats, text)
	sortMatches(want)
	gotB := slices.Collect(m.FindAll([]byte(text)))
	gotS := slices.Collect(m.FindAllString(text))
	sortMatches(gotB)
	sortMatches(gotS)
	if !slices.Equal(gotB, want) || !slices.Equal(gotS, want) {
		t.Fatalf("sparse FindAll mismatch: gotB=%v gotS=%v want=%v", gotB, gotS, want)
	}
	if m.Count([]byte(text)) != len(want) || m.CountString(text) != len(want) {
		t.Fatalf("sparse Count mismatch: want=%d", len(want))
	}
	if !m.Contains([]byte(text)) || !m.ContainsString(text) {
		t.Fatal("expected sparse Contains true")
	}
	if m.Contains([]byte("qwerty")) || m.ContainsString("qwerty") {
		t.Fatal("expected sparse Contains false")
	}
	if m.Contains([]byte("aqq")) || m.CountString("aqq") != 0 {
		t.Fatal("expected sparse failure-link miss")
	}
	// Early break on sparse iterators.
	c := 0
	for range m.FindAll([]byte(text)) {
		c++
		break
	}
	for range m.FindAllString(text) {
		c++
		break
	}
	if c != 2 {
		t.Fatalf("sparse early break count = %d, want 2", c)
	}

	// Full 256-byte alphabet must not overflow uint8 byte classes.
	allBytes := make([]byte, 256)
	for i := range 256 {
		allBytes[i] = byte(i)
	}
	bytePats := make([][]byte, 256)
	for i := range 256 {
		bytePats[i] = allBytes[i : i+1]
	}
	for _, tc := range []struct {
		name  string
		limit int64
	}{
		{"dfa_256", maxDFACells},
		{"sparse_256", 0},
	} {
		fm := buildMatcher(bytePats, tc.limit)
		if fm.PatternCount() != 256 {
			t.Fatalf("%s: PatternCount=%d, want 256", tc.name, fm.PatternCount())
		}
		if got := fm.Count(allBytes); got != 256 {
			t.Fatalf("%s: Count=%d, want 256", tc.name, got)
		}
		if !fm.Contains([]byte{0}) || !fm.Contains([]byte{255}) {
			t.Fatalf("%s: missing boundary byte match", tc.name)
		}
	}

	// Deep dictLink chain verifies O(n) precomputed matchCount.
	chainPats := []string{"a", "aa", "aaa", "aaaa"}
	chainText := "aaaaa"
	wantChain := 14 // 5 + 4 + 3 + 2
	for _, tc := range []struct {
		name string
		m    *Matcher
	}{
		{"dfa", New(chainPats)},
		{"sparse", buildMatcher(chainPats, 0)},
	} {
		if got := tc.m.CountString(chainText); got != wantChain {
			t.Fatalf("%s chain CountString = %d, want %d", tc.name, got, wantChain)
		}
		if got := len(slices.Collect(tc.m.FindAllString(chainText))); got != wantChain {
			t.Fatalf("%s chain FindAllString len = %d, want %d", tc.name, got, wantChain)
		}
	}

	// Single-byte alphabet works in both DFA and sparse modes.
	single := []string{"a", "aa"}
	for _, m := range []*Matcher{New(single), buildMatcher(single, 0)} {
		if got := m.CountString("aaa"); got != 5 {
			t.Fatalf("single-byte CountString(aaa) = %d, want 5", got)
		}
	}

	// NewBytes panics on nil or empty pattern slices.
	for _, pat := range [][]byte{nil, {}} {
		func() {
			defer func() {
				if r := recover(); r == nil {
					t.Fatalf("expected panic for empty byte pattern %v", pat)
				}
			}()
			_ = NewBytes([][]byte{pat})
		}()
	}
}
