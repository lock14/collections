// Package ahocorasick provides a multi-pattern byte and string matcher using
// the Aho-Corasick automaton.
//
// [Matcher] scans input text in a single linear pass and reports every match,
// including overlapping patterns. It also exposes immutable value-based
// [State] stepping ([Matcher.StartState], [Matcher.Step], [Matcher.HasMatch],
// [Matcher.MatchCount], [Matcher.MatchesAt], and [Matcher.PatternLen]) for
// chunked streaming and stack-based rollback. It implements [fmt.Stringer] and
// performs zero heap allocations during read operations ([Matcher.Contains],
// [Matcher.ContainsString], [Matcher.Count], [Matcher.CountString],
// [Matcher.FindAll], [Matcher.FindAllString], and the state-stepping methods).
// Choose ahocorasick for log classification, keyword scanning, streaming
// boundary detection, or multi-pattern rule matching.
//
// # Complexity
//
// Let M be the total byte length of all patterns, n be the byte length of the
// searched text, and k be the number of reported matches:
//
//   - New, NewBytes: O(M * classCount) within the dense table cap; O(M) above
//     it (treating byte alphabet |Σ| <= 256 as constant)
//   - Contains, ContainsString, Count, CountString: O(n), 0 allocs/op
//   - FindAll, FindAllString: O(n + k), 0 allocs/op
//   - StartState, HasMatch, MatchCount, PatternLen, PatternCount: O(1),
//     0 allocs/op
//   - Step: O(1) in DFA mode; amortized O(log deg) for forward scans and
//     O(L * log deg) worst case in sparse mode (where L is max pattern
//     length), 0 allocs/op
//   - MatchesAt: O(matches at state), 0 allocs/op
//
// # Construction and behavior
//
// Construct a matcher with [New] for string patterns or [NewBytes] for byte
// slices. Both panic if any pattern is empty. An empty pattern slice produces a
// valid matcher that matches nothing.
//
// The zero value of [Matcher] is an empty matcher safe for all read calls.
//
// # Concurrency
//
// [Matcher] is immutable after construction and safe to read concurrently from
// multiple goroutines, matching Go's read-only data semantics.
package ahocorasick

import (
	"fmt"
	"iter"
)

const maxDFACells = 1 << 20 // 1M int32 cells = 4 MiB cap before sparse CSR fallback

var _ fmt.Stringer = (*Matcher)(nil)

// Match describes a single pattern occurrence in the searched text.
// Pattern is the index into the slice passed to New or NewBytes.
// Start and End are byte offsets defining the half-open range [Start, End).
type Match struct {
	Pattern int
	Start   int
	End     int
}

// State represents a position in a Matcher automaton. Its zero value is the
// start state. State is a copyable value type safe to store on a stack for
// rollback or incremental streaming.
type State struct {
	id int32
}

type stateOut struct {
	dictLink int32
	outStart int32
	outLen   int32
}

// Matcher is a compiled Aho-Corasick automaton. Its zero value is an empty
// matcher that reports no matches.
type Matcher struct {
	byteClass   [256]uint8
	dfa         []int32 // non-nil in DFA mode; len == numStates << strideShift
	strideShift uint8
	// Flat CSR sparse fallback (non-nil iff dfa == nil and patCount > 0):
	edgeStart []int32 // len == numStates + 1
	edgeByte  []byte
	edgeNext  []int32
	fail      []int32
	// Shared per-state output metadata:
	matchCount []int32 // total matches ending at state (self + dictLink chain)
	outs       []stateOut
	outputs    []int32
	patLens    []int32
	patCount   int
}

// New compiles an Aho-Corasick Matcher from string patterns. It panics if any
// pattern is empty.
func New(patterns []string) *Matcher {
	return buildMatcher(patterns, maxDFACells)
}

// NewBytes compiles an Aho-Corasick Matcher from byte-slice patterns. It
// panics if any pattern is empty.
func NewBytes(patterns [][]byte) *Matcher {
	return buildMatcher(patterns, maxDFACells)
}

