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

func TestMatcher_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "MatchesNaive_SmallAlphabet_Overlaps", func(t *rapid.T) {
		patGen := rapid.StringMatching(`[ab]{1,6}`)
		patterns := rapid.SliceOfN(patGen, 0, 12).Draw(t, "patterns")
		text := rapid.StringMatching(`[ab]{0,40}`).Draw(t, "text")

		m := New(patterns)
		gotStr := slices.Collect(m.FindAllString(text))
		gotBytes := slices.Collect(m.FindAll([]byte(text)))
		want := naiveMatches(patterns, text)

		sortMatches(gotStr)
		sortMatches(gotBytes)
		sortMatches(want)
		proptest.SliceEqual(t, "FindAllString == naive", gotStr, want)
		proptest.SliceEqual(t, "FindAll == naive", gotBytes, want)
		proptest.Equal(t, "CountString", m.CountString(text), len(want))
		proptest.Equal(t, "Count", m.Count([]byte(text)), len(want))
		proptest.Equal(t, "ContainsString", m.ContainsString(text), len(want) > 0)
		proptest.Equal(t, "Contains", m.Contains([]byte(text)), len(want) > 0)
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
	proptest.AssertZeroAllocsIter(t, "FindAll", func() {
		total := 0
		for match := range m.FindAll(data) {
			total += match.Pattern
		}
		sinkInt = total
	})
	proptest.AssertZeroAllocsIter(t, "FindAllString", func() {
		total := 0
		for match := range m.FindAllString(text) {
			total += match.Pattern
		}
		sinkInt = total
	})
	_, _ = sinkBool, sinkInt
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

func FuzzMatcher(f *testing.F) {
	f.Add([]byte{3, 1, 'a', 2, 'a', 'b', 1, 'b', 5, 'a', 'b', 'a', 'b', 'a'})
	f.Add([]byte{2, 2, 0, 255, 1, 0, 4, 0, 255, 0, 0})
	f.Add([]byte{2, 2, 'a', 'a', 2, 'a', 'a', 3, 'a', 'a', 'a'})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 2 {
			return
		}
		numPats := int(data[0]) % 16
		pos := 1
		pats := make([][]byte, 0, numPats)
		strPats := make([]string, 0, numPats)
		for range numPats {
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
			return
		}
		tLen := int(data[pos]) % 129
		pos++
		end := min(pos+tLen, len(data))
		text := data[pos:end]
		textStr := string(text)

		want := naiveByteMatches(pats, text)
		sortMatches(want)

		mb := NewBytes(pats)
		gotB := slices.Collect(mb.FindAll(text))
		sortMatches(gotB)
		if !slices.Equal(gotB, want) || mb.Count(text) != len(want) || mb.Contains(text) != (len(want) > 0) {
			t.Fatalf("NewBytes mismatch: got=%v want=%v", gotB, want)
		}

		ms := New(strPats)
		gotS := slices.Collect(ms.FindAllString(textStr))
		sortMatches(gotS)
		if !slices.Equal(gotS, want) || ms.CountString(textStr) != len(want) || ms.ContainsString(textStr) != (len(want) > 0) {
			t.Fatalf("New mismatch: got=%v want=%v", gotS, want)
		}
	})
}
