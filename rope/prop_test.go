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
	proptest.AssertZeroAllocsIter(t, "Chunks", func() {
		total := 0
		for c := range r.Chunks() {
			total += len(c)
		}
		sinkI = total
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
