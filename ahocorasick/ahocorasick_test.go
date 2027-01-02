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

	assertPanics(t, "New empty pattern", func() { _ = New([]string{"ok", ""}) })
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

	// Verify ascending pattern-index order for duplicate patterns without sorting.
	dup := New([]string{"she", "he", "she"})
	wantDup := []Match{
		{Pattern: 0, Start: 0, End: 3},
		{Pattern: 2, Start: 0, End: 3},
		{Pattern: 1, Start: 1, End: 3},
	}
	if got := slices.Collect(dup.FindAllString("she")); !slices.Equal(got, wantDup) {
		t.Fatalf("duplicate FindAllString order = %v, want %v", got, wantDup)
	}

	// Build a multi-pattern matcher with a broad root fan-out.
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

	// NewBytes accepts nil/empty slices and panics on nil or empty patterns.
	if emptyB := NewBytes(nil); emptyB.PatternCount() != 0 || emptyB.Contains([]byte("x")) {
		t.Fatal("unexpected match from NewBytes(nil)")
	}
	if emptyB := NewBytes([][]byte{}); emptyB.PatternCount() != 0 || emptyB.Contains([]byte("x")) {
		t.Fatal("unexpected match from NewBytes(empty)")
	}
	for _, pat := range [][]byte{nil, {}} {
		assertPanics(t, "NewBytes empty pattern", func() { _ = NewBytes([][]byte{pat}) })
	}
}

func assertPanics(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("%s: expected panic", name)
		}
	}()
	fn()
}

func TestMatcher_StatefulStep(t *testing.T) {
	t.Parallel()

	t.Run("zero_and_empty", func(t *testing.T) {
		var zero Matcher
		empty := New(nil)
		for _, tc := range []struct {
			name string
			m    *Matcher
		}{
			{"zero", &zero},
			{"empty", empty},
		} {
			st := tc.m.StartState()
			if st != (State{}) {
				t.Fatalf("%s StartState = %+v, want zero", tc.name, st)
			}
			if next := tc.m.Step(st, 'a'); next != (State{}) {
				t.Fatalf("%s Step = %+v, want zero", tc.name, next)
			}
			if tc.m.HasMatch(st) || tc.m.MatchCount(st) != 0 {
				t.Fatalf("%s unexpected match at start state", tc.name)
			}
			if got := slices.Collect(tc.m.MatchesAt(st, 1)); got != nil {
				t.Fatalf("%s MatchesAt = %v, want nil", tc.name, got)
			}
			for _, bad := range []State{{id: -1}, {id: 1}} {
				assertPanics(t, tc.name+" Step invalid", func() { _ = tc.m.Step(bad, 'a') })
				assertPanics(t, tc.name+" HasMatch invalid", func() { _ = tc.m.HasMatch(bad) })
				assertPanics(t, tc.name+" MatchCount invalid", func() { _ = tc.m.MatchCount(bad) })
				assertPanics(t, tc.name+" MatchesAt invalid", func() { _ = tc.m.MatchesAt(bad, 0) })
			}
			assertPanics(t, tc.name+" PatternLen(0)", func() { _ = tc.m.PatternLen(0) })
		}
	})

	pats := []string{"he", "she", "hers"}
	text := "ushers"
	want := slices.Collect(New(pats).FindAllString(text))

	modes := []struct {
		name string
		m    *Matcher
	}{
		{"dfa", New(pats)},
		{"sparse", buildMatcher(pats, 0)},
	}
	for _, tc := range modes {
		t.Run(tc.name, func(t *testing.T) {
			for i, p := range pats {
				if got := tc.m.PatternLen(i); got != len(p) {
					t.Fatalf("PatternLen(%d) = %d, want %d", i, got, len(p))
				}
			}
			assertPanics(t, "PatternLen(-1)", func() { _ = tc.m.PatternLen(-1) })
			assertPanics(t, "PatternLen(len)", func() { _ = tc.m.PatternLen(len(pats)) })

			outOfRange := int32(len(tc.m.matchCount))
			for _, bad := range []State{{id: -1}, {id: outOfRange}, {id: outOfRange + 5}} {
				assertPanics(t, "Step invalid", func() { _ = tc.m.Step(bad, 'a') })
				assertPanics(t, "HasMatch invalid", func() { _ = tc.m.HasMatch(bad) })
				assertPanics(t, "MatchCount invalid", func() { _ = tc.m.MatchCount(bad) })
				assertPanics(t, "MatchesAt invalid", func() { _ = tc.m.MatchesAt(bad, 0) })
			}

			// Split across every boundary from 0..len(text).
			for split := 0; split <= len(text); split++ {
				st := tc.m.StartState()
				var got []Match
				offset := 0
				for _, chunk := range []string{text[:split], text[split:]} {
					for i := range len(chunk) {
						st = tc.m.Step(st, chunk[i])
						offset++
						if tc.m.HasMatch(st) {
							hits := slices.Collect(tc.m.MatchesAt(st, offset))
							if tc.m.MatchCount(st) != len(hits) {
								t.Fatalf("MatchCount = %d, len(hits) = %d", tc.m.MatchCount(st), len(hits))
							}
							got = append(got, hits...)
						}
					}
				}
				if !slices.Equal(got, want) {
					t.Fatalf("split %d: got=%v want=%v", split, got, want)
				}
			}

			// Early break inside MatchesAt on overlapping state ("she" + "he").
			st := tc.m.StartState()
			for i := range len("she") {
				st = tc.m.Step(st, "she"[i])
			}
			if tc.m.MatchCount(st) != 2 {
				t.Fatalf("MatchCount(she) = %d, want 2", tc.m.MatchCount(st))
			}
			taken := 0
			for range tc.m.MatchesAt(st, 3) {
				taken++
				break
			}
			if taken != 1 {
				t.Fatalf("early break taken = %d, want 1", taken)
			}

			// Stack-rollback censoring over overlapping patterns.
			censor := func(input string) string {
				buf := make([]byte, 0, len(input))
				stack := make([]State, 1, len(input)+1)
				cur := tc.m.StartState()
				for i := range len(input) {
					buf = append(buf, input[i])
					cur = tc.m.Step(cur, input[i])
					stack = append(stack, cur)
					if tc.m.HasMatch(cur) {
						for hit := range tc.m.MatchesAt(cur, len(buf)) {
							buf = buf[:hit.Start]
							stack = stack[:hit.Start+1]
							cur = stack[hit.Start]
							break
						}
					}
				}
				return string(buf)
			}
			if got := censor("sshehe"); got != "" {
				t.Fatalf("censor(sshehe) = %q, want empty", got)
			}
		})
	}
}
