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

func TestSum128_GoldenVectors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		in     string
		wantH1 uint64
		wantH2 uint64
	}{
		{
			name:   "empty",
			in:     "",
			wantH1: 0x069e40c6272cc3f9,
			wantH2: 0x63857fbba5d21579,
		},
		{
			name:   "short_tail",
			in:     "hello",
			wantH1: 0x7b04ec31f439df68,
			wantH2: 0x7b5051937c0acd94,
		},
		{
			name:   "exact_8",
			in:     "01234567",
			wantH1: 0x01f537c16ffcb161,
			wantH2: 0xd9d115b65d46f3d7,
		},
		{
			name:   "long_tail_9",
			in:     "012345678",
			wantH1: 0x9b0247e01b775cee,
			wantH2: 0x5222744925a4bc85,
		},
		{
			name:   "exact_16",
			in:     "0123456789abcdef",
			wantH1: 0x0301043e82a712eb,
			wantH2: 0xff4ca284050d0118,
		},
		{
			name:   "two_blocks_32",
			in:     strings.Repeat("0123456789abcdef", 2),
			wantH1: 0x639aff035daf546a,
			wantH2: 0xb29822ea0918b58c,
		},
		{
			name:   "two_blocks_tail_33",
			in:     strings.Repeat("0123456789abcdef", 2) + "!",
			wantH1: 0xb2340b34ad6bf21c,
			wantH2: 0x762bb2ced7f3d6c7,
		},
		{
			name:   "len_47",
			in:     strings.Repeat("0123456789abcdef", 3)[:47],
			wantH1: 0x795d1f7d1b3e9a58,
			wantH2: 0x0dace5958f6a47ad,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h1b, h2b := Sum128([]byte(tc.in))
			if h1b != tc.wantH1 || h2b != tc.wantH2 {
				t.Fatalf("Sum128 = (%#016x, %#016x), want (%#016x, %#016x)", h1b, h2b, tc.wantH1, tc.wantH2)
			}
			h1s, h2s := Sum128String(tc.in)
			if h1s != tc.wantH1 || h2s != tc.wantH2 {
				t.Fatalf("Sum128String = (%#016x, %#016x), want (%#016x, %#016x)", h1s, h2s, tc.wantH1, tc.wantH2)
			}
			if got := Sum64([]byte(tc.in)); got != tc.wantH1 {
				t.Fatalf("Sum64 = %#016x, want %#016x", got, tc.wantH1)
			}
			if got := Sum64String(tc.in); got != tc.wantH1 {
				t.Fatalf("Sum64String = %#016x, want %#016x", got, tc.wantH1)
			}
		})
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
