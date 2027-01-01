package rope

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func checkBTree(t *rapid.T, rt tree) {
	proptest.True(t, "root leaf/branch exclusive", rt.leaf == nil || rt.branch == nil)
	if rt.empty() {
		return
	}
	checkBTreeNode(t, rt, true, rt.height())
}

func checkBTreeNode(t *rapid.T, rt tree, isRoot bool, wantHeight int) {
	proptest.True(t, "node leaf/branch exclusive", rt.leaf == nil || rt.branch == nil)
	proptest.Equal(t, "node height", rt.height(), wantHeight)
	if rt.leaf != nil {
		lf := rt.leaf
		minC := minLeafChunks
		if isRoot {
			minC = 1
		}
		proptest.True(t, "leaf count bounds", lf.count >= minC && lf.count <= maxLeafChunks)
		sumLen, sumNL := 0, 0
		for i := range lf.count {
			c := lf.chunks[i]
			proptest.True(t, "chunk length bounds", len(c) > 0 && len(c) <= maxLeafBytes)
			proptest.Equal(t, "chunk newline count", lf.nl[i], strings.Count(c, "\n"))
			sumLen += len(c)
			sumNL += lf.nl[i]
		}
		for i := lf.count; i < maxLeafChunks; i++ {
			proptest.True(t, "leaf tail cleared", lf.chunks[i] == "" && lf.nl[i] == 0)
		}
		proptest.Equal(t, "leaf byteLen", lf.byteLen, sumLen)
		proptest.Equal(t, "leaf newlines", lf.newlines, sumNL)
		return
	}
	b := rt.branch
	proptest.True(t, "branch height >= 1", b.height >= 1)
	minC := minChildren
	if isRoot {
		minC = 2
	}
	proptest.True(t, "branch count bounds", b.count >= minC && b.count <= maxChildren)
	sumLen, sumNL := 0, 0
	for i := range b.count {
		if b.height == 1 {
			proptest.True(t, "height-1 leaf present", b.leaves[i] != nil)
			proptest.True(t, "height-1 children unused", b.children[i] == nil)
			checkBTreeNode(t, tree{leaf: b.leaves[i]}, false, 0)
			proptest.Equal(t, "childLen", b.childLen[i], b.leaves[i].byteLen)
			proptest.Equal(t, "childNL", b.childNL[i], b.leaves[i].newlines)
		} else {
			proptest.True(t, "branch child present", b.children[i] != nil)
			proptest.True(t, "branch leaves unused", b.leaves[i] == nil)
			checkBTreeNode(t, tree{branch: b.children[i]}, false, b.height-1)
			proptest.Equal(t, "childLen", b.childLen[i], b.children[i].byteLen)
			proptest.Equal(t, "childNL", b.childNL[i], b.children[i].newlines)
		}
		sumLen += b.childLen[i]
		sumNL += b.childNL[i]
	}
	for i := b.count; i < maxChildren; i++ {
		proptest.True(t, "branch tail cleared",
			b.children[i] == nil && b.leaves[i] == nil && b.childLen[i] == 0 && b.childNL[i] == 0)
	}
	proptest.Equal(t, "branch byteLen", b.byteLen, sumLen)
	proptest.Equal(t, "branch newlines", b.newlines, sumNL)
}

