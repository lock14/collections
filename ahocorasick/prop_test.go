package ahocorasick

import (
	"slices"
	"strings"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func naiveMatches(patterns []string, text string) []Match {
	var out []Match
	for end := 1; end <= len(text); end++ {
		for idx, pat := range patterns {
			if len(pat) <= end && text[end-len(pat):end] == pat {
				out = append(out, Match{
					Pattern: idx,
					Start:   end - len(pat),
					End:     end,
				})
			}
		}
	}
	return out
}

func sortMatches(ms []Match) {
	slices.SortFunc(ms, func(a, b Match) int {
		if a.End != b.End {
			return a.End - b.End
		}
		if a.Pattern != b.Pattern {
			return a.Pattern - b.Pattern
		}
		return a.Start - b.Start
	})
}

func assertMatcherInvariants(t *rapid.T, m *Matcher) {
	t.Helper()
	numStates := len(m.matchCount)
	proptest.Equal(t, "len(outs) == len(matchCount)", len(m.outs), numStates)
	proptest.Equal(t, "patCount == len(patLens)", m.patCount, len(m.patLens))
	if m.patCount == 0 {
		proptest.Equal(t, "empty numStates", numStates, 0)
		proptest.True(t, "empty dfa nil", m.dfa == nil)
		return
	}
	if m.dfa != nil {
		proptest.Equal(t, "dfa len", len(m.dfa), numStates<<m.strideShift)
		proptest.True(t, "sparse nil in DFA mode", m.edgeStart == nil && m.edgeByte == nil && m.edgeNext == nil && m.fail == nil)
		for _, target := range m.dfa {
			proptest.True(t, "dfa target in bounds", target >= 0 && int(target) < numStates)
		}
	} else {
		proptest.Equal(t, "edgeStart len", len(m.edgeStart), numStates+1)
		proptest.Equal(t, "edgeByte == edgeNext len", len(m.edgeByte), len(m.edgeNext))
		proptest.Equal(t, "fail len", len(m.fail), numStates)
		proptest.Equal(t, "edgeStart[0] == 0", m.edgeStart[0], int32(0))
		proptest.Equal(t, "edgeStart[last] == len(edgeByte)", int(m.edgeStart[numStates]), len(m.edgeByte))
		for st := range numStates {
			lo, hi := m.edgeStart[st], m.edgeStart[st+1]
			proptest.True(t, "monotonic edgeStart", lo <= hi)
			for i := lo; i < hi; i++ {
				if i > lo {
					proptest.True(t, "strictly sorted edgeByte", m.edgeByte[i-1] < m.edgeByte[i])
				}
				next := m.edgeNext[i]
				proptest.True(t, "edgeNext in bounds", next >= 0 && int(next) < numStates)
			}
			f := m.fail[st]
			proptest.True(t, "fail in bounds", f >= 0 && int(f) < numStates)
		}
	}
	for st := range numStates {
		sum := int32(0)
		steps := 0
		for cur := int32(st); cur != 0; cur = m.outs[cur].dictLink {
			steps++
			proptest.True(t, "dictLink acyclic", steps <= numStates)
			proptest.True(t, "dictLink in bounds", cur >= 0 && int(cur) < numStates)
			o := m.outs[cur]
			proptest.True(t, "out range valid", o.outStart >= 0 && int(o.outStart+o.outLen) <= len(m.outputs))
			sum += o.outLen
		}
		proptest.Equal(t, "matchCount matches dictLink chain", m.matchCount[st], sum)
	}
}

func TestMatcher_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "MatchesNaive_SmallAlphabet_Overlaps", func(t *rapid.T) {
		patGen := rapid.StringMatching(`[ab]{1,6}`)
		patterns := rapid.SliceOfN(patGen, 0, 12).Draw(t, "patterns")
		text := rapid.StringMatching(`[ab]{0,40}`).Draw(t, "text")

		want := naiveMatches(patterns, text)
		sortMatches(want)
		textBytes := []byte(text)

		for _, mode := range []struct {
			name string
			m    *Matcher
		}{
			{"dfa", New(patterns)},
			{"sparse", buildMatcher(patterns, 0)},
		} {
			assertMatcherInvariants(t, mode.m)
			gotStr := slices.Collect(mode.m.FindAllString(text))
			gotBytes := slices.Collect(mode.m.FindAll(textBytes))
			var gotStep []Match
			st := mode.m.StartState()
			for i := range len(text) {
				st = mode.m.Step(st, text[i])
				cnt := mode.m.MatchCount(st)
				proptest.Equal(t, mode.name+" HasMatch matches MatchCount", mode.m.HasMatch(st), cnt > 0)
				stepHits := slices.Collect(mode.m.MatchesAt(st, i+1))
				proptest.Equal(t, mode.name+" len(MatchesAt) == MatchCount", len(stepHits), cnt)
				for _, hit := range stepHits {
					proptest.Equal(t, mode.name+" PatternLen matches span", hit.End-hit.Start, mode.m.PatternLen(hit.Pattern))
				}
				gotStep = append(gotStep, stepHits...)
			}
			proptest.SliceEqual(t, mode.name+" Step == FindAllString exact order", gotStep, gotStr)
			sortMatches(gotStr)
			sortMatches(gotBytes)
			proptest.SliceEqual(t, mode.name+" FindAllString == naive", gotStr, want)
			proptest.SliceEqual(t, mode.name+" FindAll == naive", gotBytes, want)
			proptest.Equal(t, mode.name+" CountString", mode.m.CountString(text), len(want))
			proptest.Equal(t, mode.name+" Count", mode.m.Count(textBytes), len(want))
			proptest.Equal(t, mode.name+" ContainsString", mode.m.ContainsString(text), len(want) > 0)
			proptest.Equal(t, mode.name+" Contains", mode.m.Contains(textBytes), len(want) > 0)
		}
	})
}