func buildMatcher[S ~string | ~[]byte](patterns []S, dfaLimit int64) *Matcher {
	if len(patterns) == 0 {
		return &Matcher{}
	}

	// Pass 1: validate patterns, collect active bytes, and compute byte classes.
	var seen [256]bool
	totalBytes := 0
	patLens := make([]int32, len(patterns))
	for i, pat := range patterns {
		if len(pat) == 0 {
			panic("ahocorasick: pattern cannot be empty")
		}
		patLens[i] = int32(len(pat))
		totalBytes += len(pat)
		for j := range len(pat) {
			seen[pat[j]] = true
		}
	}

	var byteClass [256]uint8
	seenCount := 0
	for b := range 256 {
		if seen[b] {
			byteClass[b] = uint8(seenCount)
			seenCount++
		}
	}
	classCount := seenCount
	if seenCount < 256 {
		unseenClass := uint8(seenCount)
		for b := range 256 {
			if !seen[b] {
				byteClass[b] = unseenClass
			}
		}
		classCount = seenCount + 1
	}

	var strideShift uint8
	for (1 << strideShift) < classCount {
		strideShift++
	}
	stride := 1 << strideShift

	// Pass 2: build flat trie using rootEdge lookup and linked edge arrays.
	maxStates := totalBytes + 1
	var rootEdge [256]int32
	headEdge := make([]int32, 1, maxStates)
	headEdge[0] = -1
	edgeFrom := make([]int32, 0, totalBytes)
	edgeByte := make([]byte, 0, totalBytes)
	edgeTo := make([]int32, 0, totalBytes)
	edgeLink := make([]int32, 0, totalBytes)

	outHead := make([]int32, 1, maxStates)
	outHead[0] = -1
	outPat := make([]int32, 0, len(patterns))
	outPrev := make([]int32, 0, len(patterns))
	outLen := make([]int32, 1, maxStates)

	for idx, pat := range patterns {
		cur := int32(0)
		for j := range len(pat) {
			b := pat[j]
			var next int32
			if cur == 0 {
				next = rootEdge[b]
			} else {
				for e := headEdge[cur]; e != -1; e = edgeLink[e] {
					if edgeByte[e] == b {
						next = edgeTo[e]
						break
					}
				}
			}
			if next == 0 {
				next = int32(len(headEdge))
				headEdge = append(headEdge, -1)
				outHead = append(outHead, -1)
				outLen = append(outLen, 0)
				eIdx := int32(len(edgeByte))
				edgeFrom = append(edgeFrom, cur)
				edgeByte = append(edgeByte, b)
				edgeTo = append(edgeTo, next)
				edgeLink = append(edgeLink, headEdge[cur])
				headEdge[cur] = eIdx
				if cur == 0 {
					rootEdge[b] = next
				}
			}
			cur = next
		}
		oIdx := int32(len(outPat))
		outPat = append(outPat, int32(idx))
		outPrev = append(outPrev, outHead[cur])
		outHead[cur] = oIdx
		outLen[cur]++
	}

	numStates := len(headEdge)
	outs := make([]stateOut, numStates)
	outputs := make([]int32, len(outPat))
	cursor := int32(0)
	for st := range numStates {
		cnt := outLen[st]
		if cnt == 0 {
			continue
		}
		outs[st].outStart = cursor
		outs[st].outLen = cnt
		// Reverse LIFO list so duplicate/same-end patterns emit in ascending
		// pattern-index order.
		pos := cursor + cnt - 1
		for o := outHead[st]; o != -1; o = outPrev[o] {
			outputs[pos] = outPat[o]
			pos--
		}
		cursor += cnt
	}

	m := &Matcher{
		byteClass:  byteClass,
		matchCount: make([]int32, numStates),
		outs:       outs,
		outputs:    outputs,
		patLens:    patLens,
		patCount:   len(patterns),
	}

	// Pass 3: compile flat DFA when within cap, else flat sparse CSR fallback.
	if int64(numStates)*int64(stride) <= dfaLimit {
		m.buildDFA(numStates, strideShift, stride, headEdge, edgeByte, edgeTo, edgeLink)
		return m
	}
	m.buildSparse(numStates, edgeFrom, edgeByte, edgeTo)
	return m
}

