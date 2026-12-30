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
