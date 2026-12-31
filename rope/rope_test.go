package rope

import (
	"slices"
	"strings"
	"testing"
)

func TestRope_EmptyAndZeroValue(t *testing.T) {
	t.Parallel()
	var z Rope
	e := New("")
	for _, r := range []*Rope{&z, e} {
		if r.Len() != 0 || r.LineCount() != 1 || r.String() != "" {
			t.Fatalf("unexpected empty state: len=%d lines=%d str=%q", r.Len(), r.LineCount(), r.String())
		}
		if r.Line(0) != "" || r.LineStart(0) != 0 {
			t.Fatal("unexpected empty line 0")
		}
		if line, col := r.OffsetToLineCol(0); line != 0 || col != 0 {
			t.Fatalf("OffsetToLineCol(0) = (%d, %d)", line, col)
		}
		if off := r.LineColToOffset(0, 0); off != 0 {
			t.Fatalf("LineColToOffset(0, 0) = %d", off)
		}
		if r.Slice(0, 0) != "" {
			t.Fatal("expected empty Slice(0, 0)")
		}
		r.Insert(0, "")
		r.Delete(0, 0)
		r.Replace(0, 0, "")
		if slices.Collect(r.Chunks()) != nil {
			t.Fatal("expected no chunks on empty rope")
		}
		if !slices.Equal(slices.Collect(r.Lines()), []string{""}) {
			t.Fatalf("empty Lines() = %v", slices.Collect(r.Lines()))
		}
		c := r.Clone()
		if c.Len() != 0 {
			t.Fatal("expected empty Clone")
		}
	}
}

