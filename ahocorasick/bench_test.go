package ahocorasick_test

import (
	"strings"
	"testing"

	"github.com/lock14/collections/ahocorasick"
)

var (
	sinkBool bool
	sinkInt  int
)

func BenchmarkMatcher_ContainsString(b *testing.B) {
	m := ahocorasick.New([]string{"ERROR", "FATAL", "PANIC", "TIMEOUT", "REFUSED", "CORRUPT"})
	text := strings.Repeat("INFO request completed successfully status=200 latency=12ms\n", 100)
	b.ReportAllocs()
	for b.Loop() {
		sinkBool = m.ContainsString(text)
	}
}

func BenchmarkMatcher_FindAllString(b *testing.B) {
	m := ahocorasick.New([]string{"ERROR", "FATAL", "PANIC", "TIMEOUT", "REFUSED", "CORRUPT"})
	text := strings.Repeat("INFO ok\nERROR connection refused\nTIMEOUT upstream\n", 64)
	b.ReportAllocs()
	for b.Loop() {
		total := 0
		for match := range m.FindAllString(text) {
			total += match.Pattern
		}
		sinkInt = total
	}
}

func BenchmarkMatcher_Count(b *testing.B) {
	m := ahocorasick.New([]string{"ERROR", "FATAL", "PANIC", "TIMEOUT", "REFUSED", "CORRUPT"})
	data := []byte(strings.Repeat("INFO ok\nERROR retry\nTIMEOUT upstream\n", 64))
	b.ReportAllocs()
	for b.Loop() {
		sinkInt = m.Count(data)
	}
}

func BenchmarkMatcher_New(b *testing.B) {
	patterns := []string{"ERROR", "FATAL", "PANIC", "TIMEOUT", "REFUSED", "CORRUPT"}
	b.ReportAllocs()
	for b.Loop() {
		m := ahocorasick.New(patterns)
		sinkInt = m.PatternCount()
	}
}

func BenchmarkMatcher_Contains(b *testing.B) {
	m := ahocorasick.New([]string{"ERROR", "FATAL", "PANIC", "TIMEOUT", "REFUSED", "CORRUPT"})
	data := []byte(strings.Repeat("INFO request completed successfully status=200 latency=12ms\n", 100))
	b.ReportAllocs()
	for b.Loop() {
		sinkBool = m.Contains(data)
	}
}

func BenchmarkMatcher_FindAll(b *testing.B) {
	m := ahocorasick.New([]string{"ERROR", "FATAL", "PANIC", "TIMEOUT", "REFUSED", "CORRUPT"})
	data := []byte(strings.Repeat("INFO ok\nERROR connection refused\nTIMEOUT upstream\n", 64))
	b.ReportAllocs()
	for b.Loop() {
		total := 0
		for match := range m.FindAll(data) {
			total += match.Pattern
		}
		sinkInt = total
	}
}

func BenchmarkMatcher_CountString(b *testing.B) {
	m := ahocorasick.New([]string{"ERROR", "FATAL", "PANIC", "TIMEOUT", "REFUSED", "CORRUPT"})
	text := strings.Repeat("INFO ok\nERROR retry\nTIMEOUT upstream\n", 64)
	b.ReportAllocs()
	for b.Loop() {
		sinkInt = m.CountString(text)
	}
}

func BenchmarkMatcher_Step(b *testing.B) {
	m := ahocorasick.New([]string{"ERROR", "FATAL", "PANIC", "TIMEOUT", "REFUSED", "CORRUPT"})
	data := []byte(strings.Repeat("INFO request completed successfully status=200 latency=12ms\n", 100))
	b.ReportAllocs()
	for b.Loop() {
		st := m.StartState()
		hits := 0
		for _, ch := range data {
			st = m.Step(st, ch)
			if m.HasMatch(st) {
				hits += m.MatchCount(st)
			}
		}
		sinkInt = hits
	}
}

func BenchmarkMatcher_StepMatchesAt(b *testing.B) {
	m := ahocorasick.New([]string{"ERROR", "FATAL", "PANIC", "TIMEOUT", "REFUSED", "CORRUPT"})
	data := []byte(strings.Repeat("INFO ok\nERROR retry\nTIMEOUT upstream\n", 64))
	b.ReportAllocs()
	for b.Loop() {
		st := m.StartState()
		total := 0
		for i, ch := range data {
			st = m.Step(st, ch)
			if m.HasMatch(st) {
				for match := range m.MatchesAt(st, i+1) {
					total += match.Pattern
				}
			}
		}
		sinkInt = total
	}
}
