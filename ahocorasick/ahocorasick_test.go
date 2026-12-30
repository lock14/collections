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
