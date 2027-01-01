package rope

import (
	"errors"
	"fmt"
	"io"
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

	// Bounds panics on a multi-leaf rope.
	ml := New(strings.Repeat("abcd\n", 3000))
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

func TestRope_BTreeHeightsSplitJoin(t *testing.T) {
	t.Parallel()

	// Heights 0, 1, 2, and 3 via buildTree and Clone.
	sizes := []int{200, 2000, 10000, 60000, 600000}
	for _, sz := range sizes {
		src := strings.Repeat("0123456789\n", sz/11+1)[:sz]
		r := New(src)
		checkBTreeTest(t, r.root)
		if r.String() != src {
			t.Fatalf("size %d mismatch", sz)
		}
		cp := r.Clone()
		checkBTreeTest(t, cp.root)
		if cp.String() != src {
			t.Fatalf("clone size %d mismatch", sz)
		}
	}

	// Equal-height and unequal-height joins with underfull and full roots.
	tall := New(strings.Repeat("T", 60000))
	mid := New(strings.Repeat("M", 6000))
	tiny := New("z")
	if tall.root.height() < 2 {
		t.Fatalf("expected height >= 2, got %d", tall.root.height())
	}
	j1 := &Rope{root: join(tall.root, tiny.root)}
	checkBTreeTest(t, j1.root)
	if j1.Len() != 60001 {
		t.Fatalf("j1 len = %d", j1.Len())
	}
	j2 := &Rope{root: join(New("a").root, New(strings.Repeat("B", 60000)).root)}
	checkBTreeTest(t, j2.root)
	if j2.Len() != 60001 {
		t.Fatalf("j2 len = %d", j2.Len())
	}
	j3 := &Rope{root: join(mid.root, New(strings.Repeat("R", 6000)).root)}
	checkBTreeTest(t, j3.root)
	if j3.Len() != 12000 {
		t.Fatalf("j3 len = %d", j3.Len())
	}
	j4 := &Rope{root: join(New(strings.Repeat("L", 60000)).root, New(strings.Repeat("R", 60000)).root)}
	checkBTreeTest(t, j4.root)
	if j4.Len() != 120000 {
		t.Fatalf("j4 len = %d", j4.Len())
	}

	// Exact split boundaries and mid-chunk splits.
	sTree := New(strings.Repeat("abcdefgh", 1000))
	l0, r0 := split(sTree.root, 0)
	if !l0.empty() || r0.byteLen() != 8000 {
		t.Fatal("split(0) failed")
	}
	lEnd, rEnd := split(sTree.root, 8000)
	if lEnd.byteLen() != 8000 || !rEnd.empty() {
		t.Fatal("split(len) failed")
	}
	firstChunkLen := len(leftmostLeaf(sTree.root).chunks[0])
	lExact, rExact := split(sTree.root, firstChunkLen)
	checkBTreeTest(t, lExact)
	checkBTreeTest(t, rExact)
	if lExact.byteLen() != firstChunkLen || rExact.byteLen() != 8000-firstChunkLen {
		t.Fatal("exact chunk split failed")
	}
	lMid, rMid := split(sTree.root, firstChunkLen/2)
	checkBTreeTest(t, lMid)
	checkBTreeTest(t, rMid)
	if (&Rope{root: join(lMid, rMid)}).String() != sTree.String() {
		t.Fatal("mid-chunk split+join mismatch")
	}

	// Nil/empty joins.
	if !joinRaw(tree{}, tree{}).empty() {
		t.Fatal("joinRaw empty failed")
	}
	if joinRaw(tree{}, lExact).byteLen() != firstChunkLen {
		t.Fatal("joinRaw left empty failed")
	}
	if joinRaw(lExact, tree{}).byteLen() != firstChunkLen {
		t.Fatal("joinRaw right empty failed")
	}

	// Equal-height branch combine overflow (> maxChildren) and height >= 2
	// split/join/clearTail.
	bigA := New(strings.Repeat("A", 36000)) // height 1, 9..10 leaves
	bigB := New(strings.Repeat("B", 36000)) // height 1, 9..10 leaves
	comb := &Rope{root: join(bigA.root, bigB.root)}
	checkBTreeTest(t, comb.root)
	if comb.root.height() < 2 || comb.Len() != 72000 {
		t.Fatalf("combineBranches overflow: height=%d len=%d", comb.root.height(), comb.Len())
	}
	// Trigger left-taller root overflow by joining a full height-2 tree with
	// a height-1 tree.
	huge := New(strings.Repeat("H", 400000))
	mid2 := New(strings.Repeat("m", 32000))
	hugeJoin := &Rope{root: join(huge.root, mid2.root)}
	checkBTreeTest(t, hugeJoin.root)
	if hugeJoin.Len() != 432000 {
		t.Fatalf("hugeJoin len = %d", hugeJoin.Len())
	}

	// Exercise fixUnderfullPair on branches (both merge and borrow).
	h1Left := New(strings.Repeat("1", 28000)).root
	h1Right := New(strings.Repeat("2", 28000)).root
	h1Sib := New(strings.Repeat("3", 36000)).root
	// Build a height-2 parent with an underfull left branch (5 children) and
	// a sibling that triggers merge (sum <= 12) and another that triggers
	// borrow (sum > 12).
	if h1Left.branch != nil && h1Right.branch != nil && h1Sib.branch != nil {
		// Merge case: 5 + 6 = 11 <= 12.
		pMerge := &branch{height: 2, count: 2}
		leftUnder := cloneTree(h1Left).branch
		for leftUnder.count >= minChildren {
			removeChildFromBranch(leftUnder, leftUnder.count-1)
		}
		rightSmall := cloneTree(h1Right).branch
		for rightSmall.count > minChildren {
			removeChildFromBranch(rightSmall, rightSmall.count-1)
		}
		pMerge.setChild(0, tree{branch: leftUnder})
		pMerge.setChild(1, tree{branch: rightSmall})
		pMerge.recompute()
		fixUnderfullPair(pMerge, 0)
		if pMerge.count != 1 {
			t.Fatalf("expected branch merge to 1 child, got %d", pMerge.count)
		}
		checkBTreeNodeTest(t, pMerge.child(0), true, 1)

		// Borrow case: 5 + 8 = 13 > 12.
		pBorrow := &branch{height: 2, count: 2}
		leftUnder2 := cloneTree(h1Left).branch
		for leftUnder2.count >= minChildren {
			removeChildFromBranch(leftUnder2, leftUnder2.count-1)
		}
		rightBig := cloneTree(h1Sib).branch
		for rightBig.count > minChildren+2 {
			removeChildFromBranch(rightBig, rightBig.count-1)
		}
		pBorrow.setChild(0, tree{branch: leftUnder2})
		pBorrow.setChild(1, tree{branch: rightBig})
		pBorrow.recompute()
		fixUnderfullPair(pBorrow, 0)
		if pBorrow.count != 2 || pBorrow.children[0].count != minChildren {
			t.Fatalf("expected branch borrow, got count=%d left=%d", pBorrow.count, pBorrow.children[0].count)
		}
		checkBTreeNodeTest(t, tree{branch: pBorrow}, true, 2)
	}

	// Delete an entire single chunk from a multi-chunk leaf (newLen == 0 path).
	delChunk := New(strings.Repeat("Q", 3000))
	c0Len := len(leftmostLeaf(delChunk.root).chunks[0])
	delChunk.Delete(0, c0Len)
	checkBTreeTest(t, delChunk.root)
	if delChunk.Len() != 3000-c0Len {
		t.Fatalf("delete whole chunk len = %d", delChunk.Len())
	}
	// Delete a chunk down to 1..127 bytes inside a middle chunk (coalesce).
	delMid := New(strings.Repeat("W", 3000))
	midLf := leftmostLeaf(delMid.root)
	midStart := len(midLf.chunks[0])
	midLen := len(midLf.chunks[1])
	delMid.Delete(midStart, midStart+midLen-10)
	checkBTreeTest(t, delMid.root)
	if delMid.Len() != 3000-(midLen-10) {
		t.Fatalf("delete mid chunk len = %d", delMid.Len())
	}
	// Delete an entire single-chunk leaf to empty (depth == 0, lf.count == 0).
	one := New("hello")
	one.Delete(0, 5)
	if !one.root.empty() {
		t.Fatal("expected empty root after full single-chunk delete")
	}
	// Delete a single chunk directly via tryReplaceInLeaf on a root leaf.
	one.root = tree{leaf: newSingleLeaf("abc")}
	if !one.tryReplaceInLeaf(0, 3, "") || !one.root.empty() {
		t.Fatal("tryReplaceInLeaf empty root failed")
	}
	// Exercise height >= 2 removeChildFromBranch.
	twoLevel := New(strings.Repeat("Z", 120000)).root.branch
	if twoLevel != nil && twoLevel.height >= 2 {
		origCount := twoLevel.count
		removeChildFromBranch(twoLevel, 0)
		if twoLevel.count != origCount-1 {
			t.Fatalf("removeChildFromBranch height>=2 count=%d want %d", twoLevel.count, origCount-1)
		}
	}
}

func TestRope_InPlaceEditsAndFragmentation(t *testing.T) {
	t.Parallel()

	// Single-chunk fits, splits, leaf splits, and cascading branch splits.
	r := New(strings.Repeat("a", 400))
	for i := range 200 {
		r.Insert(r.Len()/2, strings.Repeat("b", 400))
		checkBTreeTest(t, r.root)
		if r.Len() != 400*(i+2) {
			t.Fatalf("len mismatch at %d: %d", i, r.Len())
		}
	}
	if r.root.height() < 2 {
		t.Fatalf("expected cascading branch splits to reach height >= 2, got %d", r.root.height())
	}

	// Delete whole chunk, intra-leaf coalescing, cross-leaf coalescing, full
	// delete, and multi-leaf delete.
	d := New(strings.Repeat("x", 16000))
	d.Delete(4000, 12000)
	checkBTreeTest(t, d.root)
	if d.Len() != 8000 {
		t.Fatalf("d len = %d, want 8000", d.Len())
	}
	d.Replace(10, 20, "PATCH\n")
	checkBTreeTest(t, d.root)
	d.Delete(0, d.Len())
	if d.Len() != 0 || !d.root.empty() {
		t.Fatal("full delete failed")
	}

	// Regression: many 1-byte inserts into a large rope must coalesce.
	bigText := New(strings.Repeat("line of text\n", 1000))
	for i := range 500 {
		bigText.Insert(bigText.Len()/2+i%5, "x")
	}
	checkBTreeTest(t, bigText.root)
	chunks := len(slices.Collect(bigText.Chunks()))
	if chunks > bigText.Len()/64+1 {
		t.Fatalf("excessive leaf fragmentation: %d chunks for %d bytes", chunks, bigText.Len())
	}

	// Small repeated inserts and deletes on root leaf.
	small := New("a")
	for range 100 {
		small.Insert(small.Len()/2, "xy")
		checkBTreeTest(t, small.root)
	}
	for small.Len() > 10 {
		small.Delete(0, 5)
		checkBTreeTest(t, small.root)
	}
	small.Clear()
	if small.Len() != 0 {
		t.Fatal("Clear failed")
	}
}

func TestRope_LongSingleLineAndCrossLeafQueries(t *testing.T) {
	t.Parallel()

	// Single line spanning multiple leaves (> 10 KiB with no newline), flanked
	// by short lines.
	longLine := strings.Repeat("Z", 10000)
	text := "head\n" + longLine + "\ntail"
	r := New(text)
	checkBTreeTest(t, r.root)
	if r.LineCount() != 3 {
		t.Fatalf("LineCount = %d, want 3", r.LineCount())
	}
	if got := r.Line(1); got != longLine {
		t.Fatalf("Line(1) len = %d, want %d", len(got), len(longLine))
	}
	if l, c := r.OffsetToLineCol(5 + 9000); l != 1 || c != 9000 {
		t.Fatalf("OffsetToLineCol = (%d, %d), want (1, 9000)", l, c)
	}
	if off := r.LineColToOffset(1, 9000); off != 5+9000 {
		t.Fatalf("LineColToOffset = %d, want %d", off, 5+9000)
	}
	if got := r.Slice(2, 120); got != text[2:120] {
		t.Fatalf("Slice mismatch")
	}
	if !slices.Equal(slices.Collect(r.Lines()), []string{"head", longLine, "tail"}) {
		t.Fatal("Lines mismatch")
	}
	// Trailing newline matches strings.Split.
	tr := New("a\nb\n")
	if !slices.Equal(slices.Collect(tr.Lines()), []string{"a", "b", ""}) {
		t.Fatalf("trailing newline Lines() = %v", slices.Collect(tr.Lines()))
	}
}
func TestRope_BranchCoverage(t *testing.T) {
	t.Parallel()

	// Insert empty and large text at start, middle, and end.
	r := New("hello")
	r.Insert(0, "")
	big := strings.Repeat("A", maxLeafBytes+100)
	r.Insert(0, big)
	r.Insert(r.Len()/2, big)
	r.Insert(r.Len(), big)
	want := big[:len(big)/2+2] + big + big[len(big)/2+2:] + "hello" + big
	if r.Len() != 5+3*len(big) {
		t.Fatalf("large Insert len = %d, want %d", r.Len(), 5+3*len(big))
	}
	if got := r.String(); got != want {
		t.Fatalf("large Insert string mismatch: got len %d, want len %d", len(got), len(want))
	}
	// Exact multiple of maxLeafBytes exercises buildTree chunk rounding.
	exact2 := strings.Repeat("Z", 2*maxLeafBytes)
	if got := New(exact2).String(); got != exact2 {
		t.Fatalf("exact 2*maxLeafBytes roundtrip mismatch: len=%d", len(got))
	}

	// replaceRange start==end (empty & non-empty) and full replacement.
	r.replaceRange(5, 5, "")
	r.replaceRange(5, 5, "X")
	if r.ByteAt(5) != 'X' {
		t.Fatalf("replaceRange insert failed: %q", r.ByteAt(5))
	}
	r.replaceRange(0, r.Len(), "replaced")
	if r.String() != "replaced" {
		t.Fatalf("full replaceRange = %q, want %q", r.String(), "replaced")
	}

	// tryReplaceInLeaf: delete entire single-chunk root.
	r.Delete(0, r.Len())
	if r.Len() != 0 || !r.root.empty() {
		t.Fatalf("expected empty root after full delete, len=%d", r.Len())
	}

	// Line / OffsetToLineCol / LineColToOffset / Lines edge cases.
	multiline := New(strings.Repeat("a", maxLeafBytes+50) + "\n" + strings.Repeat("b", maxLeafBytes+50) + "\n")
	if got := multiline.Line(2); got != "" {
		t.Fatalf("trailing empty line = %q, want empty", got)
	}
	if line, col := multiline.OffsetToLineCol(multiline.Len()); line != 2 || col != 0 {
		t.Fatalf("OffsetToLineCol(len) = (%d, %d), want (2, 0)", line, col)
	}
	if off := multiline.LineColToOffset(2, 0); off != multiline.Len() {
		t.Fatalf("LineColToOffset(2, 0) = %d, want %d", off, multiline.Len())
	}
	count := 0
	for range multiline.Lines() {
		count++
		if count == 1 {
			break
		}
	}
	if count != 1 {
		t.Fatalf("Lines early break count = %d, want 1", count)
	}

	// tryReplaceInLeaf: small-chunk delete & coalesce left/right/rejected/in-place.
	lf := &leaf{count: 5}
	for i := range 5 {
		lf.chunks[i] = strings.Repeat(string(rune('a'+i)), maxLeafBytes)
	}
	lf.recompute()
	rLeaf := &Rope{root: tree{leaf: lf}}
	// Delete middle chunk down to tiny string when neighbors are full -> in-place update.
	midStart := 2 * maxLeafBytes
	rLeaf.replaceRange(midStart, midStart+maxLeafBytes-2, "")
	if rLeaf.root.leaf.count != 5 || len(rLeaf.root.leaf.chunks[2]) != 2 {
		t.Fatalf("expected in-place tiny chunk, count=%d chunkLen=%d", rLeaf.root.leaf.count, len(rLeaf.root.leaf.chunks[2]))
	}
	// Make chunk 1 small enough to coalesce left with chunk 2.
	lf.chunks[1] = strings.Repeat("b", 10)
	lf.recompute()
	rLeaf.replaceRange(maxLeafBytes+10, maxLeafBytes+10+1, "z")
	if rLeaf.root.leaf.count != 4 {
		t.Fatalf("expected left coalesce to count=4, got %d", rLeaf.root.leaf.count)
	}
	// Make chunk 2 small enough to coalesce right with chunk 3.
	lf = &leaf{count: 5}
	for i := range 5 {
		lf.chunks[i] = strings.Repeat(string(rune('a'+i)), maxLeafBytes)
	}
	lf.chunks[3] = strings.Repeat("d", 10)
	lf.recompute()
	rLeaf = &Rope{root: tree{leaf: lf}}
	rLeaf.replaceRange(2*maxLeafBytes, 2*maxLeafBytes+maxLeafBytes-2, "")
	if rLeaf.root.leaf.count != 4 {
		t.Fatalf("expected right coalesce to count=4, got %d", rLeaf.root.leaf.count)
	}
	// Non-root underfull leaf rejects empty chunk delete and coalesce.
	makeUnderfullRoot := func() *Rope {
		l1 := &leaf{count: minLeafChunks}
		for i := range minLeafChunks {
			l1.chunks[i] = strings.Repeat("x", minLeafBytes)
		}
		l1.recompute()
		l2 := &leaf{count: minLeafChunks}
		for i := range minLeafChunks {
			l2.chunks[i] = strings.Repeat("y", minLeafBytes)
		}
		l2.recompute()
		br := &branch{height: 1, count: 2}
		br.setChild(0, tree{leaf: l1})
		br.setChild(1, tree{leaf: l2})
		br.recompute()
		return &Rope{root: tree{branch: br}}
	}
	uf := makeUnderfullRoot()
	uf.replaceRange(minLeafBytes, 2*minLeafBytes, "")
	if uf.Len() != (2*minLeafChunks-1)*minLeafBytes {
		t.Fatalf("underfull delete len = %d", uf.Len())
	}
	uf2 := makeUnderfullRoot()
	uf2.replaceRange(minLeafBytes, 2*minLeafBytes-2, "")
	if uf2.Len() != (2*minLeafChunks-1)*minLeafBytes+2 {
		t.Fatalf("underfull tiny replace len = %d", uf2.Len())
	}

	// fixUnderfullPair: leaf merge and leaf borrow.
	lSmall := &leaf{count: 1}
	lSmall.chunks[0] = strings.Repeat("l", minLeafBytes)
	lSmall.recompute()
	rSmall := &leaf{count: minLeafChunks}
	for i := range minLeafChunks {
		rSmall.chunks[i] = strings.Repeat("r", minLeafBytes)
	}
	rSmall.recompute()
	brMerge := &branch{height: 1, count: 2}
	brMerge.setChild(0, tree{leaf: lSmall})
	brMerge.setChild(1, tree{leaf: rSmall})
	brMerge.recompute()
	fixUnderfullPair(brMerge, 0)
	if brMerge.count != 1 || brMerge.leaves[0].count != 1+minLeafChunks {
		t.Fatalf("expected leaf merge, count=%d", brMerge.count)
	}

	lSmall2 := &leaf{count: 1}
	lSmall2.chunks[0] = strings.Repeat("l", minLeafBytes)
	lSmall2.recompute()
	rFull := &leaf{count: maxLeafChunks}
	for i := range maxLeafChunks {
		rFull.chunks[i] = strings.Repeat("r", minLeafBytes)
	}
	rFull.recompute()
	brBorrow := &branch{height: 1, count: 2}
	brBorrow.setChild(0, tree{leaf: lSmall2})
	brBorrow.setChild(1, tree{leaf: rFull})
	brBorrow.recompute()
	fixUnderfullPair(brBorrow, 0)
	if brBorrow.count != 2 || brBorrow.leaves[0].count != 2 || brBorrow.leaves[1].count != maxLeafChunks-1 {
		t.Fatalf("expected leaf borrow, count=%d left=%d right=%d", brBorrow.count, brBorrow.leaves[0].count, brBorrow.leaves[1].count)
	}

	// removeLeftmostChunk: single-chunk leaf and height>=2 branch collapse.
	one := &leaf{count: 1}
	one.chunks[0] = "z"
	one.recompute()
	if got := removeLeftmostChunk(tree{leaf: one}); !got.empty() {
		t.Fatal("expected empty tree after removing sole chunk")
	}
	h2 := buildTree(strings.Repeat("h", maxLeafBytes*maxLeafChunks*maxChildren+maxLeafBytes*4))
	if h2.height() < 2 {
		t.Fatalf("expected height>=2, got %d", h2.height())
	}
	h2Len := h2.byteLen()
	h2 = removeLeftmostChunk(h2)
	if h2.byteLen() >= h2Len {
		t.Fatalf("removeLeftmostChunk on h>=2 did not shrink: %d >= %d", h2.byteLen(), h2Len)
	}

	// joinRaw / joinRight / joinLeft: height increase with overflow on full branches.
	makeFullH1 := func(ch byte) tree {
		b := &branch{height: 1, count: maxChildren}
		for i := range maxChildren {
			lf := &leaf{count: maxLeafChunks}
			for j := range maxLeafChunks {
				lf.chunks[j] = strings.Repeat(string(ch), maxLeafBytes)
			}
			lf.recompute()
			b.setChild(i, tree{leaf: lf})
		}
		b.recompute()
		return tree{branch: b}
	}
	fullLeft := makeFullH1('L')
	smallLeaf := tree{leaf: newSingleLeaf(strings.Repeat("S", minLeafBytes))}
	wantJR := fullLeft.byteLen() + smallLeaf.byteLen()
	jr := joinRaw(fullLeft, smallLeaf)
	if jr.height() != 2 || jr.byteLen() != wantJR {
		t.Fatalf("joinRight overflow failed: h=%d len=%d want=%d", jr.height(), jr.byteLen(), wantJR)
	}
	fullRight := makeFullH1('R')
	smallLeaf2 := tree{leaf: newSingleLeaf(strings.Repeat("T", minLeafBytes))}
	wantJL := smallLeaf2.byteLen() + fullRight.byteLen()
	jl := joinRaw(smallLeaf2, fullRight)
	if jl.height() != 2 || jl.byteLen() != wantJL {
		t.Fatalf("joinLeft overflow failed: h=%d len=%d want=%d", jl.height(), jl.byteLen(), wantJL)
	}
	// Trigger branch.clearTail on height>=2.
	h2.branch.clearTail(h2.branch.count - 1)
}

type errWriter struct {
	failAfter int
	written   int
	err       error
}

func (w *errWriter) Write(p []byte) (int, error) {
	if w.written+len(p) > w.failAfter {
		take := max(0, w.failAfter-w.written)
		w.written += take
		return take, w.err
	}
	w.written += len(p)
	return len(p), nil
}

func TestRope_WriteTo(t *testing.T) {
	t.Parallel()

	// Empty rope.
	var empty Rope
	var sb strings.Builder
	n, err := empty.WriteTo(&sb)
	if err != nil || n != 0 || sb.Len() != 0 {
		t.Fatalf("empty WriteTo = (%d, %v, %q)", n, err, sb.String())
	}

	// Multi-leaf rope.
	want := strings.Repeat("alpha beta gamma\n", 1000)
	r := New(want)
	n, err = r.WriteTo(&sb)
	if err != nil || n != int64(len(want)) || sb.String() != want {
		t.Fatalf("multi-leaf WriteTo = (%d, %v), want %d", n, err, len(want))
	}

	// Mid-stream write error stops immediately and returns partial bytes.
	sentinel := errors.New("disk full")
	ew := &errWriter{failAfter: 1000, err: sentinel}
	n, err = r.WriteTo(ew)
	if !errors.Is(err, sentinel) || n != 1000 {
		t.Fatalf("failing WriteTo = (%d, %v), want (1000, %v)", n, err, sentinel)
	}
}

func TestRope_IOInterfaces(t *testing.T) {
	t.Parallel()

	// Zero-value Rope accepts Write, WriteString, and WriteByte.
	var r Rope
	if n, err := r.Write(nil); err != nil || n != 0 || r.Len() != 0 {
		t.Fatalf("empty Write = (%d, %v), len=%d", n, err, r.Len())
	}
	buf := []byte("hello")
	if n, err := r.Write(buf); err != nil || n != 5 {
		t.Fatalf("Write = (%d, %v)", n, err)
	}
	// Mutating caller slice must not mutate the rope.
	buf[0] = 'X'
	if r.String() != "hello" {
		t.Fatalf("Write retained caller buffer: got %q", r.String())
	}
	if n, err := r.WriteString(" world"); err != nil || n != 6 {
		t.Fatalf("WriteString = (%d, %v)", n, err)
	}
	if err := r.WriteByte('\n'); err != nil || r.LineCount() != 2 {
		t.Fatalf("WriteByte newline: err=%v lines=%d", err, r.LineCount())
	}
	// Raw non-ASCII bytes must occupy exactly 1 byte each.
	for _, b := range []byte{0x00, 0xff} {
		before := r.Len()
		if err := r.WriteByte(b); err != nil {
			t.Fatalf("WriteByte(%#x) err=%v", b, err)
		}
		if r.Len() != before+1 || r.ByteAt(before) != b {
			t.Fatalf("WriteByte(%#x) len=%d/%d got=%#x", b, r.Len(), before+1, r.ByteAt(before))
		}
	}
	if _, err := fmt.Fprintf(&r, ":%d", 42); err != nil {
		t.Fatalf("Fprintf err=%v", err)
	}
	// Large Write (> maxLeafBytes * maxLeafChunks) splits across multiple leaves and branches.
	large := []byte(strings.Repeat("0123456789abcdef", 600))
	if n, err := r.Write(large); err != nil || n != len(large) {
		t.Fatalf("large Write = (%d, %v)", n, err)
	}

	// ReadAt edge cases.
	var empty Rope
	dst := make([]byte, 4)
	if n, err := empty.ReadAt(dst, 0); n != 0 || !errors.Is(err, io.EOF) {
		t.Fatalf("empty ReadAt = (%d, %v), want (0, EOF)", n, err)
	}
	if n, err := r.ReadAt(dst, -1); n != 0 || err == nil {
		t.Fatalf("negative ReadAt = (%d, %v), want error", n, err)
	}
	if n, err := r.ReadAt(dst, int64(r.Len())); n != 0 || !errors.Is(err, io.EOF) {
		t.Fatalf("EOF ReadAt = (%d, %v), want (0, EOF)", n, err)
	}
	if n, err := r.ReadAt(dst, int64(r.Len())+10); n != 0 || !errors.Is(err, io.EOF) {
		t.Fatalf("past-EOF ReadAt = (%d, %v), want (0, EOF)", n, err)
	}
	if n, err := r.ReadAt(nil, 0); n != 0 || err != nil {
		t.Fatalf("zero-len ReadAt = (%d, %v), want (0, nil)", n, err)
	}

	// Full, short, and multi-leaf SectionReader reads match String().
	full := r.String()
	short := make([]byte, 8)
	n, err := r.ReadAt(short, int64(len(full)-3))
	if n != 3 || !errors.Is(err, io.EOF) || string(short[:n]) != full[len(full)-3:] {
		t.Fatalf("short ReadAt = (%d, %v, %q)", n, err, string(short[:n]))
	}
	sr := io.NewSectionReader(&r, 0, int64(r.Len()))
	gotAll, err := io.ReadAll(sr)
	if err != nil || string(gotAll) != full {
		t.Fatalf("SectionReader ReadAll mismatch: err=%v len=%d/%d", err, len(gotAll), len(full))
	}
}
