package dethash

import (
	"strings"
	"testing"
)

func TestSum128_MatchesStringAcrossLengths(t *testing.T) {
	t.Parallel()
	for n := range 65 {
		s := strings.Repeat("abcdefghij012345", (n/16)+1)[:n]
		b := []byte(s)
		h1b, h2b := Sum128(b)
		h1s, h2s := Sum128String(s)
		if h1b != h1s || h2b != h2s {
			t.Fatalf("len=%d mismatch: bytes=(%#x,%#x) string=(%#x,%#x)", n, h1b, h2b, h1s, h2s)
		}
		if Sum64(b) != h1b || Sum64String(s) != h1s {
			t.Fatalf("len=%d Sum64 mismatch", n)
		}
	}
}

func TestSum128_DeterministicAndDistinct(t *testing.T) {
	t.Parallel()
	h1Empty, h2Empty := Sum128(nil)
	h1Empty2, h2Empty2 := Sum128String("")
	if h1Empty != h1Empty2 || h2Empty != h2Empty2 {
		t.Fatalf("empty mismatch")
	}
	h1A, h2A := Sum128String("hello")
	h1B, h2B := Sum128String("hellp")
	if h1A == h1B && h2A == h2B {
		t.Fatalf("expected distinct digests for hello vs hellp")
	}
}

func TestSum128_ZeroAllocs(t *testing.T) {
	data := []byte("benchmark-key-0123456789abcdef")
	str := "benchmark-key-0123456789abcdef"
	var sink uint64
	if allocs := testing.AllocsPerRun(100, func() {
		h1, h2 := Sum128(data)
		sink = h1 ^ h2
	}); allocs != 0 {
		t.Fatalf("Sum128 allocs = %v, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() {
		h1, h2 := Sum128String(str)
		sink = h1 ^ h2
	}); allocs != 0 {
		t.Fatalf("Sum128String allocs = %v, want 0", allocs)
	}
	_ = sink
}
