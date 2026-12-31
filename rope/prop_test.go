package rope

import (
	"slices"
	"strings"
	"testing"

	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func checkAVL(t *rapid.T, n *node) {
	if n == nil {
		return
	}
	if n.leaf != "" {
		proptest.True(t, "no internal children on leaf", n.left == nil && n.right == nil)
		proptest.Equal(t, "leaf byteLen", n.byteLen, len(n.leaf))
		proptest.Equal(t, "leaf newlines", n.newlines, strings.Count(n.leaf, "\n"))
		proptest.Equal(t, "leaf height", n.height, 1)
		return
	}
	proptest.True(t, "branch has children", n.left != nil && n.right != nil)
	checkAVL(t, n.left)
	checkAVL(t, n.right)
	proptest.Equal(t, "branch byteLen", n.byteLen, n.left.byteLen+n.right.byteLen)
	proptest.Equal(t, "branch newlines", n.newlines, n.left.newlines+n.right.newlines)
	bal := n.left.height - n.right.height
	proptest.True(t, "AVL balance", bal >= -1 && bal <= 1)
	wantH := max(n.left.height, n.right.height) + 1
	proptest.Equal(t, "branch height", n.height, wantH)
}

func TestRope_Properties(t *testing.T) {
	t.Parallel()

	proptest.Check(t, "Stateful_model_equivalence_and_AVL_invariants", func(t *rapid.T) {
		r := New("")
		model := ""
		textGen := rapid.StringMatching(`[a-z\n]{0,40}`)

		t.Repeat(map[string]func(*rapid.T){
			"": func(t *rapid.T) {
				checkAVL(t, r.root)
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
		})
	})

	proptest.Check(t, "MultiLeaf_model_equivalence_and_index_operations", func(t *rapid.T) {
		seed := strings.Repeat("alpha\nbeta\ngamma\n", 120) // > 2 KiB, multi-leaf
		r := New(seed)
		model := seed

		checkIndex := func(t *rapid.T) {
			checkAVL(t, r.root)
			proptest.Equal(t, "Len", r.Len(), len(model))
			proptest.Equal(t, "String", r.String(), model)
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
				chunk := strings.Repeat(rapid.StringMatching(`[a-z\n]{1,12}`).Draw(t, "chunk"), 40)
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
				chunk := rapid.StringMatching(`[0-9\n]{0,300}`).Draw(t, "repChunk")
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
			checkAVL(t, r.root)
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

func checkAVLTest(t testing.TB, n *node) {
	t.Helper()
	if n == nil {
		return
	}
	if n.leaf != "" {
		if n.left != nil || n.right != nil {
			t.Fatal("leaf node has children")
		}
		if n.byteLen != len(n.leaf) || n.newlines != strings.Count(n.leaf, "\n") || n.height != 1 {
			t.Fatal("invalid leaf metadata")
		}
		return
	}
	if n.left == nil || n.right == nil {
		t.Fatal("branch node missing child")
	}
	checkAVLTest(t, n.left)
	checkAVLTest(t, n.right)
	bal := n.left.height - n.right.height
	if bal < -1 || bal > 1 {
		t.Fatalf("AVL balance out of range: %d", bal)
	}
	if n.byteLen != n.left.byteLen+n.right.byteLen ||
		n.newlines != n.left.newlines+n.right.newlines ||
		n.height != max(n.left.height, n.right.height)+1 {
		t.Fatal("invalid branch metadata")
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
		case 1: // insert repeated multi-leaf chunk
			if i+1 > len(script) {
				break
			}
			off := int(script[i]) % (len(model) + 1)
			i++
			if len(model) > 4096 {
				continue
			}
			chunk := strings.Repeat("xy\nz", 48)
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
		checkAVLTest(t, r.root)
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
