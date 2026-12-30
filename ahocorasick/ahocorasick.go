// Package ahocorasick provides a multi-pattern byte and string matcher using
// the Aho-Corasick automaton.
//
// [Matcher] scans input text in a single linear pass and reports every match,
// including overlapping patterns. It implements [fmt.Stringer] and performs
// zero heap allocations during read operations ([Matcher.Contains],
// [Matcher.ContainsString], [Matcher.Count], [Matcher.CountString],
// [Matcher.FindAll], and [Matcher.FindAllString]). Choose ahocorasick for
// log classification, keyword scanning, or multi-pattern rule matching.
//
// # Complexity
//
// Let M be the total byte length of all patterns, n be the byte length of the
// searched text, and k be the number of reported matches:
//
//   - New, NewBytes: O(M) build time and space
//   - Contains, ContainsString, Count, CountString: O(n), 0 allocs/op
//   - FindAll, FindAllString: O(n + k), 0 allocs/op
//   - PatternCount: O(1)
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
	"slices"
)

const denseThreshold = 8

var _ fmt.Stringer = (*Matcher)(nil)

// Match describes a single pattern occurrence in the searched text.
// Pattern is the index into the slice passed to New or NewBytes.
// Start and End are byte offsets defining the half-open range [Start, End).
type Match struct {
	Pattern int
	Start   int
	End     int
}

type edge struct {
	b    byte
	next int32
}

type state struct {
	edges    []edge
	dense    *[256]int32
	fail     int32
	dictLink int32
	outStart int32
	outLen   int32
}

// Matcher is a compiled Aho-Corasick automaton. Its zero value is an empty
// matcher that reports no matches.
type Matcher struct {
	states   []state
	outputs  []int
	patLens  []int
	patCount int
}

// New compiles an Aho-Corasick Matcher from string patterns. It panics if any
// pattern is empty.
func New(patterns []string) *Matcher {
	raw := make([][]byte, len(patterns))
	for i, p := range patterns {
		raw[i] = []byte(p)
	}
	return NewBytes(raw)
}

// NewBytes compiles an Aho-Corasick Matcher from byte-slice patterns. It
// panics if any pattern is empty.
func NewBytes(patterns [][]byte) *Matcher {
	if len(patterns) == 0 {
		return &Matcher{}
	}
	m := &Matcher{
		states:  []state{{}},
		patLens: make([]int, len(patterns)),
	}
	m.patCount = len(patterns)
	outBuckets := make([][]int, 1)

	for idx, pat := range patterns {
		if len(pat) == 0 {
			panic("ahocorasick: pattern cannot be empty")
		}
		m.patLens[idx] = len(pat)
		cur := int32(0)
		for _, b := range pat {
			next := m.findTransition(cur, b)
			if next == 0 {
				next = int32(len(m.states))
				m.states = append(m.states, state{})
				outBuckets = append(outBuckets, nil)
				m.addTransition(cur, b, next)
			}
			cur = next
		}
		outBuckets[cur] = append(outBuckets[cur], idx)
	}

	m.buildFailureLinks(outBuckets)

	// Flatten per-state outputs into a single contiguous slice.
	totalOut := 0
	for _, b := range outBuckets {
		totalOut += len(b)
	}
	m.outputs = make([]int, 0, totalOut)
	for i, b := range outBuckets {
		if len(b) > 0 {
			m.states[i].outStart = int32(len(m.outputs))
			m.states[i].outLen = int32(len(b))
			m.outputs = append(m.outputs, b...)
		}
	}
	return m
}