func TestRope_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "Stateful_model_equivalence_and_BTree_invariants", func(t *rapid.T) {
		r := New("")
		model := ""
		textGen := rapid.StringMatching(`[a-z\n]{0,40}`)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				checkBTree(t, r.root)
				proptest.Equal(t, "Len", r.Len(), len(model))
				proptest.Equal(t, "String", r.String(), model)
				wantLines := strings.Split(model, "\n")
				proptest.Equal(t, "LineCount", r.LineCount(), len(wantLines))
				proptest.SliceEqual(t, "Lines", slices.Collect(r.Lines()), wantLines)
				if len(model) > 0 {
					off := rapid.IntRange(0, len(model)).Draw(t, "off")
					line, col := r.OffsetToLineCol(off)
					proptest.Equal(t, "LineColToOffset roundtrip", r.LineColToOffset(line, col), off)
				}
			},
			"Insert": func(t *rapid.T) {
				off := rapid.IntRange(0, len(model)).Draw(t, "off")
				s := textGen.Draw(t, "s")
				r.Insert(off, s)
				model = model[:off] + s + model[off:]
			},
			"Delete": func(t *rapid.T) {
				a := rapid.IntRange(0, len(model)).Draw(t, "a")
				b := rapid.IntRange(a, len(model)).Draw(t, "b")
				r.Delete(a, b)
				model = model[:a] + model[b:]
			},
			"Replace": func(t *rapid.T) {
				a := rapid.IntRange(0, len(model)).Draw(t, "a")
				b := rapid.IntRange(a, len(model)).Draw(t, "b")
				s := textGen.Draw(t, "s")
				r.Replace(a, b, s)
				model = model[:a] + s + model[b:]
			},
			"Clear": func(_ *rapid.T) {
				r.Clear()
				model = ""
			},
			"Write": func(t *rapid.T) {
				s := textGen.Draw(t, "s")
				n, err := r.Write([]byte(s))
				proptest.True(t, "Write err nil", err == nil)
				proptest.Equal(t, "Write n", n, len(s))
				model += s
			},
			"WriteString": func(t *rapid.T) {
				s := textGen.Draw(t, "s")
				n, err := r.WriteString(s)
				proptest.True(t, "WriteString err nil", err == nil)
				proptest.Equal(t, "WriteString n", n, len(s))
				model += s
			},
			"WriteByte": func(t *rapid.T) {
				b := rapid.Byte().Draw(t, "b")
				err := r.WriteByte(b)
				proptest.True(t, "WriteByte err nil", err == nil)
				model += string([]byte{b})
			},
		})
	})

	proptest.Check(t, "ReadAt_matches_strings_Reader", func(t *rapid.T) {
		text := strings.Repeat("alpha\nbeta\ngamma\n", 120)
		r := New(text)
		ref := strings.NewReader(text)
		off := int64(rapid.IntRange(-2, len(text)+2).Draw(t, "off"))
		size := rapid.IntRange(0, 1200).Draw(t, "size")
		gotBuf := make([]byte, size)
		wantBuf := make([]byte, size)
		gn, gerr := r.ReadAt(gotBuf, off)
		wn, werr := ref.ReadAt(wantBuf, off)
		proptest.Equal(t, "ReadAt n", gn, wn)
		proptest.True(t, "ReadAt EOF match", errors.Is(gerr, io.EOF) == errors.Is(werr, io.EOF))
		proptest.True(t, "ReadAt err nilness", (gerr == nil) == (werr == nil))
		proptest.SliceEqual(t, "ReadAt bytes", gotBuf[:gn], wantBuf[:wn])
	})

	proptest.Check(t, "MultiLeaf_model_equivalence_and_index_operations", func(t *rapid.T) {
		seed := strings.Repeat("alpha\nbeta\ngamma\n", 1000) // ~17 KiB, multi-leaf branch tree
		r := New(seed)
		proptest.True(t, "seed builds multi-level tree", r.root.height() >= 1)
		model := seed

		checkIndex := func(t *rapid.T) {
			checkBTree(t, r.root)
			proptest.Equal(t, "Len", r.Len(), len(model))
			proptest.Equal(t, "String", r.String(), model)
			var sb strings.Builder
			written, err := r.WriteTo(&sb)
			proptest.True(t, "WriteTo err nil", err == nil)
			proptest.Equal(t, "WriteTo bytes", written, int64(len(model)))
			proptest.Equal(t, "WriteTo content", sb.String(), model)
			proptest.Equal(t, "Chunks concat", strings.Join(slices.Collect(r.Chunks()), ""), model)

			lines := strings.Split(model, "\n")
			proptest.Equal(t, "LineCount", r.LineCount(), len(lines))
			lineIdx := rapid.IntRange(0, len(lines)-1).Draw(t, "lineIdx")
			proptest.Equal(t, "Line", r.Line(lineIdx), lines[lineIdx])

			wantStart := 0
			for i := range lineIdx {
				wantStart += len(lines[i]) + 1
			}
			proptest.Equal(t, "LineStart", r.LineStart(lineIdx), wantStart)

			if len(model) > 0 {
				off := rapid.IntRange(0, len(model)-1).Draw(t, "byteOff")
				proptest.Equal(t, "ByteAt", r.ByteAt(off), model[off])
			}
			a := rapid.IntRange(0, len(model)).Draw(t, "sliceA")
			b := rapid.IntRange(a, len(model)).Draw(t, "sliceB")
			proptest.Equal(t, "Slice", r.Slice(a, b), model[a:b])

			pos := rapid.IntRange(0, len(model)).Draw(t, "pos")
			wantLine := strings.Count(model[:pos], "\n")
			wantCol := pos - (strings.LastIndexByte(model[:pos], '\n') + 1)
			gotLine, gotCol := r.OffsetToLineCol(pos)
			proptest.Equal(t, "OffsetToLineCol line", gotLine, wantLine)
			proptest.Equal(t, "OffsetToLineCol col", gotCol, wantCol)
			proptest.Equal(t, "LineColToOffset roundtrip", r.LineColToOffset(gotLine, gotCol), pos)
		}

		checkIndex(t)
		for range 8 {
			op := rapid.IntRange(0, 2).Draw(t, "op")
			switch op {
			case 0:
				off := rapid.IntRange(0, len(model)).Draw(t, "insOff")
				chunk := strings.Repeat(rapid.StringMatching(`[a-z\n]{1,16}`).Draw(t, "chunk"), 120)
				r.Insert(off, chunk)
				model = model[:off] + chunk + model[off:]
			case 1:
				a := rapid.IntRange(0, len(model)).Draw(t, "delA")
				b := rapid.IntRange(a, len(model)).Draw(t, "delB")
				r.Delete(a, b)
				model = model[:a] + model[b:]
			case 2:
				a := rapid.IntRange(0, len(model)).Draw(t, "repA")
				b := rapid.IntRange(a, len(model)).Draw(t, "repB")
				chunk := rapid.StringMatching(`[0-9\n]{0,600}`).Draw(t, "repChunk")
				if rapid.Bool().Draw(t, "doubleChunk") {
					chunk += chunk
				}
				r.Replace(a, b, chunk)
				model = model[:a] + chunk + model[b:]
			}
			checkIndex(t)
		}
	})

	ropeGen := rapid.Custom(func(t *rapid.T) *Rope {
		return New(rapid.StringMatching(`[a-z\n]{0,40}`).Draw(t, "text"))
	})
	ropeConcat := func(a, b *Rope) *Rope {
		out := a.Clone()
		out.Insert(out.Len(), b.String())
		return out
	}
	proptest.Monoid(t, "RopeConcat", proptest.AlgebraSpec[*Rope, string]{
		Gen:      ropeGen,
		Identity: func() *Rope { return New("") },
		Combine:  ropeConcat,
		Observe:  (*Rope).String,
		Equal:    func(a, b string) bool { return a == b },
		CheckInternal: func(t *rapid.T, r *Rope) {
			checkBTree(t, r.root)
		},
	})
	proptest.MonoidHomomorphism(
		t,
		"Rope_String",
		ropeGen,
		func() *Rope { return New("") },
		ropeConcat,
		func() string { return "" },
		func(a, b string) string { return a + b },
		func(r *Rope) string { return r.String() },
		func(a, b string) bool { return a == b },
	)
	proptest.MonoidHomomorphism(
		t,
		"Rope_Len",
		ropeGen,
		func() *Rope { return New("") },
		ropeConcat,
		func() int { return 0 },
		func(a, b int) int { return a + b },
		func(r *Rope) int { return r.Len() },
		func(a, b int) bool { return a == b },
	)
}