func TestMatcher_Complexity(t *testing.T) {
	m := New([]string{"error", "warn", "panic", "fatal", "timeout", "err"})
	text := strings.Repeat("info ok request completed; ", 100) + "error timeout"
	data := []byte(text)

	var sinkBool bool
	var sinkInt int
	proptest.AssertZeroAllocs(t, "Contains", func() { sinkBool = m.Contains(data) })
	proptest.AssertZeroAllocs(t, "ContainsString", func() { sinkBool = m.ContainsString(text) })
	proptest.AssertZeroAllocs(t, "Count", func() { sinkInt = m.Count(data) })
	proptest.AssertZeroAllocs(t, "CountString", func() { sinkInt = m.CountString(text) })
	proptest.AssertZeroAllocsIter(t, "FindAll", func() int {
		total, n := 0, 0
		for match := range m.FindAll(data) {
			total += match.Pattern
			n++
		}
		sinkInt = total
		return n
	})
	proptest.AssertZeroAllocsIter(t, "FindAllString", func() int {
		total, n := 0, 0
		for match := range m.FindAllString(text) {
			total += match.Pattern
			n++
		}
		sinkInt = total
		return n
	})
	var sinkState State
	matchState := m.StartState()
	for i := range len("error") {
		matchState = m.Step(matchState, "error"[i])
	}
	proptest.AssertZeroAllocs(t, "StartState", func() { sinkState = m.StartState() })
	proptest.AssertZeroAllocs(t, "Step", func() { sinkState = m.Step(matchState, 'x') })
	proptest.AssertZeroAllocs(t, "HasMatch", func() { sinkBool = m.HasMatch(matchState) })
	proptest.AssertZeroAllocs(t, "MatchCount", func() { sinkInt = m.MatchCount(matchState) })
	proptest.AssertZeroAllocs(t, "PatternLen", func() { sinkInt = m.PatternLen(0) })
	proptest.AssertZeroAllocsIter(t, "MatchesAt", func() int {
		total, n := 0, 0
		for match := range m.MatchesAt(matchState, 5) {
			total += match.Pattern
			n++
		}
		sinkInt = total
		return n
	})

	sparse := buildMatcher([]string{"error", "warn", "panic", "fatal", "timeout", "err"}, 0)
	proptest.AssertZeroAllocs(t, "Sparse_Contains", func() { sinkBool = sparse.Contains(data) })
	proptest.AssertZeroAllocs(t, "Sparse_ContainsString", func() { sinkBool = sparse.ContainsString(text) })
	proptest.AssertZeroAllocs(t, "Sparse_Count", func() { sinkInt = sparse.Count(data) })
	proptest.AssertZeroAllocs(t, "Sparse_CountString", func() { sinkInt = sparse.CountString(text) })
	proptest.AssertZeroAllocsIter(t, "Sparse_FindAll", func() int {
		total, n := 0, 0
		for match := range sparse.FindAll(data) {
			total += match.Pattern
			n++
		}
		sinkInt = total
		return n
	})
	proptest.AssertZeroAllocsIter(t, "Sparse_FindAllString", func() int {
		total, n := 0, 0
		for match := range sparse.FindAllString(text) {
			total += match.Pattern
			n++
		}
		sinkInt = total
		return n
	})
	sparseMatchState := sparse.StartState()
	for i := range len("error") {
		sparseMatchState = sparse.Step(sparseMatchState, "error"[i])
	}
	proptest.AssertZeroAllocs(t, "Sparse_Step", func() { sinkState = sparse.Step(sparseMatchState, 'x') })
	proptest.AssertZeroAllocs(t, "Sparse_HasMatch", func() { sinkBool = sparse.HasMatch(sparseMatchState) })
	proptest.AssertZeroAllocs(t, "Sparse_MatchCount", func() { sinkInt = sparse.MatchCount(sparseMatchState) })
	proptest.AssertZeroAllocsIter(t, "Sparse_MatchesAt", func() int {
		total, n := 0, 0
		for match := range sparse.MatchesAt(sparseMatchState, 5) {
			total += match.Pattern
			n++
		}
		sinkInt = total
		return n
	})
	_, _, _ = sinkBool, sinkInt, sinkState
}