func (m *Matcher) buildDFA(numStates int, strideShift uint8, stride int, headEdge []int32, edgeByte []byte, edgeTo []int32, edgeLink []int32) {
	dfa := make([]int32, numStates<<strideShift)
	fail := make([]int32, numStates)
	queue := make([]int32, 0, numStates)
	outs := m.outs
	byteClass := &m.byteClass

	for e := headEdge[0]; e != -1; e = edgeLink[e] {
		child := edgeTo[e]
		cls := int(byteClass[edgeByte[e]])
		dfa[cls] = child
		m.matchCount[child] = outs[child].outLen
		queue = append(queue, child)
	}

	for head := 0; head < len(queue); head++ {
		u := queue[head]
		f := fail[u]
		uRow := int(u) << strideShift
		fRow := int(f) << strideShift
		copy(dfa[uRow:uRow+stride], dfa[fRow:fRow+stride])

		for e := headEdge[u]; e != -1; e = edgeLink[e] {
			child := edgeTo[e]
			cls := int(byteClass[edgeByte[e]])
			failChild := dfa[fRow+cls]
			dfa[uRow+cls] = child
			fail[child] = failChild
			if outs[failChild].outLen > 0 {
				outs[child].dictLink = failChild
			} else {
				outs[child].dictLink = outs[failChild].dictLink
			}
			m.matchCount[child] = outs[child].outLen + m.matchCount[failChild]
			queue = append(queue, child)
		}
	}

	m.dfa = dfa
	m.strideShift = strideShift
}

func (m *Matcher) buildSparse(numStates int, edgeFrom []int32, edgeByte []byte, edgeTo []int32) {
	outs := m.outs
	edgeStart := make([]int32, numStates+1)
	for _, from := range edgeFrom {
		edgeStart[from+1]++
	}
	for i := 1; i <= numStates; i++ {
		edgeStart[i] += edgeStart[i-1]
	}

	csrByte := make([]byte, len(edgeByte))
	csrNext := make([]int32, len(edgeByte))
	writePos := make([]int32, numStates)
	copy(writePos, edgeStart[:numStates])
	for i := range len(edgeByte) {
		from := edgeFrom[i]
		p := writePos[from]
		writePos[from] = p + 1
		csrByte[p] = edgeByte[i]
		csrNext[p] = edgeTo[i]
	}
	// Sort each state's outgoing edges by byte for binary search.
	for st := range numStates {
		lo := edgeStart[st]
		hi := edgeStart[st+1]
		for i := lo + 1; i < hi; i++ {
			kb := csrByte[i]
			kn := csrNext[i]
			j := i - 1
			for j >= lo && csrByte[j] > kb {
				csrByte[j+1] = csrByte[j]
				csrNext[j+1] = csrNext[j]
				j--
			}
			csrByte[j+1] = kb
			csrNext[j+1] = kn
		}
	}

	m.edgeStart = edgeStart
	m.edgeByte = csrByte
	m.edgeNext = csrNext
	m.fail = make([]int32, numStates)

	queue := make([]int32, 0, numStates)
	for i := edgeStart[0]; i < edgeStart[1]; i++ {
		child := csrNext[i]
		m.matchCount[child] = outs[child].outLen
		queue = append(queue, child)
	}
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		for i := edgeStart[u]; i < edgeStart[u+1]; i++ {
			b := csrByte[i]
			child := csrNext[i]
			f := m.fail[u]
			for f != 0 && m.findSparse(f, b) == 0 {
				f = m.fail[f]
			}
			failChild := m.findSparse(f, b)
			m.fail[child] = failChild
			if outs[failChild].outLen > 0 {
				outs[child].dictLink = failChild
			} else {
				outs[child].dictLink = outs[failChild].dictLink
			}
			m.matchCount[child] = outs[child].outLen + m.matchCount[failChild]
			queue = append(queue, child)
		}
	}
}