func TestRope_Complexity(t *testing.T) {
	r := New(strings.Repeat("line of text content\n", 2000))
	var sinkB byte
	var sinkI int
	proptest.AssertZeroAllocs(t, "Len", func() { sinkI = r.Len() })
	proptest.AssertZeroAllocs(t, "LineCount", func() { sinkI = r.LineCount() })
	proptest.AssertZeroAllocs(t, "ByteAt", func() { sinkB = r.ByteAt(10000) })
	proptest.AssertZeroAllocs(t, "LineStart", func() { sinkI = r.LineStart(1000) })
	proptest.AssertZeroAllocs(t, "OffsetToLineCol", func() { sinkI, _ = r.OffsetToLineCol(10000) })
	proptest.AssertZeroAllocs(t, "LineColToOffset", func() { sinkI = r.LineColToOffset(1000, 5) })
	proptest.AssertZeroAllocsIter(t, "Chunks", func() int {
		total, cnt := 0, 0
		for c := range r.Chunks() {
			total += len(c)
			cnt++
		}
		sinkI = total
		return cnt
	})
	_, _ = sinkB, sinkI
}

func TestRope_EmpiricalComplexity(t *testing.T) {
	proptest.SkipUnlessEmpirical(t)

	var sinkB byte
	var sinkI int
	proptest.AssertBigO(t, "ByteAt", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		r := New(strings.Repeat("a", n))
		return func(iters int) {
			for i := range iters {
				sinkB = r.ByteAt(i % n)
			}
		}
	})
	proptest.AssertBigO(t, "LineStart", proptest.BigOLogN, proptest.StandardSizes, func(n int) func(int) {
		r := New(strings.Repeat("abc\n", n/4+1)[:n])
		lines := r.LineCount()
		return func(iters int) {
			for i := range iters {
				sinkI = r.LineStart(i % lines)
			}
		}
	})
	_, _ = sinkB, sinkI
}