func (m *Matcher) findTransition(st int32, b byte) int32 {
	s := &m.states[st]
	if s.dense != nil {
		return s.dense[b]
	}
	lo, hi := 0, len(s.edges)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if s.edges[mid].b < b {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(s.edges) && s.edges[lo].b == b {
		return s.edges[lo].next
	}
	return 0
}

func (m *Matcher) addTransition(st int32, b byte, next int32) {
	s := &m.states[st]
	if s.dense != nil {
		s.dense[b] = next
		return
	}
	if len(s.edges) >= denseThreshold {
		var table [256]int32
		for _, e := range s.edges {
			table[e.b] = e.next
		}
		table[b] = next
		s.dense = &table
		s.edges = nil
		return
	}
	lo, hi := 0, len(s.edges)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if s.edges[mid].b < b {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	s.edges = slices.Insert(s.edges, lo, edge{b: b, next: next})
}

func (m *Matcher) forEachEdge(st int32, fn func(byte, int32)) {
	s := &m.states[st]
	if s.dense != nil {
		for b, next := range s.dense {
			if next != 0 {
				fn(byte(b), next)
			}
		}
		return
	}
	for _, e := range s.edges {
		fn(e.b, e.next)
	}
}

func (m *Matcher) buildFailureLinks(outBuckets [][]int) {
	queue := make([]int32, 0, len(m.states))
	m.forEachEdge(0, func(_ byte, child int32) {
		queue = append(queue, child)
	})
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		m.forEachEdge(u, func(b byte, child int32) {
			f := m.states[u].fail
			for f != 0 && m.findTransition(f, b) == 0 {
				f = m.states[f].fail
			}
			if target := m.findTransition(f, b); target != 0 {
				m.states[child].fail = target
			}
			failSt := m.states[child].fail
			if len(outBuckets[failSt]) > 0 {
				m.states[child].dictLink = failSt
			} else {
				m.states[child].dictLink = m.states[failSt].dictLink
			}
			queue = append(queue, child)
		})
	}
}

func (m *Matcher) step(st int32, b byte) int32 {
	for st != 0 && m.findTransition(st, b) == 0 {
		st = m.states[st].fail
	}
	return m.findTransition(st, b)
}

// FindAll yields every Match found in text in order of end offset, including
// overlapping matches. It stops immediately when yield returns false.
func (m *Matcher) FindAll(text []byte) iter.Seq[Match] {
	return func(yield func(Match) bool) {
		if m.patCount == 0 {
			return
		}
		st := int32(0)
		for i, b := range text {
			st = m.step(st, b)
			end := i + 1
			for cur := st; cur != 0; cur = m.states[cur].dictLink {
				s := &m.states[cur]
				for j := range s.outLen {
					patIdx := m.outputs[s.outStart+j]
					if !yield(Match{
						Pattern: patIdx,
						Start:   end - m.patLens[patIdx],
						End:     end,
					}) {
						return
					}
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
		st := int32(0)
		for i := range len(text) {
			st = m.step(st, text[i])
			end := i + 1
			for cur := st; cur != 0; cur = m.states[cur].dictLink {
				s := &m.states[cur]
				for j := range s.outLen {
					patIdx := m.outputs[s.outStart+j]
					if !yield(Match{
						Pattern: patIdx,
						Start:   end - m.patLens[patIdx],
						End:     end,
					}) {
						return
					}
				}
			}
		}
	}
}

// Contains reports whether any pattern occurs in text.
func (m *Matcher) Contains(text []byte) bool {
	if m.patCount == 0 {
		return false
	}
	st := int32(0)
	for _, b := range text {
		st = m.step(st, b)
		if m.states[st].outLen > 0 || m.states[st].dictLink != 0 {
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
	st := int32(0)
	for i := range len(text) {
		st = m.step(st, text[i])
		if m.states[st].outLen > 0 || m.states[st].dictLink != 0 {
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
	total := 0
	st := int32(0)
	for _, b := range text {
		st = m.step(st, b)
		for cur := st; cur != 0; cur = m.states[cur].dictLink {
			total += int(m.states[cur].outLen)
		}
	}
	return total
}

// CountString returns the total number of pattern occurrences (including
// overlaps) in text without allocating.
func (m *Matcher) CountString(text string) int {
	if m.patCount == 0 {
		return 0
	}
	total := 0
	st := int32(0)
	for i := range len(text) {
		st = m.step(st, text[i])
		for cur := st; cur != 0; cur = m.states[cur].dictLink {
			total += int(m.states[cur].outLen)
		}
	}
	return total
}

// PatternCount returns the number of patterns compiled into the matcher.
func (m *Matcher) PatternCount() int {
	return m.patCount
}

// String returns a compact summary of the matcher.
func (m *Matcher) String() string {
	return fmt.Sprintf("ahocorasick[patterns=%d states=%d]", m.patCount, len(m.states))
}