func (m *Matcher) findSparse(st int32, b byte) int32 {
	lo := m.edgeStart[st]
	hi := m.edgeStart[st+1]
	for lo < hi {
		mid := int32((uint32(lo) + uint32(hi)) >> 1)
		mb := m.edgeByte[mid]
		if mb < b {
			lo = mid + 1
		} else if mb > b {
			hi = mid
		} else {
			return m.edgeNext[mid]
		}
	}
	return 0
}

func (m *Matcher) stepSparse(st int32, b byte) int32 {
	for st != 0 {
		if next := m.findSparse(st, b); next != 0 {
			return next
		}
		st = m.fail[st]
	}
	return m.findSparse(0, b)
}

// FindAll yields every Match found in text in order of end offset, including
// overlapping matches. It stops immediately when yield returns false.
func (m *Matcher) FindAll(text []byte) iter.Seq[Match] {
	return func(yield func(Match) bool) {
		if m.patCount == 0 {
			return
		}
		mc := m.matchCount
		st := int32(0)
		if dfa := m.dfa; dfa != nil {
			shift := m.strideShift
			bc := &m.byteClass
			for i, b := range text {
				st = dfa[(int(st)<<shift)|int(bc[b])]
				if mc[st] != 0 {
					end := i + 1
					if !m.emitMatches(st, end, yield) {
						return
					}
				}
			}
			return
		}
		for i, b := range text {
			st = m.stepSparse(st, b)
			if mc[st] != 0 {
				end := i + 1
				if !m.emitMatches(st, end, yield) {
					return
				}
			}
		}
	}
}

// FindAllString yields every Match found in text without allocating. It stops
// immediately when yield returns false.
func (m *Matcher) FindAllString(text string) iter.Seq[Match] {
	return func(yield func(Match) bool) {
		if m.patCount == 0 {
			return
		}
		mc := m.matchCount
		st := int32(0)
		if dfa := m.dfa; dfa != nil {
			shift := m.strideShift
			bc := &m.byteClass
			for i := range len(text) {
				st = dfa[(int(st)<<shift)|int(bc[text[i]])]
				if mc[st] != 0 {
					end := i + 1
					if !m.emitMatches(st, end, yield) {
						return
					}
				}
			}
			return
		}
		for i := range len(text) {
			st = m.stepSparse(st, text[i])
			if mc[st] != 0 {
				end := i + 1
				if !m.emitMatches(st, end, yield) {
					return
				}
			}
		}
	}
}

func (m *Matcher) emitMatches(st int32, end int, yield func(Match) bool) bool {
	for cur := st; cur != 0; cur = m.outs[cur].dictLink {
		o := m.outs[cur]
		for j := range o.outLen {
			patIdx := m.outputs[o.outStart+j]
			if !yield(Match{
				Pattern: int(patIdx),
				Start:   end - int(m.patLens[patIdx]),
				End:     end,
			}) {
				return false
			}
		}
	}
	return true
}

// Contains reports whether any pattern occurs in text.
func (m *Matcher) Contains(text []byte) bool {
	if m.patCount == 0 {
		return false
	}
	mc := m.matchCount
	st := int32(0)
	if dfa := m.dfa; dfa != nil {
		shift := m.strideShift
		bc := &m.byteClass
		for _, b := range text {
			st = dfa[(int(st)<<shift)|int(bc[b])]
			if mc[st] != 0 {
				return true
			}
		}
		return false
	}
	for _, b := range text {
		st = m.stepSparse(st, b)
		if mc[st] != 0 {
			return true
		}
	}
	return false
}

// ContainsString reports whether any pattern occurs in text without
// allocating.
func (m *Matcher) ContainsString(text string) bool {
	if m.patCount == 0 {
		return false
	}
	mc := m.matchCount
	st := int32(0)
	if dfa := m.dfa; dfa != nil {
		shift := m.strideShift
		bc := &m.byteClass
		for i := range len(text) {
			st = dfa[(int(st)<<shift)|int(bc[text[i]])]
			if mc[st] != 0 {
				return true
			}
		}
		return false
	}
	for i := range len(text) {
		st = m.stepSparse(st, text[i])
		if mc[st] != 0 {
			return true
		}
	}
	return false
}