func TestRope_EditLinesAndBounds(t *testing.T) {
	t.Parallel()
	text := strings.Repeat("alpha beta gamma\n", 40) + "final line"
	r := New(text)
	if r.String() != text || r.LineCount() != 41 {
		t.Fatalf("mismatch: len=%d lines=%d", r.Len(), r.LineCount())
	}
	if got := r.Line(40); got != "final line" {
		t.Fatalf("Line(40) = %q", got)
	}
	if got := r.ByteAt(0); got != 'a' {
		t.Fatalf("ByteAt(0) = %q", got)
	}
	if got := r.ByteAt(r.Len() - 1); got != 'e' {
		t.Fatalf("ByteAt(last) = %q", got)
	}
	if got := r.Slice(0, 5); got != "alpha" {
		t.Fatalf("Slice(0,5) = %q", got)
	}
	c := r.Clone()
	r.Insert(0, "HEAD\n")
	r.Delete(5, 11)
	r.Replace(r.Len()-4, r.Len(), "TAIL")
	if c.String() != text {
		t.Fatal("Clone mutated")
	}
	if !strings.HasPrefix(r.String(), "HEAD\n") || !strings.HasSuffix(r.String(), "TAIL") {
		t.Fatalf("unexpected edits: %q", r.String()[:20])
	}

	// Early breaks on Chunks and Lines.
	cnt := 0
	for range r.Chunks() {
		cnt++
		break
	}
	for range r.Lines() {
		cnt++
		break
	}
	if cnt != 2 {
		t.Fatalf("early break count = %d, want 2", cnt)
	}

	// Trigger AVL single/double rotations and boundary leaf coalescing.
	tall := New(strings.Repeat("0123456789\n", 1000))
	tiny := New("z")
	tall.root = join(tall.root, tiny.root)
	// Insert big chunk at offset 1 to force left-heavy rebalance and double
	// rotation.
	big := strings.Repeat("x", 1000)
	rebuilt := New(strings.Repeat("a", 200))
	rebuilt.Insert(10, strings.Repeat("b", 200))
	rebuilt.Insert(5, big)
	rebuilt.Insert(rebuilt.Len()-5, big)
	rebuilt.Delete(rebuilt.Len()/3, 2*rebuilt.Len()/3)
	// Directly exercise boundary coalescing (height <= 2, short leftTail).
	leftBranch := makeBranch(newLeaf(strings.Repeat("L", 200)), newLeaf("ab"))
	rightBranch := makeBranch(newLeaf("cd"), newLeaf(strings.Repeat("R", 200)))
	coalesced := &Rope{root: join(leftBranch, rightBranch)}
	if coalesced.Len() != 404 {
		t.Fatalf("coalesced len = %d, want 404", coalesced.Len())
	}
	// Exercise nodeHeight(nil) == 0 via rebalance on tall skewed join.
	skew := buildFromString(strings.Repeat("s", 1600))
	single := newLeaf("q")
	skew = joinRaw(single, skew)
	skew = joinRaw(skew, newLeaf("w"))
	skew = joinRaw(newLeaf("e"), skew)
	// Double rotations directly.
	lr := makeBranch(makeBranch(newLeaf("a"), makeBranch(newLeaf("b"), newLeaf("c"))), newLeaf("d"))
	lr = rebalance(lr)
	rl := makeBranch(newLeaf("a"), makeBranch(makeBranch(newLeaf("b"), newLeaf("c")), newLeaf("d")))
	rl = rebalance(rl)
	checkAVLTest(t, lr)
	checkAVLTest(t, rl)
	checkAVLTest(t, skew)
	if got := (&Rope{root: lr}).String(); got != "abcd" {
		t.Fatalf("lr String() = %q, want abcd", got)
	}
	if got := (&Rope{root: rl}).String(); got != "abcd" {
		t.Fatalf("rl String() = %q, want abcd", got)
	}
	if got := (&Rope{root: skew}).String(); got != "eq"+strings.Repeat("s", 1600)+"w" {
		t.Fatalf("skew String() mismatch: len=%d", len(got))
	}
	// Multi-chunk Slice across left and right subtrees.
	if s := tall.Slice(100, 600); len(s) != 500 {
		t.Fatalf("Slice len = %d, want 500", len(s))
	}
	// Exact split at leftLen.
	exact := makeBranch(newLeaf("hello"), newLeaf("world"))
	el, er := split(exact, 5)
	if el.leaf != "hello" || er.leaf != "world" {
		t.Fatalf("exact split failed")
	}
	// JoinRaw handles nil on either side.
	if joinRaw(nil, el) != el || joinRaw(er, nil) != er {
		t.Fatal("joinRaw nil failed")
	}
	// Regression: many single-byte inserts into a tall rope must coalesce.
	bigText := New(strings.Repeat("line of text\n", 320))
	for i := range 500 {
		bigText.Insert(bigText.Len()/2+i%5, "x")
	}
	chunks := len(slices.Collect(bigText.Chunks()))
	if chunks > bigText.Len()/32 {
		t.Fatalf("excessive leaf fragmentation: %d chunks for %d bytes", chunks, bigText.Len())
	}
	// Small leaf coalescing and multi-level AVL rotations.
	small := New("a")
	for range 100 {
		small.Insert(small.Len()/2, "xy")
	}
	for small.Len() > 10 {
		small.Delete(0, 5)
	}
	small.Clear()
	if small.Len() != 0 {
		t.Fatal("Clear failed")
	}

	// Bounds panics on a multi-leaf rope.
	ml := New(strings.Repeat("abcd\n", 300))
	panics := []struct {
		name string
		fn   func()
	}{
		{name: "ByteAt_neg", fn: func() { ml.ByteAt(-1) }},
		{name: "ByteAt_oob", fn: func() { ml.ByteAt(ml.Len()) }},
		{name: "Slice_neg_start", fn: func() { ml.Slice(-1, 1) }},
		{name: "Slice_inverted", fn: func() { ml.Slice(2, 1) }},
		{name: "Slice_oob_end", fn: func() { ml.Slice(0, ml.Len()+1) }},
		{name: "Insert_neg", fn: func() { ml.Insert(-1, "x") }},
		{name: "Insert_oob", fn: func() { ml.Insert(ml.Len()+1, "x") }},
		{name: "Delete_neg_start", fn: func() { ml.Delete(-1, 1) }},
		{name: "Delete_inverted", fn: func() { ml.Delete(2, 1) }},
		{name: "Delete_oob_end", fn: func() { ml.Delete(0, ml.Len()+1) }},
		{name: "Replace_neg_start", fn: func() { ml.Replace(-1, 0, "x") }},
		{name: "LineStart_neg", fn: func() { ml.LineStart(-1) }},
		{name: "LineStart_oob", fn: func() { ml.LineStart(ml.LineCount()) }},
		{name: "Line_neg", fn: func() { ml.Line(-1) }},
		{name: "Line_oob", fn: func() { ml.Line(ml.LineCount()) }},
		{name: "OffsetToLineCol_neg", fn: func() { ml.OffsetToLineCol(-1) }},
		{name: "OffsetToLineCol_oob", fn: func() { ml.OffsetToLineCol(ml.Len() + 1) }},
		{name: "LineColToOffset_neg_line", fn: func() { ml.LineColToOffset(-1, 0) }},
		{name: "LineColToOffset_oob_line", fn: func() { ml.LineColToOffset(ml.LineCount(), 0) }},
		{name: "LineColToOffset_neg_col", fn: func() { ml.LineColToOffset(0, -1) }},
		{name: "LineColToOffset_oob_col", fn: func() { ml.LineColToOffset(0, 5) }},
	}
	for _, tc := range panics {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				if rec := recover(); rec == nil {
					t.Fatalf("expected panic for %s", tc.name)
				}
			}()
			tc.fn()
		})
	}
}