func checkBTreeTest(t testing.TB, rt tree) {
	t.Helper()
	if rt.leaf != nil && rt.branch != nil {
		t.Fatal("tree has both leaf and branch")
	}
	if rt.empty() {
		return
	}
	checkBTreeNodeTest(t, rt, true, rt.height())
}

func checkBTreeNodeTest(t testing.TB, rt tree, isRoot bool, wantHeight int) {
	t.Helper()
	if rt.leaf != nil && rt.branch != nil {
		t.Fatal("node has both leaf and branch")
	}
	if rt.height() != wantHeight {
		t.Fatalf("node height = %d, want %d", rt.height(), wantHeight)
	}
	if rt.leaf != nil {
		lf := rt.leaf
		minC := minLeafChunks
		if isRoot {
			minC = 1
		}
		if lf.count < minC || lf.count > maxLeafChunks {
			t.Fatalf("leaf count %d out of [%d, %d]", lf.count, minC, maxLeafChunks)
		}
		sumLen, sumNL := 0, 0
		for i := range lf.count {
			c := lf.chunks[i]
			if len(c) == 0 || len(c) > maxLeafBytes {
				t.Fatalf("chunk %d length %d out of (0, %d]", i, len(c), maxLeafBytes)
			}
			if lf.nl[i] != strings.Count(c, "\n") {
				t.Fatalf("chunk %d newline mismatch", i)
			}
			sumLen += len(c)
			sumNL += lf.nl[i]
		}
		for i := lf.count; i < maxLeafChunks; i++ {
			if lf.chunks[i] != "" || lf.nl[i] != 0 {
				t.Fatalf("leaf tail slot %d not cleared", i)
			}
		}
		if lf.byteLen != sumLen || lf.newlines != sumNL {
			t.Fatalf("leaf metadata mismatch: len=%d/%d nl=%d/%d", lf.byteLen, sumLen, lf.newlines, sumNL)
		}
		return
	}
	b := rt.branch
	if b.height < 1 {
		t.Fatalf("branch height %d < 1", b.height)
	}
	minC := minChildren
	if isRoot {
		minC = 2
	}
	if b.count < minC || b.count > maxChildren {
		t.Fatalf("branch count %d out of [%d, %d]", b.count, minC, maxChildren)
	}
	sumLen, sumNL := 0, 0
	for i := range b.count {
		if b.height == 1 {
			if b.leaves[i] == nil || b.children[i] != nil {
				t.Fatalf("height-1 branch slot %d invalid", i)
			}
			checkBTreeNodeTest(t, tree{leaf: b.leaves[i]}, false, 0)
			if b.childLen[i] != b.leaves[i].byteLen || b.childNL[i] != b.leaves[i].newlines {
				t.Fatalf("height-1 branch metadata mismatch at %d", i)
			}
		} else {
			if b.children[i] == nil || b.leaves[i] != nil {
				t.Fatalf("branch slot %d invalid", i)
			}
			checkBTreeNodeTest(t, tree{branch: b.children[i]}, false, b.height-1)
			if b.childLen[i] != b.children[i].byteLen || b.childNL[i] != b.children[i].newlines {
				t.Fatalf("branch metadata mismatch at %d", i)
			}
		}
		sumLen += b.childLen[i]
		sumNL += b.childNL[i]
	}
	for i := b.count; i < maxChildren; i++ {
		if b.children[i] != nil || b.leaves[i] != nil || b.childLen[i] != 0 || b.childNL[i] != 0 {
			t.Fatalf("branch tail slot %d not cleared", i)
		}
	}
	if b.byteLen != sumLen || b.newlines != sumNL {
		t.Fatalf("branch summary mismatch: len=%d/%d nl=%d/%d", b.byteLen, sumLen, b.newlines, sumNL)
	}
}

