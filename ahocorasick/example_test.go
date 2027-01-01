package ahocorasick_test

import (
	"fmt"

	"github.com/lock14/collections/ahocorasick"
)

func ExampleNew() {
	// Classify log lines in a single pass across multiple keywords.
	patterns := []string{"ERROR", "WARN", "TIMEOUT"}
	m := ahocorasick.New(patterns)
	line := "WARN upstream TIMEOUT after 5s"
	for match := range m.FindAllString(line) {
		fmt.Printf("%s [%d:%d]\n", patterns[match.Pattern], match.Start, match.End)
	}
	// Output:
	// WARN [0:4]
	// TIMEOUT [14:21]
}

func ExampleNewBytes() {
	m := ahocorasick.NewBytes([][]byte{[]byte("he"), []byte("she")})
	fmt.Println(m.Count([]byte("ushers")))
	// Output:
	// 2
}

func ExampleMatcher_FindAll() {
	m := ahocorasick.New([]string{"ab", "bc"})
	for match := range m.FindAll([]byte("abc")) {
		fmt.Println(match.Pattern, match.Start, match.End)
	}
	// Output:
	// 0 0 2
	// 1 1 3
}

func ExampleMatcher_FindAllString() {
	m := ahocorasick.New([]string{"ab", "bc"})
	for match := range m.FindAllString("abc") {
		fmt.Println(match.Pattern, match.Start, match.End)
	}
	// Output:
	// 0 0 2
	// 1 1 3
}

func ExampleMatcher_Contains() {
	m := ahocorasick.New([]string{"panic", "fatal"})
	fmt.Printf("panic: %v, ok: %v\n",
		m.Contains([]byte("runtime panic")), m.Contains([]byte("ok")))
	// Output:
	// panic: true, ok: false
}

func ExampleMatcher_ContainsString() {
	m := ahocorasick.New([]string{"panic", "fatal"})
	fmt.Printf("panic: %v, ok: %v\n",
		m.ContainsString("runtime panic"), m.ContainsString("ok"))
	// Output:
	// panic: true, ok: false
}

func ExampleMatcher_Count() {
	m := ahocorasick.New([]string{"aa"})
	fmt.Println(m.Count([]byte("aaaa")))
	// Output:
	// 3
}

func ExampleMatcher_CountString() {
	m := ahocorasick.New([]string{"aa"})
	fmt.Println(m.CountString("aaaa"))
	// Output:
	// 3
}

func ExampleMatcher_PatternCount() {
	m := ahocorasick.New([]string{"a", "b", "c"})
	fmt.Println(m.PatternCount())
	// Output:
	// 3
}

func ExampleMatcher_String() {
	m := ahocorasick.New([]string{"a", "b"})
	fmt.Println(m.String())
	// Output:
	// ahocorasick[patterns=2 states=3]
}