// Count returns the total number of pattern occurrences (including overlaps)
// in text.
func (m *Matcher) Count(text []byte) int {
	if m.patCount == 0 {
		return 0
	}
	mc := m.matchCount
	total := 0
	st := int32(0)
	if dfa := m.dfa; dfa != nil {
		shift := m.strideShift
		bc := &m.byteClass
		for _, b := range text {
			st = dfa[(int(st)<<shift)|int(bc[b])]
			total += int(mc[st])
		}
		return total
	}
	for _, b := range text {
		st = m.stepSparse(st, b)
		total += int(mc[st])
	}
	return total
}

// CountString returns the total number of pattern occurrences (including
// overlaps) in text without allocating.
func (m *Matcher) CountString(text string) int {
	if m.patCount == 0 {
		return 0
	}
	mc := m.matchCount
	total := 0
	st := int32(0)
	if dfa := m.dfa; dfa != nil {
		shift := m.strideShift
		bc := &m.byteClass
		for i := range len(text) {
			st = dfa[(int(st)<<shift)|int(bc[text[i]])]
			total += int(mc[st])
		}
		return total
	}
	for i := range len(text) {
		st = m.stepSparse(st, text[i])
		total += int(mc[st])
	}
	return total
}

// PatternCount returns the number of patterns compiled into the matcher.
func (m *Matcher) PatternCount() int {
	return m.patCount
}

// StartState returns the initial state of the automaton, equal to the zero
// State.
func (m *Matcher) StartState() State {
	return State{}
}

func (m *Matcher) validateState(state State) {
	if m.patCount == 0 {
		if state.id != 0 {
			panic("ahocorasick: invalid state")
		}
		return
	}
	if state.id < 0 || int(state.id) >= len(m.matchCount) {
		panic("ahocorasick: invalid state")
	}
}

// Step advances the automaton from state by one byte b and returns the next
// state. It panics if state is out of range for m. Callers must not pass a
// State obtained from a different Matcher.
func (m *Matcher) Step(state State, b byte) State {
	m.validateState(state)
	if m.patCount == 0 {
		return State{}
	}
	if dfa := m.dfa; dfa != nil {
		return State{id: dfa[(int(state.id)<<m.strideShift)|int(m.byteClass[b])]}
	}
	return State{id: m.stepSparse(state.id, b)}
}

// HasMatch reports whether one or more patterns end at state. It panics if
// state is out of range for m. Callers must not pass a State obtained from a
// different Matcher.
func (m *Matcher) HasMatch(state State) bool {
	m.validateState(state)
	if m.patCount == 0 {
		return false
	}
	return m.matchCount[state.id] != 0
}

// MatchCount returns the number of patterns ending at state, including
// overlapping suffix patterns. It panics if state is out of range for m.
// Callers must not pass a State obtained from a different Matcher.
func (m *Matcher) MatchCount(state State) int {
	m.validateState(state)
	if m.patCount == 0 {
		return 0
	}
	return int(m.matchCount[state.id])
}

// MatchesAt yields every Match ending at state with End set to end and Start
// set to end - PatternLen(match.Pattern), in the same order as FindAll. It
// stops immediately when yield returns false and panics if state is out of
// range for m. Callers must not pass a State obtained from a different
// Matcher.
func (m *Matcher) MatchesAt(state State, end int) iter.Seq[Match] {
	m.validateState(state)
	return func(yield func(Match) bool) {
		if m.patCount == 0 || m.matchCount[state.id] == 0 {
			return
		}
		m.emitMatches(state.id, end, yield)
	}
}

// PatternLen returns the byte length of pattern idx. It panics if idx is
// outside [0, m.PatternCount()).
func (m *Matcher) PatternLen(idx int) int {
	if idx < 0 || idx >= m.patCount {
		panic("ahocorasick: pattern index out of range")
	}
	return int(m.patLens[idx])
}

// String returns a compact summary of the matcher.
func (m *Matcher) String() string {
	return fmt.Sprintf("ahocorasick[patterns=%d states=%d]", m.patCount, len(m.matchCount))
}