func ropeFuzzSeeds() [][]byte {
	return [][]byte{
		{0, 0, 5, 'a', '\n', 'b', 'c', 1, 0, 2, 2, 1, 3, 0, 1},
		{3, 0, 0, 0, 0, 4, 4, 0, 0, 3, 'k', '\n', 'm'},
	}
}

func runRopeFuzzScript(t *testing.T, script []byte, opsSeen *[5]bool) int {
	t.Helper()
	if len(script) > 256 {
		script = script[:256]
	}
	r := New("")
	model := ""
	ops := 0
	for i := 0; i < len(script) && ops < 64; ops++ {
		op := script[i] % 5
		i++
		if opsSeen != nil {
			opsSeen[op] = true
		}
		switch op {
		case 0: // insert small
			if i+2 > len(script) {
				break
			}
			off := int(script[i]) % (len(model) + 1)
			n := int(script[i+1]) % 24
			i += 2
			var sb strings.Builder
			for j := range n {
				b := script[(i+j)%len(script)]
				if b%5 == 0 {
					sb.WriteByte('\n')
				} else {
					sb.WriteByte('a' + (b % 26))
				}
			}
			s := sb.String()
			r.Insert(off, s)
			model = model[:off] + s + model[off:]
		case 1: // insert repeated multi-leaf chunk (~1.5 KiB)
			if i+1 > len(script) {
				break
			}
			off := int(script[i]) % (len(model) + 1)
			i++
			if len(model) > 32768 {
				continue
			}
			chunk := strings.Repeat("xy\nz", 384)
			r.Insert(off, chunk)
			model = model[:off] + chunk + model[off:]
		case 2: // delete
			if i+2 > len(script) {
				break
			}
			if len(model) == 0 {
				i += 2
				continue
			}
			a := int(script[i]) % (len(model) + 1)
			b := a + int(script[i+1])%(len(model)-a+1)
			i += 2
			r.Delete(a, b)
			model = model[:a] + model[b:]
		case 3: // replace
			if i+2 > len(script) {
				break
			}
			a := int(script[i]) % (len(model) + 1)
			b := a + int(script[i+1])%(len(model)-a+1)
			i += 2
			rep := "R\n"
			r.Replace(a, b, rep)
			model = model[:a] + rep + model[b:]
		case 4: // clear
			r.Clear()
			model = ""
		}
		checkBTreeTest(t, r.root)
		if r.Len() != len(model) || r.String() != model {
			t.Fatalf("rope mismatch: len=%d model=%d", r.Len(), len(model))
		}
	}
	lines := strings.Split(model, "\n")
	if r.LineCount() != len(lines) {
		t.Fatalf("LineCount=%d want %d", r.LineCount(), len(lines))
	}
	if len(model) > 0 {
		mid := len(model) / 2
		if r.ByteAt(mid) != model[mid] {
			t.Fatal("ByteAt mismatch")
		}
		if r.Slice(0, mid) != model[:mid] {
			t.Fatal("Slice mismatch")
		}
		line, col := r.OffsetToLineCol(mid)
		if r.LineColToOffset(line, col) != mid {
			t.Fatal("OffsetToLineCol roundtrip mismatch")
		}
		if r.Line(line) != lines[line] {
			t.Fatal("Line mismatch")
		}
	}
	return len(model)
}

func FuzzRopeEdits(f *testing.F) {
	for _, s := range ropeFuzzSeeds() {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, script []byte) {
		_ = runRopeFuzzScript(t, script, nil)
	})
}

func TestFuzzRopeEdits_SeedsCoverAllOpcodes(t *testing.T) {
	t.Parallel()
	var seen [5]bool
	sawNonEmpty := false
	for _, s := range ropeFuzzSeeds() {
		if n := runRopeFuzzScript(t, s, &seen); n > 0 {
			sawNonEmpty = true
		}
	}
	for op, ok := range seen {
		if !ok {
			t.Fatalf("FuzzRopeEdits seed corpus missed opcode %d", op)
		}
	}
	if !sawNonEmpty {
		t.Fatal("FuzzRopeEdits seed corpus never reached post-loop non-empty assertions")
	}
}
