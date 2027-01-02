package ahocorasick_test

import (
	"fmt"

	"github.com/lock14/collections/ahocorasick"
)

func ExampleMatcher_logClassification() {
	// Scan a log line in a single linear pass and report every matching rule,
	// including overlapping keywords.
	rules := []string{"ERROR", "ERR", "TIMEOUT", "OUT"}
	m := ahocorasick.New(rules)
	line := "ERROR upstream TIMEOUT after 5s"

	fmt.Printf("matcher: %s, patterns=%d\n", m.String(), m.PatternCount())
	fmt.Printf("has match: %v, total matches: %d\n",
		m.ContainsString(line), m.CountString(line))
	for match := range m.FindAllString(line) {
		fmt.Printf("%s [%d:%d]\n",
			rules[match.Pattern], match.Start, match.End)
	}
	// Output:
	// matcher: ahocorasick[patterns=4 states=16], patterns=4
	// has match: true, total matches: 4
	// ERR [0:3]
	// ERROR [0:5]
	// TIMEOUT [15:22]
	// OUT [19:22]
}

func ExampleNewBytes() {
	// Scan raw byte payloads for overlapping signatures without allocating.
	sigs := [][]byte{[]byte("he"), []byte("she"), []byte("hers")}
	m := ahocorasick.NewBytes(sigs)
	payload := []byte("ushers")

	fmt.Printf("contains signature: %v, count=%d\n",
		m.Contains(payload), m.Count(payload))
	for match := range m.FindAll(payload) {
		fmt.Printf("%s [%d:%d]\n",
			sigs[match.Pattern], match.Start, match.End)
	}
	// Output:
	// contains signature: true, count=3
	// she [1:4]
	// he [2:4]
	// hers [2:6]
}

func ExampleMatcher_streamingChunks() {
	// Advance a copyable State across chunk boundaries so patterns split
	// between reads are still matched at exact stream offsets.
	rules := []string{"TIMEOUT", "OUT", "RESET"}
	m := ahocorasick.New(rules)
	chunks := []string{"conn TIME", "OUT after ", "RESET"}

	st := m.StartState()
	offset := 0
	for _, chunk := range chunks {
		for i := range len(chunk) {
			st = m.Step(st, chunk[i])
			offset++
			if m.HasMatch(st) {
				fmt.Printf("end=%d count=%d:", offset, m.MatchCount(st))
				for hit := range m.MatchesAt(st, offset) {
					fmt.Printf(" %s[%d:%d len=%d]",
						rules[hit.Pattern], hit.Start, hit.End, m.PatternLen(hit.Pattern))
				}
				fmt.Println()
			}
		}
	}
	// Output:
	// end=12 count=2: TIMEOUT[5:12 len=7] OUT[9:12 len=3]
	// end=24 count=1: RESET[19:24 len=5]
}