func TestMatcher_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	m := New([]string{"error", "warning", "fatal", "timeout", "panic", "retry", "abort", "crash"})
	var sinkInt int
	proptest.AssertBigO(t, "CountString", proptest.BigON, proptest.StandardSizes, func(n int) func(int) {
		text := strings.Repeat("abcdefgh", n/8+1)[:n]
		return func(iters int) {
			for range iters {
				sinkInt = m.CountString(text)
			}
		}
	})
	_ = sinkInt
}

func naiveByteMatches(patterns [][]byte, text []byte) []Match {
	var out []Match
	for end := 1; end <= len(text); end++ {
		for idx, pat := range patterns {
			if len(pat) <= end && slices.Equal(text[end-len(pat):end], pat) {
				out = append(out, Match{
					Pattern: idx,
					Start:   end - len(pat),
					End:     end,
				})
			}
		}
	}
	return out
}

func ahocorasickFuzzSeeds() [][]byte {
	return [][]byte{
		{3, 0, 'a', 1, 'a', 'b', 0, 'b', 5, 'a', 'b', 'a', 'b', 'a'},
		{2, 1, 0, 255, 0, 0, 4, 0, 255, 0, 0},
		{2, 1, 'a', 'a', 1, 'a', 'a', 3, 'a', 'a', 'a'},
	}
}

func FuzzMatcher(f *testing.F) {
	for _, s := range ahocorasickFuzzSeeds() {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		fuzzMatcherCheck(t, data)
	})
}

func fuzzMatcherCheck(t *testing.T, data []byte) (numPats, numMatches int) {
	t.Helper()
	if len(data) < 2 {
		return 0, 0
	}
	nPats := int(data[0]) % 16
	pos := 1
	pats := make([][]byte, 0, nPats)
	strPats := make([]string, 0, nPats)
	for range nPats {
		if pos >= len(data) {
			break
		}
		pLen := int(data[pos])%16 + 1
		pos++
		if pos+pLen > len(data) {
			break
		}
		p := data[pos : pos+pLen]
		pos += pLen
		pats = append(pats, p)
		strPats = append(strPats, string(p))
	}
	if pos >= len(data) {
		return len(pats), 0
	}
	tLen := int(data[pos]) % 129
	pos++
	end := min(pos+tLen, len(data))
	text := data[pos:end]
	textStr := string(text)

	want := naiveByteMatches(pats, text)
	sortMatches(want)

	for _, tc := range []struct {
		name string
		m    *Matcher
	}{
		{"dfa", NewBytes(pats)},
		{"sparse", buildMatcher(pats, 0)},
	} {
		gotB := slices.Collect(tc.m.FindAll(text))
		sortMatches(gotB)
		if !slices.Equal(gotB, want) || tc.m.Count(text) != len(want) || tc.m.Contains(text) != (len(want) > 0) {
			t.Fatalf("%s mismatch: got=%v want=%v", tc.name, gotB, want)
		}
		var gotStep []Match
		st := tc.m.StartState()
		for i, b := range text {
			st = tc.m.Step(st, b)
			mc := tc.m.MatchCount(st)
			if tc.m.HasMatch(st) != (mc > 0) {
				t.Fatalf("%s HasMatch mismatch at i=%d: mc=%d", tc.name, i, mc)
			}
			hits := slices.Collect(tc.m.MatchesAt(st, i+1))
			if len(hits) != mc {
				t.Fatalf("%s MatchesAt len=%d != MatchCount=%d", tc.name, len(hits), mc)
			}
			gotStep = append(gotStep, hits...)
		}
		sortMatches(gotStep)
		if !slices.Equal(gotStep, want) {
			t.Fatalf("%s step mismatch: got=%v want=%v", tc.name, gotStep, want)
		}
	}

	ms := New(strPats)
	gotS := slices.Collect(ms.FindAllString(textStr))
	sortMatches(gotS)
	if !slices.Equal(gotS, want) || ms.CountString(textStr) != len(want) || ms.ContainsString(textStr) != (len(want) > 0) {
		t.Fatalf("New mismatch: got=%v want=%v", gotS, want)
	}
	return len(pats), len(want)
}

func TestFuzzMatcher_SeedReachability(t *testing.T) {
	t.Parallel()
	sawPats, sawMatches := false, false
	for _, s := range ahocorasickFuzzSeeds() {
		np, nm := fuzzMatcherCheck(t, s)
		if np > 0 {
			sawPats = true
		}
		if nm > 0 {
			sawMatches = true
		}
	}
	if !sawPats || !sawMatches {
		t.Fatalf("seed corpus missing coverage: sawPats=%v sawMatches=%v", sawPats, sawMatches)
	}
}
